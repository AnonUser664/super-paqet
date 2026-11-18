package smux

import "testing"

// Keep the constructed stream reachable just as the session's stream map does.
var benchmarkStream *stream

func BenchmarkStreamFootprint(b *testing.B) {
	for _, tc := range []struct {
		name   string
		frames int
	}{{"Idle", 0}, {"OneFrame", 1}, {"Burst16", 16}} {
		b.Run(tc.name, func(b *testing.B) {
			session := &Session{config: DefaultConfig()}
			b.ReportAllocs()
			for b.Loop() {
				s := newStream(1, 4096, session)
				for i := 0; i < tc.frames; i++ {
					s.pushBytes(defaultAllocator.Get(512))
				}
				s.recycleTokens()
				benchmarkStream = s
			}
			benchmarkStream = nil
		})
	}
}
