//go:build linux

// File peer_admission_test.go exercises capacity, concurrency and reload rather
// than relying only on successful forwarding when the process is mostly idle.
package engine

import (
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// TestPeerOpeningLimits covers the automatic safety bound, tiny process budgets,
// explicit overrides and unchanged one-peer admission behavior.
func TestPeerOpeningLimits(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		connections, explicit int64
		peers                 int
		want                  int64
	}{
		{"one-peer", 200000, 0, 1, 200000},
		{"usual-client", 200000, 0, 3, 4096},
		{"fair-share", 120, 0, 3, 30},
		{"tiny-budget", 2, 0, 3, 1},
		{"explicit", 200000, 10000, 3, 10000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{Limits: Limits{Connections: tc.connections, PendingOpeningsPerPeer: tc.explicit}, Peers: map[string]Endpoint{}}
			for i := range tc.peers {
				cfg.Peers[strings.Repeat("p", i+1)] = Endpoint{}
			}
			if got := peerOpeningLimit(cfg); got != tc.want {
				t.Fatalf("limit=%d want %d", got, tc.want)
			}
		})
	}
	for _, budget := range []int64{-1, 11} {
		cfg := Config{Peers: map[string]Endpoint{"p": {}}, Limits: Limits{Connections: 10, PendingOpeningsPerPeer: budget}}
		if err := cfg.prepare(); err == nil || err.Error() != "invalid resource limits" {
			t.Fatalf("invalid pending budget %d reached discovery: %v", budget, err)
		}
	}
}

// TestPeerOpeningConcurrentCapacity also verifies that failed global admission
// gives back the peer reservation and does not masquerade as transport failure.
func TestPeerOpeningConcurrentCapacity(t *testing.T) {
	e := reloadFixture(t)
	e.cfg.Limits.Connections = 96
	e.cfg.Peers = map[string]Endpoint{"a": {}, "b": {}}
	p := &peer{engine: e}
	var wg sync.WaitGroup
	for range 512 {
		wg.Add(1)
		go func() { defer wg.Done(); e.acquireForward(p, "a") }()
	}
	wg.Wait()
	if p.pendingOpenings.Load() != 32 || e.stats.Active.Load() != 32 || p.openingRejected.Load() != 480 || p.recoveryFailures.Load() != 0 {
		t.Fatalf("racing pending admission: pending=%d active=%d rejected=%d failures=%d", p.pendingOpenings.Load(), e.stats.Active.Load(), p.openingRejected.Load(), p.recoveryFailures.Load())
	}
	p.pendingOpenings.Add(-32)
	e.stats.Active.Add(-32)
	e.stats.Active.Store(96)
	if e.acquireForward(p, "a") || p.pendingOpenings.Load() != 0 {
		t.Fatal("global rejection leaked peer reservation")
	}
	e.stats.Active.Store(0)
	if !e.acquireForward(p, "a") {
		t.Fatal("peer did not admit after capacity returned")
	}
	p.pendingOpenings.Add(-1)
	e.stats.Active.Add(-1)
}

// TestPeerOpeningReloadRetainsReservations proves a lower budget neither resets
// existing pending counts nor replaces live pools; later admission sees it.
func TestPeerOpeningReloadRetainsReservations(t *testing.T) {
	e := reloadFixture(t)
	cfg := fixtureConfig(e.cfg)
	cfg.Peers = map[string]Endpoint{"a": {}, "b": {}}
	if err := e.apply(cfg); err != nil {
		t.Fatal(err)
	}
	p := e.view.Load().peers["a"]
	for range 3 {
		if !e.acquireForward(p, "a") {
			t.Fatal("initial peer admission")
		}
	}
	next := fixtureConfig(cfg)
	next.Limits.PendingOpeningsPerPeer = 1
	if err := e.apply(next); err != nil {
		t.Fatal(err)
	}
	if e.view.Load().peers["a"] != p || p.pendingOpenings.Load() != 3 || e.acquireForward(p, "a") {
		t.Fatal("reload evicted pending work or ignored lower ceiling")
	}
	p.pendingOpenings.Add(-3)
	e.stats.Active.Add(-3)
	if !e.acquireForward(p, "a") {
		t.Fatal("lower ceiling could not admit after drain")
	}
	w := httptest.NewRecorder()
	e.metrics(w, httptest.NewRequest("GET", "/metrics", nil))
	for _, line := range []string{`super_paqet_peer_pending_openings{peer="a"} 1`, `super_paqet_peer_pending_opening_limit{peer="a"} 1`, `super_paqet_peer_opening_rejected_total{peer="a"} 1`} {
		if !strings.Contains(w.Body.String(), line+"\n") {
			t.Fatalf("missing metric %s", line)
		}
	}
	p.pendingOpenings.Add(-1)
	e.stats.Active.Add(-1)
}

// BenchmarkForwardAdmission measures only opening admission, not packet-path
// throughput. Compare the two cases in one binary on the same host; the guard
// adds no operations after the opening reservation has been released.
func BenchmarkForwardAdmission(b *testing.B) {
	for _, guarded := range []bool{false, true} {
		name := "process-only"
		if guarded {
			name = "per-peer"
		}
		b.Run(name, func(b *testing.B) {
			e := &Engine{cfg: &Config{Limits: Limits{Connections: 200000}, Peers: map[string]Endpoint{"a": {}, "b": {}, "c": {}}}}
			p := &peer{engine: e}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				var ok bool
				if guarded {
					ok = e.acquireForward(p, "a")
				} else {
					ok = e.acquire()
				}
				if !ok {
					b.Fatal("unexpected admission rejection")
				}
				if guarded {
					p.pendingOpenings.Add(-1)
				}
				e.stats.Active.Add(-1)
			}
		})
	}
}
