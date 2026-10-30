//go:build linux

// File carrier_recovery_test.go: time-controlled delivery/failure tests and
// generation-race checks. Real sockets and rule ownership are checked in netns.
package engine

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"paqet/internal/conf"
	"paqet/internal/protocol"
	"paqet/internal/tnet/kcp"
)

// TestCarrierHealthDirectionalStall checks an established sender independently
// of sibling/inbound progress, idle traffic and legitimate receiver backpressure.
func TestCarrierHealthDirectionalStall(t *testing.T) {
	cfg, now := recoveryConfig(t), time.Now()
	c := new(kcp.Conn)
	h := carrierHealth{}
	h.observeCarrier(now, 0, time.Time{}, c, carrierProgress{acked: 100}, 1024, 1, 100)
	h.observeCarrier(now.Add(14*time.Second), 0, time.Time{}, c, carrierProgress{acked: 100, received: 200}, 1024, 1, 100)
	if h.ready(now.Add(14*time.Second), 0, cfg, true) {
		t.Fatal("brief delivery gap recovered")
	}
	if !h.ready(now.Add(15*time.Second), 0, cfg, true) {
		t.Fatal("inbound traffic hid outbound stall")
	}
	h.observeCarrier(now.Add(16*time.Second), 0, time.Time{}, c, carrierProgress{acked: 101}, 1024, 1, 100)
	if h.ready(now.Add(17*time.Second), 0, cfg, true) {
		t.Fatal("ACK progress did not clear stall")
	}
	for _, scenario := range []string{"idle", "no-streams", "zero-window"} {
		t.Run(scenario, func(t *testing.T) {
			h := carrierHealth{}
			pending, streams, window := uint64(1024), 1, 100
			switch scenario {
			case "idle":
				pending = 0
			case "no-streams":
				streams = 0
			case "zero-window":
				window = 0
			}
			h.observeCarrier(now, 0, time.Time{}, c, carrierProgress{}, pending, streams, window)
			if h.ready(now.Add(time.Minute), 0, cfg, true) {
				t.Fatal("non-outage became eligible")
			}
		})
	}
	h.lastAttempt = now.Add(16 * time.Second)
	if h.ready(now.Add(30*time.Second), 0, cfg, true) {
		t.Fatal("15-second cooldown ignored")
	}
	if !h.ready(now.Add(31*time.Second), 0, cfg, true) {
		t.Fatal("cooldown did not expire")
	}
}

// TestCarrierHealthTenSecondStallAndCooldown qualifies the deployed override:
// quicker detection must not accidentally shorten the independent retry budget.
func TestCarrierHealthTenSecondStallAndCooldown(t *testing.T) {
	cfg := PathRecoveryConfig{Enabled: true, StalledAfter: "10s", RetryInterval: "15s"}
	if err := cfg.prepare(false, false); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	c := new(kcp.Conn)
	h := carrierHealth{}
	h.observeCarrier(now, 0, time.Time{}, c, carrierProgress{acked: 100}, 1024, 1, 100)
	if h.ready(now.Add(10*time.Second-time.Millisecond), 0, cfg, true) {
		t.Fatal("recovery before the configured stall threshold")
	}
	if !h.ready(now.Add(10*time.Second), 0, cfg, true) {
		t.Fatal("ten-second stall did not become eligible")
	}
	h.lastAttempt = now.Add(10 * time.Second)
	if h.ready(now.Add(25*time.Second-time.Millisecond), 0, cfg, true) {
		t.Fatal("shorter stall threshold shortened the retry cooldown")
	}
	if !h.ready(now.Add(25*time.Second), 0, cfg, true) {
		t.Fatal("retry did not become eligible after fifteen seconds")
	}
}

// carrierRecoveryFixture supplies independent slots without raw socket creation.
// Every candidate still exercises the real ownership/commit implementation.
func carrierRecoveryFixture(t *testing.T) (*Engine, *peer, *slot) {
	t.Helper()
	e, old, _ := blockedRecoveryFixture(t)
	next := fixtureConfig(e.current())
	ep := next.Peers["broken"]
	ep.SharedSource, ep.Sessions, ep.MaxSessions = false, 4, 4
	next.Peers["broken"] = ep
	original := e.resourceFactory
	e.resourceFactory = func(spec resourceSpec) (*liveResource, error) {
		r, err := original(spec)
		if err == nil && spec.kind == "peer" {
			for i := 0; i < spec.endpoint.Sessions; i++ {
				r.peer.slots = append(r.peer.slots, &slot{network: conf.Network{Port: 40000 + i, IPv4: conf.Addr{Addr: &net.UDPAddr{IP: net.ParseIP("192.0.2.10"), Port: 40000 + i}}}})
			}
		}
		return r, err
	}
	if err := e.apply(next); err != nil {
		t.Fatal(err)
	}
	if e.resources["peer/broken"] == old {
		t.Fatal("fixture did not replace source contract")
	}
	p := e.resources["peer/broken"].peer
	s := p.slots[0]
	s.recoveryFailures.Store(3)
	s.recoveryHealth.lastProgress = time.Now().Add(-time.Minute)
	s.recoveryHealth.lastAttempt = time.Now()
	return e, p, s
}

