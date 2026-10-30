# Recovery-readiness exploration — 30 October 2026

Local tunnel candidate based on `880fe90`; **not deployed and not cleared for a fleet rollout**. Production remains the
stalls.1 binary recorded in the [application review](PRODUCTION-REVIEW-2026-10-30.md).
The user made the laptop available for further isolated qualification.

## Selected approach and reasons

The preceding review fixes cancellation of unfinished token negotiation when a
replacement carrier changes owners. A separate gap remains: exhausting all three
initial attempts permanently disables migration on a later-healthy carrier.
The new per-slot scheduler retries a bounded three-attempt batch only after fresh
outgoing ACK progress and backoff of 15/30/60/120/240/300 seconds, capped at five
minutes. It shares the existing one-second recovery ticker; no per-customer
state, goroutine or packet callback is added. Ready carriers return immediately.
Explicit refusal is terminal until the carrier changes, even across handoff.
Running batches are serialized. Owner/carrier identity checks prevent canceled
staging work from overwriting the live owner's result. Closed idle carriers
release their diagnostic/retry references. Existing token/epoch first-install
safety remains; an empty token reply is treated as failed setup rather than
silently appearing successful.

Readiness/backoff gauges and a single warning on restoration show whether
preservation is available. Three read-only KCP sequence-frontier gauges provide
ordered-progress evidence alongside acknowledged bytes. They do not add wire
fields or activate more aggressive migration. Their tombstone, wraparound and
application-consumption limits are in [diagnostics](../PRODUCTION-DIAGNOSTICS.md).

The observer candidate also records per-PID resource peaks with explicit coverage
start/end and sample count. The earlier global peak mixed pre-fix processes with
the current release, so it could incorrectly suggest a continuing memory leak.
Legacy summary resume does not invent historical per-process coverage. The old
global fields and the 32-run retention limit remain compatible. This change is
separate from the compiled tunnel. Its final Python checks pass and its observer-only
rollout is recorded below.

The adaptive throughput controller, queue policy, retransmission settings,
framing and raw flag contract are retained. Earlier private-output sockets,
queue-prefix retries and writer changes already have mixed or adverse evidence
in the [decision ledger](../EXPERIMENTS.md); this exploration does not repeat them
without new causal evidence. Persistent Finland soft-output drops alone do not
justify expanding buffers or making every drop shrink a carrier's pacing rate.

## Native qualification ledger

Private, unique receipts live under `build/improve-20261030/`.

- Initial recovery/migration race screen passes; full application race/vet and
  thirty focused readiness/handoff race repetitions pass before frontier metrics.
- The first new frontier test build used the wrong legacy flush argument type;
  this compile failure is retained and corrected to the current `FlushType`.
- A full KCP race attempt with a three-minute cap times out during its existing
  6 GB echo test. This is an incomplete gate, not a pass or a proved transport
  regression. The timeout/stack receipt is retained. The repository's full
  fifteen-minute non-race gate subsequently passes in 144.1 s, as do thirty
  frontier race repetitions and KCP vet. Final application race/vet and thirty
  readiness/handoff/empty-token race repetitions also pass.
- At the first source checkpoint, raw recovery, balanced link comparisons and
  connection-count checks were still pending. Their completed results and
  adverse gates are recorded below; the overall fleet gate is not cleared.

The planned matrix declares two conditioning runs before baseline/candidate/
candidate/baseline ordering for each profile. Each run retains exact command,
executable hashes, settings, CPU placement, resource results and owned cleanup.
One-second host temperature/frequency/throttle/memory evidence accompanies it.
Only disposable namespace networking is changed; host power policy and production
services are not modified. The hold attempt has explicit 1 GiB per-tunnel soft
memory budgets; sustained host available memory below 200 MiB aborts only the
owned fixture and preserves its failed receipt. Passing that fixture would not
qualify an arbitrary backend or 100,000 active high-bandwidth users.

## Second source checkpoint

