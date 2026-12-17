package protocol

import (
	"encoding/binary"
	"errors"
	"io"
)

const MaxDatagramSize = 65507

// DatagramHeader reuses storage for the size prefix on one UDP flow.
type DatagramHeader [2]byte

// ReadLength reads the unsigned network-order size of a UDP record.
func (header *DatagramHeader) ReadLength(r io.Reader) (int, error) {
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return 0, err
	}
	n := int(binary.BigEndian.Uint16(header[:]))
	if n > MaxDatagramSize {
		return 0, errors.New("invalid UDP datagram size")
	}
	return n, nil
}
