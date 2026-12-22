//go:build linux

package socket

import (
	"bytes"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"paqet/internal/conf"
	"paqet/internal/pkg/iterator"
)

func newWireTestHandle(localIP net.IP, localPort int, server, handshake bool, flags conf.TCPF) *SendHandle {
	return &SendHandle{
		srcPort:     uint16(localPort),
		srcIPv4:     localIP,
		srcIPv4RHWA: net.HardwareAddr{2, 0, 0, 0, 0, 1},
		srcIPv6:     net.ParseIP("2001:db8::2"),
		srcIPv6RHWA: net.HardwareAddr{2, 0, 0, 0, 0, 1},
		wire: wireConfig{
			profile: "linux", handshake: handshake, server: server, timeout: time.Second,
			tos: 0, ttl: 64, window: 64240, windowScale: 7, mss: 1460,
			timestamps: true, sack: true, df: true, framing: "raw",
		},
		flows: make(map[netip.AddrPort]*tcpFlow),
		tcpF: tcpF{
			tcpF:       iterator.Iterator[conf.TCPF]{Items: []conf.TCPF{flags}},
			clientTCPF: make(map[netip.AddrPort]*iterator.Iterator[conf.TCPF]),
		},
	}
}

func stepFrame(t *testing.T, sender, receiver *SendHandle, addr *net.UDPAddr, spec frameSpec, payload []byte) ([]byte, bool) {
	t.Helper()
	var hdr [96]byte
	n, err := encodeSpecHeader(sender, hdr[:], payload, addr, sender.srcIPv4RHWA, spec)
	if err != nil {
		t.Fatal(err)
	}
	frame := append(append([]byte{}, hdr[:n]...), payload...)
	meta, ok := decodeFrameMeta(frame, receiver.srcPort)
	if !ok {
		t.Fatal("failed to decode generated frame")
	}
	return receiver.handleIncoming(netip.AddrPortFrom(meta.src, meta.srcPort), meta)
}

func wirePair(t *testing.T, handshake bool, flags conf.TCPF) (*SendHandle, *SendHandle) {
	client := newWireTestHandle(net.IPv4(198, 18, 0, 2), 31000, false, handshake, flags)
	server := newWireTestHandle(net.IPv4(198, 18, 0, 1), 32000, true, handshake, flags)
	clientAddr := &net.UDPAddr{IP: net.IPv4(198, 18, 0, 2), Port: 31000}
	serverAddr := &net.UDPAddr{IP: net.IPv4(198, 18, 0, 1), Port: 32000}
	client.ctrlSend = func(addr *net.UDPAddr, spec frameSpec, payload []byte) error {
		stepFrame(t, client, server, addr, spec, payload)
		return nil
	}
	server.ctrlSend = func(addr *net.UDPAddr, spec frameSpec, payload []byte) error {
		stepFrame(t, server, client, addr, spec, payload)
		return nil
	}
	_ = clientAddr
	_ = serverAddr
	return client, server
}

func sendData(t *testing.T, sender, receiver *SendHandle, addr *net.UDPAddr, flags conf.TCPF, payload []byte) ([]byte, bool) {
	t.Helper()
	spec, out, err := sender.prepareOutbound(addr, flags, payload)
	if err != nil {
		t.Fatal(err)
	}
	return stepFrame(t, sender, receiver, addr, spec, out)
}

func TestOuterStateWaitsForAuthentication(t *testing.T) {
	_, server := wirePair(t, false, conf.TCPF{PSH: true, ACK: true})
	source := netip.AddrPortFrom(netip.MustParseAddr("198.18.0.2"), 31000)
	addr := &net.UDPAddr{IP: net.IPv4(198, 18, 0, 2), Port: 31000}
	meta := tcpMeta{payload: []byte("authenticated payload"), flags: conf.TCPF{ACK: true}, seq: 10}
	if out, deliver := server.peekIncoming(source, meta); !deliver || len(out) == 0 {
		t.Fatal("valid decapsulation was not staged")
	}
	if len(server.flows) != 0 {
		t.Fatal("unauthenticated input allocated outer flow state")
	}
	var pending pendingFrames
	pending.add(source, meta)
	pending.finish(server, addr, false)
	if len(server.flows) != 0 {
		t.Fatal("failed authentication committed outer flow state")
	}
	pending.reset()
	pending.add(source, meta)
	clear(meta.payload)
	pending.finish(server, addr, true)
	if len(server.flows) != 1 {
		t.Fatal("authenticated input did not commit outer flow state")
	}
	if got := server.flows[source].localAck; got != meta.seq+uint32(len(meta.payload)) {
		t.Fatalf("outer ACK = %d after borrowed capture was reused", got)
	}
}

