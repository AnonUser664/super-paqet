//go:build linux

// File peer.go: owns outgoing carrier pools and bounded opening recovery while retaining
// healthy established stream ownership.

package engine

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"paqet/internal/conf"
	"paqet/internal/protocol"
	"paqet/internal/tnet"
	"paqet/internal/tnet/kcp"
	"sync"
	"sync/atomic"
	"time"
)

// peer owns the outgoing carrier pool; pool membership and growth are serialized separately
// from each carrier reconnect.
type peer struct {
	// Unfinished locally forwarded TCP/UDP openings reserve capacity before the
	// global connection ceiling. A silent peer cannot consume every shared slot.
	pendingOpenings atomic.Int64
	// Saturation is distinct from transport failure: rejecting excess local work
	// must never trigger source rotation or increase transport failure counters.
	openingRejected atomic.Uint64
	// Bounds saturation warning frequency independently for each peer.
	openingWarnAt atomic.Int64
	// Protects pool membership and closed state; expensive creation also uses growMu.
	mu sync.RWMutex
	// Serializes expensive pool expansion separately from read-only carrier selection.
	growMu sync.Mutex
	// Rejects future work after lifecycle shutdown has begun.
	closed bool
	// Next permitted pool growth attempt after an allocation failure.
	growRetry time.Time
	// Bounded growth retry delay to prevent repeated failure from consuming resources.
	growBackoff time.Duration
	// Optional test seam for allocation/growth races; normal runtime uses allocateSlot.
	createSlot func(context.Context) (*slot, error)
	// Owning runtime for limits, cancellation, firewall and diagnostics.
	engine *Engine
	// Pool generation cancellation also releases half-closed application relays.
	ctx context.Context
	// Cancels generation-owned opening and relay work on replacement/removal.
	cancel context.CancelFunc
	// Endpoint-owned firewall journal; growth and close serialize their rule mutation.
	fw firewall
	// Firewall policy belongs to this generation, even during a global policy reload.
	manageFirewall bool
	// Serializes real slot allocation with final firewall teardown.
	allocationMu sync.Mutex
	// Nonshared carriers own individual journals so one tuple can be retired
	// without removing sibling rules. Allocation and transfer hold allocationMu.
	slotRules []*firewall
	// Prepared peer configuration inherited by newly allocated slots.
	endpoint Endpoint
	// Resource-owned live reliability template; nil permits small unit fixtures.
	settings *atomic.Pointer[Endpoint]
	// Carrier reservations owned by this pool, bounded by max_sessions.
	slots []*slot
	// Optional generation-owned demultiplexer for a single verified source tuple.
	shared *kcp.SharedDialer
	// One kernel reservation belongs to the pool rather than any individual lane.
	sharedGuard io.Closer
	// Prepared shared source tuple retained across lane reconnects and growth.
	sharedNetwork conf.Network
	// Atomic selection cursor used to distribute equal-pressure choices.
	next atomic.Uint64
	// Recovery only responds to transport failures, never target rejection or an idle peer.
	recoveryFailures atomic.Uint64
	recoverySuccess  atomic.Int64
	recoveryPending  atomic.Bool
	// Serializes low-frequency progress accounting with a staged probe's final check.
	recoveryMu     sync.Mutex
	recoveryHealth pathHealth
}

// slot retains a source reservation and an atomically published carrier generation, plus
// pressure score/backoff.
type slot struct {
	// Cached stream/traffic pressure; selection need not scan every stream or packet counter.
	score atomic.Uint64
	// Kernel port reservation owned by this slot until pool teardown.
	guard io.Closer
	// Per-source dispatcher permits preserving a conversation when the socket moves.
	transport *kcp.SharedDialer
	// Scoped rule ownership transferred with this slot during verified recovery.
	fw *firewall
	// Serializes cached-generation replacement and reconnect backoff.
	mu sync.Mutex
	// Atomically published owned outgoing carrier generation; readers validate it before
	// invalidation.
	conn atomic.Pointer[kcp.Conn]
	// Prepared source reservation for this carrier; replacement reuses this endpoint contract.
	network conf.Network
	// Earliest reconnect after a failed carrier creation.
	retry time.Time
	// Bounded reconnect delay; successful creation resets it.
	backoff time.Duration
	// Low-frequency health accounting is independent for each physical tuple.
	recoveryFailures atomic.Uint64
	recoverySuccess  atomic.Int64
	recoveryPending  atomic.Bool
	suspect          atomic.Bool
	// A selected old slot may outlive publication briefly; it must never reopen
	// a released source reservation after a successful recovery transaction.
	retired        atomic.Bool
	recoveryMu     sync.Mutex
	recoveryHealth carrierHealth
	// One bounded post-move warning is sampled with ordinary carrier health.
	migrationWatch migrationObservation
	// Bounds background capability negotiation independently of relay ownership.
	migrationMu    sync.Mutex
	migrationSetup migrationNegotiationState
}

