//go:build linux

// File native_udp.go prepares kernel UDP endpoint addresses and owns their bound sockets.

package engine

import (
	"context"
	"fmt"
	"net"
	"reflect"

	"paqet/internal/conf"
	"paqet/internal/tnet/kcp"
)

// prepareNativeUDP uses kernel routing and validates only the socket's address family.
func (e *Endpoint) prepareNativeUDP(remote *net.UDPAddr, listener bool) error {
	n := &e.Network
	if n.Interface_ != "" || n.GUID != "" || n.IPv4.RouterMac_ != "" || n.IPv6.RouterMac_ != "" ||
		n.PCAP.Sockbuf != 0 || !reflect.ValueOf(n.TCP).IsZero() ||
		!reflect.ValueOf(n.IPv4.Spoof).IsZero() || !reflect.ValueOf(n.IPv6.Spoof).IsZero() {
		return fmt.Errorf("network.backend udp does not use Ethernet or raw TCP settings")
	}
	if e.PathRecovery.Enabled {
		return fmt.Errorf("raw source-tuple recovery is unavailable with network.backend udp")
	}
	if e.KCP.Dshard != 0 || e.KCP.Pshard != 0 {
		return fmt.Errorf("native UDP uses persistent KCP dispatchers and requires FEC disabled")
	}

	address, unused := &n.IPv4, &n.IPv6
	network, unspecified := "udp4", net.IPv4zero
	if remote.IP.To4() == nil {
		address, unused = unused, address
		network, unspecified = "udp6", net.IPv6unspecified
	}
	if unused.Addr_ != "" {
		return fmt.Errorf("UDP local bind family must match the endpoint address")
	}
	switch {
	case address.Addr_ != "":
		bind, err := net.ResolveUDPAddr(network, address.Addr_)
		if err != nil {
			return fmt.Errorf("UDP local bind: %w", err)
		}
		if bind.IP == nil {
			bind.IP = unspecified
		}
		address.Addr = bind
	case listener:
		address.Addr = remote
	default:
		address.Addr = &net.UDPAddr{IP: unspecified}
	}
	n.Port = address.Addr.Port
	return nil
}

// allocateNativeUDPSlot binds the actual packet socket once at staging. The
// dispatcher retains the bind while individual conversations reconnect.
func (p *peer) allocateNativeUDPSlot(ctx context.Context, endpoint *Endpoint, network conf.Network) (*slot, error) {
	maximum := 1
	if endpoint.SharedSource {
		maximum = endpoint.MaxSessions
	}
	dialer, err := kcp.NewSharedDialer(&endpoint.KCP, network, maximum)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		dialer.Close()
		return nil, err
	}

	local := dialer.LocalAddr().(*net.UDPAddr)
	network.Port = local.Port
	if network.IPv4.Addr != nil {
		network.IPv4.Addr = local
	} else {
		network.IPv6.Addr = local
	}
	s := newSlot(network, nil, nil)
	if endpoint.SharedSource {
		p.shared, p.sharedNetwork = dialer, network
	} else {
		s.transport = dialer
	}
	return s, nil
}

// hasRawEndpoints scopes startup firewall journal recovery to raw transport.
func (c *Config) hasRawEndpoints() bool {
	for _, ep := range c.Listeners {
		if ep.Network.Backend != conf.UDPBackend {
			return true
		}
	}
	for _, ep := range c.Peers {
		if ep.Network.Backend != conf.UDPBackend {
			return true
		}
	}
	return false
}
