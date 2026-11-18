package kcp

import "testing"

// BenchmarkRingTurnover exercises the queue at steady occupancy. The two
// capacities cover frequent wraparound and a non-power-of-two large ring.
func BenchmarkRingTurnover(b *testing.B) {
	for _, tc := range []struct {
		name     string
		capacity int
	}{{"Small", 9}, {"Large", 1127}} {
		b.Run(tc.name, func(b *testing.B) {
			r := NewRingBuffer[segment](tc.capacity)
			for i := 0; i < tc.capacity/2; i++ {
				r.Push(segment{sn: uint32(i)})
			}
			var next uint32
			b.ReportAllocs()
			for b.Loop() {
				item, ok := r.Pop()
				if !ok || item.sn != next {
					b.Fatal("out-of-order segment")
				}
				r.Push(segment{sn: next + uint32(tc.capacity/2)})
				next++
			}
		})
	}
}
