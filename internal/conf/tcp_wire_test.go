package conf

import "testing"

func TestWireConfigValidationAndDefaults(t *testing.T) {
	cfg := TCP{}
	cfg.setDefaults()
	if cfg.Profile != "linux" || cfg.Handshake || cfg.TOSValue != 0 || cfg.TTLValue != 64 || cfg.InitialWindowVal != 64240 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if errs := cfg.validate(); len(errs) != 0 {
		t.Fatalf("default validation failed: %v", errs)
	}
	legacy := TCP{Profile: "legacy"}
	legacy.setDefaults()
	if errs := legacy.validate(); len(errs) != 0 || legacy.TOSValue != 184 || legacy.InitialWindowVal != 65535 {
		t.Fatalf("legacy defaults failed: %+v %v", legacy, errs)
	}
	bad := TCP{Profile: "bogus", Padding: -1, JitterMS: 1001, Framing: "x", HandshakeTimeout: "1ms"}
	bad.setDefaults()
	if errs := bad.validate(); len(errs) == 0 {
		t.Fatal("invalid wire config accepted")
	}
}
