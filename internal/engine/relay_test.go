//go:build linux

// File relay_test.go: exercises relay regressions; fixtures must preserve cleanup and expose
// byte/lifecycle failures explicitly.

package engine

import (
	"bytes"
	"context"
	"github.com/xtaci/smux"
	"io"
	"net"
	"paqet/internal/tnet/kcp"
	"testing"
	"time"
)

// TestTCPHalfClose checks TCP Half Close so a change cannot silently weaken the recorded
// regression contract.
func TestTCPHalfClose(t *testing.T) {
	left, right := net.Pipe()
	cfg := smux.DefaultConfig()
	cfg.Version = 2
	cfg.HalfClose = true
	cfg.MaxStreamBuffer = 4096
	client, err := smux.Client(left, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	server, err := smux.Server(right, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	a, err := client.OpenStream()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := server.AcceptStream()
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	a.SetDeadline(time.Now().Add(5 * time.Second))
	b.SetDeadline(time.Now().Add(5 * time.Second))
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	local, err := net.DialTCP("tcp", nil, listener.Addr().(*net.TCPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	tunnel, err := listener.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	local.SetDeadline(time.Now().Add(5 * time.Second))
	e := &Engine{}
	done := make(chan struct{})
	go func() { e.relay(tunnel, &kcp.Strm{Stream: a}); close(done) }()
	response := bytes.Repeat([]byte("response"), 32768)
	errCh := make(chan error, 1)
	go func() {
		request, err := io.ReadAll(b)
		if err == nil && !bytes.Equal(request, []byte("request")) {
			err = io.ErrUnexpectedEOF
		}
		if err == nil {
			_, err = b.Write(response)
		}
		if err == nil {
			err = b.CloseWrite()
		}
		errCh <- err
	}()
	if _, err := local.Write([]byte("request")); err != nil {
		t.Fatal(err)
	}
	if err := local.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(local)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, response) {
		t.Fatalf("response truncated: %d/%d", len(got), len(response))
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
		if e.stats.RelayEOF.Load() != 1 || e.stats.Aborted.Load() != 0 {
			t.Fatal("graceful half-close misclassified")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("relay failed to close")
	}
}

// TestDatagramBoundaries checks Datagram Boundaries so a change cannot silently weaken the
// recorded regression contract.
func TestDatagramBoundaries(t *testing.T) {
	var reader datagramReader
	packets := [][]byte{nil, []byte("hello"), bytes.Repeat([]byte{0x89}, 65507), []byte("last")}
	var wire bytes.Buffer
	for _, p := range packets {
		if err := writeDatagram(&wire, p); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range packets {
		p, err := reader.readDatagram(&wire)
		if err != nil {
			t.Fatal(err)
		}
		got := append([]byte(nil), (*p.b)[:p.n]...)
		copyPools[p.class].Put(p.b)
		if !bytes.Equal(got, want) {
			t.Fatalf("datagram length %d != %d", len(got), len(want))
		}
	}
	if _, err := reader.readDatagram(&wire); err != io.EOF {
		t.Fatal(err)
	}
	if err := writeDatagram(io.Discard, make([]byte, 65508)); err == nil {
		t.Fatal("accepted oversized UDP")
	}
}

// TestRejectTruncatedDatagram checks Reject Truncated Datagram so a change cannot silently
// weaken the recorded regression contract.
func TestRejectTruncatedDatagram(t *testing.T) {
	for _, b := range [][]byte{{0}, {0, 4, 1, 2}, {255, 255}} {
		if _, err := new(datagramReader).readDatagram(bytes.NewReader(b)); err == nil {
			t.Fatalf("accepted malformed %x", b)
		}
	}
}

// relayFixture connects a real TCP receiver to a half-close capable in-memory mux.
type relayFixture struct {
	local  *net.TCPConn
	remote *smux.Stream
	client *smux.Session
	engine *Engine
	done   <-chan struct{}
	cancel context.CancelFunc
}

func startRelay(t *testing.T, smallBuffers bool) relayFixture {
	t.Helper()
	left, right := net.Pipe()
	cfg := smux.DefaultConfig()
	cfg.Version = 2
	cfg.HalfClose = true
	client, err := smux.Client(left, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	server, err := smux.Server(right, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Close() })
	a, err := client.OpenStream()
	if err != nil {
		t.Fatal(err)
	}

	b, err := server.AcceptStream()
	if err != nil {
		t.Fatal(err)
	}

	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	local, err := net.DialTCP("tcp", nil, listener.Addr().(*net.TCPAddr))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { local.Close() })
	tcp, err := listener.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tcp.Close() })
	if smallBuffers {
		if err := tcp.SetWriteBuffer(4096); err != nil {
			t.Fatal(err)
		}
		if err := local.SetReadBuffer(4096); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	e := &Engine{}
	done := make(chan struct{})
	go func() { e.relayContext(ctx, tcp, &kcp.Strm{Stream: a}); close(done) }()

	return relayFixture{local: local, remote: b, client: client, engine: e, done: done, cancel: cancel}
}

// A stream can die while io.Copy is parked in TCP.Write. No further TCP read
// or write from the application should be needed to release the relay.
func TestBlockedRelayShutdown(t *testing.T) {
	for _, cause := range []string{"context", "carrier", "reset"} {
		t.Run(cause, func(t *testing.T) {
			f := startRelay(t, true)
			payload := make([]byte, 192<<10)
			if err := f.remote.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
				t.Fatal(err)
			}
			if _, err := f.remote.Write(payload); err != nil {
				t.Fatal(err)
			}
			until := time.Now().Add(time.Second)
			for f.engine.stats.Received.Load() == 0 && time.Now().Before(until) {
				time.Sleep(time.Millisecond)
			}
			time.Sleep(50 * time.Millisecond)
			if n := f.engine.stats.Received.Load(); n == 0 || n >= int64(len(payload)) {
				t.Fatalf("expected partial TCP delivery, got %d", n)
			}
			switch cause {
			case "context":
				f.cancel()
			case "carrier":
				f.client.Close()
			case "reset":
				if err := f.remote.Close(); err != nil {
					t.Fatal(err)
				}
			}
			select {
			case <-f.done:
				stats := &f.engine.stats
				if stats.RelayCanceled.Load()+stats.RelayReset.Load()+stats.RelayIOError.Load() != 1 {
					t.Fatal("expected exactly one failed relay outcome")
				}
				if cause == "context" && stats.RelayCanceled.Load() != 1 {
					t.Fatal("endpoint cancellation attributed to socket failure")
				}
				if cause == "reset" && stats.RelayReset.Load() != 1 {
					t.Fatal("remote reset attributed to socket failure")
				}
			case <-time.After(time.Second):
				t.Fatal("blocked TCP write retained relay after shutdown")
			}
		})
	}
}

// A full remote close may follow the last frame immediately. Let a reading
// application consume already accepted data before releasing the socket.
func TestRelayDrainsResponseOnReset(t *testing.T) {
	f := startRelay(t, false)
	want := bytes.Repeat([]byte("response"), 16384)
	if _, err := f.remote.Write(want); err != nil {
		t.Fatal(err)
	}
	if err := f.remote.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.local.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(f.local)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("received %d/%d: %v", len(got), len(want), err)
	}
}

// TestHalfClosedRelayEndsOnGenerationCancellation leaves the application's
// write direction deliberately idle after remote EOF. Removing its generation
// must release the relay without imposing a new normal half-close deadline.
func TestHalfClosedRelayEndsOnGenerationCancellation(t *testing.T) {
	for _, cause := range []string{"context", "carrier"} {
		t.Run(cause, func(t *testing.T) {
			f := startRelay(t, false)
			local, b, done := f.local, f.remote, f.done
			if err := b.CloseWrite(); err != nil {
				t.Fatal(err)
			}
			local.SetReadDeadline(time.Now().Add(time.Second))
			var buf [1]byte
			if _, err := local.Read(buf[:]); err != io.EOF {
				t.Fatalf("directional EOF missing: %v", err)
			}
			select {
			case <-done:
				t.Fatal("ordinary directional EOF prematurely closed opposite leg")
			case <-time.After(25 * time.Millisecond):
			}
			if cause == "context" {
				f.cancel()
			} else {
				f.client.Close()
			}
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("generation cancellation retained idle half-closed relay")
			}
		})
	}
}

