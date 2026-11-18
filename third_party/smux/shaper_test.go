// MIT License
//
// Copyright (c) 2016-2017 xtaci
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// File shaper_test.go: exercises shaper regressions; fixtures must preserve cleanup and expose
// byte/lifecycle failures explicitly.

package smux

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"
	"time"
)

// TestShaperHeapOrder checks class priority and ordering within each class.
func TestShaperHeapOrder(t *testing.T) {
	var requests shaperHeap
	for _, req := range []writeRequest{
		{class: CLSDATA, seq: 5},
		{class: CLSCTRL, seq: 6},
		{class: CLSDATA, seq: 3},
		{class: CLSDATA, seq: 4},
		{class: CLSCTRL, seq: 7},
		{class: CLSDATA, seq: 2},
		{class: CLSDATA, seq: 1},
	} {
		requests.push(req)
	}
	for _, want := range []uint32{6, 7, 1, 2, 3, 4, 5} {
		if got := requests.pop().seq; got != want {
			t.Fatalf("Pop sequence = %d, want %d", got, want)
		}
	}
}

// TestShaperQueueFairness checks Shaper Queue Fairness so a change cannot silently weaken the
// recorded regression contract.
func TestShaperQueueFairness(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	sq := NewShaperQueue()

	const streams = 10
	const testDuration = 10 * time.Second

	var wg sync.WaitGroup
	sendCount := make([]uint64, streams)
	var sendCountLock sync.Mutex

	stop := make(chan struct{})

	// Producers: each stream pushes packets
	for sid := 0; sid < streams; sid++ {
		sid := sid
		wg.Add(1)
		go func() {
			defer wg.Done()
			seq := uint32(0)
			for {
				select {
				case <-stop:
					return
				default:
				}
				sq.Push(writeRequest{
					frame: Frame{sid: uint32(sid)},
					seq:   seq,
				})
				seq++
				time.Sleep(time.Duration(rand.Intn(300)) * time.Microsecond)
			}
		}()
	}

	// Consumer: slow network, 1 pop every 10ms
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(10 * time.Millisecond)
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				req, ok := sq.Pop()
				if !ok {
					continue
				}

				sendCountLock.Lock()
				sendCount[req.frame.sid]++
				sendCountLock.Unlock()
			}
		}
	}()

	// ---- NEW: periodic live report ----
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				sendCountLock.Lock()
				fmt.Printf("[DEBUG] Current counts: %v\n", sendCount)
				sendCountLock.Unlock()
			}
		}
	}()

	// run test
	time.Sleep(testDuration)
	close(stop)
	wg.Wait()

	// ---- final report ----
	fmt.Println("=== FINAL COUNTS ===")
	fmt.Println(sendCount)

	// ---- fairness check ----
	total := uint64(0)
	sendCountLock.Lock()
	defer sendCountLock.Unlock()
	for _, c := range sendCount {
		total += c
	}
	avg := total / streams
	tolerance := avg / 4 // 25%

	for sid, c := range sendCount {
		if c < avg-tolerance || c > avg+tolerance {
			t.Errorf("stream %d unfair: got %d, avg %d", sid, c, avg)
		}
	}
}

// TestShaperQueue_FastWriteSlowRead checks Shaper Queue Fast Write Slow Read so a change
// cannot silently weaken the recorded regression contract.
func TestShaperQueue_FastWriteSlowRead(t *testing.T) {
	rand.Seed(time.Now().UnixNano())

	const (
		streams      = 10
		duration     = 10 * time.Second
		producerWait = 1 * time.Microsecond  // super fast writing
		consumerWait = 15 * time.Millisecond // super slow reading
	)

	sq := NewShaperQueue()

	sendCount := make([]uint64, streams)
	var sendCountLock sync.Mutex
	stop := make(chan struct{})
	var wg sync.WaitGroup

	// Producers: extremely fast writers
	for sid := 0; sid < streams; sid++ {
		sid := sid
		wg.Add(1)
		go func() {
			defer wg.Done()
			seq := uint32(0)
			for {
				select {
				case <-stop:
					return
				default:
				}

				sq.Push(writeRequest{
					frame: Frame{sid: uint32(sid)},
					seq:   seq,
				})
				seq++
				time.Sleep(producerWait)
			}
		}()
	}

	// Consumer: very slow reader
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}

			req, ok := sq.Pop()
			if ok {
				sendCountLock.Lock()
				sendCount[req.frame.sid]++
				sendCountLock.Unlock()
			}

			time.Sleep(consumerWait)
		}
	}()

	// Periodic monitor
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				sendCountLock.Lock()
				fmt.Printf("[DEBUG] Queue size=%d, counts=%v\n", sq.Len(), sendCount)
				sendCountLock.Unlock()
			}
		}
	}()

	// Run test
	time.Sleep(duration)
	close(stop)
	wg.Wait()

	sendCountLock.Lock()
	defer sendCountLock.Unlock()
	fmt.Printf("=== FINAL ===\ncounts=%v\nqueue remaining=%d\n", sendCount, sq.Len())

	// Check fairness
	total := uint64(0)
	for _, v := range sendCount {
		total += v
	}
	avg := total / streams
	tolerance := avg / 3 // allow 33%

	for sid, c := range sendCount {
		if c < avg-tolerance || c > avg+tolerance {
			t.Errorf("stream %d unfair: got %d, avg %d", sid, c, avg)
		}
	}
}

