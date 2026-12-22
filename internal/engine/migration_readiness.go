//go:build linux

// File migration_readiness.go owns sparse capability retries for each outgoing
// carrier. Setup failures must not permanently disable preservation on an
// otherwise healthy session; no customer or packet gets its own retry state.
package engine

import (
	"errors"
	"time"

	"paqet/internal/tnet/kcp"
)

// migrationNegotiationState belongs to a slot under migrationMu. The owner and
// carrier identity fence completions from a canceled staging generation.
type migrationNegotiationState struct {
	conn     *kcp.Conn
	owner    *peer
	running  bool
	declined bool
	failures uint32
	next     time.Time
	acked    uint64
}

// claim serializes setup and requires fresh ACK progress after a failed batch.
// Handoff may start setup immediately once the temporary owner has canceled;
// explicit protocol refusal stays terminal for the same carrier across owners.
func (m *migrationNegotiationState) claim(p *peer, c *kcp.Conn, now time.Time, acked uint64, initial bool) bool {
	if m.conn != c {
		*m = migrationNegotiationState{conn: c, owner: p}
	} else if m.owner != p {
		if m.owner != nil && m.owner.lifecycle().Err() == nil {
			return false
		}
		m.owner, m.running = p, false
	}
	if m.running || m.declined {
		return false
	}
	if !initial && m.failures > 0 && (now.Before(m.next) || acked <= m.acked) {
		return false
	}
	m.running, m.acked = true, acked
	return true
}

// migrationRetryDelay bounds control traffic during a long impairment. Each
// batch keeps the existing three attempts; later batches back off to five minutes.
func migrationRetryDelay(failures uint32) time.Duration {
	return min(5*time.Minute, 15*time.Second*time.Duration(uint64(1)<<min(max(failures, 1)-1, 5)))
}

// scheduleMigrationNegotiation uses the existing recovery ticker for retries.
// Healthy/ready carriers return before locking or collecting transport stats.
func (e *Engine) scheduleMigrationNegotiation(p *peer, s *slot, c *kcp.Conn, now time.Time, initial bool) {
	if c == nil || c.Session.IsClosed() {
		// Idle invalidation may clear the slot before its next connection.
		// Do not retain a dead mux/KCP object just for its old setup outcome.
		s.migrationMu.Lock()
		if s.conn.Load() == c {
			s.migrationSetup = migrationNegotiationState{}
		}
		s.migrationMu.Unlock()
		return
	}
	if c.Migration.Load() != nil || s.retired.Load() || p.lifecycle().Err() != nil || !p.configuration().PathRecovery.PreserveConnections {
		return
	}
	s.migrationMu.Lock()
	state := &s.migrationSetup
	if state.conn == c && state.owner == p && (state.running || state.declined || (!initial && state.failures > 0 && now.Before(state.next))) {
		s.migrationMu.Unlock()
		return
	}
	acked := c.UDPSession.TransportStats().AckedBytes
	if !state.claim(p, c, now, acked, initial) {
		s.migrationMu.Unlock()
		return
	}
	s.migrationMu.Unlock()
	e.launch(func() {
		err := e.negotiateMigration(p, c)
		acked := c.UDPSession.TransportStats().AckedBytes
		s.migrationMu.Lock()
		if state.owner != p || state.conn != c {
			s.migrationMu.Unlock()
			return
		}
		state.running = false
		restored := err == nil && c.Migration.Load() != nil && state.failures > 0
		failures := state.failures
		if errors.Is(err, errMigrationDeclined) {
			state.declined = true
			state.next = time.Time{}
		} else if err != nil {
			state.failures = min(state.failures+1, 32)
			state.acked = acked
			// Keep the existing backoff ceiling, but avoid synchronized retry batches.
			state.next = time.Now().Add(fullJitter(migrationRetryDelay(state.failures)))
		} else {
			state.next = time.Time{}
		}
		s.migrationMu.Unlock()
		if restored {
			e.log().Warn("path.migration_restored", "conv", c.UDPSession.GetConv(), "failed_batches", failures, "reason", "capability established after earlier setup failures")
		}
	})
}

// migrationReadiness copies bounded control state at scrape time. These gauges
// disclose readiness and backoff, never the bearer token or per-customer state.
func (s *slot) migrationReadiness(c *kcp.Conn, now time.Time) (ready, running, declined int, failures uint32, retrySeconds float64) {
	if c != nil && !c.Session.IsClosed() && c.Migration.Load() != nil {
		ready = 1
	}
	s.migrationMu.Lock()
	defer s.migrationMu.Unlock()
	m := &s.migrationSetup
	if m.conn != c {
		return
	}
	if m.running {
		running = 1
	}
	if m.declined {
		declined = 1
	}
	failures = m.failures
	if !m.next.IsZero() && ready == 0 && declined == 0 {
		retrySeconds = max(0, m.next.Sub(now).Seconds())
	}
	return
}
