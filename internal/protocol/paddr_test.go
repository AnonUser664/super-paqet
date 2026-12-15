package protocol

import (
	"bytes"
	"net"
	"testing"
)

func TestPADDRRoundTrip(t *testing.T) {
	for _, ips := range [][]net.IP{
		nil,
		{net.IPv4(198, 51, 100, 7).To4()},
		{net.IPv4(198, 51, 100, 8).To4(), net.ParseIP("2001:db8::7")},
	} {
		var buf bytes.Buffer
		in := Proto{Type: PADDR, ReplyIPs: ips}
		if err := in.Write(&buf); err != nil {
			t.Fatal(err)
		}
		var out Proto
		if err := out.Read(&buf); err != nil {
			t.Fatal(err)
		}
		if out.Type != PADDR || len(out.ReplyIPs) != len(ips) {
			t.Fatalf("bad decoded PADDR: %+v", out)
		}
		for i := range ips {
			if !out.ReplyIPs[i].Equal(ips[i]) {
				t.Fatalf("address %d mismatch: %v", i, out.ReplyIPs[i])
			}
		}
	}
	// Trailing bytes and invalid family must be rejected.
	for _, body := range [][]byte{{0, 4, 1, 2, 3, 4, 9}, {1, 5, 1, 2, 3, 4, 5}} {
		var buf bytes.Buffer
		buf.Write([]byte{MAGIC, VERSION, PADDR, byte(len(body) >> 8), byte(len(body))})
		buf.Write(body)
		var out Proto
		if err := out.Read(&buf); err == nil {
			t.Fatalf("accepted malformed PADDR body %x", body)
		}
	}
}
