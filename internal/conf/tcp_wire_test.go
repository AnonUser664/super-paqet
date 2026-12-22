package conf

import "testing"

func TestWireConfigValidationAndDefaults(t *testing.T) {
	cfg := TCP{}
	cfg.setDefaults()
	if cfg.Profile != "linux" || cfg.Handshake || cfg.TOSValue != 0 || cfg.TTLValue != 64 || cfg.InitialWindowVal != 64240 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if len(cfg.LF_) != 1 || cfg.LF_[0] != "SA" || len(cfg.RF_) != 1 || cfg.RF_[0] != "SA" {
		t.Fatalf("unexpected default flag cycles: %v %v", cfg.LF_, cfg.RF_)
	}
	if cfg.Framing != "raw" || cfg.PaddingValue != 0 || cfg.JitterMS != 0 {
		t.Fatalf("unexpected default opaque envelope: framing=%q padding=%d jitter=%d", cfg.Framing, cfg.PaddingValue, cfg.JitterMS)
	}
	if errs := cfg.validate(); len(errs) != 0 {
		t.Fatalf("default validation failed: %v", errs)
	}
	zero := 0
	explicit := TCP{Padding: &zero}
	explicit.setDefaults()
	if explicit.PaddingValue != 0 {
		t.Fatalf("explicit zero padding was overridden: %d", explicit.PaddingValue)
	}
	legacy := TCP{Profile: "legacy"}
	legacy.setDefaults()
	if errs := legacy.validate(); len(errs) != 0 || legacy.TOSValue != 184 || legacy.InitialWindowVal != 65535 {
		t.Fatalf("legacy defaults failed: %+v %v", legacy, errs)
	}
	negative, tooBig := -1, 257
	for _, padding := range []*int{&negative, &tooBig} {
		bad := TCP{Profile: "bogus", Padding: padding, JitterMS: 1001, Framing: "x", HandshakeTimeout: "1ms"}
		bad.setDefaults()
		if errs := bad.validate(); len(errs) == 0 {
			t.Fatal("invalid wire config accepted")
		}
	}
}
