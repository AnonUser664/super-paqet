# Mixed-load latency and KCP memory costs

Baseline `f70f563`, partial-read candidate `028a431`, and pooled-buffer
candidate `a5edf9f`. Measurements ran on four physical performance cores on
one Linux laptop. Each test matrix held the shared reservation.

## Where the 30 ms tail came from

The standard UDP fixture ran 16 bulk streams split evenly between directions
and delivered 1,500 verified 128-byte echoes over a single smux v2 and KCP
carrier. KCP used 256-packet windows and a 10 ms update interval. In the two
baseline runs, the Linux UDP receive-buffer drop counters rose by 26,790
and 29,247. The KCP pipeline reported zero local output-queue drops. In
the slowest 20 echoes, median time to the client carrier call was 13.5 and
3 µs respectively, while end-to-end time exceeded 31 ms and timeout
retransmissions occurred during those requests.

Requesting 2 MiB socket buffers in the fixture eliminated receive-buffer
drops and KCP retransmissions in both reruns. Median bulk rate across
the two runs increased from 7.38 to 10.53 Gbit/s aggregate and median echo
p99 fell from 30.65 to 1.71 ms. Immediate ACKs by themselves left p99 over
30 ms and produced more receive-buffer drops in both runs. Enabling the
application's mux options alone reduced some tail latency, with large
variation and continued drops. The buffer setting isolates the loopback
fixture's local loss mechanism. Production raw socket loss and queueing
require separate measurements.

The CPU profiles of the loss-free fixture put 53–57% of samples in Linux
syscalls. Packing message vectors in the ordinary UDP adapter also cost CPU.
These profiles describe the fixture and do not attribute syscall time to
a particular production socket implementation.

## What changed in KCP

- A short read can hold the original pooled payload for the next read. This
  saves the full-segment copy into a scratch buffer when smux reads its small
  frame header. The session recycles the segment when its unread suffix is
  drained and allocates message scratch only for fragmented partial reads.
  The same receive-window reopening path runs when a segment leaves the queue.
- The packet pool stores fixed-size array pointers. It reconstructs a slice on
  checkout and accepts shortened payload slices with the original capacity.
  This removes the heap allocation for boxing the slice header on every return.

Four pinned runs per variant in each comparison gave these medians.

| Comparison | Header plus payload | Bytes and allocations per round | Mixed UDP bulk | Mixed echo p99 |
|---|---:|---:|---:|---:|
| Baseline for read comparison | 103.0 ns | 24 B, 1 alloc | 10.53 Gbit/s | 1.380 ms |
| Retain segment across reads | 93.1 ns | 24 B, 1 alloc | 10.61 Gbit/s | 1.343 ms |
| Partial-read control for pool comparison | 116.5 ns | 24 B, 1 alloc | 7.41 Gbit/s | 1.906 ms |
| Also store packet array pointers | 91.6 ns | 0 B, 0 allocs | 7.88 Gbit/s | 1.763 ms |

Both mixed comparisons used enlarged fixture buffers and the mux transport
write budget. The partial-read controls ran at different speeds in the two
matrices. The pool comparison included a speed shift across its own runs, so
its throughput and tail medians are directional observations. The allocation
count was stable in all four runs. The fixtures start and close private
loopback sessions and join their traffic workers before exit.

## Asymmetric WAN emulation

A private Linux network namespace imposed nominal 80 ms RTT and separate
60/10 Mbit/s caps. The delayed case injected zero loss and reordering.
The reordered case added 4 ms jitter, 0.3% loss and 1% reordering. Queue
limits were 320 forward and 80 reverse packets. Each row is the median of two
runs per variant. Each run measured 45 verified echoes, so its p99 represents
its single worst echo. Bulk counts application payload across both directions.

| Case | Baseline bulk | Candidate bulk | Baseline worst echo | Candidate worst echo |
|---|---:|---:|---:|---:|
| Delay and cap, unpaced | 12.18 Mbit/s | 12.23 Mbit/s | 840 ms | 990 ms |
| Delay, cap, loss and reorder, unpaced | 12.46 Mbit/s | 12.06 Mbit/s | 1,058 ms | 976 ms |
| Delay and cap, paced | 15.92 Mbit/s | 15.83 Mbit/s | 470 ms | 471 ms |
| Delay, cap, loss and reorder, paced | 13.93 Mbit/s | 13.74 Mbit/s | 621 ms | 653 ms |

The first emulation attempt timed out during the baseline with 4,096-packet
queues. The bounded queues completed the matrix. With the fixed 256-packet
window and pacing disabled, the narrow queue dropped roughly 16,000 to
24,000 packets per run. Using the existing KCP pacer at 6.4 MB/s forward and
0.85 MB/s reverse eliminated qdisc drops in the delay-and-cap runs and
reduced drops to around 170 per run with injected loss and reordering.
Paced echoes still waited hundreds of milliseconds and the delay-and-cap
runs still recorded timeout retransmissions. These experiments identify
queue control as the next WAN performance target. The fixture uses known
rate caps with fixed KCP windows, and the application uses an independent
adaptive controller in service.

## Verification and scope

The application and KCP test suites passed uncached with the race detector.
Vet passed across the application and both bundled Go modules. The regression
test exercises pooled partial reads, fragmented messages, and advertisement of
a reopened receive window. The source changes affect local KCP buffer ownership
and leave the outer packet handling outside the experiment.

All namespaces were temporary and loopback-only. The receipts under
`build/mixed-latency-HCJuKnZf/` preserve fixture source, commands, kernel
counters, profiles, binary hashes, the timed-out experiment, and the reruns.
These results qualify a local candidate. Production behavior and comparative
performance against other tunneling protocols remain unmeasured.
[Run samples and executable hashes](mixed-load-latency-evidence.json)
