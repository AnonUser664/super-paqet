package socket

import (
	"container/list"
	"crypto/rand"
	"encoding/binary"
	mathrand "math/rand/v2"
	"net"
	"net/netip"
	"sync"
	"time"

	"paqet/internal/conf"
)

// frameSpec carries all outer header fields resolved for one frame. The manual Linux encoder
// and the gopacket pcap encoder both consume this exact plan so their wire bytes agree.
type frameSpec struct {
	flags       conf.TCPF
	seq         uint32
	ack         uint32
	window      uint16
	tsVal       uint32
	tsEcr       uint32
	includeTS   bool
	synOptions  bool
	synSACK     bool
	mss         uint16
	windowScale uint8
	tos         uint8
	ttl         uint8
	df          bool
	ipID        uint16
	flowLabel   uint32
}

// tcpMeta is the decoded outer TCP metadata needed by the optional connection state machine.
type tcpMeta struct {
	src     netip.Addr
	srcPort uint16
	dstPort uint16
	seq     uint32
	ack     uint32
	window  uint16
	flags   conf.TCPF
	hasTS   bool
	tsVal   uint32
	tsEcr   uint32
	payload []byte
}

// wireConfig is the resolved socket-side view of conf.TCP.
type wireConfig struct {
	profile     string
	legacy      bool
	handshake   bool
	server      bool
	timeout     time.Duration
	tos         uint8
	ttl         uint8
	window      uint16
	windowScale uint8
	mss         uint16
	timestamps  bool
	sack        bool
	df          bool
	padding     int
	jitterMS    int
	framing     string
}

func newWireConfig(cfg *conf.Network) wireConfig {
	t := cfg.TCP
	profile := t.ProfileValue
	if profile == "" {
		profile = t.Profile
	}
	if profile == "" {
		// Hand-built test fixtures without a prepared profile retain legacy behavior.
		profile = "legacy"
	}
	return wireConfig{
		profile:     profile,
		legacy:      profile == "legacy",
		handshake:   t.Handshake,
		server:      cfg.Role == "server",
		timeout:     t.HandshakeDur,
		tos:         t.TOSValue,
		ttl:         t.TTLValue,
		window:      t.InitialWindowVal,
		windowScale: t.WindowScaleVal,
		mss:         t.MSSValue,
		timestamps:  t.TimestampsValue,
		sack:        t.SACKValue,
		df:          t.DFValue,
		padding:     t.PaddingValue,
		jitterMS:    t.JitterMS,
		framing:     t.Framing,
	}
}

func (w wireConfig) isLegacy() bool {
	return w.profile == "" || w.profile == "legacy" || w.legacy
}

func (w wireConfig) stateful() bool {
	return !w.isLegacy() || w.handshake
}

type flowState uint8

const (
	flowInit flowState = iota
	flowSynSent
	flowSynReceived
	flowEstablished
	flowClosed
)

// tcpFlow holds per-remote outer TCP sequence, acknowledgment, timestamp and handshake state.
// KCP remains responsible for retransmission; these fields only make the envelope coherent.
type tcpFlow struct {
	order     *list.Element // Protected by SendHandle.flowsMu.
	mu        sync.Mutex
	state     flowState
	ready     chan struct{}
	localISN  uint32
	localNext uint32
	localAck  uint32
	hasRecv   bool
	peerAck   uint32
	peerTS    uint32
	hasPeerTS bool
	tsBase    uint32
	lastTS    uint32
	created   time.Time
	ipID      uint16
	flowLabel uint32
	prng      uint64
	finSent   bool
}

func randUint32() uint32 {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return uint32(time.Now().UnixNano())
	}
	v := binary.BigEndian.Uint32(b[:])
	if v == 0 {
		v = 1
	}
	return v
}

func newTCPFlow() *tcpFlow {
	isn := randUint32()
	now := time.Now()
	var seed [8]byte
	_, _ = rand.Read(seed[:])
	return &tcpFlow{
		state:     flowInit,
		localISN:  isn,
		localNext: isn,
		localAck:  randUint32(),
		peerAck:   isn,
		tsBase:    randUint32(),
		lastTS:    randUint32(),
		created:   now,
		ipID:      uint16(randUint32()),
		flowLabel: randUint32() & 0xFFFFF,
		prng:      binary.BigEndian.Uint64(seed[:]) | 1,
	}
}

