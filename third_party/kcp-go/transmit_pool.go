package kcp

import (
	"net"
	"slices"
	"sync/atomic"
)

// TransmitPool assigns one writer to each session for its lifetime, independently
// of capture fanout. All packet sockets must represent the same local endpoint.
type TransmitPool struct {
	writers []net.PacketConn
	cursor  atomic.Uint64
}

// NewTransmitPool shares the given writers without taking socket ownership.
func NewTransmitPool(writers []net.PacketConn) *TransmitPool {
	if len(writers) == 0 {
		return nil
	}
	return &TransmitPool{writers: slices.Clone(writers)}
}

func (p *TransmitPool) next() net.PacketConn {
	return p.writers[(p.cursor.Add(1)-1)%uint64(len(p.writers))]
}