The first matched phase retains clean-link parity and the expected asymmetric
rates. Its severe 240 ms RTT/jitter/loss/reorder profile has one candidate
30-second 1 MiB startup deadline failure. Four detailed full repeats and twelve
balanced startup-only repeats subsequently complete; they do not prove the
original failure's cause or erase it. The primary interrupted matrix and all
repeats remain separate receipts. Invocation failures (CPU-list syntax and an
incompatible mixed HTTP warmup option) are preserved as setup failures, not
runtime tunnel failures. A first 100,000-connection candidate screen establishes,
verifies and closes every forward without error; it uses swap and is not a
production memory-sizing guarantee.

The second source checkpoint also releases the closed probe's negotiation-state
references after a preserving adoption. This fences late probe completion from
the live slot's diagnostics. It does not change packet processing or move
semantics. Final root race/vet and all 31 Python checks pass, including the
observer's process-specific resource coverage and benchmark stall preflight.
The KCP fork is unchanged since its completed full gate. Final executable,
compatibility/recovery and exact-binary measurements follow; still no deployment.

## Final executable and selected results

Runtime source: `8f45197`. Exact final local executable SHA-256:
`cc641a34a8b089580c093728adadef9940438a0d8d3a13ec7f08db4fcffd0540`.
The first measured candidate is separately retained as
`2da4be46d8411bd06ed5351a3f3127821550295a9cfe32f777fb203e28837320`.
Reference is the exact deployed stalls.1 binary:
`71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc`.
[Compact complete receipts](recovery-readiness-2026-10-30.json) preserve all
attempts, commands, conditioning, hashes, native logs and cleanup references.

The final primary matrix has **16/17 primary fixtures complete**, plus both
predeclared conditioning runs. Its overall gate **fails** because one asymmetric
iperf result exchange fails. Successful repeats do not turn that primary gate
into a pass. The source improvements are retained as a local candidate; a fleet
tunnel rollout is not accepted or performed in this exploration.

| Final paired profile | Reference | Candidate | Assessment |
|---|---|---|---|
| Clean upload, median | 5.881 Gbit/s | 5.870 Gbit/s | −0.18%, within observed variation; no gain claimed. |
| Clean download, median | 4.159 Gbit/s | 4.138 Gbit/s | −0.49%, within observed variation; no gain claimed. |
| Strict 50/10 Mbit/s, 80 ms RTT | Two fixtures complete | One completes; one result-exchange failure | Incomplete gate; do not publish only successful bandwidth as acceptance. |
| Strict 50/10, 240 ms RTT, 20 ms jitter, 0.5% loss, 10% reorder | 28.638 / 4.587 Mbit/s | 25.492 / 4.762 Mbit/s | Both directions: median upload/download; upload is about 11% lower in this small diagnostic sample. No impaired-link improvement is established. |
| Mixed, 1 Gbit/s offered each direction plus HTTP churn | ~1.001 / 1.000 Gbit/s | ~1.000 / 1.000 Gbit/s | All four fixtures complete; zero HTTP/warmup errors. |

The first clean conditioning run exceeds 9 Gbit/s upload with cold/turbo
headroom; it is not sustained throughput. Primary order is baseline/candidate/
candidate/baseline. Client CPUs 0–3/GOMAXPROCS 4, backend CPUs 4–7/GOMAXPROCS 2,
generators CPUs 8–11. Both versions use adaptive control, null encryption,
SA/SA, four independent source ports and two backend capture workers with the
unchanged manual KCP/mux profile. The benchmark now explicitly accepts
`--stall-seconds 10` to match the deployed threshold. Captured severe-link
profiles have explicit debug/one-second observer overhead in both versions;
those results must not be silently pooled with unobserved profiles.

Mixed HTTP churn uses four request workers with a 1 ms inter-request gap,
concurrent with the two bulk directions. Reference p99 upper buckets are
5.5/5.75 ms; candidate 5.0/5.25 ms. These small samples do not establish a
universal latency reduction. Both versions sustain the offered bulk load.