func (f *tcpFlow) resetLocked(now time.Time) {
	isn := randUint32()
	var seed [8]byte
	_, _ = rand.Read(seed[:])
	f.state = flowInit
	f.ready = nil
	f.localISN = isn
	f.localNext = isn
	f.localAck = randUint32()
	f.hasRecv = false
	f.peerAck = isn
	f.peerTS = 0
	f.hasPeerTS = false
	f.tsBase = randUint32()
	f.lastTS = randUint32()
	f.created = now
	f.ipID = uint16(randUint32())
	f.flowLabel = randUint32() & 0xFFFFF
	f.prng = binary.BigEndian.Uint64(seed[:])
	if f.prng == 0 {
		f.prng = 1
	}
	f.finSent = false
}

func (f *tcpFlow) nextRand() uint64 {
	f.prng ^= f.prng << 13
	f.prng ^= f.prng >> 7
	f.prng ^= f.prng << 17
	return f.prng
}

// acceptPeerAck keeps peer acknowledgments inside our transmitted sequence range.
// Without a handshake the first peer ACK may still carry an unrelated initial value.
func (f *tcpFlow) acceptPeerAck(ack uint32) bool {
	return int32(ack-f.localISN) >= 0 && int32(ack-f.localNext) <= 0
}

func (f *tcpFlow) timestamp(now time.Time) uint32 {
	ms := uint32(now.Sub(f.created).Milliseconds())
	v := f.tsBase + ms
	if int32(v-f.lastTS) <= 0 {
		v = f.lastTS + 1
	}
	f.lastTS = v
	return v
}

func flowKey(ip net.IP, port uint16) netip.AddrPort {
	return peerAddress(ip, port)
}

const maxTrackedFlows = 16384

// getFlow returns the shared per-remote flow, creating it on first use.
func (h *SendHandle) getFlow(key netip.AddrPort) *tcpFlow {
	h.flowsMu.Lock()
	defer h.flowsMu.Unlock()
	if h.flows == nil {
		h.flows = make(map[netip.AddrPort]*tcpFlow)
	}
	if f := h.flows[key]; f != nil {
		h.flowOrder.MoveToFront(f.order)
		return f
	}
	// Evict a single least recently used entry at capacity. Never scan or
	// lock individual flows while holding the shared map lock.
	if len(h.flows) >= maxTrackedFlows {
		oldest := h.flowOrder.Back()
		delete(h.flows, h.flowOrder.Remove(oldest).(netip.AddrPort))
	}
	f := newTCPFlow()
	f.order = h.flowOrder.PushFront(key)
	h.flows[key] = f
	return f
}

func addrFromFlowKey(k netip.AddrPort) *net.UDPAddr {
	return &net.UDPAddr{IP: net.IP(k.Addr().AsSlice()), Port: int(k.Port())}
}

// profileSpec builds a frame spec from flow and header configuration. Caller holds f.mu when
// flow is non-nil and is responsible for advancing sequence numbers separately.
func (h *SendHandle) profileSpec(f *tcpFlow, flags conf.TCPF, seq, ack uint32, syn bool, payloadLen int, now time.Time) frameSpec {
	w := &h.wire
	s := frameSpec{
		flags:       flags,
		seq:         seq,
		ack:         ack,
		window:      w.window,
		synOptions:  syn,
		synSACK:     w.sack,
		mss:         w.mss,
		windowScale: w.windowScale,
		tos:         w.tos,
		ttl:         w.ttl,
		df:          w.df,
		flowLabel:   0,
		includeTS:   w.timestamps,
	}
	if f != nil {
		if w.profile != "legacy" {
			s.flowLabel = f.flowLabel
		}
		if !w.df {
			f.ipID++
			s.ipID = f.ipID
		}
		if w.timestamps {
			s.tsVal = f.timestamp(now)
			if f.hasPeerTS {
				s.tsEcr = f.peerTS
			}
		}
		if !syn {
			// Advertised TCP window is scaled by the negotiated SYN shift. Keep the
			// effective capacity in bytes and emit a shifted 16-bit field so a large
			// in-flight KCP burst cannot collapse the advertised window to zero.
			capacity := uint64(w.window) << w.windowScale
			unacked := uint64(uint32(f.localNext - f.peerAck))
			if unacked >= capacity {
				s.window = 0
			} else {
				s.window = uint16((capacity - unacked) >> w.windowScale)
			}
		}
	}
	return s
}

