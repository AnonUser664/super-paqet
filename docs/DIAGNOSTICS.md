# Diagnostics

Configure a loopback `metrics` bind to expose `/healthz` and `/metrics`.
`profiling: true` also enables `/debug/pprof/` there. Health shows local
engine state. Use an end-to-end payload check for target reachability.
See [Configuration](CONFIGURATION.md#logging-and-reload) for logging.

## Interpret deltas during a known workload

Metrics use the `super_paqet_` prefix. Take samples on both ends and compare
deltas for the same process, carrier and workload period.

| Signal | What to check |
|---|---|
| `config_revision`, `config_degraded`, reload counters | Confirm that a requested config actually applied. Degraded rollback also appears in health and logs. |
| `active_connections`, `server_sessions`, `accepted_total`, `rejected_total` | Separate application streams from KCP carriers. Check per-peer pending-opening caps and process or listener admission. |
| `opening_syn_timeouts_total`, `opening_receipt_timeouts_total`, `opening_result_timeouts_total` | Locate the stage where an opening stalled. Test the target service separately before attributing the stall to transit. |
| `tcp_relay_ends_total` by reason, `aborted_connections_total` | Distinguish cancellation, EOF, reset, closure and I/O failure. Correlate with target restarts and generator shutdown. |
| `session_acked_bytes_total`, `session_received_bytes_total`, send/receive sequence frontiers | Check carrier progress in each direction and whether the ordered send frontier is moving. Selective ACK progress can coexist with a blocked stream. |
| `session_rtt_ms`, `session_rto_ms`, `session_retransmitted_segments_total` | Rising delay and retries indicate transport pressure. Compare on both ends and inspect local queues before attributing loss to the network. |
| `session_pipeline_queued`, `session_send_queued`, `session_mux_receive_blocked` | Separate outgoing postprocessing backlog, reliable send backlog and mux receive backpressure. |
| `session_postprocessing_drops_total`, `session_local_output_drops_total`, listener capture/TX drops | Identify the stage losing packets. Shared worker totals and per-carrier totals can overlap. |
| `peer_migration_ready`, `peer_carrier_suspect`, `path_recovery_*_total` | Check recovery readiness, attempts and outcomes. Verify held application data to confirm preservation. |
| `heap_bytes`, `heap_sys_bytes`, `stack_bytes`, `goroutines`, `gc_total` | Compare Go memory against process RSS and swap, descriptor use, CPU and cgroup/kernel memory. Capture ramp, steady state and drain. |

Wire output includes control packets and retransmissions. Measure delivered
application bytes for goodput. Full metrics scrapes enumerate live carriers,
so choose cadence deliberately when profiling thousands of sessions. Bounded
logging can drop records when its consumer lags. Inspect `log_dropped_total`.
For reproduction and workload gates, see [Testing](TESTING.md).
