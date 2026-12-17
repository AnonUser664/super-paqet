package mobile

import (
	"errors"
	"net"
	"net/netip"
	"time"
)

type packetConn struct {
	PacketSocket
	target  netip.AddrPort
	address *net.UDPAddr
}

func (p *packetConn) ReadFrom(dst []byte) (int, net.Addr, error) {
	n, err := p.ReadPacket(dst)
	if n < 0 || n > len(dst) {
		return 0, nil, errors.New("packet socket returned an invalid size")
	}
	return n, p.address, err
}

func (p *packetConn) WriteTo(payload []byte, addr net.Addr) (int, error) {
	udp, ok := addr.(*net.UDPAddr)
	if !ok || udp.AddrPort() != p.target {
		return 0, errors.New("unexpected packet destination")
	}
	return p.WritePacket(payload)
}

func (*packetConn) LocalAddr() net.Addr { return &net.UDPAddr{} }

func (p *packetConn) SetDeadline(t time.Time) error {
	return errors.Join(p.SetReadDeadline(t), p.SetWriteDeadline(t))
}

func (p *packetConn) SetReadDeadline(t time.Time) error {
	return p.PacketSocket.SetReadDeadline(unixMilliseconds(t))
}

func (p *packetConn) SetWriteDeadline(t time.Time) error {
	return p.PacketSocket.SetWriteDeadline(unixMilliseconds(t))
}

func unixMilliseconds(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}