// legacySpec reproduces the original fabricated counter/options behavior.
func (h *SendHandle) legacySpec(f conf.TCPF, payloadLen int) frameSpec {
	counter := h.tsCounter.Add(1)
	tsVal := h.time + (counter >> 3)
	s := frameSpec{
		flags:       f,
		window:      65535,
		includeTS:   true,
		synOptions:  f.SYN,
		synSACK:     true,
		mss:         1460,
		windowScale: 8,
		tos:         184,
		ttl:         64,
		df:          true,
	}
	if h.wire.profile != "" {
		s.window = h.wire.window
		s.includeTS = h.wire.timestamps
		s.synSACK = h.wire.sack
		s.mss = h.wire.mss
		s.windowScale = h.wire.windowScale
		s.tos = h.wire.tos
		s.ttl = h.wire.ttl
		s.df = h.wire.df
	}
	if f.SYN {
		s.tsVal = tsVal
		s.tsEcr = 0
		s.seq = 1 + (counter & 0x7)
		if f.ACK {
			s.ack = s.seq + 1
		}
	} else {
		s.tsVal = tsVal
		s.tsEcr = tsVal - (counter%200 + 50)
		s.seq = h.time + (counter << 7)
		s.ack = s.seq - (counter & 0x3FF) + 1400
	}
	return s
}

// wrapPayload adds optional TLS-record framing and random padding to a data payload.
func (h *SendHandle) wrapPayload(f *tcpFlow, payload []byte, scratch *[]byte) []byte {
	w := &h.wire
	if w.framing != "tls" && w.padding == 0 {
		return payload
	}
	padLen := 0
	if w.padding > 0 {
		if f != nil {
			padLen = int(f.nextRand() % uint64(w.padding+1))
		} else {
			padLen = mathrand.IntN(w.padding + 1)
		}
	}
	// Allocate one contiguous record. Pcap callers own their result, while
	// the synchronous batch path can reuse its slot across complete sends.
	prefix, size := 0, len(payload)
	if w.framing == "tls" {
		prefix = 5
	}
	if w.padding > 0 {
		size += 2 + padLen
	}
	total := prefix + size
	var out []byte
	if scratch != nil && total <= 2048 {
		if cap(*scratch) < total {
			*scratch = make([]byte, 2048)
		}
		out = (*scratch)[:total]
	} else {
		out = make([]byte, total)
	}
	body := out[prefix:]
	if w.padding > 0 {
		binary.BigEndian.PutUint16(body[:2], uint16(len(payload)))
		copy(body[2:], payload)
		if padLen > 0 {
			var seed [8]byte
			if f != nil {
				binary.BigEndian.PutUint64(seed[:], f.nextRand())
			} else {
				_, _ = rand.Read(seed[:])
			}
			r := binary.BigEndian.Uint64(seed[:])
			for i := 0; i < padLen; i++ {
				r ^= r << 13
				r ^= r >> 7
				r ^= r << 17
				body[2+len(payload)+i] = byte(r)
			}
		}
	} else {
		copy(body, payload)
	}
	if prefix != 0 {
		out[0], out[1], out[2] = 0x17, 0x03, 0x03
		binary.BigEndian.PutUint16(out[3:5], uint16(len(body)))
	}
	return out
}

func (h *SendHandle) unwrapPayload(payload []byte) ([]byte, bool) {
	w := &h.wire
	if w.framing == "tls" {
		if len(payload) < 5 || payload[0] != 0x17 || payload[1] != 0x03 || payload[2] != 0x03 {
			return nil, false
		}
		n := int(binary.BigEndian.Uint16(payload[3:5]))
		if n != len(payload)-5 {
			return nil, false
		}
		payload = payload[5 : 5+n]
	}
	if w.padding > 0 {
		if len(payload) < 2 {
			return nil, false
		}
		n := int(binary.BigEndian.Uint16(payload[:2]))
		if n > len(payload)-2 {
			return nil, false
		}
		payload = payload[2 : 2+n]
	}
	return payload, true
}

