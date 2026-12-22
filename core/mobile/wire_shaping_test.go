package mobile

import (
	"testing"
	"time"
)

func TestDecodeWireShapingConfig(t *testing.T) {
	cfg, err := decodeConfig(`{"server":"127.0.0.1:29999","key":"test","padding_bucket":256,"wire_rate_bps":1000000,"wire_jitter_ms":2}`)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PaddingBucket != 256 || cfg.WireRateBps != 1000000 || cfg.WireJitter != 2*time.Millisecond {
		t.Fatalf("wire shaping did not survive JSON decoding: %+v", cfg)
	}
	if err := Validate(`{"server":"127.0.0.1:29999","key":"test","wire_jitter_ms":1001}`); err == nil {
		t.Fatal("accepted excessive wire jitter")
	}
}
