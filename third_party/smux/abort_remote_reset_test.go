// File abort_remote_reset_test.go: reproduces failed tunnel openings whose
// remote reset arrives before the caller releases its local stream ownership.
package smux

import (
	"errors"
	"io"
	"testing"
	"time"
)

// TestAbortAfterRemoteResetReleasesStream models a rejected target: the server
// resets its stream, then the client aborts its failed opening. Both events must
// reclaim local mux bookkeeping even though the remote reset already closed die.
func TestAbortAfterRemoteResetReleasesStream(t *testing.T) {
	client, _, c, server := resetPair(t)
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-c.GetDieCh():
	case <-time.After(2 * time.Second):
		t.Fatal("remote reset did not arrive")
	}
	if err := c.Abort(); err != nil && !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if got := client.NumStreams(); got != 0 {
		t.Fatalf("remote-reset opening leaked %d local streams after Abort", got)
	}
}

// TestRepeatedRejectedOpeningsDoNotRetainMuxState checks the long-lived-session
// failure pattern observed in production, including buffered reply ownership.
// An unrelated held stream must remain usable throughout rejection churn.
func TestRepeatedRejectedOpeningsDoNotRetainMuxState(t *testing.T) {
	client, server, held, remoteHeld := resetPair(t)
	for i := 0; i < 512; i++ {
		c, err := client.OpenStream()
		if err != nil {
			t.Fatal(err)
		}
		remote, err := server.AcceptStream()
		if err != nil {
			t.Fatal(err)
		}
		// Write a result before resetting, matching a target-dial rejection. Abort
		// abandons that result and must return its receive-buffer tokens as well.
		if _, err = remote.Write([]byte{1}); err != nil {
			t.Fatal(err)
		}
		if err = remote.Close(); err != nil {
			t.Fatal(err)
		}
		select {
		case <-c.GetDieCh():
		case <-time.After(2 * time.Second):
			t.Fatal("reset deadline")
		}
		c.Abort()
		if got := client.NumStreams(); got != 1 {
			t.Fatalf("iteration %d retained %d streams, want held stream only", i, got)
		}
	}
	capacity, buffered, _ := client.ReceiveBufferStats()
	if buffered != 0 || capacity != client.config.MaxReceiveBuffer {
		t.Fatalf("aborted replies retained receive storage: %d/%d", buffered, capacity)
	}
	if _, err := held.Write([]byte("still-live")); err != nil {
		t.Fatal(err)
	}
	data := make([]byte, len("still-live"))
	if _, err := io.ReadFull(remoteHeld, data); err != nil || string(data) != "still-live" {
		t.Fatalf("healthy sibling: %q %v", data, err)
	}
}
