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

// [THE GENERALIZED DATA PIPELINE FOR KCP-GO]
//
// Outgoing Data Pipeline:                        Incoming Data Pipeline:
// Stream          (Input Data)                   Packet Network  (Network Interface Card)
//   |                                               |
//   v                                               v
// KCP Output      (Reliable Transport Layer)     Reader/Listener (Reception Queue)
//   |                                               |
//   v                                               v
// FEC Encoding    (Forward Error Correction)     Decryption      (Data Security)
//   |                                               |
//   v                                               v
// CRC32 Checksum  (Error Detection)              CRC32 Checksum  (Error Detection)
//   |                                               |
//   v                                               v
// Encryption      (Data Security)                FEC Decoding    (Forward Error Correction)
//   |                                               |
//   v                                               v
// TxQueue         (Transmission Queue)           KCP Input       (Reliable Transport Layer)
//   |                                               |
//   v                                               v
// Packet Network  (Network Transmission)         Stream          (Input Data)

// File sess.go: binds protocol state to packet input, optional FEC/crypto and cancellation
// with explicit listener/session ownership.

package kcp

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"hash/crc32"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pkg/errors"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
	"golang.org/x/time/rate"
)

// Session-layer constants
const (
	// 16-bytes nonce for each packet
	nonceSize = 16

	// 4-bytes CRC32 checksum per packet
	crcSize = 4

	// overall crypto header size: nonce + CRC32
	cryptHeaderSize = nonceSize + crcSize

	// maximum packet size (Ethernet MTU)
	mtuLimit = 1500

	// conversation ID field size (bytes)
	convSize = 4

	// accept backlog: max pending connections for Listener
	acceptBacklog = 128

	// devBacklog: channel buffer size for post-processing pipeline
	devBacklog = 2048

	// max latency for consecutive FEC encoding (ms).
	// If the interval between two data packets exceeds this,
	// parity generation is skipped.
	maxFECEncodeLatency = 500

	// max number of packets batched in a single sendmmsg/writev call
	maxBatchSize = 64
)

var (
	// errInvalidOperation reports unsupported session operations rather than silently changing
	// ownership or behavior.
	errInvalidOperation = errors.New("invalid operation")
	// errTimeout is the shared deadline-expiry classification used by carrier operations.
	errTimeout = timeoutError{}
	// errNotOwner rejects socket operations that an accepted shared-socket session does not own.
	errNotOwner = errors.New("not the owner of this connection")
)

// timeoutError implements net.Error
type timeoutError struct{}

// Error formats the stored failure for callers without changing its error classification.
func (timeoutError) Error() string { return "timeout" }

// Timeout identifies deadline expiry for callers that distinguish timeouts from permanent
// transport failures.
func (timeoutError) Timeout() bool { return true }

// Temporary exposes the error's transient classification through the compatibility network-
// error contract.
func (timeoutError) Temporary() bool { return true }

// sendRequest defines a write request before encoding and transmission
type sendRequest struct {
	// Owned prepared output bytes retained until encryption/injection completes.
	buffer []byte
	// Selects the FEC out-of-band control path, which is separate from reliable application
	// delivery.
	oob           bool
	paddingBucket uint16 // Captured with the MTU under the session lock.
}

// OOB callback function
type OOBCallBackType func([]byte)

type (
	// UDPSession defines a KCP session implemented by UDP
	UDPSession struct {
		// Maximum paced frame duration used when exposing the current mux write budget.
		writeBatchMS uint32
		// Maximum deferred ACK lifetime; data traffic must not postpone it indefinitely.
		ackDelayLimit time.Duration
		// Chosen bounded feedback deferral rather than a fixed retry timeout.
		ackDelay time.Duration
		// Prevents duplicate outstanding delayed-ACK callbacks.
		ackScheduled bool
		// Next shared protocol callback deadline; superseded wakes must not create duplicate timer
		// chains.
		updateDue time.Time
		// Allows an idle session to leave the scheduler until new protocol work arrives.
		pauseIdleUpdates bool
		// Marks batched input so feedback can coalesce safely before the batch ends.
		batchACK atomic.Bool
		// Counts locally rejected queued output separately from network loss.
		postProcessingDrops atomic.Uint64
		// Soft output loss attributed by the driver to this session's batches.
		localOutputDrops atomic.Uint64
		// Counts waits for reliable send capacity rather than busy-loop attempts.
		writeWaitCount atomic.Uint64
		// Cumulative blocked write duration used by diagnostics/control.
		writeWaitNanoseconds atomic.Uint64
		// Atomically exposed maximum mux frame bytes from current carrier window/pacing.
		writeBudget atomic.Uint32
		// Physical route changes are serialized against an in-flight transmit batch.
		routeMu sync.RWMutex
		route   atomic.Pointer[sessionRoute]
		conn    net.PacketConn // the underlying packet connection
		ownConn bool           // true if we created conn internally, false if provided by caller
		kcp     *KCP           // KCP ARQ protocol
		l       *Listener      // pointing to the Listener object if it's been accepted by a Listener
		block   BlockCrypt     // block encryption object

		// recvbuf assembles fragmented messages only when the caller's buffer
		// is too small to receive them directly.
		recvbuf []byte
		// receiveSegment owns a pooled segment split across multiple reads.
		// Keep its original slice so it can be recycled when bufptr is drained.
		receiveSegment []byte
		// bufptr is the unread suffix of recvbuf or receiveSegment.
		bufptr []byte

		// FEC codec
		fecDecoder *fecDecoder
		// Optional outgoing coding state, absent when redundancy is disabled.
		fecEncoder *fecEncoder

		// settings
		remote       net.Addr     // remote peer address
		rd           atomic.Value // read deadline
		wd           atomic.Value // write deadline
		headerSize   int          // the header size additional to a KCP frame
		aeadOverhead int          // additional capacity for in-place encryption
		ackNoDelay   bool         // send ack immediately for each incoming packet(testing purpose)
		writeDelay   bool         // delay kcp.flush() for Write() for bulk transfer
		// Optional byte threshold for immediate interactive writes while retaining
		// bulk coalescing. All access is under the existing carrier mutex.
		smallWriteFlush int
		dup             int // duplicate udp packets(testing purpose)

		// notifications
		die chan struct{} // notify current session has Closed
		// Closes lifecycle signals once so failure/explicit close can race safely.
		dieOnce      sync.Once
		chReadEvent  chan struct{} // notify Read() can be called without blocking
		chWriteEvent chan struct{} // notify Write() can be called without blocking

		// socket error handling
		socketReadError atomic.Value
		// Published carrier output failure waking pending work instead of silently losing ownership.
		socketWriteError atomic.Value
		// Broadcasts permanent carrier input failure to blocked operations.
		chSocketReadError chan struct{}
		// Broadcasts permanent carrier output failure to blocked operations.
		chSocketWriteError chan struct{}
		// Publishes the first read failure only once.
		socketReadErrorOnce sync.Once
		// Publishes the first output failure only once.
		socketWriteErrorOnce sync.Once

		// packets waiting to be sent on wire
		postQueue *sendQueue

		// platform-dependent optimizations
		platform platform

		// rate limiter (bytes per second)
		rateLimiter atomic.Value
		// Optional final-wire scheduling and AEAD padding configuration.
		wireShaping   atomic.Value
		paddingBucket atomic.Int32
		configuredMTU int

		// Protects reliable protocol state, buffers and timer/window changes; callbacks leave it
		// before entering mux state.
		mu sync.Mutex

		// callbackForOOB is an optional callback for handling received out-of-band (OOB) data.
		//
		// OOB data bypasses the KCP reliable data path and is delivered unreliably.
		// The callback is invoked synchronously from the KCP input processing path.
		callbackForOOB atomic.Value
		// Atomically published callback invoked outside the protocol mutex to avoid lock inversion.
		creditHintHandler atomic.Value
	}

	// setReadBuffer detects whether the underlying packet connection supports a receive storage
	// request.
	setReadBuffer interface {
		// Requests underlying receive storage when supported by the selected packet adapter.
		SetReadBuffer(bytes int) error
	}

	// setWriteBuffer detects whether the underlying packet connection supports a transmit storage
	// request.
	setWriteBuffer interface {
		// Requests underlying output storage when supported by the selected packet adapter.
		SetWriteBuffer(bytes int) error
	}

	// setDSCP detects optional socket-level traffic class configuration without requiring it on
	// custom raw transports.
	setDSCP interface {
		// Requests traffic class when the underlying adapter supports socket-level configuration.
		SetDSCP(int) error
	}
)

