# Experiment decisions and remaining paths

Read this before repeating a tuning idea. “Accepted” describes source selected
at its recorded checkpoint; current deployment is in [STATUS.md](STATUS.md).
Detailed receipts retain binary hashes, workload settings, failures and scope.
Compact local artifacts are recoverable through [ARTIFACTS.md](ARTIFACTS.md).

| Approach | Outcome and reason | Detailed record |
|---|---|---|
| Per-peer unfinished-opening admission | Baseline unanswered peer exhausts global slots and rejects a healthy peer. Candidate bounds local TCP/UDP pending openings before global admission; repeated race/fault/reload tests pass, no established packet-path work. Deployed as isolation.1 after finite exact-package and six-host gates; healthy high-concurrency bursts can need an explicit ceiling. France itself recovered after a confirmed WARP OOM/restart without flags changes. | [Incident and qualification](history/FRANCE-INCIDENT-2026-11-02.md) |
| Preserve original raw packet behavior while rewriting the engine | Retained the packet encoder/capture/injection contract; removed SOCKS and added multi-peer forwarding, lifecycle ownership and reload. Changing flag profiles remains an explicit deployment choice. | [Architecture](ARCHITECTURE.md), [transport](TRANSPORT.md) |
| Independent source ports and established-stream migration | Selected four independently owned client slots, verified fresh tuple before moving the same KCP/mux state. Source/return blocking preserves held bytes; backend process loss or application restart cannot be reversed. | [Migration](history/MIGRATION-2026-10-07.md), [carrier recovery](history/CARRIER-RECOVERY-2026-10-07.md) |
| Opening receipt/retry/commit handling | Selected bounded retry of an unfinished opening, deduplicated target ownership and explicit commit; avoid reconnecting targets after an ambiguous successful commit. | [Opening fix](history/OPENING-FIX-2026-10-09.md), [deployment](history/OPENING-DEPLOYMENT-2026-10-12.md) |
| Owned write snapshots and exp2 integration | Selected ownership/lifetime fixes with deterministic mutation/cancellation coverage and combined integrity/recovery tests. A caller cannot recycle bytes while an asynchronous writer still owns them. | [Integration](history/INTEGRATION-REVIEW-2026-10-08.md) |
| Exp1 stream-read batching | Completed the unfinished alternative, then excluded it from the selected runtime: finite end-to-end tradeoffs did not justify adding stream-read batching. Source history and adverse workloads remain available. | [Exp1 decision](history/INTEGRATION-REVIEW-2026-10-08.md) |
| Receive processing and direct TCP reads | Useful selected paths reduce unnecessary copying/processing while retaining ownership and bounded scratch. Some faster admission/packing variants worsened mixed latency and were rejected. | [Receive](history/RECEIVE-PATH-2026-10-08.md), [latency](history/LATENCY-2026-10-08.md) |
| More capture workers everywhere | Two-worker paths have explicit functional/recovery/reload coverage. More workers are not universally faster; fanout and shared-output contention matter. Retain explicit placement/worker counts in receipts. | [Multiworker audit](history/MULTIWORKER-2026-10-08.md) |
| Cached raw-send callback | Removed allocations and improved one clean bulk screen, but pooled-pressure tail/mean latency failed. Favorable pinned placement did not clear the default WAN case. Not promoted. | [Consolidation decision table](history/CONSOLIDATION-2026-10-13.md), [exploration journal](history/EXPLORATION-2026-10-12.md) |
| Private per-carrier output sockets | Clean download gain and passing migration tests came with mixed-load throughput, CPU and latency penalties. Rejected as the default. | [Private writer screen](history/private-writer-screen-2026-10-12.json), [equal offered work](history/private-writer-matched-2026-10-12.json) |
| Shared-output scaffold plus callback | Native/functional screens passed; WAN tail worsened and a longer callback-only run timed out. Not promoted. | [Shared-output qualification](history/shared-output-qualification-2026-10-12.json) |
| Larger learned reorder ceiling (750 ms) | Some successful bodies were faster, but new timeouts failed acceptance. Retain 200 ms learned ceiling rather than discarding failed requests from the comparison. | [Ceiling screen](history/reorder-ceiling-screen-2026-10-12.json) |
| Retaining pacing feedback under reduced sending | A model reproduced learning the sender's own rate cap. Combined WAN gains did not survive equal-work latency gates; capacity-step qualification remained unfinished. Not selected. | [Pacing model/native](history/pacing-feedback-native-2026-10-12.json), [remaining gates](history/combined-pacing-remaining-2026-10-12.json) |
| ACK RTT eligibility and pre-UNA batch scan | Selected valid transmitted-segment timing evidence before cumulative retirement, with arrival-order echo selection. Retired evidence could inflate RTO; strict latest-only bootstrap and newest-echo variants failed WAN tests. | [Final tradeoffs](history/FINAL-PASS-2026-10-13.md), [ACK regression](history/ack-batch-regression-2026-10-12.json) |
| Separate ACK exploration branch | Selectively retained measurement/reproduction tools. The branch mixed several executable identities; its large matrix did not qualify its final binary. Unqualified transport changes were excluded. | [Selective review](history/EXPLORATION-REVIEW-2026-10-13.md), [original journal](history/archive/exp-ack-20261013/EXPLORATION-2026-10-13.md) |
| Average ACK bandwidth as the clean asymmetry bottleneck | Not supported in the measured 50/10 Mbit/s, 80 ms case: average return ACK load was tiny. Clean useful rates were roughly 80% of their respective caps; repeated sends and impairment costs remain questions. | [ACK accounting](history/ACK-BUDGET-2026-10-13.md), [upload](history/ASYMMETRIC-UPLOAD-2026-10-13.md) |
| Packet flags and target-service isolation | Earlier S/PA paths became unreliable; SA/SA passed the recorded country rollouts. Missing assigned IPs, backend target refusals, DNS/WARP and Reality handshake dependencies were isolated separately. No claim of universal filter evasion. | [France](history/FRANCE-PATH-2026-10-16.md), [Finland](history/FINLAND-233-PATH-2026-10-16.md), [Germany](history/GERMANY-PATH-2026-10-16.md) |
| Remotely reset failed-opening cleanup | Selected client fix: Abort must reclaim map/tokens even if reset already closed its signal. Baseline reproduced the leak; regression/race tests and held siblings pass. Both clients deployed; stale map entries cleared. | [Stalls investigation](history/PRODUCTION-STALLS-2026-10-24.md) |
| Retrying initial migration capability setup | Selected bounded background retry, terminal explicit refusal, owner cancellation and atomic first-install. Fixes one transient failure mode; does not prove every historical missing capability had that cause. | [Stalls investigation](history/PRODUCTION-STALLS-2026-10-24.md), [configuration](CONFIGURATION.md) |
| Apparent 9–10% clean upload penalty | Not reproduced in eight counterbalanced exact-binary idle runs: mean upload/download differ by less than 0.5%. Thermal/clock shifts are measured; earlier laptop activity remains plausible, not proved. Separate HTTP tail samples remain adverse evidence. | [Idle repeat](history/THROUGHPUT-IDLE-2026-10-24.md) |

