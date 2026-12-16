//go:build linux

package engine

import (
	"math/rand/v2"
	"net"
	"time"
)

// Large cohorts can go idle together. A fixed idle period can synchronize
// probes with each other and with the peer's default 15s timer. Spread the
// first probe across whole seconds (Linux TCP_KEEPIDLE resolution). Keep
// nine retries and bound idle + count*interval by the former 150s and 165s.
func relayKeepAlive(firstSecond int) net.KeepAliveConfig {
	return net.KeepAliveConfig{
		Enable:   true,
		Idle:     time.Duration(firstSecond+rand.IntN(9)) * time.Second,
		Interval: 14 * time.Second,
		Count:    9,
	}
}

func targetDialer() *net.Dialer {
	return &net.Dialer{KeepAliveConfig: relayKeepAlive(26)}
}
