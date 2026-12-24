//go:build linux

package engine

import (
	"strings"
	"testing"

	"paqet/internal/conf"
)

func TestListenerSpecsDistinguishUDPAndRaw(t *testing.T) {
	address := "127.0.0.1:28888"
	raw := Endpoint{Address: address, Network: conf.Network{Backend: "packet"}}
	udp := Endpoint{Address: address, Network: conf.Network{Backend: conf.UDPBackend}}
	rawOnly := specifications(&Config{Listeners: []Endpoint{raw}})
	mixed := specifications(&Config{Listeners: []Endpoint{raw, udp}})
	if len(rawOnly) != 1 || len(mixed) != 2 {
		t.Fatalf("unexpected resource counts: raw %d, mixed %d", len(rawOnly), len(mixed))
	}
	if !sameResource(rawOnly[listenerKey(raw)], mixed[listenerKey(raw)]) {
		t.Fatal("adding a native UDP bind would replace the existing raw listener")
	}
	if mixed[listenerKey(udp)].firewall || !mixed[listenerKey(raw)].firewall {
		t.Fatal("raw TCP firewall handling was not isolated from UDP")
	}

	// Packet and pcap share the same TCP guard, while two UDP listeners
	// compete for one kernel bind.
	pcap := raw
	pcap.Network.Backend = "pcap"
	for _, pair := range [][]Endpoint{{raw, pcap}, {udp, udp}} {
		cfg := &Config{Listeners: pair}
		if err := cfg.prepare(); err == nil || !strings.Contains(err.Error(), "duplicate listener address") {
			t.Fatalf("conflicting pair returned %v", err)
		}
	}
}
