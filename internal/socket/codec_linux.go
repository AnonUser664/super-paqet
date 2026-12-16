//go:build linux

// File codec_linux.go: encodes/checksums and bounds-checks Ethernet/IP/TCP frames without
// imposing outer TCP stream semantics unless the optional handshake profile is enabled.

package socket

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"

	"paqet/internal/conf"
)

// sum16 adds network-order words for the Internet checksum, including an odd
// trailing byte. A 32-bit word is equivalent to its two 16-bit halves modulo
// 65535; the wide accumulator avoids overflow before end-around carry folding.
// Protocol-sized payloads cannot overflow this 64-bit accumulator.
func sum16(b []byte) uint32 {
	var sum uint64
	for len(b) >= 32 {
		sum += uint64(binary.BigEndian.Uint32(b)) +
			uint64(binary.BigEndian.Uint32(b[4:])) +
			uint64(binary.BigEndian.Uint32(b[8:])) +
			uint64(binary.BigEndian.Uint32(b[12:])) +
			uint64(binary.BigEndian.Uint32(b[16:])) +
			uint64(binary.BigEndian.Uint32(b[20:])) +
			uint64(binary.BigEndian.Uint32(b[24:])) +
			uint64(binary.BigEndian.Uint32(b[28:]))
		b = b[32:]
	}
	for len(b) >= 4 {
		sum += uint64(binary.BigEndian.Uint32(b))
		b = b[4:]
	}
	if len(b) >= 2 {
		sum += uint64(binary.BigEndian.Uint16(b))
		b = b[2:]
	}
	if len(b) == 1 {
		sum += uint64(b[0]) << 8
	}
	sum = (sum >> 32) + (sum & 0xffffffff)
	sum = (sum >> 32) + (sum & 0xffffffff)
	return uint32((sum >> 16) + (sum & 0xffff))
}

// checksum folds carries and complements the checksum accumulator used by manually encoded
// headers.
func checksum(sum uint32) uint16 {
	for sum>>16 != 0 {
		sum = (sum & 65535) + (sum >> 16)
	}
	return ^uint16(sum)
}

// encodeTCPOptions writes the profile's TCP options into dst and returns their byte length.
func encodeTCPOptions(dst []byte, spec frameSpec) int {
	n := 0
	if spec.synOptions {
		// MSS (4)
		if n+4 > len(dst) {
			return n
		}
		dst[n], dst[n+1], dst[n+2], dst[n+3] = 2, 4, byte(spec.mss>>8), byte(spec.mss)
		n += 4
		if spec.synSACK {
			if n+2 > len(dst) {
				return n
			}
			dst[n], dst[n+1] = 4, 2
			n += 2
		}
		if spec.includeTS {
			if n+10 > len(dst) {
				return n
			}
			dst[n] = 8
			dst[n+1] = 10
			binary.BigEndian.PutUint32(dst[n+2:n+6], spec.tsVal)
			binary.BigEndian.PutUint32(dst[n+6:n+10], spec.tsEcr)
			n += 10
		}
		if n+1 > len(dst) {
			return n
		}
		dst[n] = 1 // NOP
		n++
		if n+3 > len(dst) {
			return n
		}
		dst[n], dst[n+1], dst[n+2] = 3, 3, spec.windowScale
		n += 3
		for n%4 != 0 && n < len(dst) {
			dst[n] = 1
			n++
		}
		return n
	}
	if spec.includeTS {
		if n+12 > len(dst) {
			return n
		}
		dst[n], dst[n+1] = 1, 1
		dst[n+2] = 8
		dst[n+3] = 10
		binary.BigEndian.PutUint32(dst[n+4:n+8], spec.tsVal)
		binary.BigEndian.PutUint32(dst[n+8:n+12], spec.tsEcr)
		n += 12
	}
	return n
}

// encodeHeader preserves the legacy helper signature; raw batches use
// encodeHeaderWithPayload so wrapped payloads are emitted consistently.
func (h *SendHandle) encodeHeader(dst []byte, payload []byte, addr *net.UDPAddr, srcMAC net.HardwareAddr, e *encoder) (int, error) {
	n, _, err := h.encodeHeaderWithPayload(dst, payload, addr, srcMAC, nil)
	return n, err
}