// BenchmarkTCPToStream measures throughput and allocations of the relay tcpToStream loop.
func BenchmarkTCPToStream(b *testing.B) {
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		b.Fatal(err)
	}
	defer listener.Close()

	payload := make([]byte, 32768)
	totalBytes := int64(b.N) * int64(len(payload))
	b.SetBytes(int64(len(payload)))

	client, err := net.DialTCP("tcp", nil, listener.Addr().(*net.TCPAddr))
	if err != nil {
		b.Fatal(err)
	}
	defer client.Close()

	server, err := listener.AcceptTCP()
	if err != nil {
		b.Fatal(err)
	}
	defer server.Close()

	b.ResetTimer()
	b.ReportAllocs()

	errCh := make(chan error, 1)
	go func() {
		for i := 0; i < b.N; i++ {
			if _, err := client.Write(payload); err != nil {
				errCh <- err
				return
			}
		}
		_ = client.CloseWrite()
		errCh <- nil
	}()

	n, err := tcpToStream(io.Discard, server)
	if err != nil {
		b.Fatal(err)
	}
	if writeErr := <-errCh; writeErr != nil {
		b.Fatal(writeErr)
	}
	if n != totalBytes {
		b.Fatalf("transferred %d bytes != expected %d", n, totalBytes)
	}
}

