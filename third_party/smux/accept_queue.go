package smux

import (
	"io"
	"sync"
	"time"
)

const initialAcceptSlots = 8

// acceptQueue keeps the channel backlog limit while allocating slots only for
// streams that have arrived. recvLoop is the sole producer.
type acceptQueue struct {
	mu          sync.Mutex
	slots       []*stream
	head, count int
	ready, room chan struct{}
}

func newAcceptQueue() *acceptQueue {
	return &acceptQueue{ready: make(chan struct{}, 1), room: make(chan struct{}, 1)}
}

func signalAccept(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

func (q *acceptQueue) push(st *stream, done <-chan struct{}) {
	for {
		q.mu.Lock()
		select {
		case <-done:
			q.mu.Unlock()
			return
		default:
		}
		if q.count < defaultAcceptBacklog {
			if q.count == len(q.slots) {
				slots := make([]*stream, max(initialAcceptSlots, len(q.slots)*2))
				n := copy(slots, q.slots[q.head:])
				copy(slots[n:], q.slots[:q.head])
				q.slots, q.head = slots, 0
			}
			q.slots[(q.head+q.count)%len(q.slots)] = st
			q.count++
			signalAccept(q.ready)
			q.mu.Unlock()
			return
		}
		q.mu.Unlock()
		select {
		case <-done:
			return
		case <-q.room:
		}
	}
}

func (q *acceptQueue) pop() *stream {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.count == 0 {
		return nil
	}
	st := q.slots[q.head]
	q.slots[q.head] = nil
	q.head = (q.head + 1) % len(q.slots)
	if q.count == defaultAcceptBacklog {
		signalAccept(q.room)
	}
	q.count--
	if q.count > 0 {
		// Hand off to another waiter if more streams are ready.
		signalAccept(q.ready)
	} else if len(q.slots) > 4*initialAcceptSlots {
		q.slots, q.head = nil, 0
	}
	return st
}

func (q *acceptQueue) clear() {
	q.mu.Lock()
	q.slots, q.head, q.count = nil, 0, 0
	q.mu.Unlock()
}

func (s *Session) acceptCompact(deadline <-chan time.Time) (*Stream, error) {
	for {
		select {
		case <-s.die:
			return nil, io.ErrClosedPipe
		default:
		}
		if st := s.compactAccepts.pop(); st != nil {
			return &Stream{stream: st}, nil
		}
		select {
		case <-s.compactAccepts.ready:
		case <-deadline:
			return nil, ErrTimeout
		case <-s.chSocketReadError:
			return nil, s.socketReadError.Load().(error)
		case <-s.chProtoError:
			return nil, s.protoError.Load().(error)
		case <-s.die:
			return nil, io.ErrClosedPipe
		}
	}
}
