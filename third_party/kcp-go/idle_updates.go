package kcp

import "time"

// PauseIdleUpdates lets a carrier stop scheduling full flushes when it has no
// outstanding data, feedback, or window probes. I/O wakes it when any of those
// become pending. Independent ACK and keepalive deadlines still run.
func (s *UDPSession) PauseIdleUpdates() {
	s.mu.Lock()
	s.pauseIdleUpdates = true
	s.mu.Unlock()
}

func (k *KCP) needsUpdate(waitsnd int) bool {
	return waitsnd > 0 || len(k.acklist) > 0 || k.probe != 0 || k.rmt_wnd == 0
}

// resumeUpdateLocked schedules the first flush after an idle period. Only a
// mutation under the session lock can create work and arm this deadline.
func (s *UDPSession) resumeUpdateLocked() {
	if !s.pauseIdleUpdates || !s.updateDue.IsZero() || s.isClosed() || !s.kcp.needsUpdate(s.kcp.WaitSnd()) {
		return
	}
	s.updateDue = time.Now().Add(time.Duration(s.kcp.interval) * time.Millisecond)
	SystemTimedSched.Put(s.update, s.updateDue)
}