// newUDPSession create a new udp session for client or server
func newUDPSession(conv uint32, dataShards, parityShards int, l *Listener, conn net.PacketConn, ownConn bool, remote net.Addr, block BlockCrypt) *UDPSession {
	sess := new(UDPSession)
	sess.die = make(chan struct{})
	sess.chReadEvent = make(chan struct{}, 1)
	sess.chWriteEvent = make(chan struct{}, 1)
	sess.chSocketReadError = make(chan struct{})
	sess.chSocketWriteError = make(chan struct{})
	compact := l != nil && l.compact
	queueCapacity := maxBatchSize
	if compact {
		queueCapacity = RINGBUFFER_MIN
	}
	sess.postQueue = newSendQueueWithCapacity(queueCapacity)
	sess.remote = remote
	sess.conn = conn
	sess.ownConn = ownConn
	sess.l = l
	sess.block = block
	sess.initPlatform()
	route := &sessionRoute{conn: conn, remote: remote, listener: l, platform: sess.platform}
	if l != nil && l.transmit != nil {
		route.conn = l.transmit.next()
		route.platform = makePlatform(route.conn)
	}
	sess.route.Store(route)

	// calculate additional header size introduced by encryption
	switch block := sess.block.(type) {
	case nil:
		sess.headerSize = 0
	case *aeadCrypt:
		sess.headerSize = block.NonceSize()
		sess.aeadOverhead = block.Overhead()
	default:
		sess.headerSize = cryptHeaderSize
	}

	// FEC codec initialization
	sess.fecDecoder = newFECDecoder(dataShards, parityShards)
	sess.fecEncoder = newFECEncoder(dataShards, parityShards, sess.headerSize)

	// calculate additional header size introduced by FEC
	if sess.fecEncoder != nil {
		sess.headerSize += fecHeaderSizePlus2
	}

	sess.kcp = newKCP(conv, compact, func(buf []byte, size int) {
		// A basic check for the minimum packet size
		if size >= IKCP_OVERHEAD {
			// make a copy
			packetSize := size + sess.headerSize
			bucket := sess.paddingBucket.Load()
			var bts []byte
			if compact && sess.fecEncoder == nil {
				extra := sess.aeadOverhead
				if bucket > 0 {
					extra += int(bucket) - 1 + paddingEnvelopeHeader
				}
				bts = defaultBufferPool.getSized(packetSize, extra)
			} else {
				bts = defaultBufferPool.Get()[:packetSize]
			}
			// copy the data to a new buffer, and reserve header space
			copy(bts[sess.headerSize:], buf)

			// delivery to post processing (non-blocking to avoid deadlock under lock)
			if !sess.postQueue.push(sendRequest{buffer: bts, paddingBucket: uint16(bucket)}, int(sess.kcp.snd_wnd)) {
				// drop and recycle to avoid blocking; KCP will retransmit if needed
				sess.postProcessingDrops.Add(1)
				defaultBufferPool.Put(bts)
			}
		}
	})

	// Inherit the listener profile before the initial MTU and first response.
	if l != nil {
		sess.paddingBucket.Store(l.paddingBucket.Load())
		if cfg, ok := l.wireShaping.Load().(wireShapingConfig); ok {
			sess.wireShaping.Store(cfg)
		}
	}
	// Keep the default MTU contract for cipher overhead. A validated listener
	// padding bucket can require a larger initial MTU before the caller tunes it.
	if !sess.SetMtu(IKCP_MTU_DEF) {
		if sess.paddingBucket.Load() == 0 || !sess.SetMtu(mtuLimit) {
			panic("Overhead too large")
		}
	}

	// create post-processing goroutine
	go sess.postProcess(queueCapacity)

	if sess.l == nil { // it's a client connection
		go sess.readLoop()
		atomic.AddUint64(&DefaultSnmp.ActiveOpens, 1)
	} else {
		atomic.AddUint64(&DefaultSnmp.PassiveOpens, 1)
	}

	// start per-session updater
	sess.updateDue = time.Now()
	SystemTimedSched.Put(sess.update, sess.updateDue)

	currestab := atomic.AddUint64(&DefaultSnmp.CurrEstab, 1)
	maxconn := atomic.LoadUint64(&DefaultSnmp.MaxConn)
	if currestab > maxconn {
		atomic.CompareAndSwapUint64(&DefaultSnmp.MaxConn, maxconn, currestab)
	}

	return sess
}

// Read implements net.Conn
func (s *UDPSession) Read(b []byte) (n int, err error) {
	var timeout *time.Timer
	var c <-chan time.Time

RESET_TIMER:
	// deadline for current reading operation
	if trd, ok := s.rd.Load().(time.Time); ok && !trd.IsZero() {
		if timeout == nil {
			timeout = time.NewTimer(time.Until(trd))
			c = timeout.C
			defer timeout.Stop()
		} else {
			// Pre-Go 1.23: Reset does not drain the channel;
			// callers must drain at the goto-site before arriving here.
			timeout.Reset(time.Until(trd))
		}
	} else if timeout != nil {
		timeout.Stop()
		c = nil // disable timeout select case
	}

	for {
		s.mu.Lock()
		if n, available := s.readAvailable(b); available {
			s.resumeUpdateLocked() // A drained receive window can need a window update.
			s.mu.Unlock()
			atomic.AddUint64(&DefaultSnmp.BytesReceived, uint64(n))
			return n, nil
		}

		s.mu.Unlock()

		// if it runs here, that means we have to block the call, and wait until the
		// next data packet arrives.
		select {
		case <-s.chReadEvent:
			if timeout != nil {
				if !timeout.Stop() {
					select {
					case <-timeout.C:
					default:
					}
				}
				goto RESET_TIMER
			}
		case <-c:
			return 0, errors.WithStack(errTimeout)
		case <-s.chSocketReadError:
			return 0, s.socketReadError.Load().(error)
		case <-s.die:
			return 0, errors.WithStack(io.ErrClosedPipe)
		}
	}
}

// readAvailable copies already deliverable bytes while the session lock is held.
// A short read of a single segment keeps its owned buffer for the next call
// instead of copying the entire segment into a session scratch buffer first.
func (s *UDPSession) readAvailable(dst []byte) (int, bool) {
	if len(s.bufptr) > 0 {
		n := copy(dst, s.bufptr)
		s.bufptr = s.bufptr[n:]
		if len(s.bufptr) == 0 {
			s.bufptr = nil
			if s.receiveSegment != nil {
				defaultBufferPool.Put(s.receiveSegment)
				s.receiveSegment = nil
			}
		}
		return n, true
	}

	front, ok := s.kcp.rcv_queue.Peek()
	if !ok {
		return 0, false
	}
	if front.frg == 0 && len(front.data) > 0 {
		data := s.kcp.takeReceiveSegment()
		n := copy(dst, data)
		if n == len(data) {
			defaultBufferPool.Put(data)
		} else {
			s.receiveSegment = data
			s.bufptr = data[n:]
		}
		return n, true
	}

	size := s.kcp.PeekSize()
	if size <= 0 {
		return 0, false
	}
	if len(dst) >= size {
		return s.kcp.Recv(dst), true
	}

	if cap(s.recvbuf) < size {
		s.recvbuf = make([]byte, max(mtuLimit, size))
	}
	s.recvbuf = s.recvbuf[:size]
	s.kcp.Recv(s.recvbuf)
	n := copy(dst, s.recvbuf)
	s.bufptr = s.recvbuf[n:]
	return n, true
}

