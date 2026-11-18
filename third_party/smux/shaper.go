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

// File shaper.go: orders data and bounded-priority controls without starving either class
// indefinitely.

package smux

import "sync"

// shaperHeap orders requests by class and then by sequence, including across
// uint32 wrap. Its typed operations keep writeRequest values off the heap.
type shaperHeap []writeRequest

// earlierWrite compares requests within one heap. Pending sequence numbers
// stay within half the uint32 range, so the signed difference handles wrap.
func earlierWrite(a, b writeRequest) bool {
	if a.class != b.class {
		return a.class < b.class
	}
	return int32(b.seq-a.seq) > 0
}

// push opens a slot and moves parents down until the new request fits.
func (h *shaperHeap) push(req writeRequest) {
	items := append(*h, writeRequest{})
	i := len(items) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if !earlierWrite(req, items[parent]) {
			break
		}
		items[i] = items[parent]
		i = parent
	}
	items[i] = req
	*h = items
}

// pop returns the root of a nonempty heap and clears the vacated slot so
// payload and write-owner references are released.
func (h *shaperHeap) pop() writeRequest {
	items := *h
	req := items[0]
	last := len(items) - 1
	replacement := items[last]
	items[last] = writeRequest{}
	items = items[:last]
	if last > 0 {
		i := 0
		for i < last/2 {
			child := 2*i + 1
			if right := child + 1; right < last && earlierWrite(items[right], items[child]) {
				child = right
			}
			if !earlierWrite(items[child], replacement) {
				break
			}
			items[i] = items[child]
			i = child
		}
		items[i] = replacement
	}
	*h = items
	return req
}

// shaperStream combines a pending stream's request heap and its entry in
// the round-robin ring. Empty streams leave the ring and return to the pool.
type shaperStream struct {
	requests shaperHeap
	next     *shaperStream
	sid      uint32
}

var shaperStreamPool = sync.Pool{
	New: func() any {
		return &shaperStream{requests: make(shaperHeap, 0, 16)}
	},
}

// shaperQueue schedules one request from each active stream per turn.
type shaperQueue struct {
	prioritizeControl bool
	control           shaperHeap
	controlBurst      int
	streams           map[uint32]*shaperStream
	// tail marks the insertion end. beforeNext precedes the next stream to
	// serve, so removing that stream needs no search.
	tail       *shaperStream
	beforeNext *shaperStream
	count      int
	mu         sync.Mutex
}

// NewShaperQueue creates the synchronized write scheduler.
func NewShaperQueue() *shaperQueue {
	return &shaperQueue{streams: make(map[uint32]*shaperStream)}
}

// Push adds a write request to the scheduler.
func (sq *shaperQueue) Push(req writeRequest) {
	sq.mu.Lock()
	defer sq.mu.Unlock()

	sq.count++
	if sq.prioritizeControl && req.class == CLSCTRL {
		sq.control.push(req)
		return
	}

	sid := req.frame.sid
	stream := sq.streams[sid]
	if stream == nil {
		stream = shaperStreamPool.Get().(*shaperStream)
		stream.sid = sid
		sq.streams[sid] = stream
		if sq.tail == nil {
			stream.next = stream
		} else {
			stream.next = sq.tail.next
			sq.tail.next = stream
		}
		// If the cursor pointed to the first stream (or the ring was empty),
		// keep it there when inserting after the old tail.
		if sq.beforeNext == sq.tail {
			sq.beforeNext = stream
		}
		sq.tail = stream
	}
	stream.requests.push(req)
}

// Pop serves up to 16 consecutive prioritized controls before giving an
// active stream a turn. Within each stream it preserves heap order.
func (sq *shaperQueue) Pop() (writeRequest, bool) {
	sq.mu.Lock()
	defer sq.mu.Unlock()

	if len(sq.control) > 0 && (sq.controlBurst < 16 || sq.tail == nil) {
		sq.count--
		sq.controlBurst++
		return sq.control.pop(), true
	}
	sq.controlBurst = 0

	if sq.beforeNext == nil {
		return writeRequest{}, false
	}
	stream := sq.beforeNext.next
	req := stream.requests.pop()
	sq.count--
	if len(stream.requests) > 0 {
		sq.beforeNext = stream
		return req, true
	}

	delete(sq.streams, stream.sid)
	if stream.next == stream {
		sq.beforeNext = nil
		sq.tail = nil
	} else {
		sq.beforeNext.next = stream.next
		if sq.tail == stream {
			sq.tail = sq.beforeNext
		}
	}
	stream.next = nil
	shaperStreamPool.Put(stream)
	return req, true
}

// IsEmpty checks if the shaperQueue is empty.
func (sq *shaperQueue) IsEmpty() bool {
	sq.mu.Lock()
	defer sq.mu.Unlock()
	return sq.count == 0
}

// Len returns the total number of writeRequests in the shaperQueue.
func (sq *shaperQueue) Len() int {
	sq.mu.Lock()
	defer sq.mu.Unlock()
	return sq.count
}
