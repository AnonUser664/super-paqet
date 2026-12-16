//go:build linux

// File metrics.go: exports counters and bounded snapshots on a local HTTP server; liveness and
// byte attempts are not delivery proof.

package engine

import (
	"fmt"
	"github.com/xtaci/kcp-go/v5"
	"net/http"
	tkcp "paqet/internal/tnet/kcp"
	"runtime"
	"runtime/metrics"
	"strconv"
	"time"
)

// heapMetrics samples only the runtime counters exported by /metrics.
// Objects plus unused span space, free spans and released spans comprise HeapSys.
func heapMetrics() (objects, heapSys, collections, stacks uint64) {
	samples := [...]metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/memory/classes/heap/unused:bytes"},
		{Name: "/memory/classes/heap/free:bytes"},
		{Name: "/memory/classes/heap/released:bytes"},
		{Name: "/gc/cycles/total:gc-cycles"},
		{Name: "/memory/classes/heap/stacks:bytes"},
	}
	metrics.Read(samples[:])
	objects = samples[0].Value.Uint64()
	return objects, objects + samples[1].Value.Uint64() + samples[2].Value.Uint64() + samples[3].Value.Uint64(), samples[4].Value.Uint64(), samples[5].Value.Uint64()
}

// metrics exports process and carrier snapshots; expensive stream scans are bounded separately
// by mux telemetry.
func (e *Engine) metrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	receipts, pending := e.openings.counts()
	fmt.Fprintf(w, "super_paqet_opening_receipts %d\nsuper_paqet_opening_pending_targets %d\nsuper_paqet_opening_capacity_retries_total %d\nsuper_paqet_opening_reused_targets_total %d\n", receipts, pending, e.stats.OpenCapacityRetries.Load(), e.stats.OpenReused.Load())
	fmt.Fprintf(w, "super_paqet_path_recovery_attempts_total %d\nsuper_paqet_path_recovery_succeeded_total %d\nsuper_paqet_path_recovery_rejected_total %d\n", e.pathRecoveryAttempts.Load(), e.pathRecoverySucceeded.Load(), e.pathRecoveryRejected.Load())
	if e.diagnostics != nil {
		fmt.Fprintf(w, "super_paqet_log_dropped_total %d\n", e.diagnostics.dropped.Load())
	}
	for _, v := range []struct {
		name  string
		value int64
	}{
		{"active_connections", e.stats.Active.Load()}, {"accepted_total", e.stats.Accepted.Load()}, {"rejected_total", e.stats.Rejected.Load()},
		{"errors_total", e.stats.Errors.Load()}, {"opening_transport_retries_total", e.stats.OpenRetries.Load()}, {"sent_bytes_total", e.stats.Sent.Load()}, {"received_bytes_total", e.stats.Received.Load()},
		{"opening_syn_timeouts_total", e.stats.OpenSYNTimeouts.Load()}, {"opening_receipt_timeouts_total", e.stats.OpenReceiptTimeouts.Load()},
		{"opening_result_timeouts_total", e.stats.OpenResultTimeouts.Load()}, {"opening_closed_attempts_total", e.stats.OpenClosed.Load()},
		{"aborted_connections_total", e.stats.Aborted.Load()},
		{"server_sessions", e.stats.Sessions.Load()}, {"goroutines", int64(runtime.NumGoroutine())},
	} {
		fmt.Fprintf(w, "super_paqet_%s %d\n", v.name, v.value)
	}
	fmt.Fprintf(w, "super_paqet_config_revision %d\nsuper_paqet_config_reload_applied_total %d\nsuper_paqet_config_reload_rejected_total %d\n", e.revision.Load(), e.reloadApplied.Load(), e.reloadRejected.Load())
	degraded := 0
	if e.degraded.Load() {
		degraded = 1
	}
	fmt.Fprintf(w, "super_paqet_config_degraded %d\n", degraded)
	objects, heapSys, collections, stacks := heapMetrics()
	fmt.Fprintf(w, "super_paqet_stack_bytes %d\n", stacks)
	fmt.Fprintf(w, "super_paqet_heap_bytes %d\nsuper_paqet_heap_sys_bytes %d\nsuper_paqet_gc_total %d\n", objects, heapSys, collections)
	for _, outcome := range []struct {
		reason string
		count  int64
	}{
		{"canceled", e.stats.RelayCanceled.Load()},
		{"remote_reset", e.stats.RelayReset.Load()},
		{"eof", e.stats.RelayEOF.Load()},
		{"closed", e.stats.RelayClosed.Load()},
		{"io_error", e.stats.RelayIOError.Load()},
	} {
		fmt.Fprintf(w, "super_paqet_tcp_relay_ends_total{reason=%q} %d\n", outcome.reason, outcome.count)
	}
	stats := kcp.DefaultSnmp.Copy()
	names, values := stats.Header(), stats.ToSlice()
	for i, name := range names {
		fmt.Fprintf(w, "super_paqet_kcp_%s %s\n", name, values[i])
	}
	// Include accepted sessions as well as outgoing peers. Copy pointers under
	// the tuner lock so formatting and stream sampling do not delay control.
	e.tuneMu.Lock()
	connections := make([]*tkcp.Conn, 0, len(e.tuners))
	for c := range e.tuners {
		connections = append(connections, c)
	}
	e.tuneMu.Unlock()
	for _, c := range connections {
		if c.Session.IsClosed() {
			continue
		}
		state := c.UDPSession.TransportStats()
		graceActive, graceStarts := c.Session.RecoveryGraceStats()
		labels := fmt.Sprintf("conv=\"%d\",remote=%s", c.UDPSession.GetConv(), strconv.Quote(c.RemoteAddr().String()))
		// Warn-level production observers need actual delivery and retry evidence
		// for each logical carrier. Injection attempts and shared-worker counters
		// cannot distinguish a broken direction from ordinary application closure.
		// Reuse the snapshot already taken here; add no work to packet processing.
		for _, v := range []struct {
			name  string
			value uint64
		}{
			{"acked_bytes_total", state.AckedBytes}, {"received_bytes_total", state.ReceivedBytes},
			{"pending_bytes", state.PendingBytes}, {"retransmitted_segments_total", state.RetransmittedSegments},
			{"spurious_retransmissions_total", state.SpuriousRetransmissions},
		} {
			fmt.Fprintf(w, "super_paqet_session_%s{%s} %d\n", v.name, labels, v.value)
		}
		// Snapshot existing sequence fields only; no per-packet counter, scan,
		// timestamp, protocol extension or automatic migration decision is added.
		fmt.Fprintf(w, "super_paqet_session_send_buffer_front_sequence{%s} %d\nsuper_paqet_session_next_send_sequence{%s} %d\nsuper_paqet_session_next_receive_sequence{%s} %d\n", labels, state.SendBufferFront, labels, state.NextSendSequence, labels, state.NextReceiveSequence)
		grace := 0
		if graceActive {
			grace = 1
		}
		fmt.Fprintf(w, "super_paqet_session_recovery_grace_active{%s} %d\nsuper_paqet_session_recovery_grace_total{%s} %d\n", labels, grace, labels, graceStarts)
		fmt.Fprintf(w, "super_paqet_session_postprocessing_drops_total{%s} %d\n", labels, c.UDPSession.PostProcessingDrops())
		// This carrier owns these failed batch attempts even on a shared worker.
		// Export the existing atomic counter at scrape time so warning-level
		// production monitoring does not need expensive debug sampling.
		fmt.Fprintf(w, "super_paqet_session_local_output_drops_total{%s} %d\n", labels, c.UDPSession.LocalOutputDrops())
		fmt.Fprintf(w, "super_paqet_session_output_packets_total{%s} %d\nsuper_paqet_session_output_kcp_bytes_total{%s} %d\nsuper_paqet_session_control_packets_total{%s} %d\nsuper_paqet_session_ack_segments_total{%s} %d\nsuper_paqet_session_pending_credits{%s} %d\n", labels, state.OutputPackets, labels, state.OutputBytes, labels, state.ACKPackets, labels, state.ACKSegments, labels, c.Session.PendingCredits())
		capacity, buffered, blocked := c.Session.ReceiveBufferStats()
		waiting := 0
		if blocked {
			waiting = 1
		}
		fmt.Fprintf(w, "super_paqet_session_mux_receive_capacity_bytes{%s} %d\nsuper_paqet_session_mux_receive_buffered_bytes{%s} %d\nsuper_paqet_session_mux_receive_blocked{%s} %d\n", labels, capacity, labels, buffered, labels, waiting)
		canceled, resetDrops := c.Session.WriteCancellationStats()
		fmt.Fprintf(w, "super_paqet_session_mux_canceled_writes_total{%s} %d\nsuper_paqet_session_mux_abort_queue_drops_total{%s} %d\n", labels, canceled, labels, resetDrops)
		minWindow, maxWindow := c.Session.ReceiveWindowStats()
		for _, v := range []struct {
			name  string
			value int
		}{
			{"send_window", state.SendWindow}, {"remote_window", state.RemoteWindow},
			{"pending", state.Pending}, {"rtt_ms", int(state.SRTT)},
			{"rto_ms", int(state.RTO)}, {"rttvar_ms", int(state.SRTTVar)},
			{"send_queued", state.SendQueued}, {"receive_queued", state.ReceiveQueued},
			{"receive_reordered", state.ReceiveReordered}, {"pipeline_queued", state.PipelineQueued},
			{"forward_queue_ms", int(state.ForwardQueue)}, {"reverse_queue_ms", int(state.ReverseQueue)},
		} {
			fmt.Fprintf(w, "super_paqet_session_%s{%s} %d\n", v.name, labels, v.value)
		}
		if maxWindow > 0 {
			fmt.Fprintf(w, "super_paqet_session_receive_window_min{%s} %d\nsuper_paqet_session_receive_window_max{%s} %d\n", labels, minWindow, labels, maxWindow)
		}
	}
	view := e.view.Load()
	if view == nil {
		return
	}
	for name, p := range view.peers {
		peerName := strconv.Quote(name)
		fmt.Fprintf(w, "super_paqet_peer_pending_openings{peer=%s} %d\nsuper_paqet_peer_pending_opening_limit{peer=%s} %d\nsuper_paqet_peer_opening_rejected_total{peer=%s} %d\n", peerName, p.pendingOpenings.Load(), peerName, peerOpeningLimit(view.cfg), peerName, p.openingRejected.Load())
		// Snapshot slot membership before writing to a potentially slow HTTP client.
		p.mu.RLock()
		slots := append([]*slot(nil), p.slots...)
		p.mu.RUnlock()
		for i, s := range slots {
			labels := fmt.Sprintf("peer=%s,session=%s", peerName, strconv.Quote(strconv.Itoa(i)))
			suspect, probing := 0, 0
			if s.suspect.Load() {
				suspect = 1
			}
			if s.recoveryPending.Load() {
				probing = 1
			}
			fmt.Fprintf(w, "super_paqet_peer_carrier_suspect{%s} %d\nsuper_paqet_peer_carrier_recovery_pending{%s} %d\nsuper_paqet_peer_carrier_transport_failures_total{%s} %d\n", labels, suspect, labels, probing, labels, s.recoveryFailures.Load())
			blocked := 0
			if s.score.Load()&blockedCarrier != 0 {
				blocked = 1
			}
			fmt.Fprintf(w, "super_paqet_peer_carrier_opening_blocked{%s} %d\n", labels, blocked)
			c := s.conn.Load()
			ready, negotiating, declined, failed, retry := s.migrationReadiness(c, time.Now())
			fmt.Fprintf(w, "super_paqet_peer_migration_ready{%s} %d\nsuper_paqet_peer_migration_negotiating{%s} %d\nsuper_paqet_peer_migration_declined{%s} %d\nsuper_paqet_peer_migration_failed_batches{%s} %d\nsuper_paqet_peer_migration_retry_after_seconds{%s} %.3f\n", labels, ready, labels, negotiating, labels, declined, labels, failed, labels, retry)
			if c != nil && !c.Session.IsClosed() {
				fmt.Fprintf(w, "super_paqet_peer_conversation_id{%s} %d\nsuper_paqet_peer_source_port{%s} %d\n", labels, c.UDPSession.GetConv(), labels, s.network.Port)
				state := c.UDPSession.TransportStats()
				fmt.Fprintf(w, "super_paqet_peer_rto_ms{%s} %d\n", labels, state.RTO)
				minWindow, maxWindow := c.Session.ReceiveWindowStats()
				if maxWindow > 0 {
					fmt.Fprintf(w, "super_paqet_peer_receive_window_min{%s} %d\nsuper_paqet_peer_receive_window_max{%s} %d\n", labels, minWindow, labels, maxWindow)
				}
				fmt.Fprintf(w, "super_paqet_peer_send_window{%s} %d\nsuper_paqet_peer_pending{%s} %d\n", labels, state.SendWindow, labels, state.Pending)
				packet := c.CurrentPacket()
				packets, drops := packet.PacketStats()
				fmt.Fprintf(w, "super_paqet_peer_tx_queue_retries_total{%s} %d\n", labels, packet.TXQueueRetries())
				fmt.Fprintf(w, "super_paqet_peer_tx_queue_drops{%s} %d\n", labels, packet.TXDrops())
				fmt.Fprintf(w, "super_paqet_peer_capture_packets{%s} %d\nsuper_paqet_peer_capture_drops{%s} %d\n", labels, packets, labels, drops)
				fmt.Fprintf(w, "super_paqet_peer_streams{%s} %d\nsuper_paqet_peer_rtt_ms{%s} %d\n", labels, c.Session.NumStreams(), labels, c.UDPSession.GetSRTT())
			}
		}
	}
	e.tuneMu.Lock()
	packets := append([]observedPacket(nil), e.packetObservers...)
	e.tuneMu.Unlock()
	for _, observed := range packets {
		i, worker, packet := observed.index, observed.worker, observed.packet
		packets, drops := packet.PacketStats()
		fmt.Fprintf(w, "super_paqet_listener_tx_queue_retries_total{listener=\"%d\",worker=\"%d\"} %d\n", i, worker, packet.TXQueueRetries())
		fmt.Fprintf(w, "super_paqet_listener_tx_queue_drops{listener=\"%d\",worker=\"%d\"} %d\nsuper_paqet_listener_capture_packets{listener=\"%d\",worker=\"%d\"} %d\nsuper_paqet_listener_capture_drops{listener=\"%d\",worker=\"%d\"} %d\n", i, worker, packet.TXDrops(), i, worker, packets, i, worker, drops)
	}
}
