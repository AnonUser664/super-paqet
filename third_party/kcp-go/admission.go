// File admission.go: limits unknown conversation allocation before acceptance to bound
// listener resource use.

package kcp

import (
	"fmt"
	"net"
	"sync/atomic"
)

// SessionAdmission shares an incoming-carrier budget across packet workers.
type SessionAdmission struct {
	maximum int64
	active  atomic.Int64
}

// NewSessionAdmission creates a fixed budget. A nonpositive maximum disables it.
func NewSessionAdmission(maximum int) *SessionAdmission {
	if maximum <= 0 {
		return nil
	}
	return &SessionAdmission{maximum: int64(maximum)}
}

func (a *SessionAdmission) acquire() bool {
	for {
		n := a.active.Load()
		if n >= a.maximum {
			return false
		}
		if a.active.CompareAndSwap(n, n+1) {
			return true
		}
	}
}

// ServeConnWithAdmission installs a shared incoming budget before receiving packets.
// Shared conversations require FEC to be disabled.
func ServeConnWithAdmission(block BlockCrypt, dataShards, parityShards int, conn net.PacketConn, multi bool, admission *SessionAdmission) (*Listener, error) {
	return ServeWorkerConn(block, dataShards, parityShards, conn, multi, admission, nil)
}

// ServeWorkerConn installs the listener's shared admission and transmit pools
// before receiving packets. The caller owns all the supplied packet sockets.
func ServeWorkerConn(block BlockCrypt, dataShards, parityShards int, conn net.PacketConn, multi bool, admission *SessionAdmission, transmit *TransmitPool) (*Listener, error) {
	return serveWorkerConn(block, dataShards, parityShards, conn, multi, admission, transmit, false)
}

// ServeCompactWorkerConn retains the same wire and window behavior with smaller
// per-session allocations, suitable for listeners with many light carriers.
func ServeCompactWorkerConn(block BlockCrypt, dataShards, parityShards int, conn net.PacketConn, multi bool, admission *SessionAdmission, transmit *TransmitPool) (*Listener, error) {
	return serveWorkerConn(block, dataShards, parityShards, conn, multi, admission, transmit, true)
}

func serveWorkerConn(block BlockCrypt, dataShards, parityShards int, conn net.PacketConn, multi bool, admission *SessionAdmission, transmit *TransmitPool, compact bool) (*Listener, error) {
	if multi && (dataShards != 0 || parityShards != 0) {
		return nil, fmt.Errorf("shared conversations require FEC disabled")
	}
	return serveConversationConn(block, dataShards, parityShards, conn, false, multi, false, admission, transmit, compact)
}

// SetMaxSessions limits allocation of session state before application Accept.
// Zero leaves upstream behavior unchanged. Existing sessions are not evicted.
func (l *Listener) SetMaxSessions(maximum int) { l.maxSessions.Store(int64(maximum)) }