// Write implements net.Conn
func (s *UDPSession) Write(b []byte) (n int, err error) { return s.WriteBuffers([][]byte{b}) }

// WriteBuffers write a vector of byte slices to the underlying connection
func (s *UDPSession) WriteBuffers(v [][]byte) (n int, err error) {
	var timeout *time.Timer
	var c <-chan time.Time

RESET_TIMER:
	if twd, ok := s.wd.Load().(time.Time); ok && !twd.IsZero() {
		if timeout == nil {
			timeout = time.NewTimer(time.Until(twd))
			c = timeout.C
			defer timeout.Stop()
		} else {
			// Pre-Go 1.23: Reset does not drain the channel;
			// callers must drain at the goto-site before arriving here.
			timeout.Reset(time.Until(twd))
		}
	} else if timeout != nil {
		timeout.Stop()
		c = nil // disable timeout select case
	}

	for {
		// check for connection close and socket error
		select {
		case <-s.chSocketWriteError:
			return 0, s.socketWriteError.Load().(error)
		case <-s.die:
			return 0, errors.WithStack(io.ErrClosedPipe)
		default:
		}

		s.mu.Lock()

		// make sure write do not overflow the max sliding window on both side
		waitsnd := s.kcp.WaitSnd()
		if waitsnd < int(s.kcp.snd_wnd) {
			// transmit all data sequentially, make sure every packet size is within 'mss'
			for _, b := range v {
				n += len(b)
				// handle each slice for packet splitting
				for {
					if len(b) <= int(s.kcp.mss) {
						s.kcp.Send(b)
						break
					} else {
						s.kcp.Send(b[:s.kcp.mss])
						b = b[s.kcp.mss:]
					}
				}
			}

			waitsnd = s.kcp.WaitSnd()
			if waitsnd >= int(s.kcp.snd_wnd) || !s.writeDelay || (s.smallWriteFlush > 0 && n <= s.smallWriteFlush) {
				// put the packets on wire immediately if the inflight window is full
				// or if we've specified write no delay(NO merging of outgoing bytes)
				// we don't have to wait until the periodical update() procedure uncorks.
				s.kcp.flush(IKCP_FLUSH_NEW)
				s.schedulePacingLocked()
			}
			s.resumeUpdateLocked()
			s.mu.Unlock()
			atomic.AddUint64(&DefaultSnmp.BytesSent, uint64(n))
			return n, nil
		}

		s.mu.Unlock()

		// if it runs here, that means we have to block the call, and wait until the
		// transmit buffer to become available again.
		waitStart := time.Now()
		s.writeWaitCount.Add(1)
		select {
		case <-s.chWriteEvent:
			s.writeWaitNanoseconds.Add(uint64(time.Since(waitStart)))
			if timeout != nil {
				if !timeout.Stop() {
					select {
					case <-timeout.C:
					default:
					}
				}
				goto RESET_TIMER
			}
		case <-c:
			s.writeWaitNanoseconds.Add(uint64(time.Since(waitStart)))
			return 0, errors.WithStack(errTimeout)
		case <-s.chSocketWriteError:
			s.writeWaitNanoseconds.Add(uint64(time.Since(waitStart)))
			return 0, s.socketWriteError.Load().(error)
		case <-s.die:
			s.writeWaitNanoseconds.Add(uint64(time.Since(waitStart)))
			return 0, errors.WithStack(io.ErrClosedPipe)
		}
	}
}

// isClosed tests the carrier close signal without allocating or retaining another lifecycle
// timer.
func (s *UDPSession) isClosed() bool {
	select {
	case <-s.die:
		return true
	default:
		return false
	}
}

// Close closes the connection.
func (s *UDPSession) Close() error {
	var once bool
	s.dieOnce.Do(func() {
		close(s.die)
		once = true
	})

	if !once {
		return errors.WithStack(io.ErrClosedPipe)
	}

	atomic.AddUint64(&DefaultSnmp.CurrEstab, ^uint64(0))

	// try best to send all queued messages especially the data in txqueue
	s.mu.Lock()
	s.kcp.flush((IKCP_FLUSH_FULL))
	s.postQueue.close()
	s.mu.Unlock()

	migrationMu.Lock()
	route := s.route.Load()
	if route.listener != nil { // remove from its current dispatcher, not its original socket
		route.listener.closeSession(route.remote, s.kcp.conv)
		if s.l != nil && s.l.admission != nil {
			s.l.admission.active.Add(-1)
		}
		migrationMu.Unlock()
		return nil
	}

	migrationMu.Unlock()
	if s.ownConn { // client socket close
		return s.conn.Close()
	}

	return nil
}

// LocalAddr returns the local network address. The Addr returned is shared by all invocations of LocalAddr, so do not modify it.
func (s *UDPSession) LocalAddr() net.Addr { return s.route.Load().conn.LocalAddr() }

// RemoteAddr returns the remote network address. The Addr returned is shared by all invocations of RemoteAddr, so do not modify it.
func (s *UDPSession) RemoteAddr() net.Addr { return s.route.Load().remote }

// SetDeadline sets the deadline associated with the listener. A zero time value disables the deadline.
func (s *UDPSession) SetDeadline(t time.Time) error {
	s.rd.Store(t)
	s.wd.Store(t)
	s.notifyReadEvent()
	s.notifyWriteEvent()
	return nil
}

// SetReadDeadline implements the Conn SetReadDeadline method.
func (s *UDPSession) SetReadDeadline(t time.Time) error {
	s.rd.Store(t)
	s.notifyReadEvent()
	return nil
}

// SetWriteDeadline implements the Conn SetWriteDeadline method.
func (s *UDPSession) SetWriteDeadline(t time.Time) error {
	s.wd.Store(t)
	s.notifyWriteEvent()
	return nil
}

// SetWriteDelay delays write for bulk transfer until the next update interval
func (s *UDPSession) SetWriteDelay(delay bool) {
	s.mu.Lock()
	s.writeDelay = delay
	s.mu.Unlock()
}

// SetSmallWriteFlush expedites small logical writes without changing the
// preset's bulk batching or ACK policy. Zero disables the exception.
func (s *UDPSession) SetSmallWriteFlush(bytes int) {
	s.mu.Lock()
	s.smallWriteFlush = max(0, min(65535, bytes))
	s.mu.Unlock()
}

// SetWindowSize set maximum window size
func (s *UDPSession) SetWindowSize(sndwnd, rcvwnd int) {
	s.mu.Lock()
	s.kcp.WndSize(sndwnd, rcvwnd)
	s.updateWriteBudgetLocked()
	s.mu.Unlock()
}

// SetMtu sets the maximum transmission unit(not including UDP header)
func (s *UDPSession) SetMtu(mtu int) bool {
	mtu = min(mtuLimit, mtu)
	s.mu.Lock()
	defer s.mu.Unlock()
	previous := s.configuredMTU
	s.configuredMTU = mtu
	if !s.setMTULocked(mtu, int(s.paddingBucket.Load())) {
		s.configuredMTU = previous
		return false
	}
	return true
}

// Deprecated: toggles the stream mode on/off
func (s *UDPSession) SetStreamMode(enable bool) {
	s.mu.Lock()
	if enable {
		s.kcp.stream = 1
	} else {
		s.kcp.stream = 0
	}
	s.mu.Unlock()
}

// SetACKNoDelay changes ack flush option, set true to flush ack immediately,
func (s *UDPSession) SetACKNoDelay(nodelay bool) {
	s.mu.Lock()
	s.ackNoDelay = nodelay
	s.mu.Unlock()
}

// (deprecated)
//
// SetDUP duplicates udp packets for kcp output.
func (s *UDPSession) SetDUP(dup int) {
	s.mu.Lock()
	s.dup = dup
	s.mu.Unlock()
}

// SetNoDelay calls nodelay() of kcp
// https://github.com/skywind3000/kcp/blob/master/README.en.md#protocol-configuration
func (s *UDPSession) SetNoDelay(nodelay, interval, resend, nc int) {
	s.mu.Lock()
	s.kcp.NoDelay(nodelay, interval, resend, nc)
	s.mu.Unlock()
}

