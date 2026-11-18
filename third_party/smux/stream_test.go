// File stream_test.go: exercises stream regressions; fixtures must preserve cleanup and expose
// byte/lifecycle failures explicitly.

package smux

import "testing"

// TestBufferRingPushPopOrder checks Buffer Ring Push Pop Order so a change cannot silently
// weaken the recorded regression contract.
func TestBufferRingPushPopOrder(t *testing.T) {
	var r bufferRing
	b1 := []byte{1}
	b2 := []byte{2}
	b3 := []byte{3}
	r.push(&b1)
	r.push(&b2)

	buf, head, ok := r.pop()
	if !ok || buf[0] != 1 || head == nil || (*head)[0] != 1 {
		t.Fatalf("unexpected pop result: ok=%v buf=%v head=%v", ok, buf, head)
	}

	r.push(&b3)

	buf, head, ok = r.pop()
	if !ok || buf[0] != 2 || head == nil || (*head)[0] != 2 {
		t.Fatalf("unexpected pop result after wrap: ok=%v buf=%v head=%v", ok, buf, head)
	}
	buf, head, ok = r.pop()
	if !ok || buf[0] != 3 || head == nil || (*head)[0] != 3 {
		t.Fatalf("unexpected pop result after wrap 2: ok=%v buf=%v head=%v", ok, buf, head)
	}
	if r.size != 0 || r.offset != 0 {
		t.Fatalf("ring not empty after pops: size=%d head=%d offset=%d", r.size, r.head, r.offset)
	}
}

// TestBufferRingGrow checks Buffer Ring Grow so a change cannot silently weaken the recorded
// regression contract.
func TestBufferRingGrow(t *testing.T) {
	var r bufferRing
	b1 := []byte{1}
	b2 := []byte{2}
	b3 := []byte{3}
	r.push(&b1)
	r.push(&b2)
	r.push(&b3) // trigger grow

	if len(r.frames) < 3 {
		t.Fatalf("expected ring to grow, capacity=%d", len(r.frames))
	}

	buf, head, ok := r.pop()
	if !ok || buf[0] != 1 || head == nil || (*head)[0] != 1 {
		t.Fatalf("unexpected pop after grow: ok=%v buf=%v head=%v", ok, buf, head)
	}
	buf, head, ok = r.pop()
	if !ok || buf[0] != 2 || head == nil || (*head)[0] != 2 {
		t.Fatalf("unexpected pop after grow 2: ok=%v buf=%v head=%v", ok, buf, head)
	}
	buf, head, ok = r.pop()
	if !ok || buf[0] != 3 || head == nil || (*head)[0] != 3 {
		t.Fatalf("unexpected pop after grow 3: ok=%v buf=%v head=%v", ok, buf, head)
	}
	if r.size != 0 || r.offset != 0 {
		t.Fatalf("ring not empty after grow pops: size=%d head=%d offset=%d", r.size, r.head, r.offset)
	}
}

// TestBufferRingEmptyPop checks Buffer Ring Empty Pop so a change cannot silently weaken the
// recorded regression contract.
func TestBufferRingEmptyPop(t *testing.T) {
	var r bufferRing
	if buf, head, ok := r.pop(); ok || buf != nil || head != nil {
		t.Fatalf("expected empty pop, got ok=%v buf=%v head=%v", ok, buf, head)
	}
}

func TestPartialReadWrapAndGrow(t *testing.T) {
	var r bufferRing
	for _, value := range []string{"a", "bc", "d", "e"} {
		frame := []byte(value)
		r.push(&frame)
		switch value {
		case "bc":
			r.pop() // Leave the second frame at the physical end of the ring.
			var first [1]byte
			if n := r.read(first[:]); n != 1 || first[0] != 'b' {
				t.Fatal("partial read lost first byte")
			}
		}
	}
	for _, want := range []string{"c", "d", "e"} {
		buf, head, ok := r.pop()
		if !ok || string(buf) != want || (want == "c" && string(*head) != "bc") {
			t.Fatalf("pop got %q, want %q with original handle", buf, want)
		}
	}
}
