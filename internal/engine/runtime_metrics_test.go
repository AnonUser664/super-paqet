//go:build linux

package engine

import (
	"runtime"
	"testing"
)

func TestHeapMetrics(t *testing.T) {
	before, total, gc, stacks := heapMetrics()
	if stacks == 0 {
		t.Fatal("missing goroutine stack measurement")
	}
	if before == 0 || before > total {
		t.Fatalf("invalid initial heap sample: %d of %d bytes", before, total)
	}
	runtime.GC()
	_, _, nextGC, _ := heapMetrics()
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