// prepareOutbound performs optional handshake setup then plans one data packet.
func (h *SendHandle) prepareOutbound(addr *net.UDPAddr, f conf.TCPF, payload []byte) (frameSpec, []byte, error) {
	if err := h.ensureHandshake(addr); err != nil {
		return frameSpec{}, nil, err
	}
	return h.prepareOutboundCore(addr, f, payload, nil)
}

// prepareOutboundCore plans one data packet without invoking handshake I/O; callers that
// already completed ensureHandshake use this to avoid re-entering the transmit lock.
func (h *SendHandle) prepareOutboundCore(addr *net.UDPAddr, f conf.TCPF, payload []byte, scratch *[]byte) (frameSpec, []byte, error) {
	w := &h.wire
	if !w.stateful() {
		out := h.wrapPayload(nil, payload, scratch)
		return h.legacySpec(f, len(out)), out, nil
	}
	key := flowKey(addr.IP, uint16(addr.Port))
	flow := h.getFlow(key)
	flow.mu.Lock()
	now := time.Now()
	if w.handshake {
		if flow.state == flowInit && w.server {
			// A server should only send data after accepting a handshake/data flow.
			flow.state = flowEstablished
		}
		// Lifecycle flags are generated; data packets carry ACK plus configured PSH/ECE/CWR.
		f.SYN, f.FIN, f.RST = false, false, false
		f.ACK = true
	}
	out := h.wrapPayload(flow, payload, scratch)
	seq := flow.localNext
	ack := flow.localAck
	flow.localNext += uint32(len(out))
	spec := h.profileSpec(flow, f, seq, ack, f.SYN, len(out), now)
	flow.mu.Unlock()
	return spec, out, nil
}

// sendControl emits one handshake/teardown frame through the driver callback.
func (h *SendHandle) sendControl(addr *net.UDPAddr, spec frameSpec, payload []byte) error {
	if h.ctrlSend != nil {
		return h.ctrlSend(h.wireDestination(addr), spec, payload)
	}
	return nil
}

// ensureHandshake initiates and waits for the optional client SYN handshake.
func (h *SendHandle) ensureHandshake(addr *net.UDPAddr) error {
	w := &h.wire
	if !w.handshake || w.server {
		return nil
	}
	timeout := w.timeout
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	key := flowKey(addr.IP, uint16(addr.Port))
	flow := h.getFlow(key)
	flow.mu.Lock()
	if flow.state == flowEstablished {
		flow.mu.Unlock()
		return nil
	}
	if flow.state == flowClosed {
		flow.resetLocked(time.Now())
	}
	var ch chan struct{}
	if flow.state == flowInit {
		flow.state = flowSynSent
		flow.localNext = flow.localISN + 1
		flow.peerAck = flow.localNext
		flow.localAck = 0
		flow.hasRecv = false
		flow.ready = make(chan struct{})
		ch = flow.ready
		spec := h.profileSpec(flow, conf.TCPF{SYN: true}, flow.localISN, 0, true, 0, time.Now())
		flow.mu.Unlock()
		if err := h.sendControl(addr, spec, nil); err != nil {
			return err
		}
	} else {
		ch = flow.ready
		flow.mu.Unlock()
	}
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	lastSyn := time.Now()
	nextSynRetry := time.Duration(mathrand.IntN(251)) * time.Millisecond
	for {
		if ch == nil {
			flow.mu.Lock()
			ch = flow.ready
			flow.mu.Unlock()
		}
		select {
		case <-ch:
			flow.mu.Lock()
			state := flow.state
			flow.mu.Unlock()
			if state == flowEstablished {
				return nil
			}
			if state == flowClosed || state == flowSynReceived {
				return net.ErrClosed
			}
		case <-ticker.C:
			if time.Now().After(deadline) {
				flow.mu.Lock()
				if flow.state == flowEstablished {
					flow.mu.Unlock()
					return nil
				}
				// A later KCP write may retry with the same reserved ISN.
				flow.state = flowInit
				flow.ready = nil
				flow.mu.Unlock()
				return net.ErrClosed
			}
			if time.Since(lastSyn) >= nextSynRetry {
				flow.mu.Lock()
				if flow.state == flowSynSent {
					spec := h.profileSpec(flow, conf.TCPF{SYN: true}, flow.localISN, 0, true, 0, time.Now())
					flow.mu.Unlock()
					_ = h.sendControl(addr, spec, nil)
					lastSyn = time.Now()
					nextSynRetry = time.Duration(mathrand.IntN(251)) * time.Millisecond
				} else {
					flow.mu.Unlock()
				}
			}
		}
	}
}

