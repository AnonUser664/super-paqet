package smux

import (
	"fmt"
	"testing"
)

// BenchmarkShaperTurnover models interleaved writes on both sides of a
// scheduler wakeup. Each round enqueues two frames per stream and drains them.
func BenchmarkShaperTurnover(b *testing.B) {
	for _, streams := range []int{1, 32, 256} {
		b.Run(fmt.Sprintf("streams_%d", streams), func(b *testing.B) {
			queue := NewShaperQueue()
			// Exercise stream IDs outside the runtime's small-integer box cache.
			const first = 1024
			var seq uint32
			b.ReportAllocs()
			for b.Loop() {
				for offset := range streams {
					sid := uint32(first + offset)
					queue.Push(writeRequest{frame: Frame{sid: sid}, seq: seq})
					queue.Push(writeRequest{frame: Frame{sid: sid}, seq: seq + 1})
					seq += 2
				}
				for range 2 * streams {
					if _, ok := queue.Pop(); !ok {
						b.Fatal("scheduler drained early")
					}
				}
			}
		})
	}
}
