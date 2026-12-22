package kcp

import (
	"crypto/rand"
	"encoding/binary"
	"math"
	"time"

	"golang.org/x/net/ipv4"
)

// The marker and original size are authenticated because the envelope is added
// before AEAD Seal. A legacy packet can only be mistaken for an envelope after
// successful authentication and an exact marker match.
var paddingEnvelopeMagic = [8]byte{0x53, 0x50, 0x51, 0x50, 0x41, 0x44, 0x01, 0xa7}

const paddingEnvelopeHeader = len(paddingEnvelopeMagic) + 2

type wireOverheadConn interface {
	WireOverhead() int
}

type wireShapingConfig struct {
	rate   uint64
	jitter time.Duration
}

// SetWireShaping shapes every final datagram, including ACKs, retransmissions,
// duplicates and FEC parity. Bytes are charged after padding and encryption,
// plus WireOverhead() when implemented by the underlying PacketConn. Zero rate
// and zero jitter preserve the original batched transmit path. Jitter is an
// independent random duration in [0,maxJitter] for each datagram. Control can
// therefore progress without batch-wide stalls, but low rates still delay
// retransmission and ACK delivery.
func (s *UDPSession) SetWireShaping(rateBytesPerSecond uint64, maxJitter time.Duration) {
	if maxJitter < 0 {
		maxJitter = 0
	}
	s.wireShaping.Store(wireShapingConfig{rate: rateBytesPerSecond, jitter: maxJitter})
}

// SetWireShaping configures the listener template and existing accepted
// sessions. Set it before serving so the first response uses the intended
// schedule. Padding is independently unwrapped on input, including initial
// datagrams, before listener conversation demultiplexing.
func (l *Listener) SetWireShaping(rateBytesPerSecond uint64, maxJitter time.Duration) {
	if maxJitter < 0 {
		maxJitter = 0
	}
	cfg := wireShapingConfig{rate: rateBytesPerSecond, jitter: maxJitter}
	l.wireShaping.Store(cfg)
	l.sessionLock.RLock()
	defer l.sessionLock.RUnlock()
	for _, s := range l.sessions {
		s.wireShaping.Store(cfg)
	}
}

func (s *UDPSession) transmit(txqueue []ipv4.Message) {
	if cfg, ok := s.wireShaping.Load().(wireShapingConfig); ok && (cfg.rate > 0 || cfg.jitter > 0) {
		s.txWireShaped(txqueue, cfg)
		return
	}
	s.tx(txqueue)
}

func (s *UDPSession) txWireShaped(txqueue []ipv4.Message, cfg wireShapingConfig) {
	overhead := 0
	if conn, ok := s.conn.(wireOverheadConn); ok {
		overhead = max(0, conn.WireOverhead())
	}
	next := time.Now()
	var timer *time.Timer
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for i := range txqueue {
		select {
		case <-s.die:
			return
		default:
		}
		charge := uint64(len(txqueue[i].Buffers[0])) + uint64(overhead)
		var delay time.Duration
		if cfg.rate > 0 {
			// Bound multiplication and round up without overflowing at high rates.
			nanos := min(charge, uint64(math.MaxInt64)/uint64(time.Second)) * uint64(time.Second)
			delay = time.Duration(nanos / cfg.rate)
			if nanos%cfg.rate != 0 {
				delay++
			}
		}
		if cfg.jitter > 0 {
			var random [8]byte
			if _, err := rand.Read(random[:]); err == nil {
				jitter := time.Duration(binary.LittleEndian.Uint64(random[:]) % uint64(cfg.jitter))
				delay += min(jitter, time.Duration(math.MaxInt64)-delay)
			}
		}
		next = next.Add(delay)
		if wait := time.Until(next); wait > 0 {
			if timer == nil {
				timer = time.NewTimer(wait)
			} else {
				timer.Reset(wait)
			}
			select {
			case <-timer.C:
			case <-s.die:
				return
			}
		}
		s.tx(txqueue[i : i+1])
	}
}

func padWirePacket(packet []byte, nonceSize, tagSize, bucket int) []byte {
	original := len(packet) - nonceSize
	padded := (original + paddingEnvelopeHeader + bucket - 1) / bucket * bucket
	// A parity group can span an MTU reduction and still include older,
	// larger shards. Send those parity packets without the optional envelope.
	if nonceSize+padded+tagSize > cap(packet) {
		return packet
	}
	packet = packet[:nonceSize+len(padPlaintext(packet[nonceSize:nonceSize+original], bucket))]
	return packet
}

