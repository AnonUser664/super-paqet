// File alias.go: translates logical KCP endpoint addresses to/from asymmetric spoofed wire
// addresses without changing KCP session identity.

package socket

import (
	"net"
	"net/netip"
	"sync"

	"paqet/internal/conf"
)

// aliases holds incoming source translation and outbound reply destination overrides.
type aliases struct {
	mu        sync.RWMutex
	peerAddr  netip.AddrPort
	peerSet   bool
	replies   map[netip.AddrPort][]net.IP
	replyByIP map[netip.Addr]net.IP
}

func normalizeNetIP(ip net.IP) netip.Addr {
	a, ok := netip.AddrFromSlice(ip)
	if !ok {
		return netip.Addr{}
	}
	return a.Unmap()
}

// setPeerAddress makes this (client) socket accept any incoming source as the configured
// logical remote, allowing the server to spoof its source IP transparently.
func (h *SendHandle) setPeerAddress(addr net.Addr) {
	a, ok := addr.(*net.UDPAddr)
	if !ok {
		return
	}
	key := peerAddress(a.IP, uint16(a.Port))
	h.aliases.mu.Lock()
	h.aliases.peerAddr = key
	h.aliases.peerSet = true
	h.aliases.mu.Unlock()
}

func (h *SendHandle) translateIncoming(src netip.AddrPort) netip.AddrPort {
	h.aliases.mu.RLock()
	defer h.aliases.mu.RUnlock()
	if h.aliases.peerSet {
		return h.aliases.peerAddr
	}
	return src
}

// setReply records real reply IPs for one logical remote tuple learned from PADDR or config.
func (h *SendHandle) setReply(addr net.Addr, ips []net.IP) {
	a, ok := addr.(*net.UDPAddr)
	if !ok || len(ips) == 0 {
		return
	}
	key := peerAddress(a.IP, uint16(a.Port))
	copies := make([]net.IP, 0, len(ips))
	for _, ip := range ips {
		if ip != nil {
			copies = append(copies, append(net.IP(nil), ip...))
		}
	}
	if len(copies) == 0 {
		return
	}
	h.aliases.mu.Lock()
	if h.aliases.replies == nil {
		h.aliases.replies = make(map[netip.AddrPort][]net.IP)
	}
	h.aliases.replies[key] = copies
	h.aliases.mu.Unlock()
}

// setReplyByIP records a source-IP-wide reply override (configured peer_replies).
func (h *SendHandle) setReplyByIP(src, reply net.IP) {
	if src == nil || reply == nil {
		return
	}
	sk := normalizeNetIP(src)
	if !sk.IsValid() {
		return
	}
	h.aliases.mu.Lock()
	if h.aliases.replyByIP == nil {
		h.aliases.replyByIP = make(map[netip.Addr]net.IP)
	}
	h.aliases.replyByIP[sk] = append(net.IP(nil), reply...)
	h.aliases.mu.Unlock()
}

func (h *SendHandle) installStaticReplies(cfg *conf.Network) {
	if cfg == nil {
		return
	}
	for _, pair := range cfg.IPv4.Spoof.PeerReplyPairs {
		h.setReplyByIP(pair.Source, pair.Reply)
	}
	for _, pair := range cfg.IPv6.Spoof.PeerReplyPairs {
		h.setReplyByIP(pair.Source, pair.Reply)
	}
}

func (h *SendHandle) resolveReplyIP(logical netip.AddrPort) net.IP {
	h.aliases.mu.RLock()
	defer h.aliases.mu.RUnlock()
	matchFamily := func(ip net.IP) bool {
		if ip == nil {
			return false
		}
		return (ip.To4() != nil) == logical.Addr().Is4()
	}
	if ips := h.aliases.replies[logical]; len(ips) > 0 {
		for _, ip := range ips {
			if matchFamily(ip) {
				return ip
			}
		}
		return ips[0]
	}
	if ip := h.aliases.replyByIP[logical.Addr().Unmap()]; matchFamily(ip) {
		return ip
	}
	return nil
}

// wireDestination translates a logical remote (the source address KCP saw) into the actual
// destination IP for outbound wire frames when asymmetric spoofing supplied a reply override.
func (h *SendHandle) wireDestination(addr *net.UDPAddr) *net.UDPAddr {
	if addr == nil {
		return nil
	}
	key := peerAddress(addr.IP, uint16(addr.Port))
	ip := h.resolveReplyIP(key)
	if ip == nil || ip.Equal(addr.IP) {
		return addr
	}
	cp := *addr
	cp.IP = append(net.IP(nil), ip...)
	return &cp
}