// SetDSCP sets the 6bit DSCP field in IPv4 header, or 8bit Traffic Class in IPv6 header.
//
// if the underlying connection has implemented `func SetDSCP(int) error`, SetDSCP() will invoke
// this function instead.
//
// It has no effect if it's accepted from Listener.
func (s *UDPSession) SetDSCP(dscp int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.l != nil {
		return errInvalidOperation
	}

	// interface enabled
	if ts, ok := s.conn.(setDSCP); ok {
		return ts.SetDSCP(dscp)
	}

	if nc, ok := s.conn.(net.Conn); ok {
		var succeed bool
		if err := ipv4.NewConn(nc).SetTOS(dscp << 2); err == nil {
			succeed = true
		}
		if err := ipv6.NewConn(nc).SetTrafficClass(dscp); err == nil {
			succeed = true
		}

		if succeed {
			return nil
		}
	}
	return errInvalidOperation
}

// SetReadBuffer sets the socket read buffer, no effect if it's accepted from Listener
func (s *UDPSession) SetReadBuffer(bytes int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.l == nil {
		if nc, ok := s.conn.(setReadBuffer); ok {
			return nc.SetReadBuffer(bytes)
		}
	}
	return errInvalidOperation
}

// SetWriteBuffer sets the socket write buffer, no effect if it's accepted from Listener
func (s *UDPSession) SetWriteBuffer(bytes int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.l == nil {
		if nc, ok := s.conn.(setWriteBuffer); ok {
			return nc.SetWriteBuffer(bytes)
		}
	}
	return errInvalidOperation
}

// SetRateLimit sets the rate limit for this session in bytes per second,
// by setting to 0 will disable rate limiting.
func (s *UDPSession) SetRateLimit(bytesPerSecond uint32) {
	var limiter *rate.Limiter
	if bytesPerSecond == 0 {
		limiter = rate.NewLimiter(rate.Inf, maxBatchSize*mtuLimit)
	} else {
		limiter = rate.NewLimiter(rate.Limit(bytesPerSecond), maxBatchSize*mtuLimit)
	}

	s.rateLimiter.Store(limiter)
}

// SetLogger configures the kcp trace logger
func (s *UDPSession) SetLogger(mask KCPLogType, logger logoutput_callback) {
	s.kcp.SetLogger(mask, logger)
}

// Control applys a procedure to the underly socket fd.
// CAUTION: BE VERY CAREFUL TO USE THIS FUNCTION, YOU MAY BREAK THE PROTOCOL.
func (s *UDPSession) Control(f func(conn net.PacketConn) error) error {
	if !s.ownConn {
		return errNotOwner
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	return f(s.conn)
}

// postProcess is the goroutine that handles the outgoing packet pipeline.
// It runs the following stages sequentially for each packet:
//  1. FEC encoding   — generate parity shards (Reed-Solomon)
//  2. Encryption     — AEAD (e.g. AES-GCM) or CFB mode with CRC32
//  3. TX batching    — accumulate packets and flush via sendmmsg/writev
//
// Pipeline: KCP output -> chPostProcessing -> [FEC] -> [Encrypt] -> TxQueue -> Network
func (s *UDPSession) postProcess(batchSize int) {
	txqueue := make([]ipv4.Message, 0, batchSize)
	txBuffers := make([][1][]byte, batchSize)
	reqBuf := make([]sendRequest, batchSize)

	ctx := context.Background()
	bytesToSend := 0
	for {
		space := batchSize - len(txqueue)
		popped := s.postQueue.popBatch(reqBuf[:space])
		if popped == 0 {
			if len(txqueue) > 0 {
				if limiter, ok := s.rateLimiter.Load().(*rate.Limiter); ok {
					_ = limiter.WaitN(ctx, bytesToSend)
				}
				s.transmit(txqueue)
				s.kcp.debugLog(IKCP_LOG_OUTPUT, "conv", s.kcp.conv, "datalen", bytesToSend)
				for k := range txqueue {
					defaultBufferPool.Put(txqueue[k].Buffers[0])
					txqueue[k].Buffers = nil
				}
				clear(txBuffers[:]) // packet slices are now recycled; drop borrowed references
				txqueue = txqueue[:0]
				bytesToSend = 0
			}
			select {
			case <-s.postQueue.ready:
				continue
			case <-s.postQueue.done:
				return
			}
		}

		for itemIdx := 0; itemIdx < popped; itemIdx++ {
			req := reqBuf[itemIdx]
			// Consumption transfers ownership to the local request. Do not
			// retain recycled payloads in the batch while the worker is idle.
			reqBuf[itemIdx] = sendRequest{}
			buf := req.buffer
			oob := req.oob

			var ecc [][]byte

			// --- Stage 1: FEC encoding ---
			if s.fecEncoder != nil {
				if !oob {
					ecc = s.fecEncoder.encode(buf, maxFECEncodeLatency)
				} else {
					s.fecEncoder.encodeOOB(buf)
				}
			}

			// --- Stage 2: Encryption ---
			// Two modes supported:
			//   - AEAD (e.g. AES-GCM): nonce + authenticated ciphertext, no separate CRC
			//   - CFB (legacy block ciphers): random nonce + CRC32 checksum + CFB encryption
			switch block := s.block.(type) {
			case nil:
			case *aeadCrypt: // AEAD mode
				nonceSize := block.NonceSize()
				if bucket := int(req.paddingBucket); bucket > 0 {
					buf = padWirePacket(buf, nonceSize, block.Overhead(), bucket)
					for k := range ecc {
						ecc[k] = padWirePacket(ecc[k], nonceSize, block.Overhead(), bucket)
					}
				}

				dst := buf[:nonceSize]
				nonce := buf[:nonceSize]
				plaintext := buf[nonceSize:]

				fillRand(nonce)
				buf = block.Seal(dst, nonce, plaintext, nil)

				for k := range ecc {
					dst := ecc[k][:nonceSize]
					nonce := ecc[k][:nonceSize]
					plaintext := ecc[k][nonceSize:]

					fillRand(nonce)
					ecc[k] = block.Seal(dst, nonce, plaintext, nil)
				}
			default: // Cipher Feedback (CFB) mode
				fillRand(buf[:nonceSize])
				checksum := crc32.ChecksumIEEE(buf[cryptHeaderSize:])
				binary.LittleEndian.PutUint32(buf[nonceSize:], checksum)
				block.Encrypt(buf, buf)

				for k := range ecc {
					fillRand(ecc[k][:nonceSize])
					checksum := crc32.ChecksumIEEE(ecc[k][cryptHeaderSize:])
					binary.LittleEndian.PutUint32(ecc[k][nonceSize:], checksum)
					block.Encrypt(ecc[k], ecc[k])
				}
			}

			// --- Stage 3: TX batching ---
			slot := len(txqueue)
			if slot < batchSize {
				txBuffers[slot][0] = buf
				msg := ipv4.Message{
					Addr:    s.RemoteAddr(),
					Buffers: txBuffers[slot][:],
				}
				bytesToSend += len(buf)
				txqueue = append(txqueue, msg)
			} else {
				var msg ipv4.Message
				msg.Addr = s.RemoteAddr()
				msg.Buffers = [][]byte{buf}
				bytesToSend += len(buf)
				txqueue = append(txqueue, msg)
			}

			// dup copies for testing if set
			for i := 0; i < s.dup; i++ {
				bts := defaultBufferPool.Get()[:len(buf)]
				copy(bts, buf)
				var dmsg ipv4.Message
				dmsg.Addr = s.RemoteAddr()
				dmsg.Buffers = [][]byte{bts}
				bytesToSend += len(bts)
				txqueue = append(txqueue, dmsg)
			}

			// parity
			for k := range ecc {
				bts := defaultBufferPool.Get()[:len(ecc[k])]
				copy(bts, ecc[k])
				var emsg ipv4.Message
				emsg.Addr = s.RemoteAddr()
				emsg.Buffers = [][]byte{bts}
				bytesToSend += len(bts)
				txqueue = append(txqueue, emsg)
			}

			// transmit when queue is drained or we've reached max batch size
			if len(txqueue) >= batchSize || (itemIdx == popped-1 && s.postQueue.empty()) {
				if limiter, ok := s.rateLimiter.Load().(*rate.Limiter); ok {
					// WaitN only returns error if the limiter is misconfigured
					// or context is cancelled. In either case, we continue sending.
					_ = limiter.WaitN(ctx, bytesToSend)
				}
				s.transmit(txqueue)
				s.kcp.debugLog(IKCP_LOG_OUTPUT, "conv", s.kcp.conv, "datalen", bytesToSend)
				// recycle
				for k := range txqueue {
					defaultBufferPool.Put(txqueue[k].Buffers[0])
					txqueue[k].Buffers = nil
				}
				clear(txBuffers[:]) // packet slices are now recycled; drop borrowed references
				txqueue = txqueue[:0]
				bytesToSend = 0
			}
		}
	}
}

// sess update to trigger protocol
func (s *UDPSession) update() {
	select {
	case <-s.die:
	default:
		s.mu.Lock()
		if s.updateDue.IsZero() || time.Now().Before(s.updateDue) {
			s.mu.Unlock()
			return // An earlier wake superseded this queued periodic callback.
		}
		interval := s.kcp.flush(IKCP_FLUSH_FULL)
		waitsnd := s.kcp.WaitSnd()
		if waitsnd < int(s.kcp.snd_wnd) {
			s.notifyWriteEvent()
		}
		if s.pauseIdleUpdates && !s.kcp.needsUpdate(waitsnd) {
			s.updateDue = time.Time{}
		} else {
			s.updateDue = time.Now().Add(time.Duration(interval) * time.Millisecond)
			SystemTimedSched.Put(s.update, s.updateDue)
		}
		s.mu.Unlock()
	}
}

// GetConv gets conversation id of a session
func (s *UDPSession) GetConv() uint32 { return s.kcp.conv }

// GetRTO gets current rto of the session
func (s *UDPSession) GetRTO() uint32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.kcp.rx_rto
}