// TestCarrierRecoveryPreservesSiblingsAndReload verifies only the failed slot
// changes; effective source reservations survive an identical config reload.
func TestCarrierRecoveryPreservesSiblingsAndReload(t *testing.T) {
	e, p, old := carrierRecoveryFixture(t)
	siblings := append([]*slot(nil), p.slots[1:]...)
	bind := e.resources[forwardKey(e.current().Forwards[0])]
	e.pathProbe = func(context.Context, *peer) error { return nil }
	e.recoverCarrier("broken", p, 0, old)
	if p.slots[0] == old || !old.retired.Load() || e.resources["peer/broken"].peer != p || e.resources[forwardKey(e.current().Forwards[0])] != bind {
		t.Fatal("incorrect carrier-scoped commit")
	}
	for i, s := range siblings {
		if p.slots[i+1] != s {
			t.Fatal("sibling replaced")
		}
	}
	if e.pathRecoverySucceeded.Load() != 1 || len(p.slots) != 4 {
		t.Fatal("incorrect recovery count or pool bound")
	}
	if _, err := p.connection(context.Background(), old); !errors.Is(err, net.ErrClosed) {
		t.Fatal("retired tuple could reopen", err)
	}
	newSlot := p.slots[0]
	if err := e.apply(fixtureConfig(e.current())); err != nil {
		t.Fatal(err)
	}
	if p.slots[0] != newSlot {
		t.Fatal("reload discarded effective tuple")
	}
}

// TestCarrierRecoveryRejectsObsoleteCandidate checks whole-path loss, resumed
// progress and both live and replacing configuration edits during a probe.
func TestCarrierRecoveryRejectsObsoleteCandidate(t *testing.T) {
	for _, scenario := range []string{"failed", "progress", "live-reliability", "reload", "remove", "cancel", "slot-changed"} {
		t.Run(scenario, func(t *testing.T) {
			e, p, old := carrierRecoveryFixture(t)
			var candidate *peer
			e.pathProbe = func(ctx context.Context, staged *peer) error {
				candidate = staged
				switch scenario {
				case "failed":
					return errors.New("no round-trip")
				case "progress":
					old.recoverySuccess.Store(time.Now().UnixNano())
				case "cancel":
					e.cancel()
				case "slot-changed":
					p.mu.Lock()
					p.slots[0] = &slot{}
					p.mu.Unlock()
				default:
					next := fixtureConfig(e.current())
					ep := next.Peers["broken"]
					switch scenario {
					case "live-reliability":
						ep.KCP.Interval = 40
					case "reload":
						ep.Address = "192.0.2.3:29999"
					case "remove":
						delete(next.Peers, "broken")
						next.Forwards = nil
					}
					if scenario != "remove" {
						next.Peers["broken"] = ep
					}
					if err := e.apply(next); err != nil {
						t.Fatal(err)
					}
				}
				return nil
			}
			e.recoverCarrier("broken", p, 0, old)
			if candidate == nil || !candidate.closed || e.pathRecoverySucceeded.Load() != 0 {
				t.Fatal("stale candidate committed or leaked")
			}
			if (scenario == "failed" || scenario == "progress") && p.slots[0] != old {
				t.Fatal("old tuple was disrupted")
			}
		})
	}
}

// TestCarrierAdmissionPrefersHealthy retains a fallback after a whole-peer
// outage, while avoiding suspect carriers whenever a healthy sibling exists.
func TestCarrierAdmissionPrefersHealthy(t *testing.T) {
	bad, good := &slot{}, &slot{}
	bad.suspect.Store(true)
	good.score.Store(busyCarrier + 10)
	p := &peer{slots: []*slot{bad, good}}
	for range 20 {
		if p.bestSlotLocked(nil) != good {
			t.Fatal("suspect tuple selected ahead of healthy sibling")
		}
	}
	good.suspect.Store(true)
	if p.bestSlotLocked(nil) == nil {
		t.Fatal("all-suspect fallback unavailable")
	}
}

// TestCarrierEarlyFailuresSurviveFirstSample covers short opening deadlines
// whose failures arrive before the one-second health sampler observes the slot.
func TestCarrierEarlyFailuresSurviveFirstSample(t *testing.T) {
	s := newSlot(conf.Network{}, nil, nil)
	s.recoveryFailures.Store(3)
	if !s.carrierRecoveryAllowed(time.Now().Add(16*time.Second), recoveryConfig(t), false, true) {
		t.Fatal("first sample erased failures from the new tuple")
	}
}

