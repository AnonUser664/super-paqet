# Recovery-readiness exploration — 30 October 2026

Local candidate based on `880fe90`; **not deployed**. Production remains the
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
separate from the compiled tunnel; its Python gates follow after the serialized
performance matrix.

The adaptive throughput controller, queue policy, retransmission settings,
framing and raw flag contract are retained. Earlier private-output sockets,
queue-prefix retries and writer changes already have mixed or adverse evidence
in the [decision ledger](../EXPERIMENTS.md); this exploration does not repeat them
without new causal evidence. Persistent Finland soft-output drops alone do not
justify expanding buffers or making every drop shrink a carrier's pacing rate.

## Qualification ledger — in progress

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
- Remaining gates: final root checks, raw recovery against the deployed backend,
  balanced clean/WAN/mixed comparisons, and a guarded 100,000-connection attempt.
  No throughput gain, full qualification or rollout is claimed at this checkpoint.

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