func TestLinuxProfileStatefulNoHandshake(t *testing.T) {
	flags := conf.TCPF{PSH: true, ACK: true}
	client, server := wirePair(t, false, flags)
	serverAddr := &net.UDPAddr{IP: net.IPv4(198, 18, 0, 1), Port: 32000}
	clientAddr := &net.UDPAddr{IP: net.IPv4(198, 18, 0, 2), Port: 31000}

	spec, out, err := client.prepareOutbound(serverAddr, flags, []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if spec.tos != 0 || spec.ttl != 64 || !spec.df {
		t.Fatalf("unexpected IP envelope: %+v", spec)
	}
	if !spec.includeTS || spec.synOptions {
		t.Fatalf("unexpected TCP options: %+v", spec)
	}
	if got, want := len(out), len([]byte("hello")); got != want {
		t.Fatalf("raw payload changed: %d", got)
	}
	firstSeq := spec.seq
	got, deliver := stepFrame(t, client, server, serverAddr, spec, out)
	if !deliver || string(got) != "hello" {
		t.Fatalf("server did not deliver payload: %q %v", got, deliver)
	}

	spec2, out2, err := client.prepareOutbound(serverAddr, flags, []byte("world!"))
	if err != nil {
		t.Fatal(err)
	}
	if spec2.seq != firstSeq+5 {
		t.Fatalf("sequence did not advance by payload length: got %d want %d", spec2.seq, firstSeq+5)
	}
	if spec2.tsVal <= spec.tsVal {
		t.Fatalf("timestamp did not advance: %d -> %d", spec.tsVal, spec2.tsVal)
	}
	if spec2.window > spec.window || spec2.window == 0 {
		t.Fatalf("scaled window became implausible: %d -> %d", spec.window, spec2.window)
	}

	// Server response must acknowledge the client's received bytes and echo a timestamp.
	rspec, rout, err := server.prepareOutbound(clientAddr, flags, []byte("ok"))
	if err != nil {
		t.Fatal(err)
	}
	_ = out2
	if rspec.ack != firstSeq+5 {
		t.Fatalf("server ack = %d, want %d", rspec.ack, firstSeq+5)
	}
	if rspec.tsEcr == 0 {
		t.Fatal("server did not echo timestamp")
	}
	if rspec.seq == 0 {
		t.Fatal("server sequence not initialized")
	}
	if got, ok := stepFrame(t, server, client, clientAddr, rspec, rout); !ok || string(got) != "ok" {
		t.Fatalf("client did not receive server response: %q", got)
	}
}

func TestOptionalHandshakeAndLifecycle(t *testing.T) {
	flags := conf.TCPF{PSH: true, ACK: true}
	client, server := wirePair(t, true, flags)
	serverAddr := &net.UDPAddr{IP: net.IPv4(198, 18, 0, 1), Port: 32000}
	clientAddr := &net.UDPAddr{IP: net.IPv4(198, 18, 0, 2), Port: 31000}

	if err := client.ensureHandshake(serverAddr); err != nil {
		t.Fatalf("handshake failed: %v", err)
	}
	key := flowKey(serverAddr.IP, uint16(serverAddr.Port))
	cf := client.getFlow(key)
	cf.mu.Lock()
	cstate := cf.state
	cf.mu.Unlock()
	if cstate != flowEstablished {
		t.Fatalf("client state = %d, want established", cstate)
	}
	sf := server.getFlow(flowKey(clientAddr.IP, uint16(clientAddr.Port)))
	sf.mu.Lock()
	sstate := sf.state
	sf.mu.Unlock()
	if sstate != flowEstablished {
		t.Fatalf("server state = %d, want established", sstate)
	}

	if got, ok := sendData(t, client, server, serverAddr, flags, []byte("request")); !ok || string(got) != "request" {
		t.Fatalf("data after handshake failed: %q", got)
	}
	if got, ok := sendData(t, server, client, clientAddr, flags, []byte("response")); !ok || string(got) != "response" {
		t.Fatalf("server data after handshake failed: %q", got)
	}

	// Closing emits a FIN and peer acknowledges/closes its flow.
	client.closeFlows()
	cf.mu.Lock()
	closed := cf.state == flowEstablished && cf.finSent
	cf.mu.Unlock()
	if !closed {
		t.Fatal("FIN was not emitted")
	}
}

func TestPaddingAndTLSFramingRoundTrip(t *testing.T) {
	flags := conf.TCPF{PSH: true, ACK: true}
	client, server := wirePair(t, false, flags)
	client.wire.padding = 16
	client.wire.framing = "tls"
	server.wire.padding = 16
	server.wire.framing = "tls"
	serverAddr := &net.UDPAddr{IP: net.IPv4(198, 18, 0, 1), Port: 32000}
	payload := []byte("framed payload")
	spec, out, err := client.prepareOutbound(serverAddr, flags, payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < len(payload)+5 {
		t.Fatalf("framing not applied: %d", len(out))
	}
	if out[0] != 0x17 || out[1] != 0x03 || out[2] != 0x03 {
		t.Fatalf("unexpected TLS-like header: %x", out[:5])
	}
	if spec.seq == 0 {
		t.Fatal("missing sequence")
	}
	got, deliver := stepFrame(t, client, server, serverAddr, spec, out)
	if !deliver || !bytes.Equal(got, payload) {
		t.Fatalf("unwrap mismatch: %q %v", got, deliver)
	}
	withTrailing := append(append([]byte(nil), out...), 0)
	if _, ok := server.unwrapPayload(withTrailing); ok {
		t.Fatal("accepted bytes trailing outside the TLS-like record")
	}
}

func TestStatefulProfileMatchesGopacket(t *testing.T) {
	handles := []struct {
		name string
		h    *SendHandle
		addr *net.UDPAddr
	}{
		{"v4", newWireTestHandle(net.IPv4(198, 18, 0, 2), 31000, false, false, conf.TCPF{PSH: true, ACK: true}), &net.UDPAddr{IP: net.IPv4(198, 18, 0, 1), Port: 32000}},
		{"v6", newWireTestHandle(net.ParseIP("2001:db8::2"), 31000, false, false, conf.TCPF{PSH: true, ACK: true}), &net.UDPAddr{IP: net.ParseIP("2001:db8::1"), Port: 32000}},
	}
	flags := []conf.TCPF{{PSH: true, ACK: true}, {ACK: true}, {SYN: true}, {SYN: true, ACK: true}}
	for _, tc := range handles {
		for _, f := range flags {
			for _, ts := range []bool{true, false} {
				for _, sack := range []bool{true, false} {
					spec := frameSpec{
						flags: f, seq: 0x11223344, ack: 0x55667788, window: 64240,
						tsVal: 0x01020304, tsEcr: 0x05060708, includeTS: ts,
						synOptions: f.SYN, synSACK: sack, mss: 1460, windowScale: 7,
						tos: 0, ttl: 64, df: true, ipID: 77, flowLabel: 0xabcde,
					}
					payload := []byte("hello frame")
					var hdr [96]byte
					n, err := encodeSpecHeader(tc.h, hdr[:], payload, tc.addr, tc.h.srcIPv4RHWA, spec)
					if err != nil {
						t.Fatal(err)
					}
					got := append(append([]byte{}, hdr[:n]...), payload...)
					// gopacket reference
					e := encoder{eth: layers.Ethernet{SrcMAC: tc.h.srcIPv4RHWA}, buf: gopacket.NewSerializeBuffer()}
					if tc.addr.IP.To4() != nil {
						e.eth.DstMAC, e.eth.EthernetType = tc.h.srcIPv4RHWA, layers.EthernetTypeIPv4
						tc.h.applySpecTCP(&e, uint16(tc.addr.Port), spec)
						tc.h.buildIPv4HeaderSpec(&e, tc.addr.IP, spec)
						e.tcp.SetNetworkLayerForChecksum(&e.ip4)
						if err := gopacket.SerializeLayers(e.buf, gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}, &e.eth, &e.ip4, &e.tcp, gopacket.Payload(payload)); err != nil {
							t.Fatal(err)
						}
					} else {
						e.eth.DstMAC, e.eth.EthernetType = tc.h.srcIPv6RHWA, layers.EthernetTypeIPv6
						tc.h.applySpecTCP(&e, uint16(tc.addr.Port), spec)
						tc.h.buildIPv6HeaderSpec(&e, tc.addr.IP, spec)
						e.tcp.SetNetworkLayerForChecksum(&e.ip6)
						if err := gopacket.SerializeLayers(e.buf, gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}, &e.eth, &e.ip6, &e.tcp, gopacket.Payload(payload)); err != nil {
							t.Fatal(err)
						}
					}
					if !bytes.Equal(got, e.buf.Bytes()) {
						t.Fatalf("%s flags=%+v ts=%v sack=%v mismatch\ngot %x\nwant %x", tc.name, f, ts, sack, got, e.buf.Bytes())
					}
				}
			}
		}
	}
}

