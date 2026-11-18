package smux

import (
	"bytes"
	"io"
	"net"
	"sync"
	"testing"
	"time"
)

// BenchmarkStreamEcho32 completes one request per stream per round on v2 mux.
// Include both directions and verify the echo. The reported time is per round.
func BenchmarkStreamEcho32(b *testing.B) {
	const streams = 32
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		b.Fatal(err)
	}
	defer listener.Close()
	rawClient, err := net.Dial("tcp4", listener.Addr().String())
	if err != nil {
		b.Fatal(err)
	}
	defer rawClient.Close()
	rawServer, err := listener.Accept()
	if err != nil {
		b.Fatal(err)
	}
	defer rawServer.Close()
	cfg := DefaultConfig()
	cfg.Version = 2
	server, err := Server(rawServer, cfg)
	if err != nil {
		b.Fatal(err)
	}
	client, err := Client(rawClient, cfg)
	if err != nil {
		server.Close()
		b.Fatal(err)
	}
	var echoes sync.WaitGroup
	defer func() { client.Close(); server.Close(); echoes.Wait() }()
	pairs := make([]*Stream, streams)
	for i := range pairs {
		pairs[i], err = client.OpenStream()
		if err != nil {
			b.Fatal(err)
		}
		s, err := server.AcceptStream()
		if err != nil {
			b.Fatal(err)
		}
		echoes.Add(1)
		go func() {
			defer echoes.Done()
			_, _ = io.Copy(s, s)
		}()
	}
	var send, recv [128]byte
	for i := range send {
		send[i] = byte(i)
	}
	deadline := time.Now().Add(90 * time.Second)
	for _, s := range pairs {
		s.SetDeadline(deadline)
	}
	b.ReportAllocs()
	b.SetBytes(streams * 2 * int64(len(send)))
	for b.Loop() {
		for _, s := range pairs {
			if n, err := s.Write(send[:]); err != nil || n != len(send) {
				b.Fatalf("write %d: %v", n, err)
			}
		}
		for _, s := range pairs {
			if _, err := io.ReadFull(s, recv[:]); err != nil {
				b.Fatal(err)
			}
			if !bytes.Equal(send[:], recv[:]) {
				b.Fatal("echo mismatch")
			}
		}
	}
}
