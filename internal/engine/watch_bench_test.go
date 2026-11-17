//go:build linux

package engine

import (
	"os"
	"path/filepath"
	"testing"
)

// BenchmarkConfigSnapshot measures the local file read performed on every
// enabled reload tick, even while the configuration is unchanged.
func BenchmarkConfigSnapshot(b *testing.B) {
	for _, tc := range []struct {
		name string
		size int
	}{{"4KiB", 4 << 10}, {"1MiB", 1 << 20}} {
		b.Run(tc.name, func(b *testing.B) {
			path := filepath.Join(b.TempDir(), "conf.yaml")
			if err := os.WriteFile(path, make([]byte, tc.size), 0600); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.SetBytes(int64(tc.size))
			for b.Loop() {
				if _, err := readConfigBytes(path); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
