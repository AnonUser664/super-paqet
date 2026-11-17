//go:build linux

// File observe.go: samples carrier and listener state without taking ownership of accepted
// carriers' shared packet sockets.

package engine

import (
	"log/slog"
	"runtime"
	"time"

	kcplib "github.com/xtaci/kcp-go/v5"
	"paqet/internal/socket"
	"paqet/internal/tnet/kcp"
)

// observedPacket identifies a listener-owned worker socket for shared drop telemetry without
// taking ownership.
type observedPacket struct {
	// Listener/worker identities matching socket-scoped diagnostic labels.
	index, worker int
	// Non-owning listener packet reference used for telemetry; it must not be closed by an
	// accepted carrier.
	packet *socket.PacketConn
}

// observedSession copies controller estimates under the tuner lock before formatting
// diagnostics.
type observedSession struct {
	// Non-owning carrier reference retained for one diagnostic snapshot.
	conn *kcp.Conn
	// Copied controller estimates for formatting outside the tuner lock.
	minRTT, rate float64
	// Copied live send window in segments.
	window int
	// Allows bounded window/rate growth while learning a new path.
	startup bool
	// Copied capacity/loss estimates kept separate from live mutable controller state.
	peakRate, lossRatio float64
	// Hysteretic queue classification used to avoid reacting permanently to reorder/jitter
	// noise.
	congested bool
	// Forward-attributed queue growth used to distinguish congestion from reverse ACK pressure.
	queueSignal float64
	// Identifies packet-window-only control for a predominantly small-message lane.
	smallMessages bool
	// Direct local host queue pressure, distinct from the RTT queue inference.
	outputPressure bool
	// Exact input epoch for the copied controller decision. Live transport
	// statistics below may be newer, so logs must distinguish both snapshots.
	sampledAt                 time.Time
	sampledRTT, sampledRTTVar int32
	ackBudget                 float64
}

// observedState retains the previous carrier counters/time so periodic logs can report deltas
// instead of misleading totals.
type observedState struct {
	// Previous coherent carrier counters used for interval delivery/retry deltas.
	stats kcplib.TransportStats
	// Prior mux wait time and local output-drop counts used to calculate sample deltas.
	flowWait, pipelineDrops uint64
	// Exact soft output loss belonging to this logical carrier across moves.
	localOutputDrops uint64
	// Timestamp for delta/rate expiry calculations.
	at time.Time
}