var (
	errPeerReconnectBackoff  = errors.New("peer reconnect backoff")
	errPeerCarriersExhausted = errors.New("all peer carriers failed this opening attempt")
)

// connection lazily creates or reuses a slot carrier, sends its flag setup and preserves
// reconnect backoff.
func (p *peer) connection(ctx context.Context, s *slot) (*kcp.Conn, error) {
	if s.retired.Load() {
		return nil, net.ErrClosed
	}
	if c := s.conn.Load(); c != nil && !c.Session.IsClosed() {
		return c, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.retired.Load() {
		return nil, net.ErrClosed
	}
	p.mu.RLock()
	closed := p.closed
	p.mu.RUnlock()
	if closed {
		return nil, net.ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c := s.conn.Load(); c != nil {
		if !c.Session.IsClosed() {
			return c, nil
		}
		c.Close()
		s.conn.Store(nil)
		s.score.Store(0)
	}
	if time.Now().Before(s.retry) {
		return nil, errPeerReconnectBackoff
	}
	endpoint := p.configuration()
	a, err := resolvePeerAddress(ctx, net.DefaultResolver, endpoint.Address)
	if err != nil {
		return nil, p.recordConnectFailure(ctx, s, endpoint.Address, "resolve", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var conn tnet.Conn
	if p.shared != nil {
		conn, err = p.shared.Dial(a, &endpoint.KCP)
	} else if s.transport != nil {
		conn, err = s.transport.Dial(a, &endpoint.KCP)
	} else if endpoint.PathRecovery.PreserveConnections {
		s.transport, err = kcp.NewSharedDialer(&endpoint.KCP, s.network, 2)
		if err == nil {
			conn, err = s.transport.Dial(a, &endpoint.KCP)
		}
	} else {
		conn, err = kcp.Dial(a, &endpoint.KCP, s.network)
	}
	if err != nil {
		return nil, p.recordConnectFailure(ctx, s, endpoint.Address, "dial", err)
	}
	c := conn.(*kcp.Conn)
	setupCtx, cancelSetup := context.WithTimeout(ctx, p.engine.current().Limits.OpenDuration)
	stopSetup := context.AfterFunc(setupCtx, func() { c.Close() })
	var setupErr error
	if endpoint.Network.Backend != conf.UDPBackend {
		strm, err := c.OpenStrmContext(setupCtx)
		if err == nil {
			setupDeadline, _ := setupCtx.Deadline()
			strm.SetDeadline(setupDeadline)
			err = (&protocol.Proto{Type: protocol.PTCPF, TCPF: endpoint.Network.TCP.RF}).Write(strm)
			// Setup owns an unpublished carrier: its context can close the carrier
			// if this ordinary close stalls, without affecting other forwards.
			strm.Close()
		}
		setupErr = err
	}
	if setupErr == nil {
		if ips := spoofReplyIPs(p.configuration().Network); len(ips) > 0 {
			setupErr = addressSetup(setupCtx, c, ips)
		}
	}
	stopped := stopSetup()
	if setupErr == nil && !stopped {
		setupErr = setupCtx.Err()
		if setupErr == nil {
			setupErr = context.Canceled
		}
	}
	cancelSetup()
	if setupErr != nil {
		c.Close()
		return nil, p.recordConnectFailure(ctx, s, endpoint.Address, "setup", setupErr)
	}
	// Publish only after control setup succeeded; other opens may now reuse this complete carrier generation.
	s.conn.Store(c)
	if endpoint.PathRecovery.PreserveConnections {
		p.engine.scheduleMigrationNegotiation(p, s, c, time.Now(), true)
	}
	p.engine.log().Debug("session.connected", "conv", c.UDPSession.GetConv(), "remote", p.configuration().Address, "local", c.LocalAddr().String(), "phase", "local_setup", "peer_verified", false)
	if p.settings != nil {
		p.engine.addEndpoint(c, p.settings, s)
	} else if p.endpoint.Adaptive == nil || *p.endpoint.Adaptive {
		p.engine.addTuner(c, p.endpoint.KCP.Sndwnd, p.endpoint.KCP.Rcvwnd, s)
	} else {
		p.engine.addPassive(c)
	}
	s.backoff = 0
	s.retry = time.Time{}
	return c, nil
}

// recordConnectFailure bounds repeated cold-path work. A canceled caller
// provides no evidence of a failed peer and must not penalize the next opener.
// The caller holds s.mu and has not published a new carrier.
func (p *peer) recordConnectFailure(ctx context.Context, s *slot, address, phase string, err error) error {
	if canceled := ctx.Err(); canceled != nil {
		return canceled
	}
	s.backoff = min(5*time.Second, max(100*time.Millisecond, s.backoff*2))
	// Full jitter spreads synchronized outages without extending the existing
	// exponential backoff ceiling or creating work while the carrier is healthy.
	retryDelay := fullJitter(s.backoff)
	s.retry = time.Now().Add(retryDelay)
	p.engine.log().Debug("session.connect_failed", "remote", address, "phase", phase, "retry_ms", retryDelay.Milliseconds(), "error", err)
	return err
}

// open opens one target stream, separates transport receipt from target failure and bounds
// carrier retry selection.
func (p *peer) open(ctx context.Context, kind byte, target string, initialTCP ...*net.TCPConn) (tnet.Strm, error) {
	ctx, cancel := context.WithTimeout(ctx, p.engine.current().Limits.OpenDuration)
	defer cancel()
	a, err := tnet.NewAddr(target)
	if err != nil {
		return nil, err
	}
	p.mu.RLock()
	attemptLimit := len(p.slots) + 1
	canUseSibling := len(p.slots) > 1 || p.configuration().MaxSessions > 1
	p.mu.RUnlock()
	// A fixed one-carrier pool cannot retry on a sibling. Keep its original
	// handshake: allocating replay identities and waiting for a commit would
	// add cost (including a server-first RTT) without enabling recovery.
	// Growable pools retain replay support before their next slot is created.
	if !canUseSibling {
		switch kind {
		case protocol.PTCP3:
			kind = protocol.PTCP2
		case protocol.PUDP3:
			kind = protocol.PUDP2
		}
	}
	var requestID [16]byte
	retryableOpening := kind == protocol.PTCP3 || kind == protocol.PUDP3
	if retryableOpening {
		if _, err := rand.Read(requestID[:]); err != nil {
			return nil, err
		}
	}
	var last error
	var excluded map[*slot]bool
	transportRetry := false
	for attempts := 0; attempts < attemptLimit; attempts++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if transportRetry {
			if err := waitOpeningRetry(ctx); err != nil {
				return nil, err
			}
		}
		s, err := p.selectSlot(ctx, excluded)
		if err != nil {
			if last != nil && err == errPeerCarriersExhausted {
				return nil, fmt.Errorf("peer unavailable: %w", last)
			}
			return nil, err
		}
		if transportRetry {
			p.engine.stats.OpenRetries.Add(1)
			transportRetry = false
		}
		c, err := p.connection(ctx, s)
		if err != nil {
			if last == nil || err != errPeerReconnectBackoff {
				last = err
			}
			if excluded == nil {
				excluded = make(map[*slot]bool)
			}
			excluded[s] = true
			continue
		}
		deadline, _ := ctx.Deadline()
		firstReply := p.receiptDeadline(time.Now(), deadline, s, excluded, c.UDPSession.GetSRTT())
		openingCtx, cancelOpening := context.WithDeadline(ctx, firstReply)
		strm, err := c.OpenStrmContext(openingCtx)
		cancelOpening()
		if err != nil {
			if errors.Is(err, context.Canceled) {
				p.invalidateIdle(s, c)
				return nil, err
			}
			var timeout interface{ Timeout() bool }
			if errors.As(err, &timeout) && timeout.Timeout() && p.engine.ctx.Err() == nil {
				p.engine.stats.OpenSYNTimeouts.Add(1)
				p.recoveryFailures.Add(1)
				s.recordTransportFailure()
				p.invalidateIdle(s, c)
				transportRetry = true
				p.engine.log().Debug("opening.syn_timeout", "remote", p.configuration().Address, "conv", c.UDPSession.GetConv(), "attempt", attempts+1, "remaining_ms", time.Until(deadline).Milliseconds(), "streams", c.Session.NumStreams(), "error", err)
			} else {
				p.invalidate(s, c)
			}
			if excluded == nil {
				excluded = make(map[*slot]bool)
			}
			excluded[s] = true
			last = err
			continue
		}
		strm.SetDeadline(firstReply)
		stop := context.AfterFunc(ctx, func() { abortStream(strm) })
		err = (&protocol.Proto{Type: kind, Addr: a, RequestID: requestID}).Write(strm)
		var ack [1]byte
		if err == nil {
			_, err = io.ReadFull(strm, ack[:])
			if err == nil && ack[0] == 2 {
				strm.SetDeadline(deadline)
				if retryableOpening {
					err = p.readOpeningResult(ctx, strm, c, s, excluded, deadline, ack[:])
				} else {
					_, err = io.ReadFull(strm, ack[:])
				}
			}
			if err == nil && ack[0] != 0 {
				err = fmt.Errorf("remote target connection rejected")
			}
		}
		// A target becomes a relay only after this winning stream commits.
		// Never retry a failed commit: its write may already have been accepted.
		if err == nil && retryableOpening {
			strm.SetDeadline(deadline)
			var initial *net.TCPConn
			if len(initialTCP) > 0 {
				initial = initialTCP[0]
			}
			err = writeOpeningCommit(strm, initial, &p.engine.stats.Sent)
			if err != nil {
				abortStream(strm)
				stop()
				return nil, fmt.Errorf("opening commit: %w", err)
			}
		}
		stopped := stop()
		if err == nil && !stopped {
			err = ctx.Err()
			if err == nil {
				err = context.Canceled
			}
		}
		if err != nil {
			var timeout interface{ Timeout() bool }
			transportTimedOut := (ack[0] == 0 || retryableOpening) && errors.As(err, &timeout) && timeout.Timeout()
			unreceivedClose := (ack[0] == 0 || retryableOpening) && (errors.Is(err, io.EOF) || errors.Is(err, io.ErrClosedPipe) || errors.Is(err, net.ErrClosed))
			if (transportTimedOut || unreceivedClose) && ctx.Err() == nil && p.engine.ctx.Err() == nil {
				// Count the failed phase independently of the eventual sibling
				// retry. A received ACK2 distinguishes target-result waiting
				// from an opening whose transport receipt never arrived.
				if transportTimedOut {
					if ack[0] == 2 {
						p.engine.stats.OpenResultTimeouts.Add(1)
					} else {
						p.engine.stats.OpenReceiptTimeouts.Add(1)
					}
				} else {
					p.engine.stats.OpenClosed.Add(1)
				}
				_, _, blocked := c.Session.ReceiveBufferStats()
				if blocked {
					p.engine.stats.OpenCapacityRetries.Add(1)
				}
				if !blocked {
					p.recoveryFailures.Add(1)
					s.recordTransportFailure()
				}
				abortStream(strm)
				// Only this new stream failed. Existing forwards retain their carrier.
				transportRetry = true
				p.engine.log().Debug("opening.transport_retry", "receive_blocked", blocked, "receipt", ack[0], "remote", p.configuration().Address, "target", target, "conv", c.UDPSession.GetConv(), "attempt", attempts+1, "remaining_ms", time.Until(deadline).Milliseconds(), "streams", c.Session.NumStreams(), "error", err)
				p.invalidateIdle(s, c)
				if excluded == nil {
					excluded = make(map[*slot]bool)
				}
				excluded[s] = true
				last = err
				continue
			}
			abortStream(strm)
			_, buffered, blocked := c.Session.ReceiveBufferStats()
			return nil, fmt.Errorf("opening reply receipt=%d conv=%d receive_blocked=%t buffered=%d: %w", ack[0], c.UDPSession.GetConv(), blocked, buffered, err)
		}
		strm.SetDeadline(time.Time{})
		p.recoverySuccess.Store(time.Now().UnixNano())
		s.recoverySuccess.Store(time.Now().UnixNano())
		s.suspect.Store(false)
		return strm, nil
	}
	return nil, fmt.Errorf("peer unavailable: %w", last)
}

// abortStream releases abandoned stream ownership without spending another
// control-write timeout. KCP streams support a bounded best-effort reset; the
// fallback preserves the generic stream contract for other implementations.
func abortStream(stream tnet.Strm) {
	if abort, ok := stream.(interface{ Abort() error }); ok {
		abort.Abort()
	} else {
		stream.Close()
	}
}

// receiptDeadline reserves time for untried carriers when one ordered lane
// stalls. A busy carrier is retained by invalidateIdle; its existing streams do
// not justify spending the whole new-opening deadline. ACK2 subsequently grants
// the full target-dial budget, so slow target connections are never retried.
func (p *peer) receiptDeadline(now, deadline time.Time, selected *slot, excluded map[*slot]bool, rtt int32) time.Time {
	p.mu.RLock()
	remaining := 1
	for _, s := range p.slots {
		if s != selected && !excluded[s] {
			remaining++
		}
	}
	p.mu.RUnlock()
	if remaining == 1 {
		return deadline
	}
	budget := max(2*time.Second, time.Duration(rtt)*8*time.Millisecond)
	budget = min(budget, deadline.Sub(now)/time.Duration(remaining))
	return now.Add(budget)
}

// invalidate retires only the cached generation that failed so an old operation cannot close
// its replacement.
func (p *peer) invalidate(s *slot, c *kcp.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn.Load() == c {
		p.engine.log().Debug("session.invalidated", "conv", c.UDPSession.GetConv(), "remote", p.configuration().Address)
		c.Close()
		s.conn.Store(nil)
		s.score.Store(0)
	}
}

// invalidateIdle retires stale carriers only when they have no established streams to disrupt.
func (p *peer) invalidateIdle(s *slot, c *kcp.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn.Load() == c && c.Session.CloseIfIdle() {
		p.engine.log().Debug("session.idle_invalidated", "conv", c.UDPSession.GetConv(), "remote", p.configuration().Address)
		c.Close()
		s.conn.Store(nil)
		s.score.Store(0)
	}
}

// close marks the pool closed and releases every published carrier/guard while excluding
// concurrent growth.
func (p *peer) close() {
	p.mu.Lock()
	p.closed = true
	slots := p.slots
	p.mu.Unlock()
	if p.cancel != nil {
		p.cancel()
	}
	for _, s := range slots {
		s.mu.Lock()
		if c := s.conn.Swap(nil); c != nil {
			c.Close()
		}
		if s.transport != nil {
			s.transport.Close()
		}
		if s.guard != nil {
			s.guard.Close()
		}
		s.mu.Unlock()
	}
	// Allocation and final journal teardown already serialize on this lock.
	// Taking it here also excludes a first shared socket being staged during close.
	p.allocationMu.Lock()
	if p.shared != nil {
		p.shared.Close()
	}
	if p.sharedGuard != nil {
		p.sharedGuard.Close()
	}
	p.allocationMu.Unlock()
}

// busyCarrier adds a cached pressure penalty so new short streams prefer capacity away from
// sustained bulk work.
const busyCarrier = uint64(1) << 63

// blockedCarrier adds receive-capacity pressure inside the existing score word.
// A blocked lane also sets busyCarrier, ranking above an ordinary busy lane.
// Lower bits retain the stream count; configured connection limits are far
// below bit 62. This preserves slot layout and the original admission loads.
const blockedCarrier = uint64(1) << 62

// Admission reads cached pressure, avoiding KCP locks and snapshot allocations
// on the path that establishes hundreds of thousands of forwards. Capacity
// backpressure ranks below transport health but before ordinary bulk pressure:
// a full ordered receive lane cannot promptly parse a new opening's reply.
func (p *peer) bestSlotLocked(excluded map[*slot]bool) *slot {
	start := int((p.next.Add(1) - 1) % uint64(len(p.slots)))
	var best *slot
	for i := 0; i < len(p.slots); i++ {
		candidate := p.slots[(start+i)%len(p.slots)]
		if excluded[candidate] {
			continue
		}
		// Prefer a progressing tuple over one with repeated transport failures;
		// retain a fallback when every tuple is suspect so restored paths can
		// still prove progress before a replacement is ready.
		if best == nil || (best.suspect.Load() && !candidate.suspect.Load()) ||
			(best.suspect.Load() == candidate.suspect.Load() && candidate.score.Load() < best.score.Load()) {
			best = candidate
		}
	}
	return best
}

// selectSlot chooses low-pressure carriers and serializes bounded pool growth so concurrent
// opens do not create duplicate spares.
func (p *peer) selectSlot(ctx context.Context, exclusions ...map[*slot]bool) (*slot, error) {
	var excluded map[*slot]bool
	if len(exclusions) > 0 {
		excluded = exclusions[0]
	}
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return nil, net.ErrClosed
	}
	best := p.bestSlotLocked(excluded)
	if best == nil {
		p.mu.RUnlock()
		return nil, errPeerCarriersExhausted
	}
	grow := best.score.Load() >= busyCarrier && len(p.slots) < p.configuration().MaxSessions
	p.mu.RUnlock()
	if !grow {
		return best, nil
	}
	p.growMu.Lock()
	defer p.growMu.Unlock()
	if time.Now().Before(p.growRetry) {
		return best, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return nil, net.ErrClosed
	}
	best = p.bestSlotLocked(excluded)
	if best == nil {
		p.mu.RUnlock()
		return nil, errPeerCarriersExhausted
	}
	grow = best.score.Load() >= busyCarrier && len(p.slots) < p.configuration().MaxSessions
	p.mu.RUnlock()
	if !grow {
		return best, nil
	}
	factory := p.allocateSlot
	if p.createSlot != nil {
		factory = p.createSlot
	}
	s, err := factory(ctx)
	if err != nil {
		if p.growBackoff == 0 {
			p.growBackoff = 100 * time.Millisecond
		} else {
			p.growBackoff = min(5*time.Second, p.growBackoff*2)
		}
		p.growRetry = time.Now().Add(p.growBackoff)
		p.engine.log().Debug("peer.pool_growth_failed", "remote", p.configuration().Address, "error", err)
		return best, nil
	}
	p.mu.Lock()
	if p.closed || ctx.Err() != nil {
		p.mu.Unlock()
		if s.transport != nil {
			s.transport.Close()
		}
		if s.guard != nil {
			s.guard.Close()
		}
		return nil, net.ErrClosed
	}
	p.slots = append(p.slots, s)
	p.growBackoff = 0
	p.growRetry = time.Time{}
	count := len(p.slots)
	p.mu.Unlock()
	p.engine.log().Debug("peer.pool_grew", "remote", p.configuration().Address, "carriers", count, "maximum", p.configuration().MaxSessions)
	return s, nil
}

// allocateSlot reserves source-port/firewall resources without opening the remote carrier
// until traffic needs it.
func (p *peer) allocateSlot(ctx context.Context) (*slot, error) {
	p.allocationMu.Lock()
	defer p.allocationMu.Unlock()
	p.mu.RLock()
	closed := p.closed
	index := len(p.slots)
	p.mu.RUnlock()
	if closed {
		return nil, net.ErrClosed
	}
	endpoint := p.configuration()
	if endpoint.SharedSource && p.shared != nil {
		return newSlot(p.sharedNetwork, nil, nil), nil
	}
	network := selectSpoofNetwork(endpoint.Network, index)
	if len(endpoint.SourcePorts) > 0 {
		if index >= len(endpoint.SourcePorts) {
			return nil, fmt.Errorf("peer source port list exhausted")
		}
		network.Port = endpoint.SourcePorts[index]
	}
	if network.Backend == conf.UDPBackend {
		return p.allocateNativeUDPSlot(ctx, endpoint, network)
	}
	guard, n, err := reserve(network)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		guard.Close()
		return nil, err
	}
	var rules *firewall
	if p.manageFirewall {
		rules = &p.fw
		if !endpoint.SharedSource {
			rules = &firewall{}
			p.slotRules = append(p.slotRules, rules)
		}
		if err := rules.add(&n); err != nil {
			guard.Close()
			if !endpoint.SharedSource {
				p.cleanSlotRules(rules)
			}
			return nil, err
		}
	}
	if endpoint.SharedSource {
		shared, err := kcp.NewSharedDialer(&endpoint.KCP, n, endpoint.MaxSessions)
		if err != nil {
			guard.Close()
			return nil, err
		}
		p.shared, p.sharedGuard, p.sharedNetwork = shared, guard, n
		return newSlot(n, nil, nil), nil
	}
	return newSlot(n, guard, rules), nil
}

// newSlot starts the evidence clock when the tuple is reserved. Very short
// opening deadlines must not lose failures that precede the first health tick.
func newSlot(network conf.Network, guard io.Closer, rules *firewall) *slot {
	s := &slot{network: network, guard: guard, fw: rules}
	s.recoveryHealth.lastProgress = time.Now()
	return s
}

// cleanSlotRules removes one journal only after successful scoped cleanup.
// The caller holds allocationMu; a failed cleanup remains owned for shutdown.
func (p *peer) cleanSlotRules(rules *firewall) error {
	if err := rules.close(); err != nil {
		return err
	}
	for i, owned := range p.slotRules {
		if owned == rules {
			p.slotRules = append(p.slotRules[:i], p.slotRules[i+1:]...)
			break
		}
	}
	return nil
}

// closeSlotRules retries every nonshared journal after sockets have stopped.
func (p *peer) closeSlotRules() error {
	p.allocationMu.Lock()
	defer p.allocationMu.Unlock()
	var errs []error
	for _, rules := range append([]*firewall(nil), p.slotRules...) {
		errs = append(errs, p.cleanSlotRules(rules))
	}
	return errors.Join(errs...)
}

// configuration supplies a coherent immutable endpoint template. Live reload
// replaces the pointer rather than mutating a value used by concurrent opens.
func (p *peer) configuration() *Endpoint {
	if p.settings != nil {
		if endpoint := p.settings.Load(); endpoint != nil {
			return endpoint
		}
	}
	return &p.endpoint
}

// lifecycle is the pool generation's context, with a fallback for unit fixtures.
func (p *peer) lifecycle() context.Context {
	if p.ctx != nil {
		return p.ctx
	}
	return p.engine.ctx
}

// readOpeningResult polls only unfinished idempotent openings. Capacity can fill
// after selection/ACK2, hiding ACK0 behind another stream's data. A short read
// checkpoint discovers that case while healthy slow target dials keep the full
// budget and remain one target dial across any retry. No established relay polls.
func (p *peer) readOpeningResult(ctx context.Context, stream tnet.Strm, conn *kcp.Conn, selected *slot, excluded map[*slot]bool, deadline time.Time, ack []byte) error {
	for {
		checkpoint := minTime(deadline, time.Now().Add(250*time.Millisecond))
		stream.SetReadDeadline(checkpoint)
		_, err := io.ReadFull(stream, ack)
		if err == nil {
			return nil
		}
		var timeout interface{ Timeout() bool }
		if !errors.As(err, &timeout) || !timeout.Timeout() || ctx.Err() != nil || !time.Now().Before(deadline) {
			return err
		}
		_, _, blocked := conn.Session.ReceiveBufferStats()
		if blocked {
			p.mu.RLock()
			alternative := false
			for _, s := range p.slots {
				if s != selected && !excluded[s] && !s.suspect.Load() && s.score.Load()&blockedCarrier == 0 {
					alternative = true
					break
				}
			}
			p.mu.RUnlock()
			if alternative {
				return err
			}
		}
	}
}

// minTime retains an earlier user deadline instead of extending cancellation.
func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
