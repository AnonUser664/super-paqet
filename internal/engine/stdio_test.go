//go:build linux

package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"testing"
	"time"
)

func TestStdioLifecycle(t *testing.T) {
	udp, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	address := udp.LocalAddr().String()
	udp.Close()
	valid := json.RawMessage(fmt.Sprintf(`{"listeners":[{"address":%q,"key":"test-core","network":{"backend":"udp"}}]}`, address))
	invalid := json.RawMessage(`"listeners: [{unexpected_secret_field: private-test-value}]"`)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	host, child := net.Pipe()
	defer host.Close()
	defer child.Close()
	host.SetDeadline(time.Now().Add(10 * time.Second))
	done := make(chan error, 1)
	go func() { done <- RunStdio(ctx, child, child) }()
	enc, dec := json.NewEncoder(host), json.NewDecoder(host)
	call := func(req controlRequest, ok bool, rev uint64, running bool) controlReply {
		t.Helper()
		req.ID = req.Method
		if err := enc.Encode(req); err != nil {
			t.Fatal(err)
		}
		var reply controlReply
		if err := dec.Decode(&reply); err != nil {
			t.Fatal(err)
		}
		if reply.ID != req.ID || reply.Version != 1 || reply.OK != ok || reply.Revision != rev || reply.Running != running {
			t.Fatalf("%s: unexpected reply %+v", req.Method, reply)
		}
		return reply
	}
	call(controlRequest{Method: "status"}, true, 0, false)
	call(controlRequest{Method: "validate", Config: valid}, true, 0, false)
	call(controlRequest{Method: "apply", Config: valid}, true, 1, true)
	if reply := call(controlRequest{Method: "apply", Config: invalid}, false, 1, true); reply.Error != "invalid_config" {
		t.Fatalf("validation response leaked configuration: %+v", reply)
	}
	stale := uint64(0)
	call(controlRequest{Method: "apply", Config: valid, Revision: &stale}, false, 1, true)
	current := uint64(1)
	call(controlRequest{Method: "apply", Config: valid, Revision: &current}, true, 2, true)
	call(controlRequest{Method: "shutdown"}, true, 2, false)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	reopened, err := net.ListenPacket("udp4", address)
	if err != nil {
		t.Fatalf("shutdown left the listener bound: %v", err)
	}
	reopened.Close()
}