// GetSRTT gets current srtt of the session
func (s *UDPSession) GetSRTT() int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.kcp.rx_srtt
}

// GetRTTVar gets current rtt variance of the session
func (s *UDPSession) GetSRTTVar() int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.kcp.rx_rttvar
}

// SetOOBHandler registers a callback for receiving out-of-band (OOB) data.
//
// OOB data is delivered unreliably and bypasses the KCP reliable data path.
// The callback is invoked synchronously from the KCP input processing path.
//
// The callback MUST return quickly and MUST NOT perform any blocking operations.
// Blocking inside the callback will stall processing of all other KCP packets.
//
// Passing a nil callback unregisters the current OOB callback.
//
// OOB support requires FEC to be enabled, as the OOB packet format
// reuses the FEC header layout for demultiplexing.
func (s *UDPSession) SetOOBHandler(callback OOBCallBackType) error {
	if s.fecEncoder == nil {
		return errors.New("OOB requires FEC to be enabled")
	}
	if callback == nil {
		s.callbackForOOB.Store(OOBCallBackType(func([]byte) {}))
		return nil
	}
	s.callbackForOOB.Store(callback)
	return nil
}

// GetOOBMaxSize returns the maximum payload size for an OOB packet.
//
// The returned value is the maximum number of bytes that can be carried as
// OOB data in a single packet, based on the current MTU and protocol layout.
// If FEC is not enabled, OOB is unsupported and this function returns 0.
func (s *UDPSession) GetOOBMaxSize() int {
	if s.fecEncoder == nil {
		return 0
	}
	// Packet layout: | conv (4B) | OOB payload |
	return int(s.kcp.mtu) - convSize
}

// SendOOB sends an out-of-band (OOB) data packet.
//
// OOB packets:
//   - Are unreliable: they are NOT retransmitted if lost.
//   - Are unordered: delivery order is not guaranteed.
//   - Are unacknowledged: no ACKs are generated.
//   - Bypass the KCP reliable data path.
//   - Reuse the FEC header layout for demultiplexing, but are NOT protected by FEC.
//
// The OOB payload MUST fit into a single packet.
// If the payload is too large, an error is returned.
//
// If the internal send queue is full, the OOB packet is dropped silently.
func (s *UDPSession) SendOOB(data []byte) error {
	if s.fecEncoder == nil {
		return errors.New("OOB requires FEC to be enabled")
	}

	// lock the session during OOB packet construction
	s.mu.Lock()
	defer s.mu.Unlock()

	// Packet layout: | conv (4B) | OOB payload |
	size := convSize + len(data)
	if size > int(s.kcp.mtu) {
		return errors.New("OOB payload too large")
	}

	// Allocate buffer with reserved header space.
	// s.headerSize includes the space needed by the FEC encoder.
	buf := defaultBufferPool.Get()[:size+s.headerSize]
	// Encode conversation ID.
	binary.LittleEndian.PutUint32(buf[s.headerSize:], s.kcp.conv)

	// Copy OOB payload immediately after the conversation ID.
	copy(buf[s.headerSize+convSize:], data)

	// Enqueue the packet for post-processing.
	// Performs OOB framing, encryption, and transmission, bypassing FEC and KCP.
	if s.isClosed() {
		// Session is closing.
		defaultBufferPool.Put(buf)
		return errors.WithStack(io.ErrClosedPipe)
	}
	if s.postQueue == nil || !s.postQueue.push(sendRequest{buffer: buf, oob: true, paddingBucket: uint16(s.paddingBucket.Load())}, int(s.kcp.snd_wnd)) {
		// Drop silently to avoid blocking the sender.
		// OOB delivery is best-effort by design.
		defaultBufferPool.Put(buf)
		s.postProcessingDrops.Add(1)
	}
	return nil
}

// notifyReadEvent wakes blocked readers without blocking the protocol input path.
func (s *UDPSession) notifyReadEvent() {
	select {
	case s.chReadEvent <- struct{}{}:
	default:
	}
}

// notifyWriteEvent wakes writers after send capacity or deadline state changes.
func (s *UDPSession) notifyWriteEvent() {
	select {
	case s.chWriteEvent <- struct{}{}:
	default:
	}
}

// notifyReadError publishes the first socket-input failure and releases blocked readers.
func (s *UDPSession) notifyReadError(err error) {
	s.socketReadErrorOnce.Do(func() {
		s.socketReadError.Store(err)
		close(s.chSocketReadError)
	})
}

// notifyWriteError publishes output failure so blocked writers cannot remain asleep
// indefinitely.
func (s *UDPSession) notifyWriteError(err error) {
	s.socketWriteErrorOnce.Do(func() {
		s.socketWriteError.Store(err)
		close(s.chSocketWriteError)
	})
}

// -----------------------------------------------------------------------
// Packet input pipeline (decryption -> integrity check -> FEC -> KCP)
// -----------------------------------------------------------------------