// TestTCPToStreamVaryingBursts exercises scratch growth/shrink while preserving
// exact bytes and EOF. TCP may coalesce writes; the relay must not depend on the
// sender's chunk boundaries or a queued-byte ioctl to size its next read.
func TestTCPToStreamVaryingBursts(t *testing.T) {
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	local, err := net.DialTCP("tcp", nil, listener.Addr().(*net.TCPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	source, err := listener.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	if err := local.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := source.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	for repeat := 0; repeat < 32; repeat++ {
		for _, size := range []int{1, 4095, 4096, 8192, 16384, 65536, 5, 131072, 65} {
			for offset := 0; offset < size; offset++ {
				want.WriteByte(byte(repeat*31 + offset))
			}
		}
	}
	done := make(chan error, 1)
	go func() {
		payload := want.Bytes()
		for len(payload) > 0 {
			// An intentionally awkward write length crosses every scratch class.
			n, writeErr := local.Write(payload[:min(len(payload), 17003)])
			payload = payload[n:]
			if writeErr != nil {
				done <- writeErr
				return
			}
		}
		done <- local.CloseWrite()
	}()
	var got bytes.Buffer
	n, err := tcpToStream(&got, source)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if n != int64(want.Len()) || !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Fatalf("adaptive read lost or changed bytes: accepted=%d got=%d want=%d", n, got.Len(), want.Len())
	}
}

func TestRelayHandoffOwnsAdmissionUntilCompletion(t *testing.T) {
	e := &Engine{}
	e.stats.Active.Store(1)
	entered, release := make(chan struct{}), make(chan struct{})
	e.launch(func() {
		e.launchRelay(func() {
			close(entered)
			<-release
		})
	})
	<-entered
	if got := e.stats.Active.Load(); got != 1 {
		t.Errorf("active during relay = %d", got)
	}
	close(release)
	e.wg.Wait()
	if got := e.stats.Active.Load(); got != 0 {
		t.Errorf("active after shutdown = %d", got)
	}
}
