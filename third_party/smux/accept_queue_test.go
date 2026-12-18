package smux

import (
	"io"
	"net"
	"testing"
	"time"
)

func TestCompactAcceptBurst(t *testing.T) {
	a, b := net.Pipe()
	cfg := DefaultConfig()
	cfg.CompactAcceptQueue = true
	cfg.KeepAliveDisabled = true
	client, err := Client(a, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	server, err := Server(b, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	server.SetDeadline(time.Now().Add(10 * time.Second))
	const streams = 384
	for i := 0; i < streams; i++ {
		if _, err := client.OpenStream(); err != nil {
			t.Fatalf("opening stream %d: %v", i, err)
		}
	}
	for i := 0; i < streams; i++ {
		st, err := server.AcceptStream()
		if err != nil {
			t.Fatalf("accepting stream %d: %v", i, err)
		}
		if want := uint32(3 + 2*i); st.ID() != want {
			t.Fatalf("got stream %d, want %d", st.ID(), want)
		}
	}
	server.compactAccepts.mu.Lock()
	retained := len(server.compactAccepts.slots)
	server.compactAccepts.mu.Unlock()
	if retained != 0 {
		t.Fatalf("drained burst retained %d slots", retained)
	}
	server.SetDeadline(time.Now())
	if _, err := server.AcceptStream(); err != ErrTimeout {
		t.Fatalf("accept on empty expired queue: %v", err)
	}
	server.Close()
	if _, err := server.AcceptStream(); err != io.ErrClosedPipe {
		t.Fatalf("accept on closed session: %v", err)
	}
}

func TestCompactAcceptBacklogResumesInOrder(t *testing.T) {
	q := newAcceptQueue()
	done := make(chan struct{})
	defer close(done)
	queue := make([]stream, defaultAcceptBacklog+1)
	for i := 0; i < defaultAcceptBacklog; i++ {
		q.push(&queue[i], done)
	}
	pushed := make(chan struct{})
	go func() {
		q.push(&queue[defaultAcceptBacklog], done)
		close(pushed)
	}()
	select {
	case <-pushed:
		t.Fatal("producer exceeded backlog limit")
	default:
	}
	if got := q.pop(); got != &queue[0] {
		t.Fatal("queue returned the wrong first stream")
	}
	select {
	case <-pushed:
	case <-time.After(time.Second):
		t.Fatal("producer did not resume")
	}
	for i := 1; i < len(queue); i++ {
		if got := q.pop(); got != &queue[i] {
			t.Fatalf("queue returned the wrong stream at position %d", i)
		}
	}
}
