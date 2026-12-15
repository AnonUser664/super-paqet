//go:build linux

// File batch_linux.go: exposes batch I/O and driver drop counters to KCP without switching the
// raw transport to UDP.

package socket

import "golang.org/x/net/ipv4"

// TXDrops reports socket-scoped transmit queue loss for either driver rather than treating
// attempted bytes as delivered bytes.
func (c *PacketConn) TXDrops() uint64 {
	if raw, ok := c.raw.(*rawPacket); ok {
		return raw.txDrops.Load()
	}
	if c.sendHandle != nil {
		return c.sendHandle.txDrops.Load()
	}
	return 0
}

// SharePacketEncoder retains the baseline's single timestamp/sequence counter
// and per-client flag state across a server's packet receive workers.
func (c *PacketConn) SharePacketEncoder(first *PacketConn) {
	raw, ok := c.raw.(*rawPacket)
	leader, shared := first.raw.(*rawPacket)
	if ok && shared {
		raw.send = leader.send
	}
}

// PacketStats returns cumulative packet capture counters from the active driver without
// changing carrier ownership.
func (c *PacketConn) PacketStats() (uint64, uint64) {
	if raw, ok := c.raw.(*rawPacket); ok {
		return raw.packetStats()
	}
	return 0, 0
}

// WriteBatch delegates Linux packet batching or falls back to ordered individual pcap
// injections.
func (c *PacketConn) WriteBatch(ms []ipv4.Message, flags int) (int, error) {
	switch packet := c.raw.(type) {
	case *rawPacket:
		return packet.WriteBatch(ms, flags)
	case *nativeUDP:
		return packet.batch.WriteBatch(ms, flags)
	}
	for i := range ms {
		n, err := c.WriteTo(ms[i].Buffers[0], ms[i].Addr)
		ms[i].N = n
		if err != nil {
			return i, err
		}
	}
	return len(ms), nil
}

// WriteBatchWithDrops is optional KCP feedback for this batch only. Report
// wholly rejected datagrams as consumed loss, preserving reliable retry rather
// than turning transient queue pressure into a fatal socket error.
func (c *PacketConn) WriteBatchWithDrops(ms []ipv4.Message, flags int) (int, int, error) {
	if raw, ok := c.raw.(*rawPacket); ok {
		return raw.writeBatchWithDrops(ms, flags)
	}
	// Only AF_PACKET supplies per-call soft-loss attribution.
	n, err := c.WriteBatch(ms, flags)
	return n, 0, err
}

// ReadBatch delegates raw receive batches or fills one pcap message through the same packet
// interface.
func (c *PacketConn) ReadBatch(ms []ipv4.Message, flags int) (int, error) {
	if len(ms) == 0 {
		return 0, nil
	}
	switch packet := c.raw.(type) {
	case *rawPacket:
		return packet.ReadBatch(ms, flags)
	case *nativeUDP:
		return packet.readBatch(ms, flags)
	}
	n, addr, err := c.ReadFrom(ms[0].Buffers[0])
	ms[0].N = n
	ms[0].Addr = addr
	if err != nil {
		return 0, err
	}
	return 1, nil
}

// TXQueueRetries reports pre-send recovery attempts without conflating them
// with emitted retransmissions or unresolved datagram loss. Pcap retains its
// existing per-packet drop behavior and has no queue-retry counter.
func (c *PacketConn) TXQueueRetries() uint64 {
	if raw, ok := c.raw.(*rawPacket); ok {
		return raw.txRetries.Load()
	}
	return 0
}
