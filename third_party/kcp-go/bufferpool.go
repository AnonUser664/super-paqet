// The MIT License (MIT)
//
// # Copyright (c) 2015 xtaci
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// File bufferpool.go: reuses packet byte storage; returned buffers must not remain referenced
// by queued work.

package kcp

import (
	"errors"
	"sync"
)

// pre-allocated error to avoid repeated allocations
var errBufferSizeMismatch = errors.New("buffer size mismatch")

// A system-wide packet buffer shared among sending, receiving and FEC
// to mitigate high-frequency memory allocation of packets.
var defaultBufferPool = newBufferPool()

const smallPacketCapacity = 256

// bufferPool owns reusable transport packet storage so allocation cost is independent of each
// emitted datagram.
type bufferPool struct {
	// Pool of reusable packet slices returned only after queued transmission no longer
	// references them.
	xmitBuf sync.Pool
	small   sync.Pool
}

// newBufferPool creates a pool of fixed-size packet buffers. Storing array
// pointers avoids allocating an interface box for each returned slice header.
func newBufferPool() *bufferPool {
	return &bufferPool{
		small: sync.Pool{New: func() any { return new([smallPacketCapacity]byte) }},
		xmitBuf: sync.Pool{
			New: func() any {
				return new([mtuLimit]byte)
			},
		},
	}
}

// Get retrieves a buffer from the pool.
func (bp *bufferPool) Get() []byte {
	return bp.xmitBuf.Get().(*[mtuLimit]byte)[:]
}

// getSized keeps small packets in a separate size class, reserving any
// additional capacity needed by in-place AEAD encryption.
func (bp *bufferPool) getSized(size, overhead int) []byte {
	if size+overhead <= smallPacketCapacity {
		return bp.small.Get().(*[smallPacketCapacity]byte)[:size]
	}
	return bp.Get()[:size]
}

// Put returns a buffer to the pool.
func (bp *bufferPool) Put(buf []byte) error {
	// Only put back buffers of the correct size.
	switch cap(buf) {
	case mtuLimit:
		bp.xmitBuf.Put((*[mtuLimit]byte)(buf[:mtuLimit]))
	case smallPacketCapacity:
		bp.small.Put((*[smallPacketCapacity]byte)(buf[:smallPacketCapacity]))
	default:
		return errBufferSizeMismatch
	}
	return nil
}
