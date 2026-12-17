package kcp

import (
	"io"
	"testing"
	"time"
)

func TestIdleUpdatesResumeDelayedWriteAndACK(t *testing.T) {
	listener, err := ListenWithOptions("127.0.0.1:0", nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	deadline := time.Now().Add(4 * time.Second)
	listener.SetDeadline(deadline)
	client, err := DialWithOptions(listener.Addr().String(), nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.SetDeadline(deadline)
	client.SetWriteDelay(true)
	client.PauseIdleUpdates()
	if _, err := client.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	server, err := listener.AcceptKCP()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	server.SetDeadline(deadline)
	server.SetWriteDelay(true)
	server.SetACKDelay(10 * time.Millisecond)
	server.PauseIdleUpdates()
	read := func(session *UDPSession, want byte) {
		t.Helper()
		var b [1]byte
		if _, err := io.ReadFull(session, b[:]); err != nil || b[0] != want {
			t.Fatalf("read byte %d, want %d: %v", b[0], want, err)
		}
	}
	waitIdle := func(session *UDPSession) {
		t.Helper()
		for time.Now().Before(deadline) {
			session.mu.Lock()
			idle := session.updateDue.IsZero()
			session.mu.Unlock()
			if idle {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal("transport did not enter idle state after its data was acknowledged")
	}
	read(server, 1)
	waitIdle(client)
	waitIdle(server)
	if _, err := client.Write([]byte{2}); err != nil {
		t.Fatal(err)
	}
	read(server, 2)
	waitIdle(client)
	waitIdle(server)
	if _, err := server.Write([]byte{3}); err != nil {
		t.Fatal(err)
	}
	read(client, 3)
	waitIdle(server)
}
