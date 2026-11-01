//go:build linux

// File peer_isolation_test.go checks that an unanswered route cannot consume
// every shared admission slot while a different route remains responsive.
package engine

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"

	"paqet/internal/protocol"
	"paqet/internal/tnet/kcp"
)

// TestForwardIsolatesUnansweredPeer drives the real TCP accept/open/relay path.
// A silent peer receives more attempts than the whole process limit; a healthy
// peer must still echo bytes before any silent attempt reaches its timeout.
func TestForwardIsolatesUnansweredPeer(t *testing.T) {
	for _, mode := range []string{"tcp", "udp", "mixed"} {
		t.Run(mode, func(t *testing.T) { forwardIsolatesUnansweredPeer(t, mode) })
	}
}

// forwardIsolatesUnansweredPeer uses both local protocols against the same
// silent pool: their pending work must share one reservation budget.
func forwardIsolatesUnansweredPeer(t *testing.T, mode string) {
	e := reloadFixture(t)
	e.cfg.Limits.Connections = 32
	e.cfg.Limits.OpenDuration = 20 * time.Second
	e.cfg.Peers = map[string]Endpoint{"silent": {}, "healthy": {}}
	broken, _ := openingCarrier(t, 2401)
	brokenConn := broken.conn.Load()
	good, server := openingCarrier(t, 2402)
	peers := map[string]*peer{
		"silent":  {engine: e, endpoint: Endpoint{MaxSessions: 1}, slots: []*slot{broken}},
		"healthy": {engine: e, endpoint: Endpoint{MaxSessions: 1}, slots: []*slot{good}},
	}
	view := &runtimeView{cfg: e.cfg, peers: peers, routes: map[string]routeBinding{}}
	listeners := map[string]*net.TCPListener{}
	for name, p := range peers {
		listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		listeners[name] = listener
		t.Cleanup(func() { listener.Close() })
		f := Forward{Protocol: "tcp", Listen: listener.Addr().String(), Peer: name, Target: "127.0.0.1:2096"}
		view.routes[forwardKey(f)] = routeBinding{forward: f, peer: p}
	}
	var udp *net.UDPConn
	if mode != "tcp" {
		var err error
		udp, err = net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { udp.Close() })
		f := Forward{Protocol: "udp", Listen: udp.LocalAddr().String(), Peer: "silent", Target: "127.0.0.1:2096"}
		view.routes[forwardKey(f)] = routeBinding{forward: f, peer: peers["silent"]}
		e.serveUDP(e.ctx, udp, forwardKey(f))
	}
	e.view.Store(view)
	for _, l := range listeners {
		key := "forward/tcp/" + l.Addr().String()
		e.launch(func() { e.forward(l, key) })
	}
	// The responsive endpoint acknowledges the actual opening and echoes the
	// application payload. Its ordinary handler never shares the silent endpoint.
	e.launch(func() {
		for {
			s, err := server.AcceptStream()
			if err != nil {
				return
			}
			e.launch(func() {
				defer s.Close()
				var request protocol.Proto
				if request.Read(s) != nil {
					return
				}
				if writeOpeningAck(&kcp.Strm{Stream: s}, 0) != nil {
					return
				}
				io.Copy(s, s)
			})
		}
	})
	// Cancellation and carrier closure release blocked fixture goroutines before
	// the engine fixture joins them, including when an assertion fails.
	t.Cleanup(func() { e.cancel(); brokenConn.Close(); good.conn.Load().Close(); server.Close() })
	for i := range 64 {
		if mode == "udp" || (mode == "mixed" && i%2 == 0) {
			c, err := net.DialUDP("udp", nil, udp.LocalAddr().(*net.UDPAddr))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { c.Close() })
			if _, err = c.Write([]byte("pending")); err != nil {
				t.Fatal(err)
			}
			continue
		}
		c, err := net.DialTimeout("tcp", listeners["silent"].Addr().String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
	}
	deadline := time.Now().Add(2 * time.Second)
	for e.stats.Accepted.Load()+e.stats.Rejected.Load() < 64 {
		if time.Now().After(deadline) {
			t.Fatal("silent flood did not reach admission")
		}
		time.Sleep(time.Millisecond)
	}
	c, err := net.DialTimeout("tcp", listeners["healthy"].Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(2 * time.Second))
	payload := bytes.Repeat([]byte("healthy beside failed peer\n"), 32)
	if _, err = c.Write(payload); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, len(payload))
	if _, err = io.ReadFull(c, got); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("silent peer starved healthy forward: active=%d accepted=%d rejected=%d read=%v", e.stats.Active.Load(), e.stats.Accepted.Load(), e.stats.Rejected.Load(), err)
	}
	if peers["healthy"].pendingOpenings.Load() != 0 || peers["silent"].pendingOpenings.Load() != 10 {
		t.Fatalf("opening reservations retained by healthy relay or escaped silent cap: healthy=%d silent=%d", peers["healthy"].pendingOpenings.Load(), peers["silent"].pendingOpenings.Load())
	}
	// A terminal transport failure must release both kinds of local reservation;
	// the already established healthy relay keeps only its global active slot.
	brokenConn.Close()
	deadline = time.Now().Add(2 * time.Second)
	for peers["silent"].pendingOpenings.Load() != 0 || e.stats.Active.Load() != 1 {
		if time.Now().After(deadline) {
			t.Fatalf("failed openings leaked admission: pending=%d active=%d", peers["silent"].pendingOpenings.Load(), e.stats.Active.Load())
		}
		time.Sleep(time.Millisecond)
	}
}