// peekIncoming decapsulates a data packet without committing outer flow state.
// The tentative metadata is committed by ReceiveAuthenticated after KCP has
// validated the payload. Control-only lifecycle frames retain their explicit
// compatibility behavior and are handled synchronously.
func (h *SendHandle) peekIncoming(src netip.AddrPort, m tcpMeta) ([]byte, bool) {
	if len(m.payload) == 0 {
		return h.handleIncoming(src, m)
	}
	out, ok := h.unwrapPayload(m.payload)
	if !ok {
		return nil, false
	}
	h.pendingMu.Lock()
	if h.pending == nil {
		h.pending = make(map[netip.AddrPort][]tcpMeta)
	}
	queue := h.pending[src]
	if len(queue) >= 256 {
		queue = queue[1:]
	}
	h.pending[src] = append(queue, m)
	h.pendingMu.Unlock()
	return out, true
}

// ReceiveAuthenticated commits the oldest tentative outer transition for src.
// KCP calls it exactly once for each decapsulated data datagram. Invalid input
// is discarded without allocating a flow or changing timestamp/ACK/window state.
func (h *SendHandle) ReceiveAuthenticated(addr net.Addr, authenticated bool) {
	udp, ok := addr.(*net.UDPAddr)
	if !ok {
		return
	}
	key := peerAddress(udp.IP, uint16(udp.Port))
	h.pendingMu.Lock()
	queue := h.pending[key]
	if len(queue) == 0 {
		h.pendingMu.Unlock()
		return
	}
	m := queue[0]
	if len(queue) == 1 {
		delete(h.pending, key)
	} else {
		h.pending[key] = queue[1:]
	}
	h.pendingMu.Unlock()
	if authenticated {
		_, _ = h.handleIncoming(key, m)
	}
}