func TestFlagCycleDoesNotBreakZeroHandshakeStatefulData(t *testing.T) {
	// Existing deployments often configure SA cycles; those flags must still carry KCP data
	// when handshake is disabled rather than being consumed as handshake controls.
	flags := conf.TCPF{SYN: true, ACK: true}
	client, server := wirePair(t, false, flags)
	serverAddr := &net.UDPAddr{IP: net.IPv4(198, 18, 0, 1), Port: 32000}
	spec, out, err := client.prepareOutbound(serverAddr, flags, []byte("payload"))
	if err != nil {
		t.Fatal(err)
	}
	if !spec.flags.SYN || !spec.flags.ACK {
		t.Fatalf("zero-handshake flags changed: %+v", spec.flags)
	}
	if spec.seq == 0 || !spec.includeTS {
		t.Fatalf("unexpected stateful fields: %+v", spec)
	}
	got, deliver := stepFrame(t, client, server, serverAddr, spec, out)
	if !deliver || string(got) != "payload" {
		t.Fatalf("SA data was not delivered: %q %v", got, deliver)
	}
	// With handshake enabled data flags are normalized to ACK (plus configured PSH/ECE/CWR).
	client2, server2 := wirePair(t, true, flags)
	if err := client2.ensureHandshake(serverAddr); err != nil {
		t.Fatal(err)
	}
	spec2, out2, err := client2.prepareOutbound(serverAddr, flags, []byte("payload2"))
	if err != nil {
		t.Fatal(err)
	}
	if spec2.flags.SYN || !spec2.flags.ACK {
		t.Fatalf("handshake data retained lifecycle SYN flag: %+v", spec2.flags)
	}
	if got, ok := stepFrame(t, client2, server2, serverAddr, spec2, out2); !ok || string(got) != "payload2" {
		t.Fatalf("handshake data delivery failed: %q", got)
	}
}

