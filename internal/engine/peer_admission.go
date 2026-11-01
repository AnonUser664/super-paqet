//go:build linux

// File peer_admission.go bounds unfinished local openings before they consume
// shared process slots, sockets, goroutines or mux state. It adds no work to an
// established flow's packet/relay path and does not classify network failures.
package engine

import "time"

// peerOpeningLimit leaves room for other outgoing peers when one route stops
// answering. The automatic ceiling is a quarter of the connection budget for
// the usual three-peer client, capped at 4096 unfinished openings. A one-peer
// engine keeps its old admission ceiling; there is no other route to isolate.
// Explicit limits are useful for very high RTT/opening-rate deployments. Reload
// affects future reservations without aborting already admitted openings.
func peerOpeningLimit(cfg *Config) int64 {
	if cfg.Limits.PendingOpeningsPerPeer > 0 {
		return cfg.Limits.PendingOpeningsPerPeer
	}
	if len(cfg.Peers) <= 1 {
		return cfg.Limits.Connections
	}
	return max(1, min(4096, cfg.Limits.Connections/int64(len(cfg.Peers)+1)))
}

// acquireForward reserves an unfinished-opening slot before global admission.
// Rejection is immediate instead of queueing work behind a failed peer. Release
// the peer reservation as soon as opening succeeds or fails, while a successful
// relay retains its ordinary global active slot. TCP and UDP share this budget.
func (e *Engine) acquireForward(p *peer, name string) bool {
	limit := peerOpeningLimit(e.current())
	for {
		pending := p.pendingOpenings.Load()
		if pending >= limit {
			e.stats.Rejected.Add(1)
			rejected := p.openingRejected.Add(1)
			// Saturation is logged at most once per ten seconds per peer. Metrics keep
			// every rejection; diagnostics do not amplify an unavailable-route storm.
			now := time.Now().UnixNano()
			last := p.openingWarnAt.Load()
			if now-last >= int64(10*time.Second) && p.openingWarnAt.CompareAndSwap(last, now) {
				e.log().Warn("peer.opening_capacity", "peer", name, "pending", pending, "limit", limit, "rejected_total", rejected)
			}
			return false
		}
		if p.pendingOpenings.CompareAndSwap(pending, pending+1) {
			if e.acquire() {
				return true
			}
			p.pendingOpenings.Add(-1)
			return false
		}
	}
}