// TestCarrierBackpressurePreservesFailureEvidence prevents legitimate remote
// flow control from rotating a tuple, while retaining evidence if it later
// reopens its window without delivering the queued traffic.
func TestCarrierBackpressurePreservesFailureEvidence(t *testing.T) {
	cfg, now := recoveryConfig(t), time.Now()
	c := new(kcp.Conn)
	h := carrierHealth{}
	h.observeCarrier(now, 0, time.Time{}, c, carrierProgress{acked: 100}, 1024, 1, 100)
	h.observeCarrier(now.Add(16*time.Second), 3, time.Time{}, c, carrierProgress{acked: 100}, 1024, 1, 0)
	if h.ready(now.Add(16*time.Second), 3, cfg, true) {
		t.Fatal("failed openings during remote backpressure rotated a live carrier")
	}
	h.observeCarrier(now.Add(17*time.Second), 3, time.Time{}, c, carrierProgress{acked: 100}, 1024, 1, 100)
	if !h.ready(now.Add(17*time.Second), 3, cfg, true) {
		t.Fatal("remote window reopening erased failed-opening evidence")
	}
}

// TestCarrierRecoveryRestartsStagedNegotiation reproduces a verified candidate
// whose PMTOKEN reply is still outstanding when its temporary peer is retired.
// The installed carrier must finish negotiation under the lasting peer instead
// of silently losing preservation support for its entire remaining lifetime.
func TestCarrierRecoveryRestartsStagedNegotiation(t *testing.T) {
	e, p, old := carrierRecoveryFixture(t)
	ep := *p.configuration()
	ep.PathRecovery.PreserveConnections = true
	e.resources["peer/broken"].spec.endpoint = ep
	p.settings.Store(&ep)
	stagedSlot, server := openingCarrier(t, 4815)
	c := stagedSlot.conn.Load()
	firstRequest := make(chan struct{})
	negotiated := make(chan struct{})
	var stagedContext context.Context
	e.pathProbe = func(_ context.Context, staged *peer) error {
		staged.ctx, staged.cancel = context.WithCancel(e.ctx)
		stagedContext = staged.ctx
		staged.slots[0].conn.Store(c)
		go func() {
			s, err := server.AcceptStream()
			if err != nil {
				return
			}
			var request protocol.Proto
			if request.Read(s) != nil || request.Type != protocol.PMTOKEN {
				s.Close()
				return
			}
			close(firstRequest)
			<-staged.ctx.Done()
			s.Close()
			// Only a new negotiation owned by the live pool can reach here.
			s, err = server.AcceptStream()
			if err != nil {
				return
			}
			defer s.Close()
			if request.Read(s) != nil || request.Type != protocol.PMTOKEN {
				return
			}
			if (&protocol.Proto{Type: protocol.PMREPLY, Capability: [32]byte{23}}).Write(s) == nil {
				close(negotiated)
			}
		}()
		e.scheduleMigrationNegotiation(staged, staged.slots[0], c, time.Now(), true)
		select {
		case <-firstRequest:
			return nil
		case <-time.After(2 * time.Second):
			return errors.New("initial staged negotiation never started")
		}
	}
	e.recoverCarrier("broken", p, 0, old)
	if e.pathRecoverySucceeded.Load() != 1 || stagedContext == nil || stagedContext.Err() == nil {
		t.Fatal("fixture did not commit and retire the temporary owner")
	}
	select {
	case <-negotiated:
	case <-time.After(2 * time.Second):
		t.Fatal("installed carrier lost negotiation when temporary owner was canceled")
	}
	deadline := time.Now().Add(time.Second)
	for c.Migration.Load() == nil && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if cap := c.Migration.Load(); cap == nil || cap.Token[0] != 23 {
		t.Fatal("replacement did not retain its migration capability")
	}
	if p.slots[0].conn.Load() != c || c.Session.IsClosed() || p.lifecycle().Err() != nil {
		t.Fatal("negotiation disrupted the installed carrier or lasting peer")
	}
}

// TestCarrierRecoveryNegotiationHandoffGuards keeps disabled preservation quiet
// and retains an already negotiated token/epoch through temporary-owner cleanup.
func TestCarrierRecoveryNegotiationHandoffGuards(t *testing.T) {
	for _, ready := range []bool{false, true} {
		t.Run(map[bool]string{false: "disabled", true: "already-ready"}[ready], func(t *testing.T) {
			e, p, old := carrierRecoveryFixture(t)
			ep := *p.configuration()
			ep.PathRecovery.PreserveConnections = ready
			e.resources["peer/broken"].spec.endpoint = ep
			p.settings.Store(&ep)
			candidateSlot, server := openingCarrier(t, 4816)
			c := candidateSlot.conn.Load()
			var capability *kcp.MigrationCapability
			if ready {
				capability = &kcp.MigrationCapability{Token: [32]byte{29}, Epoch: 7}
				c.Migration.Store(capability)
			}
			e.pathProbe = func(_ context.Context, staged *peer) error {
				staged.ctx, staged.cancel = context.WithCancel(e.ctx)
				staged.slots[0].conn.Store(c)
				return nil
			}
			e.recoverCarrier("broken", p, 0, old)
			e.wg.Wait()
			if e.pathRecoverySucceeded.Load() != 1 || c.Migration.Load() != capability || c.Session.IsClosed() || server.NumStreams() != 0 {
				t.Fatal("handoff changed capability or launched unnecessary negotiation")
			}
		})
	}
}
