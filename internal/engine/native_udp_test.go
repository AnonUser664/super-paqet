//go:build linux

package engine

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestNativeUDPForward uses the actual engine and kernel sockets to verify
// application bytes through the native KCP carrier over each address family.
func TestNativeUDPForward(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "::1"} {
		t.Run(ip, func(t *testing.T) {
			probe, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP(ip)})
			if err != nil {
				if ip == "::1" {
					t.Skipf("IPv6 loopback unavailable: %v", err)
				}
				t.Fatal(err)
			}
			address := probe.LocalAddr().String()
			probe.Close()

			bind, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			forward := bind.Addr().String()
			bind.Close()

			payload := bytes.Repeat([]byte("direct KCP over kernel UDP\n"), 49000)
			target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Write(payload)
			}))
			defer target.Close()
			configuration := fmt.Sprintf(`
listeners:
  - address: %q
    key: local-test-only
    network: {backend: udp}
peers:
  local:
    address: %q
    key: local-test-only
    sessions: 2
    max_sessions: 2
    network: {backend: udp}
forwards:
  - listen: %q
    peer: local
    target: %q
`, address, address, forward, target.Listener.Addr().String())

			cfg, err := parseConfig([]byte(configuration))
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan error, 1)
			ready := make(chan *Engine, 1)
			go func() { done <- run(ctx, cfg, func(e *Engine) { ready <- e }) }()
			t.Cleanup(func() {
				cancel()
				select {
				case err := <-done:
					if err != nil {
						t.Error(err)
					}
				case <-time.After(5 * time.Second):
					t.Error("engine did not release native UDP sockets")
				}
			})

			var eng *Engine
			select {
			case eng = <-ready:
			case err := <-done:
				done <- err
				t.Fatal(err)
			case <-time.After(5 * time.Second):
				t.Fatal("engine did not start")
			}
			client := &http.Client{Timeout: 8 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
			for i := 0; i < 2; i++ {
				response, err := client.Get("http://" + forward)
				if err != nil {
					t.Fatal(err)
				}
				actual, err := io.ReadAll(response.Body)
				response.Body.Close()
				if err != nil || response.StatusCode != http.StatusOK || !bytes.Equal(actual, payload) {
					t.Fatalf("transfer %d returned status %d, %d bytes, error %v", i, response.StatusCode, len(actual), err)
				}
			}
			for i, s := range eng.view.Load().peers["local"].slots {
				if s.conn.Load() == nil || s.network.Port == 0 {
					t.Fatalf("UDP carrier %d lacks an established conversation or bound port", i)
				}
			}
		})
	}
}

func TestNativeUDPRejectsRawOptions(t *testing.T) {
	for _, option := range []string{"tcp: {ttl: 64}", "tcp: {padding: 0}", "ipv4: {spoof: {enabled: true}}", "ipv6: {spoof: {enabled: true}}"} {
		_, err := parseConfig([]byte(fmt.Sprintf("listeners:\n  - address: 127.0.0.1:23456\n    key: local-test-only\n    network: {backend: udp, %s}\n", option)))
		if err == nil || !strings.Contains(err.Error(), "does not use Ethernet") {
			t.Errorf("%s: %v", option, err)
		}
	}
}
