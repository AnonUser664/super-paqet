package kcp

import (
	"bytes"
	"io"
	"testing"
)

// TestSessionMixedReadBoundaries exercises short reads across pooled single
// segments and across a fragmented message, including a reopened receive window.
func TestSessionMixedReadBoundaries(t *testing.T) {
	s := &UDPSession{kcp: NewKCP(1, nil)}
	s.kcp.rcv_wnd = 3
	for i, payload := range []string{"single", "frag", "mented"} {
		seg := s.kcp.newSegment(len(payload))
		copy(seg.data, payload)
		if i == 1 {
			seg.frg = 1
		}
		s.kcp.rcv_queue.Push(seg)
	}
	first := make([]byte, 2)
	if _, err := io.ReadFull(s, first); err != nil || string(first) != "si" {
		t.Fatalf("first read = %q, %v", first, err)
	}
	if s.receiveSegment == nil || s.recvbuf != nil {
		t.Fatal("partial segment should be retained without allocating message scratch")
	}
	if s.kcp.probe&IKCP_ASK_TELL == 0 {
		t.Fatal("partial read did not advertise the reopened receive window")
	}
	tail := make([]byte, len("nglefragmented"))
	for i := range tail {
		if _, err := io.ReadFull(s, tail[i:i+1]); err != nil {
			t.Fatal(err)
		}
	}
	if string(tail) != "nglefragmented" {
		t.Fatalf("tail = %q", tail)
	}
	if s.receiveSegment != nil || s.bufptr != nil {
		t.Fatal("read retained a drained segment")
	}
}

// BenchmarkSessionReadHeaderPayload reads a small header followed by a
// payload across ordinary KCP segment boundaries, as a stream mux does.
func BenchmarkSessionReadHeaderPayload(b *testing.B) {
	s := &UDPSession{kcp: NewKCP(1, nil)}
	const payloadSize = 1300
	expected := bytes.Repeat([]byte{0xab}, payloadSize)
	var header [8]byte
	payload := make([]byte, payloadSize-len(header))
	b.SetBytes(payloadSize)
	b.ReportAllocs()
	for b.Loop() {
		seg := s.kcp.newSegment(payloadSize)
		copy(seg.data, expected)
		s.kcp.rcv_queue.Push(seg)
		if n, err := s.Read(header[:]); n != len(header) || err != nil {
			b.Fatalf("header = %d, %v", n, err)
		}
		if n, err := s.Read(payload); n != len(payload) || err != nil {
			b.Fatalf("payload = %d, %v", n, err)
		}
	}
	if !bytes.Equal(header[:], expected[:len(header)]) || !bytes.Equal(payload, expected[len(header):]) {
		b.Fatal("read data differs")
	}
}
