package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

const checkHeader = "HTTP/1.1 200 OK\r\nContent-Length: 16\r\n\r\n"

// checkHeld binds each expected response to one connection's index. A
// stale response or a response delivered to a different stream fails.
func checkHeld(c net.Conn, index int, end time.Time) error {
	token := fmt.Sprintf("%016x", index)
	if err := c.SetDeadline(end); err != nil {
		return err
	}
	defer c.SetDeadline(time.Time{})
	if _, err := io.WriteString(c, "GET /check/"+token+" HTTP/1.1\r\nHost: bench\r\n\r\n"); err != nil {
		return err
	}
	var response [len(checkHeader) + 16]byte
	if _, err := io.ReadFull(c, response[:]); err != nil {
		return err
	}
	if string(response[:]) != checkHeader+token {
		return fmt.Errorf("wrong response for held socket %d", index)
	}
	if !time.Now().Before(end) {
		return context.DeadlineExceeded
	}
	return nil
}

// sweepHeld distributes the checks across the middle of the hold. Only one
// worker uses each connection. All workers join before final verification.
func sweepHeld(ctx context.Context, conns []net.Conn, workers int, end time.Time, duration time.Duration) int {
	var next, verified atomic.Int64
	var wg sync.WaitGroup
	start := end.Add(2*time.Second - duration + duration/10)
	span := duration * 3 / 4
	for range min(workers, len(conns)) {
		wg.Go(func() {
			timer := time.NewTimer(time.Hour)
			defer timer.Stop()
			for {
				i := int(next.Add(1) - 1)
				if i >= len(conns) || ctx.Err() != nil || !time.Now().Before(end) {
					return
				}
				due := start.Add(time.Duration(i) * (span / time.Duration(len(conns))))
				if wait := time.Until(due); wait > 0 {
					timer.Reset(wait)
					select {
					case <-timer.C:
					case <-ctx.Done():
						return
					}
				}
				if checkHeld(conns[i], i, end) == nil {
					verified.Add(1)
				}
			}
		})
	}
	wg.Wait()
	return int(verified.Load())
}
