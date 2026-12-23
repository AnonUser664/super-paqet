//go:build linux

package engine

import (
	"context"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"paqet/internal/protocol"
	"paqet/internal/tnet"
	"paqet/internal/tnet/kcp"
)

func TestDirectListenerRejectsUnlistedTargets(t *testing.T) {
	e := reloadFixture(t)
	target, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	targetAddr, err := tnet.NewAddr(target.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	for _, kind := range []protocol.PType{protocol.PTCP2, protocol.PTCP3, protocol.PUDP2, protocol.PUDP3} {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			s, listener := openingCarrier(t, uint32(kind)+100)
			client, server := holdOpeningCarrier(t, s, listener)
			resource := &liveResource{}
			resource.settings.Store(&Endpoint{AllowedTCPTargets: []string{"127.0.0.1:8443"}})
			ctx, cancel := context.WithTimeout(e.ctx, 2*time.Second)
			defer cancel()
			finished := make(chan net.Conn, 1)
			go func() {
				finished <- e.acceptTarget(ctx, nil, &kcp.Strm{Stream: server}, 0, 0, resource)
			}()
			client.SetDeadline(time.Now().Add(2 * time.Second))
			req := protocol.Proto{Type: kind, Addr: targetAddr, RequestID: [16]byte{1}}
			if err := req.Write(client); err != nil {
				t.Fatal(err)
			}
			var status [2]byte
			if _, err := io.ReadFull(client, status[:]); err != nil || status != [2]byte{2, 1} {
				t.Fatalf("opening status %v, %v", status, err)
			}
			if conn := <-finished; conn != nil {
				conn.Close()
				t.Fatal("disallowed target opened")
			}
		})
	}
	target.SetDeadline(time.Now().Add(100 * time.Millisecond))
	if conn, err := target.Accept(); err == nil {
		conn.Close()
		t.Fatal("disallowed target received a connection")
	}
}

func TestDirectListenerTargetPolicy(t *testing.T) {
	target, err := tnet.NewAddr("127.0.0.1:8443")
	if err != nil {
		t.Fatal(err)
	}
	request := protocol.Proto{Type: protocol.PTCP3, Addr: target}
	for _, allowed := range [][]string{nil, {"127.0.0.1:8443"}} {
		if !allowedTarget(allowed, request) {
			t.Fatalf("target blocked by %v", allowed)
		}
	}
	for _, allowed := range [][]string{{}, {"127.0.0.1:443"}} {
		if allowedTarget(allowed, request) {
			t.Fatalf("target allowed by %v", allowed)
		}
	}
}
