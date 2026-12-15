//go:build linux

package engine

import (
	"net"
	"testing"

	"paqet/internal/conf"
)

func TestSelectSpoofNetworkModes(t *testing.T) {
	orig := net.ParseIP("198.51.100.10").To4()
	pool := []net.IP{net.ParseIP("203.0.113.1").To4(), net.ParseIP("203.0.113.2").To4(), net.ParseIP("203.0.113.3").To4()}
	network := conf.Network{
		IPv4: conf.Addr{
			Addr:  &net.UDPAddr{IP: orig, Port: 12345},
			Spoof: conf.Spoof{Enabled: true, ModeValue: "round_robin", AssignValue: true, IPs: pool},
		},
	}
	for i := 0; i < 6; i++ {
		got := selectSpoofNetwork(network, i)
		want := pool[i%len(pool)]
		if got.IPv4.Addr == nil || !got.IPv4.Addr.IP.Equal(orig) || got.IPv4.Addr.Port != 12345 ||
			!got.IPv4.Spoof.SourceIP.Equal(want) {
			t.Fatalf("index %d selected %v, want %v", i, got.IPv4, want)
		}
		if len(network.IPv4.Spoof.SourceIP) != 0 {
			t.Fatal("selection mutated the original network")
		}
	}
	network.IPv4.Spoof.ModeValue = "static"
	if got := selectSpoofNetwork(network, 2); !got.IPv4.Spoof.SourceIP.Equal(pool[0]) {
		t.Fatalf("static mode selected %v", got.IPv4.Spoof.SourceIP)
	}
	network.IPv4.Spoof.ModeValue = "random"
	got := selectSpoofNetwork(network, 0)
	found := false
	for _, ip := range pool {
		if got.IPv4.Spoof.SourceIP.Equal(ip) {
			found = true
		}
	}
	if !found {
		t.Fatalf("random mode selected out-of-pool %v", got.IPv4.Spoof.SourceIP)
	}
	disabled := network
	disabled.IPv4.Spoof.Enabled = false
	if got := selectSpoofNetwork(disabled, 1); len(got.IPv4.Spoof.SourceIP) != 0 {
		t.Fatalf("disabled spoof selected source: %v", got.IPv4.Spoof.SourceIP)
	}
}

func TestSpoofRequestsIncludeEnabledFamilies(t *testing.T) {
	iface, err := net.InterfaceByName("lo")
	if err != nil {
		t.Skip("no loopback interface")
	}
	n := conf.Network{
		Interface: iface,
		IPv4:      conf.Addr{Addr: &net.UDPAddr{IP: net.IPv4(203, 0, 113, 1).To4(), Port: 1000}, Spoof: conf.Spoof{Enabled: true, AssignValue: false}},
		IPv6:      conf.Addr{Addr: &net.UDPAddr{IP: net.ParseIP("2001:db8::1"), Port: 1000}, Spoof: conf.Spoof{Enabled: true, AssignValue: true}},
	}
	reqs := spoofRequests(n)
	if len(reqs) != 2 || reqs[0].sysctl != "/proc/sys/net/ipv4/ip_nonlocal_bind" || reqs[1].sysctl != "/proc/sys/net/ipv6/ip_nonlocal_bind" {
		t.Fatalf("unexpected spoof requests: %+v", reqs)
	}
	if !spoofEnabledFor(n, net.IPv4(203, 0, 113, 1)) || !spoofEnabledFor(n, net.ParseIP("2001:db8::1")) {
		t.Fatal("spoof family detection failed")
	}
}