// observe snapshots controller/listener state under ownership locks and reports sampled queue
// and delivery changes.
func (e *Engine) observe() {
	ticker := time.NewTicker(e.current().Log.duration)
	defer ticker.Stop()
	previous := make(map[*kcp.Conn]observedState)
	previousDrops := make(map[*socket.PacketConn]uint64)
	previousRetries := make(map[*socket.PacketConn]uint64)
	retryWarnings := openingRetryObservation{}
	retryWarnings.sample(time.Now(), &e.stats)
	for {
		select {
		case <-e.ctx.Done():
			e.log().Info("engine.stopping", "active", e.stats.Active.Load(), "errors", e.stats.Errors.Load(), "aborted", e.stats.Aborted.Load(), "log_dropped", e.diagnostics.dropped.Load())
			return
		case <-e.observeChanged:
			// The maps own references to sampled sessions and sockets. A live
			// switch out of debug mode stops the normal stale-entry sweep.
			if !e.log().Enabled(e.ctx, slog.LevelDebug) {
				clear(previous)
				clear(previousDrops)
				clear(previousRetries)
			}
			ticker.Reset(e.current().Log.duration)
		case now := <-ticker.C:
			if burst, ok := retryWarnings.sample(now, &e.stats); ok {
				// Successful fallback can hide a disruption from errors_total.
				// One aggregate event per observer interval keeps warning logs
				// useful without logging each customer's retry or target address.
				e.log().Warn("opening.retry_burst", "retry_delta", burst.retries, "accepted_delta", burst.accepted,
					"interval_ms", burst.elapsed.Milliseconds(), "active", e.stats.Active.Load(),
					"syn_timeouts", burst.syn, "receipt_timeouts", burst.receipt,
					"result_timeouts", burst.result, "closed_attempts", burst.closed)
			}
			if logger := e.log(); logger.Enabled(e.ctx, slog.LevelInfo) {
				logger.Info("engine.summary", "active", e.stats.Active.Load(), "accepted", e.stats.Accepted.Load(), "rejected", e.stats.Rejected.Load(), "errors", e.stats.Errors.Load(), "aborted", e.stats.Aborted.Load(), "sent_bytes", e.stats.Sent.Load(), "received_bytes", e.stats.Received.Load(), "goroutines", runtime.NumGoroutine(), "log_dropped", e.diagnostics.dropped.Load())
			}
			if !e.log().Enabled(e.ctx, slog.LevelDebug) {
				continue
			}

			e.tuneMu.Lock()
			connections := make([]observedSession, 0, len(e.tuners))
			for conn, c := range e.tuners {
				connections = append(connections, observedSession{
					conn: conn, minRTT: c.minRTT, rate: c.rate, window: c.window,
					startup: c.startup, peakRate: c.peakRate, lossRatio: c.lossRatio,
					congested: c.congested, queueSignal: c.queueSignal, smallMessages: c.smallMessages,
					outputPressure: c.outputPressure,
					sampledAt:      c.last, sampledRTT: c.previous.SRTT, sampledRTTVar: c.previous.SRTTVar,
					ackBudget: c.ackScheduleBudget,
				})
			}
			packets := append([]observedPacket(nil), e.packetObservers...)
			e.tuneMu.Unlock()
			livePackets := make(map[*socket.PacketConn]bool, len(packets))
			for _, observed := range packets {
				livePackets[observed.packet] = true
				packet := observed.packet
				total := packet.TXDrops()
				retries := packet.TXQueueRetries()
				if total != previousDrops[packet] || retries != previousRetries[packet] {
					e.log().Debug("packet.tx_queue", "listener", observed.index, "worker", observed.worker, "local", packet.LocalAddr().String(), "drops_total", total, "drops_delta", total-previousDrops[packet], "retries_total", retries, "retries_delta", retries-previousRetries[packet])
					previousDrops[packet] = total
					previousRetries[packet] = retries
				}
			}
			for packet := range previousDrops {
				if !livePackets[packet] {
					delete(previousDrops, packet)
					delete(previousRetries, packet)
				}
			}
			live := make(map[*kcp.Conn]struct{}, len(connections))
			for _, v := range connections {
				conn := v.conn
				if conn.Session.IsClosed() {
					continue
				}
				live[conn] = struct{}{}
				s := conn.UDPSession.TransportStats()
				waitCount, flowWait := conn.Session.FlowControlStats()
				creditPending := conn.Session.PendingCredits()
				hintsSent, hintsReceived := conn.Session.CreditHintStats()
				muxCapacity, muxBuffered, muxBlocked := conn.Session.ReceiveBufferStats()
				muxCanceled, muxResetDrops := conn.Session.WriteCancellationStats()
				minWindow, maxWindow := conn.Session.ReceiveWindowStats()
				drops := conn.UDPSession.PostProcessingDrops()
				localOutputDrops := conn.UDPSession.LocalOutputDrops()
				old := previous[conn]
				var txDrops any
				if packet, ok := conn.UDPSession.OutputPacketConn().(*socket.PacketConn); ok {
					// Accepted sessions share worker counters; this is socket
					// pressure and must not be summed as per-carrier packet loss.
					txDrops = packet.TXDrops()
				}
				seconds := now.Sub(old.at).Seconds()
				if old.at.IsZero() {
					seconds = e.current().Log.duration.Seconds()
				}
				previous[conn] = observedState{stats: s, flowWait: flowWait, pipelineDrops: drops, localOutputDrops: localOutputDrops, at: now}
				// A queued observer tick can precede the most recent tuner update.
				// Use wall monotonic age at formatting, not the stale tick time.
				var controllerAge int64 = -1
				if !v.sampledAt.IsZero() {
					controllerAge = max(0, time.Since(v.sampledAt).Milliseconds())
				}
				e.log().Debug("transport.sample", "conv", conn.UDPSession.GetConv(), "remote", conn.RemoteAddr().String(), "pacing_mbit", float64(s.PacingBytesPerSecond)*8/1e6, "startup", v.startup, "peak_mbit", v.peakRate*8/1e6, "loss_ratio", v.lossRatio,
					"delivery_mbit", float64(s.AckedBytes-old.stats.AckedBytes)*8/seconds/1e6, "estimate_mbit", v.rate*8/1e6,
					"output_pps", float64(s.OutputPackets-old.stats.OutputPackets)/seconds, "output_kcp_mbit", float64(s.OutputBytes-old.stats.OutputBytes)*8/seconds/1e6,
					"ack_pps", float64(s.ACKPackets-old.stats.ACKPackets)/seconds, "ack_segments_delta", s.ACKSegments-old.stats.ACKSegments,
					"mux_canceled_writes", muxCanceled, "mux_abort_queue_drops", muxResetDrops,
					"mux_receive_capacity_bytes", muxCapacity, "mux_receive_buffered_bytes", muxBuffered, "mux_receive_blocked", muxBlocked,
					"credit_pending", creditPending, "credit_hints_sent", hintsSent, "credit_hints_received", hintsReceived,
					"write_budget_bytes", s.WriteBudgetBytes,
					"rtt_ms", s.SRTT, "rttvar_ms", s.SRTTVar, "min_rtt_ms", v.minRTT, "rto_ms", s.RTO,
					// Late original ACKs can identify possible spurious retries.
					// Keep these separate from total retransmissions: random
					// loss, reorder and local queue drops need different fixes.
					"spurious_retransmit_delta", s.SpuriousRetransmissions-old.stats.SpuriousRetransmissions, "spurious_retransmit_total", s.SpuriousRetransmissions, "reorder_delay_ms", s.ReorderDelay,
					"carrier_output_drop_delta", localOutputDrops-old.localOutputDrops, "carrier_output_drops_total", localOutputDrops,
					"controller_sample_age_ms", controllerAge, "controller_rtt_ms", v.sampledRTT, "controller_rttvar_ms", v.sampledRTTVar, "controller_ack_budget_ms", v.ackBudget, "controller_window", v.window,
					"forward_queue_ms", s.ForwardQueue, "reverse_queue_ms", s.ReverseQueue, "transit_samples", s.TransitSamples, "congested", v.congested, "small_messages", v.smallMessages,
					"queue_signal_ms", v.queueSignal, "local_output_pressure", v.outputPressure, "peer_ack_delay_ms", s.PeerACKDelay,
					"send_window", s.SendWindow, "remote_window", s.RemoteWindow, "pending", s.Pending, "send_queued", s.SendQueued,
					"receive_queued", s.ReceiveQueued, "receive_reordered", s.ReceiveReordered, "pipeline_queued", s.PipelineQueued,
					"retransmit_delta", s.RetransmittedSegments-old.stats.RetransmittedSegments, "sent_delta", s.SentSegments-old.stats.SentSegments,
					"kcp_wait_ms", float64(s.WriteWaitNanoseconds-old.stats.WriteWaitNanoseconds)/1e6, "kcp_wait_count", s.WriteWaitCount-old.stats.WriteWaitCount,
					"mux_wait_ms", float64(flowWait-old.flowWait)/1e6, "mux_wait_count_total", waitCount,
					"stream_window_min", minWindow, "stream_window_max", maxWindow, "streams", conn.Session.NumStreams(), "tx_queue_drops", txDrops, "pipeline_drop_delta", drops-old.pipelineDrops)
			}
			for conn := range previous {
				if _, ok := live[conn]; !ok {
					delete(previous, conn)
				}
			}
		}
	}
}
