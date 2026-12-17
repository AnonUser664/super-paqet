//go:build linux && !android

package core_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"

	"paqet/core"
	"paqet/core/mobile"
	"paqet/internal/engine"
)

func TestClientInteroperatesWithControlledEngine(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	udp := listenUDP(t)
	server := udp.LocalAddr().(*net.UDPAddr).AddrPort()
	udp.Close()

	tcpEcho, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcpEcho.Close()
	go func() {
		for {
			c, err := tcpEcho.Accept()
			if err != nil {
				return
			}
			go func() { defer c.Close(); io.Copy(c, c) }()
		}
	}()
	udpEcho := listenUDP(t)
	defer udpEcho.Close()
	go func() {
		buf := make([]byte, 65507)
		for {
			n, addr, err := udpEcho.ReadFrom(buf)
			if err != nil {
				return
			}
			udpEcho.WriteTo(buf[:n], addr)
		}
	}()

	host, child := net.Pipe()
	defer host.Close()
	defer child.Close()
	host.SetDeadline(time.Now().Add(20 * time.Second))
	serverDone := make(chan error, 1)
	go func() { serverDone <- engine.RunStdio(ctx, child, child) }()
	enc, dec := json.NewEncoder(host), json.NewDecoder(host)
	command := func(request map[string]string) {
		t.Helper()
		if err := enc.Encode(request); err != nil {
			t.Fatal(err)
		}
		var result struct{ OK bool }
		if err := dec.Decode(&result); err != nil || !result.OK {
			t.Fatalf("control request %s failed: %v", request["method"], err)
		}
	}
	command(map[string]string{"method": "apply", "config": fmt.Sprintf("listeners: [{address: %q, key: example-key, network: {backend: udp}}]", server)})
	var currentSocket net.PacketConn
	c := core.NewClient(func(ctx context.Context, remote netip.AddrPort) (net.PacketConn, error) {
		socket, err := (&net.ListenConfig{}).ListenPacket(ctx, "udp4", "127.0.0.1:0")
		currentSocket = socket
		return socket, err
	})
	defer c.Close()
	cfg := core.Config{Server: server, Key: "example-key", OpenTimeout: 4 * time.Second}
	if err := c.Apply(ctx, cfg); err != nil || !c.Ready() {
		t.Fatalf("apply: %v", err)
	}
	open := func(network, target string) net.Conn {
		t.Helper()
		stream, err := c.DialContext(ctx, network, target)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { stream.Close() })
		stream.SetDeadline(time.Now().Add(5 * time.Second))
		return stream
	}
	tcp := open("tcp", tcpEcho.Addr().String())
	probe := []byte("inner VPN TCP bytes")
	checkTCP := func() {
		t.Helper()
		if _, err := tcp.Write(probe); err != nil {
			t.Fatal(err)
		}
		b := make([]byte, len(probe))
		if _, err := io.ReadFull(tcp, b); err != nil || !bytes.Equal(b, probe) {
			t.Fatalf("TCP bytes: %q, %v", b, err)
		}
	}
	checkTCP()
	cfg.OpenTimeout = 2 * time.Second
	if err := c.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	bad := cfg
	bad.Key, bad.OpenTimeout = "wrong-key", 120*time.Millisecond
	if err := c.Apply(ctx, bad); err == nil {
		t.Fatal("published an unreachable replacement carrier")
	}
	checkTCP()
	flow := open("udp", udpEcho.LocalAddr().String())
	for _, p := range [][]byte{bytes.Repeat([]byte{7}, 6000), {1, 2, 3}, {}} {
		if _, err := flow.Write(p); err != nil {
			t.Fatal(err)
		}
		buf := make([]byte, 10)
		n, err := flow.Read(buf)
		want := p[:min(len(p), len(buf))]
		if err != nil || !bytes.Equal(buf[:n], want) {
			t.Fatalf("UDP datagram: %d bytes, %v", n, err)
		}
	}
	if err := c.Reconnect(ctx); err != nil {
		t.Fatalf("reconnect: %v", err)
	}
	tcp = open("tcp", tcpEcho.Addr().String())
	checkTCP()
	currentSocket.Close()
	for end := time.Now().Add(2 * time.Second); c.Ready() && time.Now().Before(end); {
		time.Sleep(time.Millisecond)
	}
	if c.Ready() {
		t.Fatal("carrier still ready after transport failure")
	}
	if err := c.Apply(ctx, cfg); err != nil {
		t.Fatalf("reapply after transport failure: %v", err)
	}
	tcp = open("tcp", tcpEcho.Addr().String())
	checkTCP()
	if err := c.Close(); err != nil || c.Ready() {
		t.Fatalf("close: %v", err)
	}
	binding, err := mobile.NewTunnel(mobileDialer{})
	if err != nil {
		t.Fatal(err)
	}
	defer binding.Close()
	mobileConfig := fmt.Sprintf(`{"server":%q,"key":"example-key","open_timeout_ms":4000}`, server)
	if err := mobile.Validate(mobileConfig); err != nil {
		t.Fatal(err)
	}
	if err := binding.Apply(mobileConfig); err != nil || !binding.Ready() {
		t.Fatalf("mobile apply: %v", err)
	}
	if err := binding.Probe(); err != nil {
		t.Fatalf("mobile probe: %v", err)
	}
	mobileFlow, err := binding.Open("udp", udpEcho.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer mobileFlow.Close()
	mobileFlow.SetReadTimeout(3000)
	if _, err := mobileFlow.Write(probe); err != nil {
		t.Fatal(err)
	}
	mobileReply := make([]byte, len(probe))
	if n, err := mobileFlow.Read(mobileReply); err != nil || n != len(probe) || !bytes.Equal(mobileReply, probe) {
		t.Fatalf("mobile UDP read: %d bytes, %v", n, err)
	}
	if err := binding.Close(); err != nil || binding.Ready() {
		t.Fatalf("mobile close: %v", err)
	}
	command(map[string]string{"method": "shutdown"})
	if err := <-serverDone; err != nil {
		t.Fatal(err)
	}
}

func listenUDP(t *testing.T) *net.UDPConn {
	t.Helper()
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	return conn
}

type mobileDialer struct{}

func (mobileDialer) OpenPacketSocket(server string, timeoutMS int64) (mobile.PacketSocket, error) {
	conn, err := net.DialTimeout("udp4", server, time.Duration(timeoutMS)*time.Millisecond)
	if err != nil {
		return nil, err
	}
	return &mobilePacket{conn}, nil
}

type mobilePacket struct{ net.Conn }

func (p *mobilePacket) ReadPacket(b []byte) (int, error)  { return p.Read(b) }
func (p *mobilePacket) WritePacket(b []byte) (int, error) { return p.Write(b) }
func (p *mobilePacket) SetReadDeadline(ms int64) error {
	return p.Conn.SetReadDeadline(time.UnixMilli(ms))
}
func (p *mobilePacket) SetWriteDeadline(ms int64) error {
	return p.Conn.SetWriteDeadline(time.UnixMilli(ms))
}
