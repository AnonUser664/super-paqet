//go:build linux

package engine

import (
	"runtime"
	"testing"
)

func TestHeapMetrics(t *testing.T) {
	before, total, gc := heapMetrics()
	if before == 0 || before > total {
		t.Fatalf("invalid initial heap sample: %d of %d bytes", before, total)
	}
	runtime.GC()
	_, _, nextGC := heapMetrics()
	if nextGC <= gc {
		t.Fatalf("GC counter failed to advance: %d to %d", gc, nextGC)
	}
}

func BenchmarkHeapScrape(b *testing.B) {
	b.Run("ReadMemStats", func(b *testing.B) {
		var m runtime.MemStats
		for b.Loop() {
			runtime.ReadMemStats(&m)
		}
	})
	b.Run("SelectedCounters", func(b *testing.B) {
		for b.Loop() {
			heapMetrics()
		}
	})
}
