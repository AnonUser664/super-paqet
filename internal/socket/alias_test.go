package socket

import (
	"net"
	"net/netip"
	"testing"

	"paqet/internal/conf"
)

func TestSpoofReplyDestinationTranslation(t *testing.T) {
	h := newWireTestHandle(net.IPv4(198, 51, 100, 2), 31000, true, false, conf.TCPF{PSH: true, ACK: true})
	h.aliases.peerSet = false
	logical := &net.UDPAddr{IP: net.IPv4(203, 0, 113, 50), Port: 40000}
	real := net.IPv4(192, 0, 2, 77)
	h.setReply(logical, []net.IP{real})
	got := h.wireDestination(logical)
	if got == logical || !got.IP.Equal(real) || got.Port != logical.Port {
		t.Fatalf("reply destination = %v, want %v:%d", got, real, logical.Port)
	}
	if logical.IP.String() != "203.0.113.50" {
		t.Fatal("logical address mutated")
	}
	// Static source-IP map works without exact tuple registration.
	h2 := newWireTestHandle(net.IPv4(198, 51, 100, 2), 31000, true, false, conf.TCPF{PSH: true, ACK: true})
	h2.installStaticReplies(&conf.Network{IPv4: conf.Addr{Spoof: conf.Spoof{PeerReplyPairs: []conf.PeerReply{{Source: net.IPv4(203, 0, 113, 9), Reply: net.IPv4(192, 0, 2, 9)}}}}})
	got2 := h2.wireDestination(&net.UDPAddr{IP: net.IPv4(203, 0, 113, 9), Port: 1234})
	if !got2.IP.Equal(net.IPv4(192, 0, 2, 9)) || got2.Port != 1234 {
		t.Fatalf("static reply destination = %v", got2)
	}
}

func TestIncomingPeerSourceTranslation(t *testing.T) {
	h := newWireTestHandle(net.IPv4(198, 51, 100, 10), 31000, false, false, conf.TCPF{PSH: true, ACK: true})
	server := &net.UDPAddr{IP: net.IPv4(203, 0, 113, 20), Port: 29999}
	h.setPeerAddress(server)
	spoofed := netip.MustParseAddrPort("198.51.100.200:29999")
	if got := h.translateIncoming(spoofed); got != peerAddress(server.IP, uint16(server.Port)) {
		t.Fatalf("incoming spoof source translated to %v", got)
	}
	h2 := newWireTestHandle(net.IPv4(198, 51, 100, 10), 31000, true, false, conf.TCPF{PSH: true, ACK: true})
	if got := h2.translateIncoming(spoofed); got != spoofed {
		t.Fatalf("server-side source changed: %v", got)
	}
}

func TestSendControlUsesWireDestination(t *testing.T) {
	h := newWireTestHandle(net.IPv4(198, 51, 100, 2), 31000, true, false, conf.TCPF{PSH: true, ACK: true})
	logical := &net.UDPAddr{IP: net.IPv4(203, 0, 113, 50), Port: 40000}
	real := net.IPv4(192, 0, 2, 77)
	h.setReply(logical, []net.IP{real})
	var got *net.UDPAddr
	h.ctrlSend = func(addr *net.UDPAddr, spec frameSpec, payload []byte) error {
		got = addr
		return nil
	}
	if err := h.sendControl(logical, frameSpec{}, nil); err != nil {
		t.Fatal(err)
	}
	if got == nil || !got.IP.Equal(real) || got.Port != logical.Port {
		t.Fatalf("control destination = %v, want %v:%d", got, real, logical.Port)
	}
}
