//go:build linux

package engine

import (
	"net"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestRelayKeepAlive(t *testing.T) {
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	dialer := targetDialer()
	c, err := dialer.Dial("tcp4", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	a, err := l.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	cfg := relayKeepAlive(16)
	if err := a.SetKeepAliveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	check := func(conn *net.TCPConn, cfg net.KeepAliveConfig, minIdle, limit time.Duration) {
		t.Helper()
		if !cfg.Enable || cfg.Idle < minIdle || cfg.Count != 9 || cfg.Idle+time.Duration(cfg.Count)*cfg.Interval > limit {
			t.Fatalf("unexpected keepalive policy %+v", cfg)
		}
		raw, err := conn.SyscallConn()
		if err != nil {
			t.Fatal(err)
		}
		if err := raw.Control(func(fd uintptr) {
			for option, want := range map[int]int{
				unix.TCP_KEEPIDLE:  int(cfg.Idle / time.Second),
				unix.TCP_KEEPINTVL: int(cfg.Interval / time.Second),
				unix.TCP_KEEPCNT:   cfg.Count,
			} {
				got, err := unix.GetsockoptInt(int(fd), unix.IPPROTO_TCP, option)
				if err != nil || got != want {
					t.Errorf("option %d got %d, %v, want %d", option, got, err, want)
				}
			}
		}); err != nil {
			t.Fatal(err)
		}
	}
	check(a, cfg, 16*time.Second, 150*time.Second)
	check(c.(*net.TCPConn), dialer.KeepAliveConfig, 26*time.Second, 165*time.Second)
}
