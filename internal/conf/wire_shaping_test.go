package conf

import "testing"

func TestWireShapingValidation(t *testing.T) {
	valid := KCP{Block_: "aes-128-gcm", Key: "test", MTU: 1350, PaddingBucket: 256, WireRateBps: 1000000, WireJitterMS: 2}
	if err := PrepareKCP(&valid, "client"); err != nil {
		t.Fatalf("valid wire shaping rejected: %v", err)
	}
	for _, cfg := range []KCP{
		{Block_: "null", MTU: 1350, PaddingBucket: 256},
		{Block_: "none", MTU: 1350, PaddingBucket: 256},
		{Block_: "aes-128-gcm", Key: "test", MTU: 1350, PaddingBucket: 63},
		{Block_: "aes-128-gcm", Key: "test", MTU: 1350, WireJitterMS: 1001},
	} {
		if err := PrepareKCP(&cfg, "client"); err == nil {
			t.Fatalf("invalid wire shaping accepted: %+v", cfg)
		}
	}
}

func TestZeroWireShapingPreservesDefaults(t *testing.T) {
	cfg := KCP{Block_: "aes-128-gcm", Key: "test", MTU: 1350}
	if err := PrepareKCP(&cfg, "client"); err != nil {
		t.Fatal(err)
	}
	if cfg.PaddingBucket != 0 || cfg.WireRateBps != 0 || cfg.WireJitterMS != 0 {
		t.Fatalf("zero-cost defaults changed: %+v", cfg)
	}
}