// encodeHeaderWithPayload plans stateful/wrapped output and serializes one frame header.
func (h *SendHandle) encodeHeaderWithPayload(dst []byte, payload []byte, addr *net.UDPAddr, srcMAC net.HardwareAddr, scratch *[]byte) (int, []byte, error) {
	spec, out, err := h.prepareOutboundCore(addr, h.getClientTCPF(addr.IP, uint16(addr.Port)), payload, scratch)
	if err != nil {
		return 0, nil, err
	}
	n, err := encodeSpecHeader(h, dst, out, h.wireDestination(addr), srcMAC, spec)
	if err != nil {
		return 0, nil, err
	}
	return n, out, nil
}

// encodeControlHeader serializes a handshake/teardown frame from an already resolved spec.
func (h *SendHandle) encodeControlHeader(dst []byte, payload []byte, addr *net.UDPAddr, srcMAC net.HardwareAddr, spec frameSpec) (int, error) {
	return encodeSpecHeader(h, dst, payload, addr, srcMAC, spec)
}

// encodeSpecHeader is the shared manual frame serializer for a resolved spec.
func encodeSpecHeader(h *SendHandle, dst []byte, payload []byte, addr *net.UDPAddr, srcMAC net.HardwareAddr, spec frameSpec) (int, error) {
	if len(srcMAC) != 6 {
		return 0, fmt.Errorf("raw transport requires an Ethernet interface")
	}
	ip4 := addr.IP.To4()
	iplen := 40
	router := h.srcIPv6RHWA
	src := h.srcIPv6.To16()
	remote := addr.IP.To16()
	if ip4 != nil {
		iplen = 20
		router = h.srcIPv4RHWA
		src = h.srcIPv4.To4()
		remote = ip4
	}
	if src == nil || len(router) != 6 || remote == nil {
		return 0, fmt.Errorf("destination address family has no configured source or next-hop")
	}
	var optBuf [40]byte
	optsLen := encodeTCPOptions(optBuf[:], spec)
	tcplen := 20 + optsLen
	length := 14 + iplen + tcplen
	if len(dst) < length || len(payload)+iplen+tcplen > 65535 {
		return 0, fmt.Errorf("packet exceeds supported MTU")
	}
	clear(dst[:length])
	copy(dst[:6], router)
	copy(dst[6:12], srcMAC)
	ip := dst[14 : 14+iplen]
	var pseudo uint32
	if ip4 != nil {
		binary.BigEndian.PutUint16(dst[12:14], 0x0800)
		ip[0] = 0x45
		ip[1] = spec.tos
		binary.BigEndian.PutUint16(ip[2:4], uint16(iplen+tcplen+len(payload)))
		binary.BigEndian.PutUint16(ip[4:6], spec.ipID)
		if spec.df {
			ip[6] = 0x40
		}
		ip[8] = spec.ttl
		ip[9] = 6
		copy(ip[12:16], src)
		copy(ip[16:20], remote)
		binary.BigEndian.PutUint16(ip[10:12], checksum(sum16(ip)))
		pseudo = sum16(ip[12:20]) + 6 + uint32(tcplen+len(payload))
	} else {
		binary.BigEndian.PutUint16(dst[12:14], 0x86dd)
		ip[0] = 0x60 | ((spec.tos >> 4) & 0x0f)
		ip[1] = (spec.tos << 4) | byte((spec.flowLabel>>16)&0x0f)
		ip[2] = byte(spec.flowLabel >> 8)
		ip[3] = byte(spec.flowLabel)
		binary.BigEndian.PutUint16(ip[4:6], uint16(tcplen+len(payload)))
		ip[6] = 6
		ip[7] = spec.ttl
		copy(ip[8:24], src)
		copy(ip[24:40], remote)
		pseudo = sum16(ip[8:40]) + 6 + uint32(tcplen+len(payload))
	}
	tcp := dst[14+iplen : length]
	binary.BigEndian.PutUint16(tcp[:2], uint16(h.srcPort))
	binary.BigEndian.PutUint16(tcp[2:4], uint16(addr.Port))
	binary.BigEndian.PutUint32(tcp[4:8], spec.seq)
	binary.BigEndian.PutUint32(tcp[8:12], spec.ack)
	tcp[12] = byte(tcplen/4) << 4
	f := spec.flags
	if f.NS {
		tcp[12] |= 1
	}
	var flags byte
	if f.FIN {
		flags |= 1 << 0
	}
	if f.SYN {
		flags |= 1 << 1
	}
	if f.RST {
		flags |= 1 << 2
	}
	if f.PSH {
		flags |= 1 << 3
	}
	if f.ACK {
		flags |= 1 << 4
	}
	if f.URG {
		flags |= 1 << 5
	}
	if f.ECE {
		flags |= 1 << 6
	}
	if f.CWR {
		flags |= 1 << 7
	}
	tcp[13] |= flags
	binary.BigEndian.PutUint16(tcp[14:16], spec.window)
	if optsLen > 0 {
		copy(tcp[20:], optBuf[:optsLen])
	}
	binary.BigEndian.PutUint16(tcp[16:18], checksum(pseudo+sum16(tcp)+sum16(payload)))
	return length, nil
}

