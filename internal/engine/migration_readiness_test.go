//go:build linux

// File migration_readiness_test.go qualifies delayed setup, terminal refusal,
// progress/backoff gating and ownership fencing without production traffic.
package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"paqet/internal/protocol"
	"paqet/internal/tnet/kcp"
)

// TestMigrationRetryClaimBounds uses synthetic time so long production backoffs
// are checked without sleeping or sending speculative setup traffic.
func TestMigrationRetryClaimBounds(t *testing.T) {
	e := reloadFixture(t)
	ctx, cancel := context.WithCancel(e.ctx)
	defer cancel()
	p := &peer{engine: e, ctx: ctx}
	c := new(kcp.Conn)
	now := time.Now()
	var m migrationNegotiationState
	if !m.claim(p, c, now, 10, true) || m.claim(p, c, now, 11, true) {
		t.Fatal("setup not serialized")
	}
	m.running = false
	m.failures = 1
	m.acked = 10
	m.next = now.Add(15 * time.Second)
	if m.claim(p, c, now.Add(14*time.Second), 11, false) {
		t.Fatal("backoff ignored")
	}
	if m.claim(p, c, now.Add(time.Minute), 10, false) {
		t.Fatal("dead carrier repeatedly probed")
	}
	if m.claim(p, c, now.Add(time.Minute), 9, false) {
		t.Fatal("decreased counter manufactured progress")
	}
	if !m.claim(p, c, now.Add(time.Minute), 11, false) {
		t.Fatal("healthy progress did not permit retry")
	}
	other := &peer{engine: e}
	if m.claim(other, c, now, 11, true) {
		t.Fatal("live owner lost setup ownership")
	}
	m.declined = true
	cancel()
	if m.claim(other, c, now, 20, true) || !m.declined {
		t.Fatal("handoff forgot explicit refusal")
	}
	if !m.claim(other, new(kcp.Conn), now, 0, true) || m.declined || m.failures != 0 {
		t.Fatal("new carrier inherited stale setup state")
	}
	for i, want := range []time.Duration{15 * time.Second, 30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 5 * time.Minute} {
		if got := migrationRetryDelay(uint32(i + 1)); got != want {
			t.Fatalf("round %d backoff %s want %s", i+1, got, want)
		}
	}
	if migrationRetryDelay(32) != 5*time.Minute {
		t.Fatal("backoff overflowed its ceiling")
	}
}