// packetInput is the entry point for incoming packets.
// It handles decryption and CRC32 verification before passing data to kcpInput.
//
// Pipeline: Network -> [Decrypt] -> [CRC32] -> kcpInput
func (s *UDPSession) packetInput(data []byte) {
	var receiver interface{ ReceiveAuthenticated(net.Addr, bool) }
	reported := false
	if IsAEAD(s.block) {
		receiver, _ = s.conn.(interface{ ReceiveAuthenticated(net.Addr, bool) })
		if receiver != nil {
			defer func() {
				if !reported {
					receiver.ReceiveAuthenticated(s.remote, false)
				}
			}()
		}
	}
	switch block := s.block.(type) {
	case nil:
	case *aeadCrypt:
		nonceSize := block.NonceSize()
		if len(data) < nonceSize+block.Overhead() {
			return
		}

		nonce := data[:nonceSize]
		ciphertext := data[nonceSize:]

		plaintext, err := block.Open(ciphertext[:0], nonce, ciphertext, nil)
		if err != nil {
			atomic.AddUint64(&DefaultSnmp.InCsumErrors, 1)
			return
		}

		data = plaintext
		var validPadding bool
		data, validPadding = unpadPlaintext(data)
		if !validPadding {
			atomic.AddUint64(&DefaultSnmp.InErrs, 1)
			return
		}
	default:
		// decryption and crc32 check
		if len(data) < cryptHeaderSize {
			return
		}

		block.Decrypt(data, data)
		data = data[nonceSize:]

		checksum := crc32.ChecksumIEEE(data[crcSize:])
		if checksum != binary.LittleEndian.Uint32(data) {
			atomic.AddUint64(&DefaultSnmp.InCsumErrors, 1)
			return
		}

		data = data[crcSize:]
	}

	// basic check for minimum packet size
	// NOTE: OOB allows sending small packets and even empty packets.
	if len(data) < min(IKCP_OVERHEAD, fecHeaderSizePlus2+convSize) {
		atomic.AddUint64(&DefaultSnmp.KCPInErrors, 1)
		return
	}

	// Commit authenticated outer state before KCP can emit feedback that uses it.
	if receiver != nil {
		reported = true
		receiver.ReceiveAuthenticated(s.remote, true)
	}
	s.kcpInput(data)
}

// kcpInput routes a decrypted packet into the KCP state machine,
// handling FEC decoding and OOB delivery.
//
// Packet demultiplexing uses the 16-bit field at offset 4:
//   - 0xf1 (typeData) / 0xf2 (typeParity): FEC-encoded packet
//   - 0xf3 (typeOOB): out-of-band packet (unreliable, bypasses KCP)
//   - other values: raw KCP packet (no FEC)
//
// Note: KCP cmd values [81-84] with frg [0-255] do not collide with
// FEC type markers 0x00f1/0x00f2/0x00f3 in little-endian.
func (s *UDPSession) kcpInput(data []byte) {
	atomic.AddUint64(&DefaultSnmp.InPkts, 1)
	atomic.AddUint64(&DefaultSnmp.InBytes, uint64(len(data)))

	// 16bit kcp cmd [81-84] and frg [0-255] will not overlap with FEC type 0x00f1 0x00f2
	fecFlag := binary.LittleEndian.Uint16(data[4:])

	switch fecFlag {
	case typeData, typeParity: // packet with FEC
		if len(data) < fecHeaderSizePlus2 {
			atomic.AddUint64(&DefaultSnmp.InErrs, 1)
			return
		}

		var kcpInErrors uint64
		f := fecPacket(data)

		// lock
		s.mu.Lock()
		defer s.unlockAndDispatchCredits()

		// if fecDecoder is not initialized, create one with default parameter
		// lazy initialization
		if s.fecDecoder == nil {
			s.fecDecoder = newFECDecoder(1, 1)
		}

		// KCP input for data packets
		// only data packets are fed into kcp directly
		// parity packets are only used for recovery
		if f.flag() == typeData {
			if ret := s.kcp.Input(data[fecHeaderSizePlus2:], IKCP_PACKET_REGULAR, s.ackImmediately()); ret != 0 {
				kcpInErrors++
			}
		}

		// FEC decoding
		// If there're some packets recovered from FEC, feed them into kcp
		recovers := s.fecDecoder.decode(f)
		for _, r := range recovers {
			if len(r) >= 2 { // must be larger than 2bytes
				sz := binary.LittleEndian.Uint16(r)
				if int(sz) <= len(r) && sz >= 2 {
					if ret := s.kcp.Input(r[2:sz], IKCP_PACKET_FEC, s.ackImmediately()); ret != 0 {
						kcpInErrors++
					}
				}
			}
			// recycle the buffer
			defaultBufferPool.Put(r)
		}

		// to notify the readers to receive the data if there's any
		if n := s.kcp.PeekSize(); n > 0 {
			s.notifyReadEvent()
		}

		// to notify the writers if the window size allows to send more packets
		// and the remote window size is not full.
		waitsnd := s.kcp.WaitSnd()
		if waitsnd < int(s.kcp.snd_wnd) {
			s.notifyWriteEvent()
		}

		if kcpInErrors > 0 {
			atomic.AddUint64(&DefaultSnmp.KCPInErrors, kcpInErrors)
		}
		s.schedulePacingLocked()
		s.resumeUpdateLocked()
	case typeOOB:
		if len(data) < fecHeaderSizePlus2+convSize {
			atomic.AddUint64(&DefaultSnmp.InErrs, 1)
			return
		}
		if binary.LittleEndian.Uint32(data[fecHeaderSizePlus2:]) != s.kcp.conv {
			return
		}
		// Count received OOB packet
		atomic.AddUint64(&DefaultSnmp.OOBPackets, 1)
		// If an OOB callback is registered, invoke it synchronously.
		// The callback is responsible for ensuring non-blocking behavior.
		if callback := s.callbackForOOB.Load(); callback != nil {
			// Data layout: | FEC header (fecHeaderSizePlus2) | conv (4B) | OOB payload |
			callback.(OOBCallBackType)(data[fecHeaderSizePlus2+convSize:])
		}
	default: // packet without FEC
		s.mu.Lock()
		defer s.unlockAndDispatchCredits()

		if ret := s.kcp.Input(data, IKCP_PACKET_REGULAR, s.ackImmediately()); ret != 0 {
			atomic.AddUint64(&DefaultSnmp.KCPInErrors, 1)
		}

		if n := s.kcp.PeekSize(); n > 0 {
			s.notifyReadEvent()
		}

		waitsnd := s.kcp.WaitSnd()
		if waitsnd < int(s.kcp.snd_wnd) {
			s.notifyWriteEvent()
		}
		s.schedulePacingLocked()
		s.resumeUpdateLocked()
		return
	}
}

// -----------------------------------------------------------------------
// Listener: server-side session multiplexer
// -----------------------------------------------------------------------

type (
	// Listener defines a server which will be waiting to accept incoming connections
	Listener struct {
		// Marks batched input so feedback can coalesce safely before the batch ends.
		batchACK atomic.Bool
		// A validated outgoing route avoids per-packet address formatting/map lookup.
		outgoing   atomic.Pointer[outgoingHint]
		pendingACK map[*UDPSession]struct{} // owned by the single packet monitor
		// Atomic pre-accept conversation ceiling limiting unknown-session allocation.
		maxSessions  atomic.Int64
		admission    *SessionAdmission
		transmit     *TransmitPool
		block        BlockCrypt     // block encryption
		dataShards   int            // FEC data shard
		parityShards int            // FEC parity shard
		conn         net.PacketConn // the underlying packet connection
		ownConn      bool           // true if we created conn internally, false if provided by caller

		sessions map[conversationKey]*UDPSession // all sessions owned by this Listener
		// Opt-in address/conversation routing permits several carriers on a fixed tuple.
		multiConversation bool
		// Outgoing shared sockets never allocate unsolicited incoming conversations.
		dialOnly bool
		compact  bool
		// Accepted-session wire profile template, configured before serving.
		wireShaping   atomic.Value
		paddingBucket atomic.Int32
		// Protects the incoming conversation table and acceptance state.
		sessionLock sync.RWMutex
		chAccepts   chan *UDPSession // Listen() backlog

		die chan struct{} // notify the listener has closed
		// Closes lifecycle signals once so failure/explicit close can race safely.
		dieOnce sync.Once

		// socket error handling
		socketReadError atomic.Value
		// Broadcasts permanent carrier input failure to blocked operations.
		chSocketReadError chan struct{}
		// Publishes the first read failure only once.
		socketReadErrorOnce sync.Once

		rd atomic.Value // read deadline for Accept()
	}
)