The final executable establishes **100,000 forwards in 16.28 seconds**, verifies
all 100,000 and closes all without errors. Peak sampled tunnel RSS is about
1.36 GiB client / 1.57 GiB backend. Simultaneous RSS-plus-swap peaks reach about
1.60 / 1.58 GiB; maximum swap and maximum RSS need not occur together. The target
and generator also consume resources. Explicit 1 GiB Go budgets are soft,
not hard process limits, and cannot reclaim live connection/stack storage.
Some swapping occurs on this 7.4 GiB laptop. This is a finite held-connection
capacity/correctness screen, not maximum throughput with 100,000 active users
or a safe sizing promise for a backend also running Xray.

Three final raw recovery checks against the exact deployed backend all pass:
repeated established failure, simultaneous four-carrier failure and immediate
post-move failure. Each retains four sequenced 16 KiB held streams with zero
held-stream errors and 176 successful healthy-path exchanges. There are two,
four and two preserving moves respectively. Wire flags/sequence behavior,
logical conversations, sibling rules, fixed four-carrier ceiling and owned
namespace/firewall cleanup pass. The early-stall case emits the intended
bounded warning without claiming a filtering cause. These checks qualify
compatibility and recovery behavior, not every WAN performance profile.

## Adverse cases and investigation limits

1. The first measured candidate exceeds the unchanged 30-second deadline while
   reading a 1 MiB body on the severe reordered link. It remains process-alive
   and receives bytes slowly. Four detailed full repeats and twelve balanced
   startup-only checks subsequently complete, including six per version.
   Their cold transfers are mostly about three seconds, with one near five.
   The final severe-link four-fixture screen also completes. The initial failure
   remains unexplained; no claim is made that it is fixed or existed in reference.
2. The final candidate has an asymmetric download result-exchange failure in
   iperf 3.20. Logs show continued tunnel byte progress and no tunnel process
   crash. A mid-run snapshot has substantial backend pending data and inflated
   RTT/RTO; it does not establish the precise causal sequence. Four subsequent
   balanced controls with one-second metrics/debug and bounded synthetic
   loopback captures complete. Those repeats do not explain the original event.

The iperf warning alone does not prove transport EOF or corrupted bytes. Its
[3.20 JSON reader](https://github.com/esnet/iperf/blob/3.20/src/iperf_api.c#L2846)
reads a four-byte length using Nread; the
[3.20 socket reader](https://github.com/esnet/iperf/blob/3.20/src/net.c#L361)
can return zero on its initial ten-second select timeout. That is a
source-supported possibility, not a diagnosis of this event. No tool/request
limit is relaxed to manufacture acceptance, and an unrelated upstream issue
is not treated as proof of a local cause.

Remaining hypotheses include ordered control traffic delayed behind already
queued carrier data, small-control-to-bulk startup behavior and misleading early
RTT floors under reordering. They remain unproved/untested optimization paths.
No pacing/window controller change, new flag profile, aggressive gap-triggered
migration, extra carriers or larger buffers is selected on this evidence.

## Observer-only production renewal

All six passive observers are upgraded after their 32-check Python suite passes.
They now keep per-PID resource peaks with explicit coverage and separately retain
Linux process-lifetime `VmHWM`. Old global peaks remain compatible and are not
attributed to the current process. The observer's script hash, exact new command,
unique systemd override and per-host before/after verification are in the receipt.

The common finite deadline is **6 November 2026, 18:29 UTC**. Existing sample
and journal directories are preserved, with the same ten-second cadence,
32 MiB × 16 sample-file retention, Nice 10 / idle I/O and 128 MiB observer cap.
Source scripts live under `/var/lib/super-paqet-watch/20261030T182907Z/`;
`90-resource-20261030T182907Z.conf` overrides only the observer ExecStart.
Per-process resource coverage begins at approximately 18:29–18:30 UTC on
30 October. Kernel high-water values can include earlier same-PID peaks.
Raw retention remains size bounded; it does not guarantee an entire week's
individual samples.

All six tunnel PIDs, running executable hashes, config hashes and restart counts
remain unchanged during renewal, and health checks pass. There is no tunnel,
Xray, Nginx, WARP or firewall rollout. The new compiled readiness/frontier fields
are not present in production until a separately qualified tunnel deployment.