## Recovery-readiness exploration — 30 October

[Complete checkpoint](history/EXPLORATION-2026-10-30-RECOVERY.md): retain sparse,
progress-gated token setup retries and explicit readiness/sequence metrics as a
local candidate. Root race/vet, full KCP non-race, focused races, 32 Python checks,
three raw SA/SA recovery cases against the deployed backend and final 100,000
held forwards pass. Clean medians remain within 0.5% of reference; no bandwidth
gain is claimed. Preserve both adverse timing cases and setup/timeout failures.
The final primary WAN matrix has one failed result exchange; **fleet acceptance
is not cleared**. Four captured asymmetric repeats and the earlier twelve startup
controls complete, without proving the failure causes. No adaptive-controller or
queue-policy change is selected. Per-PID observer resource summaries are the only
production upgrade and run for another bounded week; tunnel processes/configs
remain unchanged.

## Production application review — 30 October

[Latest review](history/PRODUCTION-REVIEW-2026-10-30.md): process/config stability
continues; the old stream leak is not observed. A new deterministic regression
proves temporary-candidate cancellation can stop unfinished migration capability
setup after carrier handoff. A local fix resumes bounded negotiation under the
lasting owner. Original-source overlay fails; fixed race repetitions, application
race/vet and two SA/SA raw recovery checks against the deployed backend pass.
**Not deployed.** No new throughput gain is claimed. Partial-progress detection,
late capability readiness and Finland soft-output pressure remain opportunities.
Retained resource detail covers roughly 24–31 hours, not the entire week.

## First production-day findings — 24 October

[Twenty-hour review](history/PRODUCTION-REVIEW-2026-10-24-DAY1.md): leak fix holds,
all six processes/PIDs/configs stable, one preserving Finland migration takes
0.376 s from probe start, and no failed recovery probe occurs after deployment.
There are still substantial France opening disruptions with sampled ACK progress,
plus 38,477 Finland per-session output-drop increments. Fresh forwarded checks
pass 17/18; France backend loopback subsequently passes repeated controls.

Shorter retry/probe caps are assessed and **not applied**: they would not speed
up that observed successful probe, and the main recorded failures are not simple
continuous ACK silence. The runtime currently rejects stall/retry values below
10 s. A 5 s detector would need code/false-positive qualification; ten-second
production samples cannot certify it. Prioritize partial-progress/ordered-delivery
or repeated receipt-failure evidence while preserving legitimate backpressure
exclusions. Do not assume all stalls are filtering or every passing KCP ACK means
customer bytes progressed. Sequential loopback checks do not prove the exact
cause of a previous transient timeout.

## Unresolved or insufficiently qualified

- Partial/selective ACK-byte progress may protect a carrier while an older
  ordered hole stalls application delivery. Add evidence before changing the
  detector; preserve zero-window/backpressure exclusions.
- A tiny recovery probe passing does not prove sustained large-payload delivery.
  Qualification needs distinguishable failure injection and held-stream integrity.
- Finland local output pressure needs isolated queue/pacing controls. Do not
  equate overlapping host/worker/carrier drops or blindly raise global buffers.
- Loss-free repeated KCP payload, peak ACK bursts, range/bitmap ACK encoding and
  bidirectional capacity changes need separate measurements. Average ACK usage
  alone is not a burst-budget measurement.
- Busy UDP, encrypted WAN and very large numbers of simultaneously busy flows
  remain workload-specific qualification, not certified by mostly idle scale
  tests. Historical 20k/100k gates do not transfer automatically to new code.
- Earlier HTTP saturation tail outliers remain unresolved; the clean iperf
  repeat establishes bulk parity only. Production application restarts are a
  separate interruption source that transport migration cannot repair.

For every new candidate, record the executable hash, clean source identity,
settings, rate/loss/delay/reordering, CPU/worker placement, offered work,
latency/error budgets, failed attempts and cleanup. Do not select winners by
discarding timeouts or applying old acceptance to a different executable.

## Production promotion — 2 November

The [isolation.1 rollout](history/FLEET-ISOLATION1-2026-11-02.md) promotes the
recovery-readiness/ownership changes and pending-opening guard after fresh
exact-package local gates and six-host application checks. The earlier failed
WAN gate and new preliminary packaging/runtime failures remain in the evidence;
this is finite deployment acceptance, not a retroactive rewrite of those tests.
