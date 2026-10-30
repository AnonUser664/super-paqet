// File telemetry_frontier_test.go verifies read-only sequence evidence during
// selective ACK progress, an ordered receive gap, retirement and uint32 wrap.
package kcp

import (
	"math"
	"testing"
)

// TestTransportFrontiersSeparateSelectiveAndOrderedProgress models a lost first
// segment while later data is ACKed. Byte progress must not imply ordered progress.
func TestTransportFrontiersSeparateSelectiveAndOrderedProgress(t *testing.T) {
	k := NewKCP(9, func([]byte, int) {})
	k.NoDelay(1, 10, 2, 1)
	k.WndSize(32, 32)
	for i := 0; i < 4; i++ {
		if err := k.Send([]byte{byte(i)}); err != 0 {
			t.Fatal(err)
		}
	}
	k.flush(IKCP_FLUSH_FULL)
	s := &UDPSession{kcp: k}
	before := s.TransportStats()
	k.parse_ack(1)
	k.shrink_buf()
	k.parse_data(segment{sn: 1, data: []byte{1}})
	gap := s.TransportStats()
	if gap.AckedBytes <= before.AckedBytes || gap.SendBufferFront != before.SendBufferFront || gap.NextSendSequence != 4 || gap.NextReceiveSequence != 0 {
		t.Fatalf("selective ACK or reordered input claimed ordered progress: %+v", gap)
	}
	k.parse_data(segment{sn: 0, data: []byte{0}})
	k.parse_una(2)
	k.shrink_buf()
	after := s.TransportStats()
	if after.SendBufferFront != 2 || after.NextReceiveSequence != 2 || after.NextSendSequence != 4 {
		t.Fatalf("contiguous progress missing: %+v", after)
	}
	// Scrapes must not alter ARQ state or build the optional gap index.
	indexed := k.pendingIndexed
	for i := 0; i < 10; i++ {
		if got := s.TransportStats(); got != after {
			t.Fatal("snapshot mutated transport")
		}
	}
	if k.pendingIndexed != indexed {
		t.Fatal("snapshot modified pending index")
	}
}

// TestTransportFrontiersWrap retains raw wrapping sequence values, avoiding
// a false enormous delta when long-lived high-throughput carriers wrap around.
func TestTransportFrontiersWrap(t *testing.T) {
	k := NewKCP(10, func([]byte, int) {})
	k.NoDelay(1, 10, 2, 1)
	k.WndSize(32, 32)
	k.snd_una = math.MaxUint32 - 1
	k.snd_nxt = k.snd_una
	k.rcv_nxt = math.MaxUint32
	for i := 0; i < 3; i++ {
		k.Send([]byte{byte(i)})
	}
	k.flush(IKCP_FLUSH_FULL)
	s := &UDPSession{kcp: k}
	got := s.TransportStats()
	if got.SendBufferFront != math.MaxUint32-1 || got.NextSendSequence != 1 || got.NextReceiveSequence != math.MaxUint32 {
		t.Fatalf("wrapped frontiers incorrect: %+v", got)
	}
}
