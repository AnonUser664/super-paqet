//go:build linux

package engine

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"paqet/internal/protocol"
)

// TestPeerAddressMatchesUDPResolution preserves address selection and zones.
func TestPeerAddressMatchesUDPResolution(t *testing.T) {
	for _, address := range []string{"127.0.0.1:8000", "[::1]:8000", "[fe80::1%lan0]:8000", "localhost:8000", "127.0.0.1:domain"} {
		t.Run(address, func(t *testing.T) {
			want, err := net.ResolveUDPAddr("udp", address)
			if err != nil {
				t.Fatal(err)
			}
			got, err := resolvePeerAddress(context.Background(), net.DefaultResolver, address)
			if err != nil {
				t.Fatal(err)
			}
			if !got.IP.Equal(want.IP) || got.Port != want.Port || got.Zone != want.Zone {
				t.Fatalf("resolved %v; want %v", got, want)
			}
		})
	}
}

// TestPeerAddressCancelsDNS makes DNS stall without contacting an external resolver.
func TestPeerAddressCancelsDNS(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	var once sync.Once
	resolver := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		once.Do(func() { close(entered) })
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-release:
			return nil, net.ErrClosed
		}
	}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := resolvePeerAddress(ctx, resolver, "peer.invalid.:8000")
		done <- err
	}()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("test resolver did not start")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("resolution returned %v after cancellation", err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled lookup retained carrier setup")
	}
}

// TestPeerReconnectThrottlesResolutionFailure drives the actual cold opening
// path and checks that cancellation does not impose a new retry delay.
func TestPeerReconnectThrottlesResolutionFailure(t *testing.T) {
	p := &peer{engine: &Engine{}, endpoint: Endpoint{Address: "invalid-no-port"}}
	s := &slot{}
	ctx := context.Background()
	for _, want := range []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond, 800 * time.Millisecond, 1600 * time.Millisecond, 3200 * time.Millisecond, 5 * time.Second, 5 * time.Second} {
		s.retry = time.Time{}
		before := time.Now()
		_, err := p.connection(ctx, s)
		var addressErr *net.AddrError
		if !errors.As(err, &addressErr) {
			t.Fatalf("first opening returned %v", err)
		}
		if s.backoff != want || s.retry.Before(before) || s.retry.After(before.Add(want)) {
			t.Fatalf("full-jitter retry bound %v (%v remaining); want [0, %v]", s.backoff, time.Until(s.retry), want)
		}
		s.retry = time.Now().Add(time.Minute)
		retry := s.retry
		if _, err := p.connection(ctx, s); !errors.Is(err, errPeerReconnectBackoff) {
			t.Fatalf("opening during cooldown returned %v", err)
		}
		if s.retry != retry || s.backoff != want {
			t.Fatal("cooldown was extended by blocked opening")
		}
	}
	retry := s.retry
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := p.recordConnectFailure(canceled, s, p.endpoint.Address, "setup", net.ErrClosed); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled setup returned %v", err)
	}
	if s.retry != retry {
		t.Fatal("canceled setup delayed other openers")
	}
}

// TestOpeningReportsReconnectCause preserves a real failure when the next
// carrier is cooling down and the pool has no more eligible carriers.
func TestOpeningReportsReconnectCause(t *testing.T) {
	e := reloadFixture(t)
	p := &peer{
		engine:   e,
		endpoint: Endpoint{Address: "invalid-no-port", MaxSessions: 2},
		slots:    []*slot{{}, {retry: time.Now().Add(time.Minute)}},
	}
	_, err := p.open(e.ctx, protocol.PTCP2, "127.0.0.1:80")
	var addressErr *net.AddrError
	if !errors.As(err, &addressErr) {
		t.Fatalf("opening lost its resolution failure: %v", err)
	}
}