func TestScaledWindowSurvivesLargeInFlightBurst(t *testing.T) {
	h := newWireTestHandle(net.IPv4(198, 18, 0, 2), 31000, false, false, conf.TCPF{PSH: true, ACK: true})
	addr := &net.UDPAddr{IP: net.IPv4(198, 18, 0, 1), Port: 32000}
	payload := make([]byte, 1350)
	var lastWindow uint16
	for i := 0; i < 64; i++ {
		spec, _, err := h.prepareOutboundCore(addr, conf.TCPF{PSH: true, ACK: true}, payload, nil)
		if err != nil {
			t.Fatal(err)
		}
		if spec.window == 0 {
			t.Fatalf("scaled advertised window collapsed after %d segments", i+1)
		}
		lastWindow = spec.window
	}
	flow := h.getFlow(flowKey(addr.IP, uint16(addr.Port)))
	flow.mu.Lock()
	flow.peerAck = flow.localNext
	flow.mu.Unlock()
	spec, _, err := h.prepareOutboundCore(addr, conf.TCPF{PSH: true, ACK: true}, payload, nil)
	if err != nil {
		t.Fatal(err)
	}
	if spec.window <= lastWindow || spec.window < 64000 {
		t.Fatalf("window did not recover after full acknowledgment: %d -> %d", lastWindow, spec.window)
	}
}

func TestPeerAckMustBelongToTransmittedRange(t *testing.T) {
	f := newTCPFlow()
	f.localNext = f.localISN + 1000
	if f.acceptPeerAck(f.localISN - 1) {
		t.Fatal("accepted an unrelated initial peer acknowledgment")
	}
	if !f.acceptPeerAck(f.localISN) || !f.acceptPeerAck(f.localNext) {
		t.Fatal("rejected an acknowledgment within the transmitted range")
	}
	if f.acceptPeerAck(f.localNext + 1) {
		t.Fatal("accepted a future acknowledgment")
	}
}

func TestFlowCacheRetainsRecentlyUsedEntries(t *testing.T) {
	h := new(SendHandle)
	key := func(i int) netip.AddrPort { return netip.AddrPortFrom(netip.MustParseAddr("192.0.2.1"), uint16(i)) }
	active := h.getFlow(key(1))
	for i := 2; i <= maxTrackedFlows; i++ {
		h.getFlow(key(i))
	}
	h.getFlow(key(1))
	h.getFlow(key(maxTrackedFlows + 1))
	if len(h.flows) != maxTrackedFlows || h.flowOrder.Len() != maxTrackedFlows || h.flows[key(2)] != nil || h.flows[key(1)] != active {
		t.Fatal("capacity eviction lost active state or retained the oldest entry")
	}
}
