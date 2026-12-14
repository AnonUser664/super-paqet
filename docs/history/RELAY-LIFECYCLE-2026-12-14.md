# Relay lifecycle and cleanup measurements, 14 December 2026

Local candidate `9694232` compared with master `6895b53`. No deployment or live
load test was performed. Release qualification on production hardware remains
open. The checks below measure local resource use and shutdown behavior.

## Findings and tradeoffs

A receiver that stopped reading after 64 KiB could keep a TCP writer parked
inside the relay copy. The existing cancellation select ran after the copy
returned. Removing the endpoint, closing the session and receiving a remote
reset each failed the one-second release check on the baseline.

The candidate registers cancellation before starting the copies. Closing the
owner aborts the stream and closes the TCP socket. An optional pointer in the
mux stream lets full closure bound pending TCP writes to 500 ms without an
idle watcher goroutine. A slow reader can lose remaining buffered bytes at that
deadline after full closure. Ordinary FIN imposes no drain limit. The tests
cover reading the queued response after reset and directional EOF separately.
New outcome counters and the observer summary are described in
[Diagnostics](../DIAGNOSTICS.md).

In a 1,024-pair loopback test both versions added 2,048 goroutines and 2,048
TCP descriptors. Both returned to their original descriptor counts after
teardown in all three runs. Median additional Go heap per idle pair rose from
4,058 to 4,341 bytes. This includes both endpoints and fixture objects. The
283-byte difference would be about 27 MiB at 100,000 pairs if it scaled
linearly. That extrapolation excludes kernel memory.

| Median of four runs per version | Baseline | Candidate |
|---|---:|---:|
| Opening and gracefully closing a short local relay | 37.16 µs | 37.58 µs |
| Allocated bytes per short relay | 3,412 | 3,613 |
| Allocations per short relay | 46 | 49 |
| Mixed aggregate bulk | 17.42 Gbit/s | 17.40 Gbit/s |
| Echo p50 | 177 µs | 176 µs |
| Echo p99 | 435 µs | 437.5 µs |

The short-relay comparison used checkpoint `36aaa9a`. Later changes affected
monitoring, sampling and UDP expiry. The mixed comparison used the final Go
source with eight bulk streams split evenly by direction and a 128-byte echo
stream. Each run included 250 ms of warmup and two seconds of measurement.
TCP loopback carried smux v2 with half-close. KCP, raw packet handling and WAN
delay were outside this fixture. Both versions verified transferred data.
The alternating order was ABBA ABBA on CPUs 0, 2, 4 and 6 with four Go
processors. Syscalls took 56.8% and 58.3% of the aggregate CPU samples
respectively, including fixture work. The observed rate and latency differences
were within run-to-run variation. These measurements do not establish a
production throughput improvement.

## Periodic maintenance

A synthetic 100,000-entry UDP map retained all entries while a second
goroutine waited for the sweep lock. Two groups of 80 scans per variant ran
in ABBA order. The old median wait was 978–981 µs. Releasing the lock and
yielding every 1,024 entries cut this to 8.2–8.4 µs. Median scan time stayed
near 1 ms. These are mutex waits during a scan, not end-to-end UDP latency.
The race test also replaces flows during removal and checks the exact cutoff.

Passive and established controllers can skip the session lock on ticks before
their 250 ms sample interval expires. With regular 50 ms ticks, four out of
five snapshots are avoidable. Startup still inspects current queues, and
closed sessions are removed before the early return. No gain in aggregate CPU
is claimed. Retired generation references are cleared after successful
cleanup. The monitoring server bounds scrape writes and idle connections.

## Local evidence

The ignored directories below are relative to `build/reviews/` in the lifecycle
worktree. Logs include commands and hashes of separately built fixture
executables. The benchmark sources and CPU profiles stay alongside their runs.
The machine-wide lock covered each matrix. Sockets were local to the fixtures.
No persistent services, network namespaces or firewall rules were required.

- `relay-before-i4s2utkq` records the three baseline failures.
- `relay-first-wfo1tfta` and `relay-race-gi3i0dk5` retain the first fixes and race checks.
- `lifecycle-cost-7798ywht` records the short-connection comparison.
- `resource-compare-_c6m96ng` holds the expiry, idle and mixed-load comparisons.
- `suite-x24xdh7c` records the Go application and smux race suites, KCP tests
  and vet for all three modules.
- Earlier attempts remain in `relay-before-nm_u89re` (fixture scope error),
  `lifecycle-cost-nd4febw5` (the harness initially rejected EOF) and
  `suite-da4b137h` (Go discovered receipt sources as separate packages).
  A local module boundary now isolates the saved fixtures from package discovery.
- `final-check-o0neehus` records ten race-enabled repetitions of the focused
  regressions, a successful CLI build and help invocation, and 37 passing
  Python tooling tests.