// handleIncoming advances outer TCP state from one captured frame and returns the KCP payload
// to deliver (if any). Control-only frames are consumed here.
func (h *SendHandle) handleIncoming(src netip.AddrPort, m tcpMeta) ([]byte, bool) {
	w := &h.wire
	if !w.stateful() {
		if len(m.payload) == 0 {
			return nil, false
		}
		out, ok := h.unwrapPayload(m.payload)
		if !ok {
			return nil, false
		}
		return out, true
	}
	flow := h.getFlow(src)
	flow.mu.Lock()
	now := time.Now()
	if m.hasTS {
		flow.peerTS = m.tsVal
		flow.hasPeerTS = true
	}
	addr := addrFromFlowKey(src)
	var deliver []byte
	sendIt := false
	var sendSpec frameSpec

	if !w.handshake {
		if m.flags.ACK && flow.acceptPeerAck(m.ack) {
			flow.peerAck = m.ack
		}
		var out []byte
		if len(m.payload) > 0 {
			next := m.seq + uint32(len(m.payload))
			if !flow.hasRecv || int32(next-flow.localAck) > 0 {
				flow.localAck = next
				flow.hasRecv = true
			}
			if unwrapped, ok := h.unwrapPayload(m.payload); ok {
				out = unwrapped
			}
		}
		flow.mu.Unlock()
		if out == nil {
			return nil, false
		}
		return out, true
	}

	switch {
	case m.flags.RST:
		flow.state = flowClosed
		if flow.ready != nil {
			close(flow.ready)
			flow.ready = nil
		}
		flow.mu.Unlock()
		return nil, false
	case m.flags.SYN && !m.flags.ACK:
		// New or retransmitted SYN. Server completes a fresh handshake; a new SYN on an
		// established/reused tuple resets the server ISN.
		if w.server || flow.state != flowSynSent {
			if flow.state != flowSynReceived {
				flow.resetLocked(now)
				if m.hasTS {
					flow.peerTS = m.tsVal
					flow.hasPeerTS = true
				}
				flow.state = flowSynReceived
				flow.localNext = flow.localISN + 1
				flow.peerAck = flow.localNext
				flow.localAck = m.seq + 1
				flow.hasRecv = true
			} else {
				flow.localNext = flow.localISN + 1
				flow.peerAck = flow.localNext
				flow.localAck = m.seq + 1
				flow.hasRecv = true
			}
			flow.state = flowSynReceived
			if flow.ready != nil {
				close(flow.ready)
				flow.ready = nil
			}
			spec := h.profileSpec(flow, conf.TCPF{SYN: true, ACK: true}, flow.localISN, flow.localAck, true, 0, now)
			sendSpec, sendIt = spec, true
		}
		flow.mu.Unlock()
		if sendIt {
			_ = h.sendControl(addr, sendSpec, nil)
		}
		return nil, false
	case m.flags.SYN && m.flags.ACK:
		if flow.state != flowEstablished {
			flow.state = flowEstablished
			flow.localNext = flow.localISN + 1
			flow.peerAck = flow.localNext
		}
		flow.localAck = m.seq + 1
		flow.hasRecv = true
		ready := flow.ready
		flow.ready = nil
		spec := h.profileSpec(flow, conf.TCPF{ACK: true}, flow.localNext, flow.localAck, false, 0, now)
		flow.mu.Unlock()
		_ = h.sendControl(addr, spec, nil)
		if ready != nil {
			close(ready)
		}
		return nil, false
	case m.flags.FIN:
		flow.state = flowClosed
		flow.localAck = m.seq + uint32(len(m.payload)) + 1
		flow.hasRecv = true
		if flow.ready != nil {
			close(flow.ready)
			flow.ready = nil
		}
		spec := h.profileSpec(flow, conf.TCPF{ACK: true}, flow.localNext, flow.localAck, false, 0, now)
		sendSpec, sendIt = spec, true
		if len(m.payload) > 0 {
			if out, ok := h.unwrapPayload(m.payload); ok {
				deliver = out
			}
		}
		flow.mu.Unlock()
		if sendIt {
			_ = h.sendControl(addr, sendSpec, nil)
		}
		return deliver, deliver != nil
	}

	// ACK/data handling.
	if flow.state == flowSynReceived && m.flags.ACK {
		flow.state = flowEstablished
		if flow.ready != nil {
			close(flow.ready)
			flow.ready = nil
		}
	}
	if flow.state == flowInit && !w.handshake {
		flow.state = flowEstablished
		flow.localNext = flow.localISN
		flow.peerAck = flow.localNext
	}
	if m.flags.ACK {
		// Accept an acknowledgment only when it is within our sent sequence scope; this
		// keeps window accounting plausible under reordering and duplicates.
		if flow.acceptPeerAck(m.ack) {
			flow.peerAck = m.ack
		}
	}
	if len(m.payload) > 0 {
		next := m.seq + uint32(len(m.payload))
		if !flow.hasRecv || int32(next-flow.localAck) > 0 {
			flow.localAck = next
			flow.hasRecv = true
		}
		if flow.state == flowInit || flow.state == flowSynReceived {
			flow.state = flowEstablished
		}
		if out, ok := h.unwrapPayload(m.payload); ok {
			deliver = out
		}
	}
	flow.mu.Unlock()
	if deliver == nil {
		return nil, false
	}
	return deliver, true
}

// closeFlows emits a best-effort FIN for established outer flows before socket teardown.
func (h *SendHandle) closeFlows() {
	if !h.wire.handshake {
		return
	}
	h.flowsMu.Lock()
	keys := make([]netip.AddrPort, 0, len(h.flows))
	flows := make([]*tcpFlow, 0, len(h.flows))
	for k, f := range h.flows {
		keys = append(keys, k)
		flows = append(flows, f)
	}
	h.flowsMu.Unlock()
	for i, f := range flows {
		f.mu.Lock()
		if f.state != flowEstablished || f.finSent {
			f.mu.Unlock()
			continue
		}
		f.finSent = true
		seq := f.localNext
		f.localNext++
		spec := h.profileSpec(f, conf.TCPF{FIN: true, ACK: true}, seq, f.localAck, false, 0, time.Now())
		f.mu.Unlock()
		_ = h.sendControl(addrFromFlowKey(keys[i]), spec, nil)
	}
}
