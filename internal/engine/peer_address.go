//go:build linux

// File peer_address.go: resolves an outgoing endpoint within its opening budget.

package engine

import (
	"context"
	"net"
	"net/netip"
	"strings"
)

// resolvePeerAddress retains ResolveUDPAddr's IPv4 preference for hostnames,
// service-name ports and scoped IPv6 literals, while allowing canceled opens
// to release the carrier setup lock during DNS outages.
func resolvePeerAddress(ctx context.Context, resolver *net.Resolver, address string) (*net.UDPAddr, error) {
	if literal, err := netip.ParseAddrPort(address); err == nil {
		return net.UDPAddrFromAddrPort(literal), nil
	}

	host, service, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	port, err := resolver.LookupPort(ctx, "udp", service)
	if err != nil {
		return nil, err
	}
	ips, err := resolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, &net.DNSError{Err: "no addresses", Name: host, IsNotFound: true}
	}
	selected := ips[0]
	wantIPv4 := !strings.HasPrefix(address, "[")
	for _, ip := range ips {
		if (ip.IP.To4() != nil) == wantIPv4 {
			selected = ip
			break
		}
	}
	return &net.UDPAddr{IP: selected.IP, Zone: selected.Zone, Port: port}, nil
}
