package kcp

import (
	"net"
	"testing"
	"time"
)

func TestTransmitPoolDistributesCarriersAndRetainsWriterOnMove(t *testing.T) {
	socket := func() *net.UDPConn {
		t.Helper()
		conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		return conn
	}
	writers := []net.PacketConn{socket(), socket(), socket()}
	pool := NewTransmitPool(writers)
	worker := func() *Listener {
		t.Helper()
		l, err := ServeWorkerConn(nil, 0, 0, socket(), true, nil, pool)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { l.Close() })
		l.SetReadDeadline(time.Now().Add(4 * time.Second))
		return l
	}
	first, second := worker(), worker()
	for _, writer := range writers {
		client, err := DialWithOptions(first.Addr().String(), nil, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { client.Close() })
		if _, err := client.Write([]byte("open")); err != nil {
			t.Fatal(err)
		}
		carrier, err := first.AcceptKCP()
		if err != nil {
			t.Fatal(err)
		}
		if route := carrier.route.Load(); route.listener != first || route.conn != writer {
			t.Fatal("carrier writer followed the capture socket")
		}
		if err := second.MoveSession(carrier, carrier.RemoteAddr()); err != nil {
			t.Fatal(err)
		}
		if route := carrier.route.Load(); route.listener != second || route.conn != writer {
			t.Fatal("carrier lost its selected writer when the receive worker changed")
		}
	}
}
