package core

import (
	"encoding/binary"
	"errors"
	"io"
	"sync"

	"github.com/xtaci/smux"

	"paqet/internal/protocol"
)

type datagramConn struct {
	*smux.Stream
	readMu, writeMu sync.Mutex
	readHeader      protocol.DatagramHeader
	writeHeader     [2]byte
}

var smallDatagrams = sync.Pool{New: func() any { return new([2050]byte) }}

func (c *datagramConn) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	c.readMu.Lock()
	defer c.readMu.Unlock()
	n, err := c.readHeader.ReadLength(c.Stream)
	if err != nil {
		c.Abort()
		return 0, err
	}
	read, err := io.ReadFull(c.Stream, p[:min(n, len(p))])
	if err == nil && read < n {
		_, err = io.CopyN(io.Discard, c.Stream, int64(n-read))
	}
	if err != nil {
		c.Abort()
	}
	return read, err
}

func (c *datagramConn) Write(p []byte) (int, error) {
	if len(p) > protocol.MaxDatagramSize {
		return 0, errors.New("UDP datagram too large")
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if len(p) <= 2048 {
		record := smallDatagrams.Get().(*[2050]byte)
		binary.BigEndian.PutUint16(record[:2], uint16(len(p)))
		copy(record[2:], p)
		n, err := c.Stream.Write(record[:2+len(p)])
		smallDatagrams.Put(record)
		if err != nil || n != 2+len(p) {
			c.Abort()
			if err == nil {
				err = io.ErrShortWrite
			}
			return max(0, n-2), err
		}
		return len(p), nil
	}
	binary.BigEndian.PutUint16(c.writeHeader[:], uint16(len(p)))
	if n, err := c.Stream.Write(c.writeHeader[:]); err != nil || n != len(c.writeHeader) {
		c.Abort()
		if err == nil {
			err = io.ErrShortWrite
		}
		return 0, err
	}
	n, err := c.Stream.Write(p)
	if err != nil || n != len(p) {
		c.Abort()
		if err == nil {
			err = io.ErrShortWrite
		}
	}
	return n, err
}
