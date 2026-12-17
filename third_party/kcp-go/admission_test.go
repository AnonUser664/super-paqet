package kcp

import (
	"net"
	"testing"
	"time"
)

func TestIncomingAdmissionSharedByWorkers(t *testing.T) {
	budget := NewSessionAdmission(1)
	open := func(admission *SessionAdmission) *Listener {
		t.Helper()
		socket, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { socket.Close() })
		listener, err := ServeConnWithAdmission(nil, 0, 0, socket, false, admission)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { listener.Close() })
		return listener
	}
	connect := func(listener *Listener) *UDPSession {
		t.Helper()
		client, err := DialWithOptions(listener.Addr().String(), nil, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { client.Close() })
		client.SetWriteDeadline(time.Now().Add(time.Second))
		if _, err := client.Write([]byte("payload")); err != nil {
			t.Fatal(err)
		}
		return client
	}
	accept := func(listener *Listener) *UDPSession {
		t.Helper()
		listener.SetReadDeadline(time.Now().Add(3 * time.Second))
		carrier, err := listener.AcceptKCP()
		if err != nil {
			t.Fatal(err)
		}
		return carrier
	}

	worker1, worker2 := open(budget), open(budget)
	otherPort := open(NewSessionAdmission(1))
	connect(worker1)
	first := accept(worker1)
	connect(worker2)
	worker2.SetReadDeadline(time.Now().Add(150 * time.Millisecond))
	if carrier, err := worker2.AcceptKCP(); err == nil {
		carrier.Close()
		t.Fatal("second worker exceeded the shared session limit")
	}
	connect(otherPort)
	accept(otherPort).Close()
	first.Close()
	accept(worker2).Close()
	if got := budget.active.Load(); got != 0 {
		t.Fatalf("sessions still reserved: %d", got)
	}
}
