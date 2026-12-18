package kcp

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

func TestCompactCarrierEncryptedStream(t *testing.T) {
	block, err := NewAESGCMCrypt(make([]byte, 16))
	if err != nil {
		t.Fatal(err)
	}
	packet, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer packet.Close()
	listener, err := ServeCompactWorkerConn(block, 0, 0, packet, false, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	deadline := time.Now().Add(5 * time.Second)
	listener.SetDeadline(deadline)
	client, err := DialWithOptions(packet.LocalAddr().String(), block, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.SetDeadline(deadline)
	client.SetStreamMode(true)
	if _, err := client.Write([]byte("open")); err != nil {
		t.Fatal(err)
	}
	server, err := listener.AcceptKCP()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	server.SetDeadline(deadline)
	server.SetStreamMode(true)

	check := func(conn *UDPSession, want []byte) {
		t.Helper()
		got := make([]byte, len(want))
		if _, err := io.ReadFull(conn, got); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("mismatched %d-byte stream payload", len(want))
		}
	}
	check(server, []byte("open"))
	for _, payload := range [][]byte{[]byte("small encrypted reply"), bytes.Repeat([]byte{1, 2, 3, 4}, 6000)} {
		if _, err := server.Write(payload); err != nil {
			t.Fatal(err)
		}
		check(client, payload)
	}
}