// TestShaperQueue_PopBoundary checks Shaper Queue Pop Boundary so a change cannot silently
// weaken the recorded regression contract.
func TestShaperQueue_PopBoundary(t *testing.T) {
	sq := NewShaperQueue()

	// 1. Empty Queue
	if _, ok := sq.Pop(); ok {
		t.Fatal("Pop on empty queue should return false")
	}

	// 2. Single Stream Lifecycle
	// Push 2 items to Stream 10
	sq.Push(writeRequest{frame: Frame{sid: 10}, seq: 1})
	sq.Push(writeRequest{frame: Frame{sid: 10}, seq: 2})

	if sq.Len() != 2 {
		t.Fatalf("Expected len 2, got %d", sq.Len())
	}

	// Pop 1
	req, ok := sq.Pop()
	if !ok || req.frame.sid != 10 || req.seq != 1 {
		t.Fatalf("Expected sid 10 seq 1, got %v %v", req.frame.sid, req.seq)
	}
	// Check internals
	if len(sq.streams) != 1 {
		t.Errorf("Expected 1 stream in map, got %d", len(sq.streams))
	}

	// Pop 2 (Stream becomes empty)
	req, ok = sq.Pop()
	if !ok || req.frame.sid != 10 || req.seq != 2 {
		t.Fatalf("Expected sid 10 seq 2, got %v %v", req.frame.sid, req.seq)
	}
	// Check internals - should be cleaned up
	if len(sq.streams) != 0 {
		t.Errorf("Expected 0 streams in map, got %d", len(sq.streams))
	}
	if sq.beforeNext != nil || sq.tail != nil {
		t.Error("Expected empty ring")
	}

	// Pop empty again
	if _, ok := sq.Pop(); ok {
		t.Fatal("Pop on empty queue should return false")
	}
}

// TestShaperQueue_MultiStreamRemoval checks Shaper Queue Multi Stream Removal so a change
// cannot silently weaken the recorded regression contract.
func TestShaperQueue_MultiStreamRemoval(t *testing.T) {
	sq := NewShaperQueue()

	// Setup:
	// Stream 10: 1 item
	// Stream 20: 2 items
	// Stream 30: 1 item
	// Push order matters for Round Robin initial order if we push sequentially for new streams.
	// The scheduler appends new streams in order: 10, 20, 30.

	sq.Push(writeRequest{frame: Frame{sid: 10}, seq: 1})
	sq.Push(writeRequest{frame: Frame{sid: 20}, seq: 1})
	sq.Push(writeRequest{frame: Frame{sid: 20}, seq: 2})
	sq.Push(writeRequest{frame: Frame{sid: 30}, seq: 1})

	// Current List: [10, 20, 30]
	// Next: 10

	// 1. Pop Stream 10 (seq 1). Stream 10 becomes empty and should be removed.
	// Next should move to 20.
	req, ok := sq.Pop()
	if !ok || req.frame.sid != 10 {
		t.Fatalf("Expected sid 10, got %v", req.frame.sid)
	}
	if _, exists := sq.streams[10]; exists {
		t.Error("Stream 10 should be removed")
	}
	// Remaining stream order: [20, 30].
	// Next should be 20.

	// 2. Pop Stream 20 (seq 1). Stream 20 has 1 left.
	// Next should move to 30.
	req, ok = sq.Pop()
	if !ok || req.frame.sid != 20 || req.seq != 1 {
		t.Fatalf("Expected sid 20 seq 1, got %v %v", req.frame.sid, req.seq)
	}

	// 3. Pop Stream 30 (seq 1). Stream 30 becomes empty and removed.
	// Next should wrap around to 20.
	req, ok = sq.Pop()
	if !ok || req.frame.sid != 30 {
		t.Fatalf("Expected sid 30, got %v", req.frame.sid)
	}
	if _, exists := sq.streams[30]; exists {
		t.Error("Stream 30 should be removed")
	}

	// 4. Pop Stream 20 (seq 2). Stream 20 becomes empty and removed.
	// List becomes empty.
	req, ok = sq.Pop()
	if !ok || req.frame.sid != 20 || req.seq != 2 {
		t.Fatalf("Expected sid 20 seq 2, got %v %v", req.frame.sid, req.seq)
	}
	if sq.beforeNext != nil || sq.tail != nil {
		t.Error("Expected empty ring")
	}
}

