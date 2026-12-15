//go:build linux

// File udp_linux.go binds ordinary UDP sockets for direct KCP datagrams.

package socket

import (
	"fmt"
	"net"

	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
	"golang.org/x/sys/unix"

	"paqet/internal/conf"
)

// nativeUDP keeps kernel socket ownership and batched I/O together.
type nativeUDP struct {
	*net.UDPConn
	batch interface {
		ReadBatch([]ipv4.Message, int) (int, error)
		WriteBatch([]ipv4.Message, int) (int, error)
	}
}

func newNativeUDP(cfg *conf.Network) (*nativeUDP, error) {
	network, address := "udp4", cfg.IPv4.Addr
	if address == nil {
		network, address = "udp6", cfg.IPv6.Addr
	}
	if address == nil {
		return nil, fmt.Errorf("UDP backend requires a prepared bind address")
	}
	local := *address
	local.Port = cfg.Port
	conn, err := net.ListenUDP(network, &local)
	if err != nil {
		return nil, err
	}
	packet := &nativeUDP{UDPConn: conn}
	if network == "udp4" {
		packet.batch = ipv4.NewPacketConn(conn)
	} else {
		packet.batch = ipv6.NewPacketConn(conn)
	}
	return packet, nil
}

// readBatch drops oversized datagrams before KCP sees a partial record.
func (p *nativeUDP) readBatch(messages []ipv4.Message, flags int) (int, error) {
	n, err := p.batch.ReadBatch(messages, flags)
	accepted := 0
	for i := 0; i < n; i++ {
		if messages[i].Flags&unix.MSG_TRUNC == 0 {
			if accepted != i {
				messages[accepted], messages[i] = messages[i], messages[accepted]
			}
			accepted++
		}
	}
	return accepted, err
}
