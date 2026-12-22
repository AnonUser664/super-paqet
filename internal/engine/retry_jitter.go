//go:build linux

package engine

import (
	"context"
	"math/rand/v2"
	"time"
)

// fullJitter returns a delay uniformly distributed over [0, limit]. Callers use
// it only on existing retry/recovery paths; healthy operation remains immediate.
func fullJitter(limit time.Duration) time.Duration {
	if limit <= 0 {
		return 0
	}
	return time.Duration(rand.Int64N(int64(limit) + 1))
}

// waitOpeningRetry paces only a retry after a failed opening transport. The
// caller's original opening deadline remains the upper bound for the delay.
func waitOpeningRetry(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		return nil
	}
	pause := fullJitter(min(100*time.Millisecond, time.Until(deadline)))
	if pause <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(pause)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
