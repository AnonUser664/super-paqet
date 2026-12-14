//go:build linux

package engine

import (
	"net/netip"
	"sync"
	"testing"
)

// Exercise several unlock boundaries with concurrent flow replacements.
// An expired entry's old cleanup must never close a fresh replacement.
func TestUDPExpiryDuringReplacement(t *testing.T) {
	flows := make(map[netip.AddrPort]*udpFlow)
	var mu sync.Mutex
	const count = 8192
	addr := func(i int) netip.AddrPort { return netip.AddrPortFrom(netip.IPv6Loopback(), uint16(i)) }
	for i := 0; i < count; i++ {
		v := &udpFlow{done: make(chan struct{})}
		v.last.Store(int64(i % 2))
		flows[addr(i)] = v
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < count; i += 4 {
			mu.Lock()
			v := &udpFlow{done: make(chan struct{})}
			v.last.Store(2)
			flows[addr(i)] = v
			mu.Unlock()
		}
	}()
	expireUDPFlows(&mu, flows, 1)
	<-done
	for i := 0; i < count; i++ {
		v := flows[addr(i)]
		if (v == nil) != (i%4 == 2) {
			t.Fatalf("wrong expiry for %d", i)
		}
		if v != nil {
			select {
			case <-v.done:
				t.Fatalf("closed current flow %d", i)
			default:
			}
		}
	}
}
