package socket

import (
	"paqet/internal/conf"
	"testing"
)

func TestWireOverhead(t *testing.T) {
	for _, tc := range []struct {
		backend string
		framing string
		padding int
		want    int
	}{
		{backend: conf.UDPBackend, want: 48},
		{backend: "packet", framing: "raw", want: 80},
		{backend: "packet", framing: "tls", padding: 32, want: 119},
	} {
		padding := tc.padding
		conn := &PacketConn{cfg: &conf.Network{Backend: tc.backend, TCP: conf.TCP{Framing: tc.framing, PaddingValue: padding}}}
		if got := conn.WireOverhead(); got != tc.want {
			t.Fatalf("%+v: got %d, want %d", tc, got, tc.want)
		}
	}
}
