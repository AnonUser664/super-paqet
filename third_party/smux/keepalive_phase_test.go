package smux

import (
	"math"
	"testing"
	"time"
)

func TestInitialKeepaliveDelayBounds(t *testing.T) {
	for _, interval := range []time.Duration{
		time.Nanosecond,
		time.Second,
		time.Duration(math.MaxInt64),
	} {
		for range 100 {
			delay := initialKeepaliveDelay(interval)
			if delay < 0 || delay >= interval {
				t.Fatalf("initial delay %v outside [0, %v)", delay, interval)
			}
		}
	}
}
