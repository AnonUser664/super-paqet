# Production diagnostics

All six deployed isolation.1 instances keep warning-level logging and loopback-only `/metrics`
on port 29090, with profiling disabled. The finite systemd observer retains
bounded metric samples, process identity, kernel queue/drop/scheduling evidence
and warning journals. It never collects customer payloads or authentication
configuration. The final.1 release exports these fields; earlier opening.10 binaries do not.

The [30 October observer-only renewal](history/EXPLORATION-2026-10-30-RECOVERY.md#observer-only-production-renewal)
extends all six bounded jobs through **6 November 18:29 UTC**, preserving their
existing sample/journal directories and resource limits. Per-PID resource peaks
and kernel RSS high-water marks are now recorded. The compiled tunnel is now
isolation.1, adding readiness/sequence metrics,
progress-gated late capability retries and a per-peer pending-opening budget.
Explicit capability refusal remains terminal; late retry does not run on a dead
carrier without fresh delivery evidence. Generation/handoff ownership guards
avoid canceling adopted setup work. The
[rollout record](history/FLEET-ISOLATION1-2026-11-02.md) links exact qualification
and retained adverse attempts. `peer_pending_openings`,
`peer_pending_opening_limit` and `peer_opening_rejected_total` distinguish local
quota saturation from transport failure; names carry the `super_paqet_` prefix.
`peer.opening_capacity` warns at most once per ten seconds per peer. Warning
logging remains the production default; no per-packet log is added.

## Recovered opening disruptions

`errors_total` counts unsuccessful application handling. A successful retry can
hide an opening disruption from that total. `opening_transport_retries_total`
counts subsequent transport retry starts; the new counters describe failed
attempt phases independently of their eventual outcome:

| Counter suffix | Evidence | Interpretation limits |
| --- | --- | --- |
| `opening_syn_timeouts_total` | Stream SYN submission exhausted its deadline. | A locally blocked mux writer can cause this; it does not prove filtering. |
| `opening_receipt_timeouts_total` | Request write or receipt wait timed out before ACK2. | Could be ordered-carrier congestion, capacity or path interruption. |
| `opening_result_timeouts_total` | Result wait after ACK2 caused a retry. | Target delay and a full receive buffer can both delay this phase. |
| `opening_closed_attempts_total` | An unfinished opening saw EOF or a closed transport. | Peer shutdown and configuration changes can also close it. |

Each name has the `super_paqet_` prefix. Existing
`opening_capacity_retries_total` distinguishes receive-capacity retries from
physical-tuple failure evidence. These counters count attempts, not distinct
customers or proven network outages; phase totals need not equal retry starts.

`opening.retry_burst` emits one aggregate warning per observer interval when
retry starts reach at least 10 and at least approximately 1% of admissions.
It includes interval duration, accepted/retry deltas, active count and the four
phase deltas. Quiet intervals advance the baseline. Counter resets and observer
startup do not invent a historical burst. There are no per-customer or target
addresses in the event, and it does not label a cause as censorship.

## Per-carrier evidence

Outgoing and accepted carriers expose these existing transport snapshots:

- `session_acked_bytes_total`, `session_received_bytes_total` and
  `session_pending_bytes`: actual progress versus outstanding data.
- `session_retransmitted_segments_total` and
  `session_spurious_retransmissions_total`: retry evidence, not a direct estimate
  of packet loss or a diagnosis of filtering.
- `session_rtt_ms`, `session_rto_ms`, `session_rttvar_ms`: measured timing and the
  current retry budget.
- `session_send_queued`, `session_receive_queued`,
  `session_receive_reordered`, `session_pipeline_queued`: queue locations.

Each has the `super_paqet_` prefix and conversation/remote labels. Compare
within a process and carrier generation; migration can change endpoint labels.
A new label or counter reset is not a new loss. Existing receive-buffer capacity,
buffered bytes and blocked-state metrics help distinguish local backpressure
from loss of ACK/data progress. Kernel qdisc and softnet counters cover drops
that occur after successful injection. Missing kernel tools stay explicit.
Do not add worker and per-carrier drop counts together: they can describe the
same attempted output. A ten-second sampled snapshot can miss a shorter event.

## Release timing behavior

The corrected RTT sampler considers transmitted, live, unacknowledged sequences
before cumulative ACK processing retires them. It ignores retired duplicates,
unsent sequences and impossible future echoes, retains old-attempt bootstrap on
long links, and samples the last eligible echo in datagram order. Delivery and
packet layout are unchanged. The deployed adaptive controller and 200 ms learned
reordering ceiling are retained; 200 ms is a ceiling, not a fixed retry delay.

The unexplained 17:47 UTC retry cohort on 12 October is not retrospectively
classified by these new counters. Its old receipts remain valid. Use the added
phase and queue evidence to investigate any recurrence rather than claiming the
new metrics prove its cause.

## Recovery-readiness metrics — deployed in isolation.1

The 30 October exploration, deployed in the 2 November rollout, adds five
outgoing peer/session gauges, all prefixed
`super_paqet_peer_`: `migration_ready`, `migration_negotiating`,
`migration_declined`, `migration_failed_batches` and
`migration_retry_after_seconds`. A ready token permits attempting preservation;
it does not prove the path is healthy or that a restarted backend kept its state.
Failed batches is a bounded gauge for the current carrier, not a lifetime counter.
The backoff gauge is a minimum wait, not a promised retry time: fresh ACK progress
is also required. No bearer capability is exported. Recovery after exhausted
setup emits one `path.migration_restored` warning with conversation ID and failed
batch count. Ordinary successful initial setup stays at debug level.

The same release adds `super_paqet_session_send_buffer_front_sequence`,
`session_next_send_sequence` and `session_next_receive_sequence`, with the latter
two also prefixed `super_paqet_`. These snapshot existing KCP fields; there is no
new wire field, per-packet timestamp or automatic gap-triggered migration.
Increasing acknowledged-byte totals alongside a stationary sequence frontier
can justify closer investigation. The send-buffer front can be an acknowledged
tombstone waiting for cumulative retirement; it is not the oldest proven lost
segment or proof of application delivery. The receive frontier describes ordered
KCP queue admission, not customer socket consumption. All values wrap at uint32:
compare within the same process/conversation using modular sequence arithmetic.

## Observer process resource coverage — deployed 30 October

The observer upgrade retains resource peaks inside each
bounded `summary.json` `runs[pid]` entry: active forwards, RSS, descriptors and,
when available, heap, goroutines and opening bookkeeping. `resource_first_utc`,
`resource_last_utc` and `resource_samples` describe their actual coverage. Resuming
an older summary starts these new fields at upgrade time; it does not backfill a
current process from another process's global peak. Global peaks remain for
compatibility. Cross-check PID/start time when using a summary across host
reboots; PID reuse is not a durable process identity. This Python change is
separate from the compiled tunnel and is installed on all six hosts.

`kernel_peak_rss_kib` separately preserves Linux `VmHWM` for that process when
available. It can include an earlier same-PID peak before observer upgrade;
`peak_rss_kib` describes only observed samples within the resource coverage.
Neither field is a peak for a different PID or a durable identity across reboots.
