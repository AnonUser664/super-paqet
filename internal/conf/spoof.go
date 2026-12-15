// File spoof.go: parses optional source-IP spoofing pools for a network address family.

package conf

import (
	"fmt"
	"net"
	"strings"
)

// Spoof configures optional source-IP spoofing for one address family. The application
// configures local sysctl/interface state when a spoofed source is selected.
type Spoof struct {
	// Enabled activates source-IP spoofing for this address family.
	Enabled bool `yaml:"enabled"`
	// Addresses is an optional pool of source IPs (or a single chosen source). If
	// empty, the configured address family addr is treated as the spoofed source.
	Addresses []string `yaml:"addresses"`
	// Mode selects how a peer carrier chooses from Addresses: static, round_robin or random.
	Mode string `yaml:"mode"`
	// Assign controls automatic interface address assignment while spoofing is active.
	Assign *bool `yaml:"assign"`
	// ReplyAddr is the real local address peers should use when replying to this endpoint
	// (useful when the outgoing source is spoofed). Defaults to the configured family addr.
	ReplyAddr string `yaml:"reply_addr"`
	// PeerReplies maps a peer's spoofed source IP to the real reply IP this endpoint should
	// use when sending back to that source. Useful before in-band PADDR negotiation (for
	// example with outer handshake enabled).
	PeerReplies map[string]string `yaml:"peer_replies"`

	// Prepared fields consumed by the runtime.
	ModeValue      string      `yaml:"-"`
	AssignValue    bool        `yaml:"-"`
	IPs            []net.IP    `yaml:"-"`
	SourceIP       net.IP      `yaml:"-"`
	ReplyIP        net.IP      `yaml:"-"`
	PeerReplyPairs []PeerReply `yaml:"-"`
}

// PeerReply is one validated configured source-IP -> reply-IP mapping.
type PeerReply struct {
	Source net.IP
	Reply  net.IP
}

// SendIP returns the outgoing source IP for an address family: the selected spoof source when
// present, otherwise the configured local address.
func (a *Addr) SendIP() net.IP {
	if a == nil || a.Addr == nil {
		return nil
	}
	if len(a.Spoof.SourceIP) > 0 {
		return a.Spoof.SourceIP
	}
	return a.Addr.IP
}

// prepare validates and resolves the spoof settings against the configured family address.
func (s *Spoof) prepare(configured net.IP, wantV4 bool) []error {
	var errs []error
	s.IPs = nil
	s.ReplyIP = nil
	s.PeerReplyPairs = nil
	if s.Mode == "" {
		if len(s.Addresses) > 1 {
			s.Mode = "random"
		} else {
			s.Mode = "static"
		}
	}
	mode := strings.ToLower(s.Mode)
	switch mode {
	case "static", "round_robin", "random":
		s.Mode = mode
		s.ModeValue = mode
	default:
		errs = append(errs, fmt.Errorf("spoof.mode must be static, round_robin or random"))
	}
	if s.Assign == nil {
		s.AssignValue = true
	} else {
		s.AssignValue = *s.Assign
	}
	if len(s.Addresses) > 1024 {
		errs = append(errs, fmt.Errorf("spoof.addresses exceeds max 1024"))
	}
	if !s.Enabled && len(s.Addresses) == 0 && s.ReplyAddr == "" && len(s.PeerReplies) == 0 {
		return errs
	}
	if configured == nil {
		if s.Enabled {
			errs = append(errs, fmt.Errorf("spoof requires a configured family address"))
		}
		return errs
	}
	if (configured.To4() != nil) != wantV4 {
		errs = append(errs, fmt.Errorf("spoof address family mismatch"))
		return errs
	}
	// Resolve reply address (defaults to the configured local address).
	if strings.TrimSpace(s.ReplyAddr) != "" {
		ip := net.ParseIP(strings.TrimSpace(s.ReplyAddr))
		if ip == nil || (ip.To4() != nil) != wantV4 {
			errs = append(errs, fmt.Errorf("invalid spoof.reply_addr %q", s.ReplyAddr))
		} else if wantV4 {
			s.ReplyIP = append(net.IP(nil), ip.To4()...)
		} else {
			s.ReplyIP = append(net.IP(nil), ip.To16()...)
		}
	} else if wantV4 {
		s.ReplyIP = append(net.IP(nil), configured.To4()...)
	} else {
		s.ReplyIP = append(net.IP(nil), configured.To16()...)
	}
	for srcText, dstText := range s.PeerReplies {
		src := net.ParseIP(strings.TrimSpace(srcText))
		dst := net.ParseIP(strings.TrimSpace(dstText))
		if src == nil || dst == nil {
			errs = append(errs, fmt.Errorf("invalid spoof.peer_replies mapping %q -> %q", srcText, dstText))
			continue
		}
		if (src.To4() != nil) != wantV4 || (dst.To4() != nil) != wantV4 {
			errs = append(errs, fmt.Errorf("spoof.peer_replies address family mismatch %q -> %q", srcText, dstText))
			continue
		}
		if wantV4 {
			src, dst = src.To4(), dst.To4()
		} else {
			src, dst = src.To16(), dst.To16()
		}
		s.PeerReplyPairs = append(s.PeerReplyPairs, PeerReply{
			Source: append(net.IP(nil), src...),
			Reply:  append(net.IP(nil), dst...),
		})
	}
	if len(s.Addresses) == 0 {
		if configured == nil {
			errs = append(errs, fmt.Errorf("spoof requires a configured family address"))
			return errs
		}
		s.IPs = []net.IP{append(net.IP(nil), configured...)}
		return errs
	}
	seen := make(map[string]bool, len(s.Addresses))
	for _, text := range s.Addresses {
		ip := net.ParseIP(strings.TrimSpace(text))
		if ip == nil {
			errs = append(errs, fmt.Errorf("invalid spoof address %q", text))
			continue
		}
		isV4 := ip.To4() != nil
		if isV4 != wantV4 {
			errs = append(errs, fmt.Errorf("spoof address %q does not match address family", text))
			continue
		}
		if isV4 {
			ip = ip.To4()
		} else {
			ip = ip.To16()
		}
		key := ip.String()
		if seen[key] {
			continue
		}
		seen[key] = true
		s.IPs = append(s.IPs, append(net.IP(nil), ip...))
	}
	return errs
}