// TestShaperHeap_MemoryLeak checks Shaper Heap Memory Leak so a change cannot silently weaken
// the recorded regression contract.
func TestShaperHeap_MemoryLeak(t *testing.T) {
	// Verify the fix for memory leak in Pop
	h := &shaperHeap{}

	req := writeRequest{frame: Frame{sid: 1, data: make([]byte, 100)}}
	h.push(req)

	if len(*h) != 1 {
		t.Fatal("Heap len should be 1")
	}

	popped := h.pop()
	if popped.frame.sid != 1 {
		t.Fatal("Incorrect popped item")
	}

	if len(*h) != 0 {
		t.Fatal("Heap len should be 0")
	}
	if (*h)[:1][0].frame.data != nil {
		t.Fatal("vacated slot retained the frame payload")
	}
}

// TestShaperIsEmpty checks Shaper Is Empty so a change cannot silently weaken the recorded
// regression contract.
func TestShaperIsEmpty(t *testing.T) {
	sq := NewShaperQueue()
	if !sq.IsEmpty() {
		t.Fatal("ShaperQueue should be empty")
	}
	sq.Push(writeRequest{
		frame: newFrame(1, cmdPSH, 1),
	})
	if sq.IsEmpty() {
		t.Fatal("ShaperQueue should not be empty")
	}
}

// TestShaperQueueInsertMidRound checks that a new stream joins at the end of
// the current insertion order even when the cursor has already advanced.
func TestShaperQueueInsertMidRound(t *testing.T) {
	sq := NewShaperQueue()
	sq.Push(writeRequest{frame: Frame{sid: 11}, seq: 2})
	sq.Push(writeRequest{frame: Frame{sid: 11}, seq: 1})
	sq.Push(writeRequest{frame: Frame{sid: 22}, seq: 3})

	check := func(sid, seq uint32) {
		t.Helper()
		got, ok := sq.Pop()
		if !ok || got.frame.sid != sid || got.seq != seq {
			t.Fatalf("Pop = (%d, %d, %t), want (%d, %d, true)", got.frame.sid, got.seq, ok, sid, seq)
		}
	}
	check(11, 1)
	sq.Push(writeRequest{frame: Frame{sid: 33}, seq: 4})
	check(22, 3)
	check(33, 4)
	sq.Push(writeRequest{frame: Frame{sid: 44}, seq: 5})
	check(11, 2)
	check(44, 5)
	if !sq.IsEmpty() {
		t.Fatalf("scheduler still has %d pending requests", sq.Len())
	}
}

// TestShaperSequenceWrap verifies ordering when concurrent writes enqueue
// around the uint32 sequence boundary.
func TestShaperSequenceWrap(t *testing.T) {
	var requests shaperHeap
	for _, seq := range []uint32{1, ^uint32(0), 2, 0, ^uint32(0) - 1} {
		requests.push(writeRequest{seq: seq})
	}
	for _, want := range []uint32{^uint32(0) - 1, ^uint32(0), 0, 1, 2} {
		if got := requests.pop().seq; got != want {
			t.Fatalf("Pop sequence = %d, want %d", got, want)
		}
	}
}