// packetInput is the Listener's packet input handler.
// It decrypts the packet, demultiplexes by remote address,
// and dispatches to existing sessions or creates new ones.
func (l *Listener) packetInput(data []byte, addr net.Addr) {
	var receiver interface{ ReceiveAuthenticated(net.Addr, bool) }
	reported := false
	if IsAEAD(l.block) {
		receiver, _ = l.conn.(interface{ ReceiveAuthenticated(net.Addr, bool) })
		if receiver != nil {
			defer func() {
				if !reported {
					receiver.ReceiveAuthenticated(addr, false)
				}
			}()
		}
	}
	switch block := l.block.(type) {
	case nil:
	case *aeadCrypt:
		nonceSize := block.NonceSize()
		if len(data) < nonceSize+block.Overhead() {
			return
		}

		nonce := data[:nonceSize]
		ciphertext := data[nonceSize:]

		plaintext, err := block.Open(ciphertext[:0], nonce, ciphertext, nil)
		if err != nil {
			atomic.AddUint64(&DefaultSnmp.InCsumErrors, 1)
			return
		}

		data = plaintext
		var validPadding bool
		data, validPadding = unpadPlaintext(data)
		if !validPadding {
			atomic.AddUint64(&DefaultSnmp.InErrs, 1)
			return
		}
	default:
		// decryption and crc32 check
		if len(data) < cryptHeaderSize {
			return
		}

		block.Decrypt(data, data)
		data = data[nonceSize:]

		checksum := crc32.ChecksumIEEE(data[crcSize:])
		if checksum != binary.LittleEndian.Uint32(data) {
			atomic.AddUint64(&DefaultSnmp.InCsumErrors, 1)
			return
		}

		data = data[crcSize:]
	}

	// basic check for minimum packet size
	// NOTE: OOB allows sending small packets and even empty packets.
	if len(data) < min(IKCP_OVERHEAD, fecHeaderSizePlus2+convSize) {
		return
	}

	// Commit authenticated outer state before listener dispatch or feedback.
	if receiver != nil {
		reported = true
		receiver.ReceiveAuthenticated(addr, true)
	}
	var conv, sn uint32
	hasConv := false
	initialData := false
	isData := false

	// try to get conversation id from the packet
	// 16bit kcp cmd [81-84] and frg [0-255] will not overlap with FEC type 0x00f1 0x00f2
	fecFlag := binary.LittleEndian.Uint16(data[4:])

	switch fecFlag {
	case typeData:
		// data packet of FEC, conversation id inside
		if len(data) < fecHeaderSizePlus2+IKCP_OVERHEAD {
			break
		}

		hasConv = true
		conv = binary.LittleEndian.Uint32(data[fecHeaderSizePlus2:])
		sn = binary.LittleEndian.Uint32(data[fecHeaderSizePlus2+IKCP_SN_OFFSET:])
		isData = data[fecHeaderSizePlus2+4] == IKCP_CMD_PUSH
		initialData = isData && sn == 0
	case typeParity:
		// parity packet of FEC, conversation id inside
	case typeOOB:
		// OOB packets always carry the conversation ID immediately after the FEC header.
		hasConv = true
		// Data layout: | FEC header (fecHeaderSizePlus2) | conv (4B) | OOB payload |
		conv = binary.LittleEndian.Uint32(data[fecHeaderSizePlus2:])
	default:
		// packet without FEC
		if len(data) < IKCP_OVERHEAD { // basic check for minimum kcp packet size
			return
		}
		hasConv = true
		conv = binary.LittleEndian.Uint32(data)
		sn = binary.LittleEndian.Uint32(data[IKCP_SN_OFFSET:])
		isData = data[4] == IKCP_CMD_PUSH
		initialData = isData && sn == 0
	}

	if l.multiConversation && !hasConv {
		return
	}
	var s *UDPSession
	exist := false
	// Port-per-session clients normally receive one conversation. Keep this
	// allocation-free path scoped to outgoing sockets and validate both tuple
	// and current dispatcher so stale hints cannot accept a retired source.
	if hint := l.outgoing.Load(); hint != nil && hint.session.kcp.conv == conv {
		if udp, ok := addr.(*net.UDPAddr); ok && sameUDPAddr(hint.remote, udp) {
			if route := hint.session.route.Load(); route.listener == l {
				s, exist = hint.session, true
			}
		}
	}
	var key conversationKey
	if !exist {
		key = l.conversationKey(addr, conv)
		l.sessionLock.RLock()
		s, exist = l.sessions[key]
		l.sessionLock.RUnlock()
	}

	// on an existing connection
	if exist {
		// If we have a valid conversation id or we cannot get conversation id from the packet,
		// just feed the data into the existing session.
		if !hasConv || conv == s.kcp.conv {
			s.kcpInput(data)
			if l.batchACK.Load() {
				l.pendingACK[s] = struct{}{}
			}
			return
		}
		// conversation id mismatched, only accept reset packet with sn == 0
		if !initialData {
			return
		}
		// Close will remove the session from listener's session map,
		// So we can create a new session with the same addr below.
		s.Close()
	}

	// The connection does not exist, try to create a new one.
	if l.dialOnly || (l.multiConversation && !initialData) {
		return
	}
	// But if we don't have a valid conversation id, nothing we can do here except dropping the packet.
	if !hasConv || !isData {
		return
	}

	// Now we have a valid conversation id here without a session object, create a new session.
	// do not let the new sessions overwhelm accept queue
	if len(l.chAccepts) >= cap(l.chAccepts) {
		return
	}
	if maximum := l.maxSessions.Load(); maximum > 0 {
		l.sessionLock.RLock()
		full := int64(len(l.sessions)) >= maximum
		l.sessionLock.RUnlock()
		if full {
			return
		}
	}

	// new session
	l.sessionLock.Lock()
	select {
	case <-l.die:
		l.sessionLock.Unlock()
		return
	default:
	}
	if l.admission != nil && !l.admission.acquire() {
		l.sessionLock.Unlock()
		return
	}
	s = newUDPSession(conv, l.dataShards, l.parityShards, l, l.conn, false, addr, l.block)
	l.sessions[key] = s
	l.sessionLock.Unlock()
	s.kcpInput(data)
	if l.batchACK.Load() {
		l.pendingACK[s] = struct{}{}
	}
	select {
	case l.chAccepts <- s:
	case <-l.die:
		s.Close()
	}
}

// notifyReadError publishes a listener input failure and wakes pending accepts.
func (l *Listener) notifyReadError(err error) {
	l.socketReadErrorOnce.Do(func() {
		l.socketReadError.Store(err)
		close(l.chSocketReadError)

		// propagate read error to all sessions
		l.sessionLock.RLock()
		for _, s := range l.sessions {
			s.notifyReadError(err)
		}
		l.sessionLock.RUnlock()
	})
}

// SetReadBuffer sets the socket read buffer for the Listener
func (l *Listener) SetReadBuffer(bytes int) error {
	if conn, ok := l.conn.(setReadBuffer); ok {
		return conn.SetReadBuffer(bytes)
	}
	return errInvalidOperation
}

// SetWriteBuffer sets the socket write buffer for the Listener
func (l *Listener) SetWriteBuffer(bytes int) error {
	if conn, ok := l.conn.(setWriteBuffer); ok {
		return conn.SetWriteBuffer(bytes)
	}
	return errInvalidOperation
}

// SetDSCP sets the 6bit DSCP field in IPv4 header, or 8bit Traffic Class in IPv6 header.
//
// if the underlying connection has implemented `func SetDSCP(int) error`, SetDSCP() will invoke
// this function instead.
func (l *Listener) SetDSCP(dscp int) error {
	// interface enabled
	if conn, ok := l.conn.(setDSCP); ok {
		return conn.SetDSCP(dscp)
	}

	conn, ok := l.conn.(net.Conn)
	if !ok {
		return errInvalidOperation
	}

	var succeed bool
	if err := ipv4.NewConn(conn).SetTOS(dscp << 2); err == nil {
		succeed = true
	}

	if err := ipv6.NewConn(conn).SetTrafficClass(dscp); err == nil {
		succeed = true
	}

	if succeed {
		return nil
	}

	return errInvalidOperation
}

// Accept implements the Accept method in the Listener interface; it waits for the next call and returns a generic Conn.
func (l *Listener) Accept() (net.Conn, error) {
	return l.AcceptKCP()
}

