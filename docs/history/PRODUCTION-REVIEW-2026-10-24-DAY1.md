# First production-day review — 24 October 2026

The fleet is process-stable and the stream-retention fix is holding, but this is
**not an incident-free review**. France has substantial opening disruptions in
the morning and smaller retry bursts later. One of eighteen fresh forwarded
application checks fails. Reducing timeouts alone does not address the dominant
observed failure pattern, so no runtime/configuration/service/flag change is
made in this review. Temporary authenticated probes are owned and cleaned up.

## Window and deployed identities

The review starts with six-host snapshots at 20:04–20:05 UTC. Retained ten-second
observer samples cover approximately **00:02:43–20:12:39 UTC**, about twenty
hours after the fleet deployment, not a completed twenty-four-hour soak. All six
running/disk hashes match stalls.1:
`71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc`.
Tunnel PIDs match the [completed rollout](FLEET-STALLS1-EMERGENCY147-2026-10-24.md),
automatic restart counts are zero, config hashes match, and no tunnel cgroup
OOM event is present. All six health endpoints and bounded observers are active.
Warning logging/profiling settings remain unchanged. Xray/Nginx process
identities match the rollout; there is no evidence of another process restart
explaining the main failure window. This does not exclude in-process policy edits.

[Compact evidence](production-review-2026-10-24-day1.json) retains identities,
hourly counters, sampled focus windows, resource peaks, RTT distributions,
warning/error classifications, recovery timing and application results. Full
private snapshots and aggregates remain under `build/reviews/review-20261024T200441Z/`
and `build/review-day1-20261024/`. No customer payload or application credentials
are exported in the public receipt.

## Resource behavior and cleanup fix

| Host | Peak active forwards | Peak tunnel RSS MiB | Mean tunnel CPU cores |
|---|---:|---:|---:|
| Client .109 | 4,549 | 184.2 | 0.87 |
| Client .142 | 4,812 | 184.5 | 0.86 |
| Emergency .147 | 2 | 32.3 | 0.11 |
| Germany | 4,476 | 167.5 | 0.27 |
| Finland | 3,267 | 132.3 | 0.28 |
| France | 3,706 | 136.6 | 0.17 |

One CPU core means one second of tunnel cgroup CPU per elapsed second. The hosts
have other services; their CPU-pressure samples cannot be attributed entirely
to the tunnel. Busy client CPU intervals peak around 1.58/1.62 cores of four.
These traffic mixes do not qualify maximum link capacity or busy-user limits.
The emergency host has little traffic; idle stability is not customer-load proof.

At the initial snapshot, client .109 has **3,805 mux streams / 3,805 active forwards**,
and .142 **3,978 / 3,978**. The maximum sampled positive difference across the
period is only six/seven entries, consistent with concurrent counter sampling
rather than the previous roughly 150,000 retained entries per client. There is
no evidence that the old unbounded failed-opening leak has returned. Peak heap
is about 108/104 MiB on the busy clients, and dropped-log totals stay zero.

## Recovery events versus opening stalls

There is **one** source-port recovery after the post-deployment cutoff: .142 to
Finland, session 2, at **02:12:20 UTC**, source 44637 → 58585. Connections are
preserved. The probe begins at 02:12:20.418 and recovery logs at 02:12:20.794,
about **0.376 seconds later**. No failed recovery probe or unavailable migration
capability is recorded in this review window. The clients' larger lifetime
recovery totals include the earlier planned backend restarts and must not be
reported as twenty-hour spontaneous outages.

Many openings stall while the carrier still acknowledges some traffic. Across
the retained interval:

| Client | Accepted forwards | Transport retry starts | Handling errors |
|---|---:|---:|---:|
| .109 | 1,755,611 | 29,996 | 4,634 |
| .142 | 1,772,820 | 28,321 | 3,775 |

Retries and phase timeouts count attempts, not distinct users; one connection can
retry several times and later succeed. Aborted sockets are also not all tunnel
failures. The error/accepted ratios are approximately 0.264%/0.213% over this mix,
but the concentrated France failure interval is worse than those fleet-wide
averages suggest. No generic customer success-rate guarantee follows from them.

Most recorded handling errors and the largest retry bursts concern France around
**09:40–10:25 UTC**. At 10:16:32–33, three .109 France carriers and one .142 France
carrier close on mux keepalive timeout; their source tuples do not rotate in the
sampled record. The backend Xray processes do not restart. Several smaller later
bursts occur around 17:20–17:22, 18:35–18:36 and 19:58; .109 records 51 errors in
hour 17, while most later bursts eventually retry successfully.