// decodeFrameMeta accepts unfragmented Ethernet IPv4/IPv6 TCP datagrams only and exposes
// header fields needed by the optional outer TCP state machine.
func decodeFrameMeta(frame []byte, port uint16) (tcpMeta, bool) {
	var m tcpMeta
	if len(frame) < 14 {
		return m, false
	}
	typ := binary.BigEndian.Uint16(frame[12:14])
	offset := 14
	for tags := 0; typ == 0x8100 || typ == 0x88a8; tags++ {
		if tags >= 2 || len(frame) < offset+4 {
			return m, false
		}
		typ = binary.BigEndian.Uint16(frame[offset+2 : offset+4])
		offset += 4
	}
	var tcp []byte
	switch typ {
	case 0x0800:
		ip := frame[offset:]
		if len(ip) < 20 || ip[0]>>4 != 4 || ip[9] != 6 {
			return m, false
		}
		header := int(ip[0]&15) * 4
		total := int(binary.BigEndian.Uint16(ip[2:4]))
		if header < 20 || total > len(ip) || total < header+20 || binary.BigEndian.Uint16(ip[6:8])&0x3fff != 0 {
			return m, false
		}
		m.src = netip.AddrFrom4([4]byte(ip[12:16]))
		tcp = ip[header:total]
	case 0x86dd:
		ip := frame[offset:]
		if len(ip) < 60 || ip[0]>>4 != 6 || ip[6] != 6 {
			return m, false
		}
		total := 40 + int(binary.BigEndian.Uint16(ip[4:6]))
		if total > len(ip) || total < 60 {
			return m, false
		}
		m.src = netip.AddrFrom16([16]byte(ip[8:24]))
		tcp = ip[40:total]
	default:
		return m, false
	}
	header := int(tcp[12]>>4) * 4
	if header < 20 || header > len(tcp) || binary.BigEndian.Uint16(tcp[2:4]) != port {
		return m, false
	}
	m.srcPort = binary.BigEndian.Uint16(tcp[:2])
	m.dstPort = binary.BigEndian.Uint16(tcp[2:4])
	m.seq = binary.BigEndian.Uint32(tcp[4:8])
	m.ack = binary.BigEndian.Uint32(tcp[8:12])
	m.window = binary.BigEndian.Uint16(tcp[14:16])
	fl := tcp[13]
	m.flags = conf.TCPF{
		FIN: fl&(1<<0) != 0, SYN: fl&(1<<1) != 0, RST: fl&(1<<2) != 0, PSH: fl&(1<<3) != 0,
		ACK: fl&(1<<4) != 0, URG: fl&(1<<5) != 0, ECE: fl&(1<<6) != 0, CWR: fl&(1<<7) != 0,
		NS: tcp[12]&1 != 0,
	}
	// Parse the TCP timestamp option when present.
	for i := 20; i < header; {
		kind := tcp[i]
		switch kind {
		case 0:
			i = header
		case 1:
			i++
		default:
			if i+1 >= header {
				i = header
				continue
			}
			l := int(tcp[i+1])
			if l < 2 || i+l > header {
				i = header
				continue
			}
			if kind == 8 && l == 10 {
				m.hasTS = true
				m.tsVal = binary.BigEndian.Uint32(tcp[i+2 : i+6])
				m.tsEcr = binary.BigEndian.Uint32(tcp[i+6 : i+10])
			}
			i += l
		}
	}
	m.payload = tcp[header:]
	return m, true
}

// decodeFrame keeps the legacy decoder signature for existing packet tests and fuzzers.
func decodeFrame(frame []byte, port uint16) ([]byte, netip.AddrPort, bool) {
	m, ok := decodeFrameMeta(frame, port)
	if !ok {
		return nil, netip.AddrPort{}, false
	}
	return m.payload, netip.AddrPortFrom(m.src, m.srcPort), true
}
