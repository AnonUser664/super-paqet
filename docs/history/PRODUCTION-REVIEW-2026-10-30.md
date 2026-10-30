# Production application review — 30 October 2026

The tunnel processes are stable after nearly seven days. There is no observed
return of the failed-opening stream leak, tunnel crash, tunnel OOM, configuration
drift or sustained CPU saturation. The review also finds a reproducible recovery
handoff bug. It is fixed and tested **locally only**; production remains on
stalls.1 with the same configuration and processes. External application and
network interruptions are recorded separately, not counted as tunnel crashes.

[Sanitized evidence](production-review-2026-10-30.json) contains current identities,
resource windows, hourly counters, recovery classifications and local checks.
Private snapshots are under `build/reviews/review-20261030T164032Z/`; aggregation,
failed/passing tests and isolated namespace receipts are under
`build/review-week-20261030/`. No production traffic generator or profiler is run.

## Scope and current runtime

All six hosts have the expected running/disk SHA-256:
`71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc`.
Runtime source remains `89e1a5b6fc0c5e1848e1cb201dd2db7eb0694027`.
Their PIDs/start times match the completed fleet rollout, services are enabled,
health endpoints pass, automatic restart counts are zero, and configs match the
24 October review. Tunnel cgroup memory events and dropped-log totals are zero;
no rejected/degraded reload is observed. Warning logging stays enabled and
profiling stays disabled. No tunnel, Xray, Nginx, WARP, flags or settings are
changed by this review. A closing six-host recheck also passes with the same
hashes/PIDs and no increase in error or opening-retry counters since the initial
snapshot. It is a liveness/metrics check, not an authenticated application probe.

Journals are requested for seven days, with no 40,000-row cap reached. Retained
raw ten-second samples cover only approximately **24–31 hours**, depending on
host, because rotation is size bounded. Every file is pinned before parsing to
avoid the rotation race found in the day-one collection. The retained current-PID
windows have no missing metrics, counter resets or gaps exceeding fifteen
seconds. Lifetime counters and journals support a longer process history but do
not recreate missing detailed samples. Observer summary global peaks include
older executable PIDs and must not be called current-release resource peaks.

## Resources and connection cleanup

| Host | Current active forwards | Retained peak forwards | Peak RSS MiB | Mean tunnel CPU cores |
|---|---:|---:|---:|---:|
| Client .109 | 3,637 | 4,657 | 201.7 | 0.905 |
| Client .142 | 3,402 | 4,851 | 201.1 | 0.918 |
| Emergency .147 | 0 | 3 | 33.2 | 0.118 |
| Germany | 3,677 | 4,542 | 215.1 | 0.299 |
| Finland | 2,046 | 3,832 | 141.9 | 0.274 |
| France | 1,338 | 2,547 | 118.6 | 0.191 |

Peak RSS and CPU means are calculated within each host's retained window, not a
common whole-week interval. Busy-client CPU intervals peak at about 1.64/1.70
cores of four. Current RSS is lower than its retained peak. Hourly memory and
goroutine counts vary with live connections rather than showing unbounded
accumulation. File descriptors remain close to active connections: maximum
sampled client excess is 51/56. Backend pending-opening/receipt counts also drain
instead of accumulating continuously. This is evidence against the prior leak,
not a mathematical proof that every possible leak is absent.

At the snapshot, .109 has 3,636 mux streams for 3,637 active forwards, and .142
3,402 for 3,402. The largest sampled positive difference is 18/9 entries, consistent
with counter sampling during churn rather than the previous roughly 150,000
retained failed openings. Each busy client accepts about 2.2–2.3 million forwards
in its retained window, and about 13.4/14.8 million over its current process
lifetime. Accepted forwards are not distinct users or successful deliveries.
Emergency .147 remains mostly idle and supplies no busy-load qualification.
No new maximum-throughput or 100,000-connection acceptance is claimed.

## Recovery findings and local fix

After the post-rollout cutoff of 24 October 00:02:42 UTC, the two busy clients log
**112 completed source-port recoveries**: 56 preserve connections and 56 replace
carriers. Replacement reasons are 37 `capability_unavailable`, nine
`capability_check_failed`, seven `carrier_closed`, and three `no_live_carrier`.
Those counts exclude the planned rollout recoveries. Failed probes and six
post-move early-stall warnings also occur; a fresh tuple is not guaranteed to
survive a wider network outage. These events do not establish censorship as the
cause of every failure.

Code review finds a concrete ownership bug in replacement recovery:

1. The temporary candidate peer starts background migration-token negotiation.
2. Its ping can succeed before the token reply arrives.
3. Recovery installs its carrier into the lasting peer, then closes the temporary
   peer. This correctly cancels temporary work but also cancels token negotiation.
4. The carrier remains usable for ordinary forwarding with no migration token.
   A subsequent outage can therefore replace its established connections.

The new deterministic regression holds the initial token reply until temporary
owner cancellation. It fails against the original production code and passes
with the fix. Production logs are consistent with this failure mode, including
repeated missing-capability fallbacks after earlier replacement recoveries, but
they do not prove this mechanism caused every missing-capability event.

The local fix resumes bounded negotiation under the lasting peer after temporary
cleanup, only for a replacement with preservation enabled and no token. Existing
tokens/epochs and adopted carriers are retained. No packet loop, retransmission
parameter, opening deadline or throughput setting changes. Cancellation and
atomic first-install behavior remain in force. It does not add infinite retry:
three failed initial/live-owner attempts can still leave a carrier without a
token. A healthy legacy peer's explicit refusal stops its negotiation invocation;
a handoff can start one further bounded invocation if no token exists.

Local qualification uses candidate SHA-256:
`c1c5f9216eee89ce35b3256bae817163d84a43f00d3c09adabc711738ed32ed7`.

- Final regression against an overlay of original source fails as expected;
  twenty race-enabled repetitions with the fix pass. Disabled/already-ready
  handoff guards pass. Full application-module race tests and `go vet` pass.
- Two isolated raw-packet checks pass against the exact deployed backend binary:
  repeated established-carrier failure, and failure of all four established
  carriers. Both use adaptive/null/SA-SA, four independent sources, two backend
  workers, 80 ms RTT, ten-second stall detection and sequenced 16 KiB exchanges.
- Both retain four established streams with zero held-stream errors, retain the
  logical conversations and healthy siblings, verify the flag/sequence contract,
  and remove owned firewall rules/namespaces while preserving unrelated rules.
  Each has 176 successful healthy-path exchanges. Source change is sampled about
  11.97–11.98 seconds after fault injection. Repeated failure produces two moves;
  four-carrier failure produces four moves.

The raw checks qualify normal preserving recovery and compatibility; the
unit regression specifically exercises the canceled-negotiation handoff. Nested
KCP/smux code is unchanged; their complete module suites and a new bulk throughput
matrix are not rerun. There is no claimed throughput gain or production rollout.

## Remaining improvements, without speculative tuning

- **Capability readiness:** resumable or sparse, progress-triggered renegotiation
  could recover from all three setup attempts failing. Add explicit readiness
  metrics and preserve terminal refusal, epoch safety and lifecycle cancellation.
  The selected handoff fix does not solve every long-lived missing-token case.
- **Partial progress:** the detector resets its clock on any acknowledged bytes.
  Ordered delivery/opening receipts can stall while unrelated ACKs advance.
  Diagnose ordered frontiers/oldest genuinely unacknowledged transmitted data
  and separate target-dial delay from transport failure. Validate false positives
  under reordering, pacing, idle traffic and receiver backpressure before enabling
  a stronger detector. This review does not enable one or lower the timeouts.
- **Finland local output pressure:** 88,982 per-session soft-output-drop increments
  appear over its roughly 31-hour window. The corresponding listener counter
  increases by the same amount; these overlap and must not be added. France has
  34 such increments; other hosts have none in their retained windows. KCP can
  retransmit local losses, but they cost latency/work. There is no sampled capture
  or postprocessing overflow. Identify transient injection/queue pressure before
  changing global buffers or pacing. CPU saturation is not established.
- **Bounded abort queue:** .142 currently exposes 111 historical abort-queue drops
  on one Germany carrier, with no increase in its retained window. Monitor future
  growth; the snapshot does not establish an ongoing cleanup failure.

Kernel evidence separately includes Xray OOM kills on Germany/Finland and WARP
OOM kills on France, plus multi-process soft-lockup warnings on .109 involving
Nginx, vmtoolsd and a tunnel thread. These are important host/dependency events,
not proof of a tunnel userspace deadlock or tunnel memory leak. No changes to
those services are attempted. Current tunnel cgroup OOM events remain zero.

The original five bounded observers expire **30 October at 21:53 UTC**; .147
expires **31 October at 00:00 UTC**. Their deadlines are not extended in this
review. Existing files survive expiry, but fresh ten-second collection stops.
The source fix is a tested local candidate; deploying it requires a separate
rollout and validation of the new running executable identities.