During selected France incident minutes, sampled RTT rises into approximately
300–360 ms and RTO up to about 1.1 seconds. KCP acknowledged-byte counters keep
advancing in most ten-second lane samples, including all 24 sampled lane entries
in several bad minutes. Their remote window is nonzero and mux receive-blocked
flags are false in those samples. That evidence is consistent with **partial
delivery/ordered opening stalls**, rather than every event being a continuously
silent source tuple. Ten-second observations cannot reconstruct every shorter
gap, prove a particular head-of-line mechanism or establish filtering/censorship.

Finland separately accumulates **38,477 per-session local-output-drop counter
increments** over the interval; France has 136 and Germany zero. Do not add
these to overlapping worker/qdisc counters or call them unique lost customer
packets. This remains an output-pressure investigation, not a reason to blindly
rotate every tuple or enlarge global queues. Previous pacing/writer/queue
tradeoffs are in the [decision ledger](../EXPERIMENTS.md).

## Fresh application controls

All eighteen combinations of three clients × three countries × two protocols
are attempted using a separate loopback Xray client and the actual backend
credentials kept only in memory/stdin. Each check requires HTTP 200 and exactly
1,048,576 downloaded bytes. **17/18 pass**:

- Germany and Finland pass on every client.
- France Shadowsocks/Reality pass on .142 and emergency .147.
- France on .109 has a slow successful Shadowsocks transfer (13.95 seconds) and
  a Reality connect timeout at approximately eight seconds, before response data.

Subsequent backend-loopback controls bypass the tunnel and pass **10/10**:
three repetitions per France protocol, one per Germany/Finland protocol.
France loopback totals are about 0.125–0.138 seconds for Shadowsocks and
0.456–0.550 seconds for Reality. That argues against a persistent broken France
Xray/egress dependency at the time of the controls and is consistent with an
intermittent client carrier/path issue. These checks are sequential, not a
simultaneous packet capture, so they do not prove the exact cause of .109's
earlier timeout or exclude every transient external dependency.

All temporary client probe processes/directories are removed; backend controls
use an owned isolated process on a free loopback port and close it after each
check. Live Xray/Nginx/tunnel services and YAML are not changed or restarted.

## Timeout recommendation

| Setting | Current | What shortening would change | Decision from these observations |
|---|---:|---|---|
| `stalled_after` | 10 s | Earlier eligibility only after a qualifying continuous delivery/ACK silence; a 5 s setting could save about 5 s in that case. | Current runtime validates a minimum of 10 s. Lowering it needs code support and false-positive/slow-link qualification. It does not by itself fix ACK-progress masking. |
| `retry_interval` | 15 s | Earlier next candidate after an unsuccessful or continuing recovery; current validation minimum is 10 s. | No failed probe in this window, so no demonstrated benefit from shortening it. |
| `probe_timeout` | 5 s maximum | Gives up sooner on a slow candidate/control exchange. Successful probes return immediately. | Observed recovery already completes in 0.376 s. A smaller cap would not improve that event and can reject viable delayed/lossy candidates. |
| Opening budget | 15 s | Bounds new target/opening attempts, not an already established stream's recovery. | Lowering it can increase failed openings rather than fix a stall. The early receipt stage already tries siblings with a roughly 2 s / RTT-aware budget. |
| Mux keepalive timeout | 60 s in the deployed profile | Expires logical sessions and their established streams earlier. | Preserve it; it is a fallback teardown deadline, not a hitless recovery timer. |

The detector observes health every second. It intentionally ignores idle paths
and remote-zero-window flow control. `carrierHealth.observeCarrier` resets the
unacknowledged-data clock on **any** ACKed-byte progress; `pathHealth.observe`
also clears failed-opening evidence on ACK/opening progress. Reducing ten to
five seconds does not alter those evidence rules. The ten-second archive cannot
establish how often a five-second threshold would falsely rotate healthy paths.

The next priority is evidence and controlled qualification for **partial-progress
delivery/opening stalls**: distinguish ordered delivery from selective ACKs,
or bounded repeated missing receipts from unrelated healthy carrier traffic.
Keep zero-window/backpressure protections, target-result semantics, verified
fresh-path checks and held-stream integrity. A new detector must be tested under
transient loss, reordering, slow receivers, high RTT and busy mixed traffic before
promotion. A blanket timer reduction is not justified as the fix for this record.

## Collection correction and limits

The first France archive scan raced a normal live rotation: between reading
`.1` and opening `samples.jsonl`, the old live file moved to `.1`. That scan
therefore appeared to have a roughly two-hour late-day gap. Its failed coverage
attempt remains in the private receipts. Reopening all file descriptors first
and rerunning read-only recovers the complete France interval, with maximum
sample spacing about 10.01 seconds. The apparent gap is not reported as a
production outage. Other hosts' sample gaps peak around 10–11.7 seconds, with no
missing-metrics samples in the selected period.

Production remains unchanged. This review confirms process/resource stability,
the stream-cleanup result and successful preservation in one observed recovery;
it also explicitly preserves the remaining France failures and Finland pressure.
