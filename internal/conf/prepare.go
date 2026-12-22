// File prepare.go: combines defaults and validation at the boundary between public endpoint
// configuration and transport construction.

package conf

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// writeErr joins configuration failures for the caller instead of starting a partly valid
// transport.
func writeErr(errs []error) error {
	if len(errs) == 0 {
		return nil
	}
	messages := make([]string, len(errs))
	for i, err := range errs {
		messages[i] = err.Error()
	}
	return fmt.Errorf("validation failed:\n  - %s", strings.Join(messages, "\n  - "))
}

// PrepareNetwork resolves and validates a network after automatic discovery.
func PrepareNetwork(n *Network, role string) error {
	n.Role = role
	n.setDefaults(role)
	return writeErr(n.validate())
}

// PrepareKCP applies the existing encryption derivation and transport defaults.
func PrepareKCP(k *KCP, role string) error {
	k.setDefaults(role)
	if k.SmuxRecoveryGrace < 0 || k.SmuxRecoveryGrace > 120 {
		return fmt.Errorf("smux_recovery_grace must be 0..120 seconds")
	}
	if k.WriteBatchMS < 1 || k.WriteBatchMS > 1000 || k.ACKDelayMaxMS < 1 || k.ACKDelayMaxMS > 20 {
		return fmt.Errorf("write_batch_ms must be 1..1000 and ack_delay_max_ms must be 1..20")
	}
	if k.SmallWriteFlush < 0 || k.SmallWriteFlush > 65535 {
		return fmt.Errorf("small_write_flush must be 0..65535 bytes")
	}
	if k.PaddingBucket < 0 || k.PaddingBucket > 2048 || k.PaddingBucket > 0 && k.PaddingBucket < 64 {
		return fmt.Errorf("padding_bucket must be zero or 64..2048 bytes")
	}
	if k.WireJitterMS < 0 || k.WireJitterMS > 1000 {
		return fmt.Errorf("wire_jitter_ms must be 0..1000")
	}
	if k.Smuxkalive_ < 1 || int64(k.Smuxkalive_) > math.MaxInt64/int64(time.Second) ||
		k.Smuxktimeout_ < 1 || int64(k.Smuxktimeout_) > math.MaxInt64/int64(time.Second) {
		return fmt.Errorf("keepalive seconds exceed duration bounds")
	}
	if errs := k.validate(); len(errs) > 0 {
		return writeErr(errs)
	}
	if k.PaddingBucket > 0 {
		if _, ok := k.Block.(interface {
			NonceSize() int
			Overhead() int
		}); !ok {
			return fmt.Errorf("padding_bucket requires an authenticated AEAD cipher")
		}
	}
	if k.Smuxkalive <= 0 || k.Smuxktimeout <= k.Smuxkalive {
		return fmt.Errorf("keepalive timeout must exceed a positive interval")
	}
	// Compare before converting milliseconds to a duration to avoid overflow.
	if k.SmuxkaliveJitterMS < 0 || int64(k.SmuxkaliveJitterMS) >= int64(k.Smuxkalive/time.Millisecond) ||
		int64(k.SmuxkaliveJitterMS) >= int64((k.Smuxktimeout-k.Smuxkalive)/time.Millisecond) {
		return fmt.Errorf("smux_keepalive_jitter_ms must be nonnegative and smaller than both the interval and timeout margin")
	}
	if k.Streambuf > k.Smuxbuf {
		return fmt.Errorf("stream buffer cannot exceed session receive budget")
	}
	if k.Smuxbuf > 2147483647 || k.Streambuf > 2147483647 {
		return fmt.Errorf("smux buffer ceilings must fit a signed 32-bit window")
	}
	overhead := 20
	if k.Block == nil {
		overhead = 0
	}
	if aead, ok := k.Block.(interface {
		NonceSize() int
		Overhead() int
	}); ok {
		overhead = aead.NonceSize() + aead.Overhead()
	}
	if k.PaddingBucket > 0 {
		// Authenticated marker/length plus the worst-case next-bucket remainder.
		overhead += 10 + k.PaddingBucket - 1
	}
	if k.Dshard > 0 {
		overhead += 8
	}
	if k.MTU < overhead+50 {
		return fmt.Errorf("KCP MTU is too small for encryption/FEC overhead")
	}
	if (k.Dshard == 0) != (k.Pshard == 0) || k.Dshard < 0 || k.Pshard < 0 ||
		k.Dshard > 255 || k.Pshard > 255 || k.Dshard+k.Pshard > 256 {
		return fmt.Errorf("FEC requires positive data/parity shards with total <=256, or both zero")
	}
	if k.Mode == "manual" && (k.Interval < 10 || k.Interval > 5000 || k.NoDelay < 0 || k.NoDelay > 1 || k.Resend < 0 || k.Resend > 2 || k.NoCongestion < 0 || k.NoCongestion > 1) {
		return fmt.Errorf("invalid manual KCP tuning")
	}
	return nil
}
