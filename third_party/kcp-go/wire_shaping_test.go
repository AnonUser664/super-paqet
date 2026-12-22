package kcp

import (
	"bytes"
	"net"
	"testing"
	"time"

	"golang.org/x/net/ipv4"
)

func TestPaddingEnvelopeRoundTrip(t *testing.T) {
	for _, size := range []int{1, 8, 24, 63, 64, 65, 511} {
		original := bytes.Repeat([]byte{0x5a}, size)
		packet := make([]byte, size, mtuLimit)
		copy(packet, original)
		packet = padPlaintext(packet, 64)
		if len(packet)%64 != 0 {
			t.Fatalf("size %d produced %d-byte packet", size, len(packet))
		}
		if bytes.Equal(packet[paddingEnvelopeHeader+size:], make([]byte, len(packet)-paddingEnvelopeHeader-size)) {
			t.Fatalf("size %d has non-random zero padding", size)
		}
		plain, ok := unpadPlaintext(packet)
		if !ok || !bytes.Equal(plain, original) {
			t.Fatalf("size %d did not round trip", size)
		}
	}
}

func TestPaddingEnvelopeRejectsMalformedLength(t *testing.T) {
	packet := padPlaintext(make([]byte, 32, mtuLimit), 64)
	packet[8] = 0xff
	packet[9] = 0xff
	if _, ok := unpadPlaintext(packet); ok {
		t.Fatal("accepted original length beyond authenticated envelope")
	}
	packet[8], packet[9] = 0, 0
	if _, ok := unpadPlaintext(packet); ok {
		t.Fatal("accepted empty envelope")
	}
}

func TestPaddingBucketZeroPreservesLayout(t *testing.T) {
	packet := bytes.Repeat([]byte{0x42}, 73)
	got := padPlaintext(packet, 0)
	if len(got) != len(packet) || &got[0] != &packet[0] {
		t.Fatal("bucket zero changed packet layout")
	}
	legacy := append([]byte(nil), packet...)
	got, ok := unpadPlaintext(legacy)
	if !ok || !bytes.Equal(got, packet) {
		t.Fatal("legacy plaintext was not preserved")
	}
}

func TestListenerPaddingFitsFirstSession(t *testing.T) {
	block, err := NewAESGCMCrypt(make([]byte, 16))
	if err != nil {
		t.Fatal(err)
	}
	packet, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer packet.Close()
	listener, err := ServeConn(block, 0, 0, packet)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if err := listener.SetPaddingBucket(1500); err == nil {
		t.Fatal("accepted padding that cannot fit a new session")
	}
	if err := listener.SetPaddingBucket(1400); err != nil {
		t.Fatal(err)
	}
	session := newUDPSession(1, 0, 0, listener, packet, false, packet.LocalAddr(), block)
	defer session.Close()
	if got := session.paddingBucket.Load(); got != 1400 {
		t.Fatalf("new session padding = %d, want 1400", got)
	}
}

func TestWireShapingStopsOnClose(t *testing.T) {
	session := &UDPSession{die: make(chan struct{})}
	finished := make(chan struct{})
	go func() {
		session.txWireShaped([]ipv4.Message{{Buffers: [][]byte{make([]byte, 1500)}}}, wireShapingConfig{rate: 1})
		close(finished)
	}()
	close(session.die)
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("closed session still waits for wire shaping")
	}
}
