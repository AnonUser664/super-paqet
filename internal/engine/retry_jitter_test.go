//go:build linux

package engine

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFullJitterBounds(t *testing.T) {
	for _, limit := range []time.Duration{-time.Second, 0, time.Nanosecond, 100 * time.Millisecond, 5 * time.Second} {
		for i := 0; i < 100; i++ {
			got := fullJitter(limit)
			if limit <= 0 {
				if got != 0 {
					t.Fatalf("fullJitter(%v) = %v", limit, got)
				}
				continue
			}
			if got < 0 || got > limit {
				t.Fatalf("fullJitter(%v) = %v", limit, got)
			}
		}
	}
}

func TestWaitOpeningRetryHonorsExistingDeadline(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	if err := waitOpeningRetry(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expired opening retry returned %v", err)
	}

	ctx, cancel = context.WithCancel(context.Background())
	cancel()
	if err := waitOpeningRetry(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled opening retry returned %v", err)
	}
}
