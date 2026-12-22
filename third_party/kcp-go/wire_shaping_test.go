package kcp

import (
	"bytes"
	"testing"
)

func TestPaddingEnvelopeRoundTrip(t *testing.T) {
	for _, size := range []int{1, 8, 24, 63, 64, 65, 511} {
		original := bytes.Repeat([]byte{0x5a}, size)
		packet := make([]byte, size, mtuLimit)
		copy(packet, original)
		packet = padPlaintext(packet, 64)
		if len(packet)%64 != 0 {
			t.Fatalf("size %d produced %d-byte packet", size, len(packet))
		}
		if bytes.Equal(packet[paddingEnvelopeHeader+size:], make([]byte, len(packet)-paddingEnvelopeHeader-size)) {
			t.Fatalf("size %d has non-random zero padding", size)
		}
		plain, ok := unpadPlaintext(packet)
		if !ok || !bytes.Equal(plain, original) {
			t.Fatalf("size %d did not round trip", size)
		}
	}
}

func TestPaddingEnvelopeRejectsMalformedLength(t *testing.T) {
	packet := padPlaintext(make([]byte, 32, mtuLimit), 64)
	packet[8] = 0xff
	packet[9] = 0xff
	if _, ok := unpadPlaintext(packet); ok {
		t.Fatal("accepted original length beyond authenticated envelope")
	}
	packet[8], packet[9] = 0, 0
	if _, ok := unpadPlaintext(packet); ok {
		t.Fatal("accepted empty envelope")
	}
}

func TestPaddingBucketZeroPreservesLayout(t *testing.T) {
	packet := bytes.Repeat([]byte{0x42}, 73)
	got := padPlaintext(packet, 0)
	if len(got) != len(packet) || &got[0] != &packet[0] {
		t.Fatal("bucket zero changed packet layout")
	}
	legacy := append([]byte(nil), packet...)
	got, ok := unpadPlaintext(legacy)
	if !ok || !bytes.Equal(got, packet) {
		t.Fatal("legacy plaintext was not preserved")
	}
}
