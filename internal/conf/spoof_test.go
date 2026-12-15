package conf

import (
	"net"
	"testing"
)

func TestSpoofPreparationAndValidation(t *testing.T) {
	base := net.ParseIP("198.51.100.10").To4()
	s := Spoof{Enabled: true, Addresses: []string{"203.0.113.5", "203.0.113.6"}}
	if errs := s.prepare(base, true); len(errs) != 0 {
		t.Fatalf("valid spoof rejected: %v", errs)
	}
	if s.Mode != "random" || !s.AssignValue || len(s.IPs) != 2 {
		t.Fatalf("unexpected prepared spoof: %+v", s)
	}

	fallback := Spoof{Enabled: true}
	if errs := fallback.prepare(base, true); len(errs) != 0 {
		t.Fatalf("fallback spoof rejected: %v", errs)
	}
	if len(fallback.IPs) != 1 || !fallback.IPs[0].Equal(base) || fallback.Mode != "static" {
		t.Fatalf("configured address fallback failed: %+v", fallback)
	}

	bad := Spoof{Enabled: true, Addresses: []string{"not-an-ip", "2001:db8::1"}}
	if errs := bad.prepare(base, true); len(errs) != 2 {
		t.Fatalf("expected invalid and family-mismatch errors, got %v", errs)
	}
	disabled := Spoof{}
	if errs := disabled.prepare(base, true); len(errs) != 0 || !disabled.AssignValue {
		t.Fatalf("disabled spoof defaults failed: %+v %v", disabled, errs)
	}
	replies := Spoof{Enabled: true, ReplyAddr: "192.0.2.44", PeerReplies: map[string]string{"203.0.113.9": "192.0.2.9"}}
	if errs := replies.prepare(base, true); len(errs) != 0 {
		t.Fatalf("reply spoof rejected: %v", errs)
	}
	if !replies.ReplyIP.Equal(net.ParseIP("192.0.2.44")) || len(replies.PeerReplyPairs) != 1 ||
		!replies.PeerReplyPairs[0].Source.Equal(net.ParseIP("203.0.113.9")) ||
		!replies.PeerReplyPairs[0].Reply.Equal(net.ParseIP("192.0.2.9")) {
		t.Fatalf("reply addresses not prepared: %+v", replies)
	}
	defaultReply := Spoof{Enabled: true}
	if errs := defaultReply.prepare(base, true); len(errs) != 0 || !defaultReply.ReplyIP.Equal(base) {
		t.Fatalf("default reply address failed: %+v %v", defaultReply, errs)
	}
}
