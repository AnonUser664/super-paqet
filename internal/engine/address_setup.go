//go:build linux

// File address_setup.go: negotiates real reply addresses with a spoofing peer over the inner
// reliable control stream.

package engine

import (
	"context"
	"fmt"
	"net"

	"paqet/internal/conf"
	"paqet/internal/protocol"
	"paqet/internal/tnet/kcp"
)

// spoofReplyIPs returns the real local reply addresses to advertise when this endpoint's
// outgoing source is spoofed.
func spoofReplyIPs(n conf.Network) []net.IP {
	var out []net.IP
	if n.IPv4.Addr != nil && n.IPv4.Spoof.Enabled && len(n.IPv4.Spoof.ReplyIP) > 0 {
		out = append(out, append(net.IP(nil), n.IPv4.Spoof.ReplyIP...))
	}
	if n.IPv6.Addr != nil && n.IPv6.Spoof.Enabled && len(n.IPv6.Spoof.ReplyIP) > 0 {
		out = append(out, append(net.IP(nil), n.IPv6.Spoof.ReplyIP...))
	}
	return out
}

// addressSetup sends PADDR and waits for the peer's acknowledgement so the reply mapping is
// active before the carrier is published.
func addressSetup(ctx context.Context, c *kcp.Conn, ips []net.IP) error {
	strm, err := c.OpenStrmContext(ctx)
	if err != nil {
		return err
	}
	defer strm.Close()
	if deadline, ok := ctx.Deadline(); ok {
		_ = strm.SetDeadline(deadline)
	}
	if err := (&protocol.Proto{Type: protocol.PADDR, ReplyIPs: ips}).Write(strm); err != nil {
		return fmt.Errorf("address setup write: %w", err)
	}
	var reply protocol.Proto
	if err := reply.Read(strm); err != nil {
		return fmt.Errorf("address setup reply: %w", err)
	}
	if reply.Type != protocol.PADDR {
		return fmt.Errorf("address setup unexpected reply type %d", reply.Type)
	}
	return nil
}