// AcceptKCP accepts a KCP connection
func (l *Listener) AcceptKCP() (*UDPSession, error) {
	var timeout <-chan time.Time
	if tdeadline, ok := l.rd.Load().(time.Time); ok && !tdeadline.IsZero() {
		timer := time.NewTimer(time.Until(tdeadline))
		defer timer.Stop()

		timeout = timer.C
	}

	select {
	case <-timeout:
		return nil, errors.WithStack(errTimeout)
	case c := <-l.chAccepts:
		return c, nil
	case <-l.chSocketReadError:
		return nil, l.socketReadError.Load().(error)
	case <-l.die:
		return nil, errors.WithStack(io.ErrClosedPipe)
	}
}

// SetDeadline sets the deadline associated with the listener. A zero time value disables the deadline.
func (l *Listener) SetDeadline(t time.Time) error {
	l.SetReadDeadline(t)
	l.SetWriteDeadline(t)
	return nil
}

// SetReadDeadline implements the Conn SetReadDeadline method.
func (l *Listener) SetReadDeadline(t time.Time) error {
	l.rd.Store(t)
	return nil
}

// SetWriteDeadline implements the Conn SetWriteDeadline method.
func (l *Listener) SetWriteDeadline(t time.Time) error {
	return errInvalidOperation
}

// Close stops listening on the UDP address, and closes the socket
func (l *Listener) Close() error {
	migrationMu.Lock()
	var once bool
	l.dieOnce.Do(func() {
		close(l.die)
		once = true
	})
	migrationMu.Unlock()

	if !once {
		return errors.WithStack(io.ErrClosedPipe)
	}
	if l.multiConversation || l.admission != nil {
		l.sessionLock.RLock()
		owned := make([]*UDPSession, 0, len(l.sessions))
		for _, session := range l.sessions {
			owned = append(owned, session)
		}
		l.sessionLock.RUnlock()
		for _, session := range owned {
			session.Close()
		}
	}

	if l.ownConn {
		return l.conn.Close()
	}

	return nil
}

// Control applys a procedure to the underly socket fd.
// CAUTION: BE VERY CAREFUL TO USE THIS FUNCTION, YOU MAY BREAK THE PROTOCOL.
func (l *Listener) Control(f func(conn net.PacketConn) error) error {
	l.sessionLock.Lock()
	defer l.sessionLock.Unlock()

	return f(l.conn)
}

// closeSession notify the listener that a session has closed
func (l *Listener) closeSession(remote net.Addr, conv ...uint32) (ret bool) {
	l.sessionLock.Lock()
	defer l.sessionLock.Unlock()

	var id uint32
	if len(conv) > 0 {
		id = conv[0]
	}
	key := l.conversationKey(remote, id)
	if _, ok := l.sessions[key]; ok {
		l.clearOutgoing(l.sessions[key])
		delete(l.sessions, key)
		return true
	}
	return false
}

// Addr returns the listener's network address, The Addr returned is shared by all invocations of Addr, so do not modify it.
func (l *Listener) Addr() net.Addr {
	return l.conn.LocalAddr()
}

// -----------------------------------------------------------------------
// Public API: Dial, Listen, and connection factory functions
// -----------------------------------------------------------------------

// Listen listens for incoming KCP packets addressed to the local address laddr on the network "udp",
func Listen(laddr string) (net.Listener, error) {
	return ListenWithOptions(laddr, nil, 0, 0)
}

// ListenWithOptions listens for incoming KCP packets addressed to the local address laddr on the network "udp" with packet encryption.
//
// 'block' is the block encryption algorithm to encrypt packets.
//
// 'dataShards', 'parityShards' specify how many parity packets will be generated following the data packets.
//
// Check https://github.com/klauspost/reedsolomon for details
func ListenWithOptions(laddr string, block BlockCrypt, dataShards, parityShards int) (*Listener, error) {
	udpaddr, err := net.ResolveUDPAddr("udp", laddr)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	conn, err := net.ListenUDP("udp", udpaddr)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return serveConn(block, dataShards, parityShards, conn, true)
}

// ServeConn serves KCP protocol for a single packet connection.
func ServeConn(block BlockCrypt, dataShards, parityShards int, conn net.PacketConn) (*Listener, error) {
	return serveConn(block, dataShards, parityShards, conn, false)
}

// serveConn constructs listener state around a supplied packet connection and its explicit
// ownership policy.
func serveConn(block BlockCrypt, dataShards, parityShards int, conn net.PacketConn, ownConn bool) (*Listener, error) {
	return serveConversationConn(block, dataShards, parityShards, conn, ownConn, false, false, nil, nil, false)
}

// serveConversationConn publishes immutable demultiplexing policy before the
// receive goroutine starts. FEC-free packets already carry their conversation ID.
func serveConversationConn(block BlockCrypt, dataShards, parityShards int, conn net.PacketConn, ownConn, multi, dialOnly bool, admission *SessionAdmission, transmit *TransmitPool, compact bool) (*Listener, error) {
	l := new(Listener)
	l.compact = compact
	l.admission = admission
	l.transmit = transmit
	l.conn = conn
	l.ownConn = ownConn
	l.sessions = make(map[conversationKey]*UDPSession)
	l.multiConversation, l.dialOnly = multi, dialOnly
	l.chAccepts = make(chan *UDPSession, acceptBacklog)
	l.die = make(chan struct{})
	l.dataShards = dataShards
	l.parityShards = parityShards
	l.block = block
	l.chSocketReadError = make(chan struct{})
	go l.monitor()
	return l, nil
}

// Dial connects to the remote address "raddr" on the network "udp" without encryption and FEC
func Dial(raddr string) (net.Conn, error) {
	return DialWithOptions(raddr, nil, 0, 0)
}

// DialWithOptions connects to the remote address "raddr" on the network "udp" with packet encryption
//
// 'block' is the block encryption algorithm to encrypt packets.
//
// 'dataShards', 'parityShards' specify how many parity packets will be generated following the data packets.
//
// Check https://github.com/klauspost/reedsolomon for details
func DialWithOptions(raddr string, block BlockCrypt, dataShards, parityShards int) (*UDPSession, error) {
	// network type detection
	udpaddr, err := net.ResolveUDPAddr("udp", raddr)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	network := "udp4"
	if udpaddr.IP.To4() == nil {
		network = "udp"
	}

	conn, err := net.ListenUDP(network, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	var convid uint32
	binary.Read(rand.Reader, binary.LittleEndian, &convid)
	return newUDPSession(convid, dataShards, parityShards, nil, conn, true, udpaddr, block), nil
}

// NewConn4 establishes a session and talks KCP protocol over a packet connection.
func NewConn4(convid uint32, raddr net.Addr, block BlockCrypt, dataShards, parityShards int, ownConn bool, conn net.PacketConn) (*UDPSession, error) {
	return newUDPSession(convid, dataShards, parityShards, nil, conn, ownConn, raddr, block), nil
}

// NewConn3 establishes a session and talks KCP protocol over a packet connection.
func NewConn3(convid uint32, raddr net.Addr, block BlockCrypt, dataShards, parityShards int, conn net.PacketConn) (*UDPSession, error) {
	return newUDPSession(convid, dataShards, parityShards, nil, conn, false, raddr, block), nil
}

// NewConn2 establishes a session and talks KCP protocol over a packet connection.
func NewConn2(raddr net.Addr, block BlockCrypt, dataShards, parityShards int, conn net.PacketConn) (*UDPSession, error) {
	var convid uint32
	binary.Read(rand.Reader, binary.LittleEndian, &convid)
	return NewConn3(convid, raddr, block, dataShards, parityShards, conn)
}

// NewConn establishes a session and talks KCP protocol over a packet connection.
func NewConn(raddr string, block BlockCrypt, dataShards, parityShards int, conn net.PacketConn) (*UDPSession, error) {
	udpaddr, err := net.ResolveUDPAddr("udp", raddr)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return NewConn2(udpaddr, block, dataShards, parityShards, conn)
}
