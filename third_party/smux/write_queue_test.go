package smux

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

func TestSmallWriteQueueDrainsConcurrentStreams(t *testing.T) {
	a, b := net.Pipe()
	t.Cleanup(func() { a.Close(); b.Close() })
	deadline := time.Now().Add(5 * time.Second)
	a.SetDeadline(deadline)
	b.SetDeadline(deadline)
	cfg := DefaultConfig()
	cfg.WriteQueue = 1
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
	if cap(client.shaper) != 1 || cap(server.shaper) != 1 {
		t.Fatal("write queue size was not applied")
	}

	const streams = 12
	payload := bytes.Repeat([]byte("queue flow"), 14000)
	writes := make(chan error, streams)
	for range streams {
		go func() {
			stream, err := client.OpenStream()
			if err == nil {
				defer stream.Close()
				_, err = stream.Write(payload)
			}
			writes <- err
		}()
	}
	reads := make(chan error, streams)
	server.SetDeadline(deadline)
	for range streams {
		stream, err := server.AcceptStream()
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			defer stream.Close()
			buf := make([]byte, len(payload))
			_, err := io.ReadFull(stream, buf)
			if err == nil && !bytes.Equal(buf, payload) {
				err = io.ErrUnexpectedEOF
			}
			reads <- err
		}()
	}
	for range streams {
		if err := <-writes; err != nil {
			t.Fatal(err)
		}
		if err := <-reads; err != nil {
			t.Fatal(err)
		}
	}
}