func padPlaintext(plaintext []byte, bucket int) []byte {
	if bucket == 0 {
		return plaintext
	}
	original := len(plaintext)
	padded := (original + paddingEnvelopeHeader + bucket - 1) / bucket * bucket
	plaintext = plaintext[:padded]
	copy(plaintext[paddingEnvelopeHeader:], plaintext[:original])
	copy(plaintext, paddingEnvelopeMagic[:])
	binary.BigEndian.PutUint16(plaintext[8:paddingEnvelopeHeader], uint16(original))
	_, _ = rand.Read(plaintext[paddingEnvelopeHeader+original:])
	return plaintext
}

func unpadPlaintext(plaintext []byte) ([]byte, bool) {
	if len(plaintext) < paddingEnvelopeHeader || string(plaintext[:8]) != string(paddingEnvelopeMagic[:]) {
		return plaintext, true
	}
	original := int(binary.BigEndian.Uint16(plaintext[8:paddingEnvelopeHeader]))
	if original == 0 || original > len(plaintext)-paddingEnvelopeHeader {
		return nil, false
	}
	return plaintext[paddingEnvelopeHeader : paddingEnvelopeHeader+original], true
}

// SetPaddingBucket selects the final AEAD plaintext size quantum. Bucket zero
// preserves the legacy wire layout exactly. Positive buckets require AEAD and
// reserve worst-case envelope/padding space in the session MTU. Both endpoints
// must enable the feature before their first packet; receivers recognize and
// strictly strip the authenticated envelope regardless of their send setting.
func (s *UDPSession) SetPaddingBucket(bucket int) error {
	if bucket < 0 || bucket > mtuLimit || bucket > 65535-paddingEnvelopeHeader {
		return errInvalidOperation
	}
	if bucket > 0 {
		if _, ok := s.block.(*aeadCrypt); !ok {
			return errInvalidOperation
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if int(s.paddingBucket.Load()) == bucket {
		return nil
	}
	if !s.setMTULocked(s.configuredMTU, bucket) {
		return errInvalidOperation
	}
	s.paddingBucket.Store(int32(bucket))
	return nil
}

// SetPaddingBucket configures the listener template and existing accepted
// sessions. Configure it on the listener before serving; new sessions inherit
// it during construction, before their initial MTU and first response.
func (l *Listener) SetPaddingBucket(bucket int) error {
	if bucket < 0 || bucket > mtuLimit || bucket > 65535-paddingEnvelopeHeader {
		return errInvalidOperation
	}
	if bucket > 0 {
		aead, ok := l.block.(*aeadCrypt)
		if !ok {
			return errInvalidOperation
		}
		header := aead.NonceSize() + aead.Overhead() + bucket - 1 + paddingEnvelopeHeader
		if l.dataShards > 0 && l.parityShards > 0 {
			header += fecHeaderSizePlus2
		}
		if mtuLimit-header <= IKCP_OVERHEAD {
			return errInvalidOperation
		}
	}
	l.sessionLock.Lock()
	defer l.sessionLock.Unlock()
	type previousPadding struct {
		s      *UDPSession
		bucket int
	}
	changed := make([]previousPadding, 0, len(l.sessions))
	for _, s := range l.sessions {
		previous := int(s.paddingBucket.Load())
		if err := s.SetPaddingBucket(bucket); err != nil {
			for i := len(changed) - 1; i >= 0; i-- {
				_ = changed[i].s.SetPaddingBucket(changed[i].bucket)
			}
			return err
		}
		changed = append(changed, previousPadding{s: s, bucket: previous})
	}
	l.paddingBucket.Store(int32(bucket))
	return nil
}

func (s *UDPSession) setMTULocked(mtu int, bucket int) bool {
	mtu -= s.headerSize
	if aead, ok := s.block.(*aeadCrypt); ok {
		mtu -= aead.Overhead()
	}
	if bucket > 0 {
		mtu -= bucket - 1 + paddingEnvelopeHeader
	}
	ret := s.kcp.SetMtu(mtu)
	if ret == 0 {
		s.updateWriteBudgetLocked()
	}
	return ret == 0
}