// waitMigrationSetup waits for a bounded control-state transition, avoiding
// dependence on an arbitrary sleep or leaked asynchronous work at test teardown.
func waitMigrationSetup(t *testing.T, s *slot, predicate func(migrationNegotiationState) bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		s.migrationMu.Lock()
		state := s.migrationSetup
		s.migrationMu.Unlock()
		if predicate(state) {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("migration setup did not reach expected state")
}

// TestMigrationReadinessRecoversAfterExhaustion fails all three initial replies,
// delivers an ordinary ping, then obtains a token without replacing the carrier.
func TestMigrationReadinessRecoversAfterExhaustion(t *testing.T) {
	e := reloadFixture(t)
	listener := migrationServer(t)
	server, c := acceptedMigrationPair(t, listener, "127.0.0.1")
	server.UDPSession.SetNoDelay(1, 10, 2, 1)
	p := &peer{engine: e, endpoint: Endpoint{PathRecovery: PathRecoveryConfig{PreserveConnections: true, probeTimeout: 100 * time.Millisecond}}}
	s := &slot{}
	s.conn.Store(c)
	p.slots = []*slot{s}
	var requests atomic.Int32
	server.Session.SetDeadline(time.Now().Add(5 * time.Second))
	go func() {
		for {
			stream, err := server.AcceptStrm()
			if err != nil {
				return
			}
			var q protocol.Proto
			if q.Read(stream) != nil {
				stream.Close()
				continue
			}
			switch q.Type {
			case protocol.PMTOKEN:
				if requests.Add(1) > 3 {
					(&protocol.Proto{Type: protocol.PMREPLY, Capability: [32]byte{31}}).Write(stream)
				}
			case protocol.PPING:
				(&protocol.Proto{Type: protocol.PPONG}).Write(stream)
			}
			stream.Close()
		}
	}()
	e.scheduleMigrationNegotiation(p, s, c, time.Now(), true)
	waitMigrationSetup(t, s, func(m migrationNegotiationState) bool { return !m.running && m.failures == 1 })
	if requests.Load() != 3 || c.Migration.Load() != nil {
		t.Fatal("initial failure fixture did not exhaust setup")
	}
	s.migrationMu.Lock()
	oldAck := s.migrationSetup.acked
	s.migrationMu.Unlock()
	if err := c.Ping(true); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for c.UDPSession.TransportStats().AckedBytes <= oldAck && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if c.UDPSession.TransportStats().AckedBytes <= oldAck {
		t.Fatal("ordinary ping did not create actual ACK progress")
	}
	e.scheduleMigrationNegotiation(p, s, c, time.Now(), false)
	e.wg.Wait()
	if requests.Load() != 3 {
		t.Fatal("traffic progress bypassed backoff")
	}
	e.scheduleMigrationNegotiation(p, s, c, time.Now().Add(time.Minute), false)
	waitMigrationSetup(t, s, func(m migrationNegotiationState) bool { return !m.running && c.Migration.Load() != nil })
	if requests.Load() != 4 || c.Migration.Load().Token[0] != 31 || s.conn.Load() != c || c.Session.IsClosed() {
		t.Fatal("retry did not restore capability on original carrier")
	}
	ready, running, declined, failed, retry := s.migrationReadiness(c, time.Now())
	if ready != 1 || running != 0 || declined != 0 || failed != 1 || retry != 0 {
		t.Fatal("readiness gauges lost recovered state")
	}
}

// TestMigrationRefusalSurvivesOwnerHandoff prevents background retries and
// transferred staging ownership from repeatedly probing a healthy legacy peer.
func TestMigrationRefusalSurvivesOwnerHandoff(t *testing.T) {
	e := reloadFixture(t)
	s, server := openingCarrier(t, 4817)
	c := s.conn.Load()
	ctx, cancel := context.WithCancel(e.ctx)
	defer cancel()
	endpoint := Endpoint{PathRecovery: PathRecoveryConfig{PreserveConnections: true, probeTimeout: time.Second}}
	p := &peer{engine: e, ctx: ctx, endpoint: endpoint}
	var requests atomic.Int32
	go func() {
		for {
			stream, err := server.AcceptStream()
			if err != nil {
				return
			}
			var q protocol.Proto
			if q.Read(stream) == nil {
				requests.Add(1)
				(&protocol.Proto{Type: protocol.PMREPLY, Status: 1}).Write(stream)
			}
			stream.Close()
		}
	}()
	e.scheduleMigrationNegotiation(p, s, c, time.Now(), true)
	waitMigrationSetup(t, s, func(m migrationNegotiationState) bool { return !m.running && m.declined })
	cancel()
	other := &peer{engine: e, endpoint: endpoint}
	e.scheduleMigrationNegotiation(other, s, c, time.Now().Add(time.Hour), true)
	e.wg.Wait()
	if requests.Load() != 1 {
		t.Fatal("explicit refusal was retried after handoff")
	}
	_, _, declined, _, retry := s.migrationReadiness(c, time.Now())
	if declined != 1 || retry != 0 {
		t.Fatal("terminal refusal not visible")
	}
}

// TestMigrationReadinessReleasesClosedCarrier prevents diagnostic/retry state
// from retaining a retired mux/KCP object while its pool slot remains idle.
func TestMigrationReadinessReleasesClosedCarrier(t *testing.T) {
	e := reloadFixture(t)
	s, _ := openingCarrier(t, 4818)
	c := s.conn.Load()
	p := &peer{engine: e, endpoint: Endpoint{PathRecovery: PathRecoveryConfig{PreserveConnections: true}}}
	s.migrationSetup = migrationNegotiationState{conn: c, owner: p, declined: true}
	c.Close()
	s.conn.Store(nil)
	e.scheduleMigrationNegotiation(p, s, nil, time.Now(), false)
	if s.migrationSetup.conn != nil || s.migrationSetup.owner != nil {
		t.Fatal("idle slot retained closed carrier setup state")
	}
}

// TestMigrationEmptyCapabilityRetries prevents a malformed success reply from
// silently disabling preservation or bypassing the failed-batch backoff.
func TestMigrationEmptyCapabilityRetries(t *testing.T) {
	e := reloadFixture(t)
	s, server := openingCarrier(t, 4819)
	c := s.conn.Load()
	p := &peer{engine: e, endpoint: Endpoint{PathRecovery: PathRecoveryConfig{probeTimeout: 20 * time.Millisecond}}}
	var attempts atomic.Int32
	go func() {
		for {
			stream, err := server.AcceptStream()
			if err != nil {
				return
			}
			var q protocol.Proto
			if q.Read(stream) == nil {
				n := attempts.Add(1)
				reply := protocol.Proto{Type: protocol.PMREPLY}
				if n > 1 {
					reply.Capability = [32]byte{37}
				}
				reply.Write(stream)
			}
			stream.Close()
		}
	}()
	if err := e.negotiateMigration(p, c); err != nil {
		t.Fatal(err)
	}
	if attempts.Load() != 2 || c.Migration.Load() == nil || c.Migration.Load().Token[0] != 37 {
		t.Fatal("empty capability accepted as successful setup")
	}
}
