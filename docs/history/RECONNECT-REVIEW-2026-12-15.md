# Reconnect and deployment-readiness review, 2026-12-15

## Review of the pending diff

The reference was `3de988931d85a99c2d997d49bd19440f9267d90b`. The original worktree contained 22 changed or new files, mostly a new outer wire profile and its handshake, packet shaping, configuration and documentation. The original worktree holds the reviewed diff. The original diff has these release blockers.

- Existing configuration files select a different wire path implicitly. The new default affects ordinary traffic even when the optional features are disabled. Existing fleet configuration validation alone could therefore give a false assurance about rollout impact.
- At 8,192 entries the new flow table begins scanning under the shared mutex on insertions. At 16,384 it can replace the whole map, including established state. Incoming capture reaches this state before KCP processes the payload. This exposes established traffic to both lock contention and state loss during peer churn.
- Optional packet wrappers increase payload size after the existing MTU budget is validated. Accepted configurations can therefore send frames larger than the interface permits.
- Invalid keepalive jitter can pass the app configuration check and fail only during session creation. The timer rewrite also allocates a write-deadline timer on every keepalive and shifts scheduling even when the new option is zero.

## Included reliability work

The separate candidate makes cold peer resolution honor the existing opening context. It preserves the address-family preference and service-port handling of the previous resolver. It extends the existing per-carrier 100 ms–5 s reconnect cooldown from local dial errors to genuine resolution and setup failures. Caller cancellation returns the caller’s error before entering cooldown. When the pool exhausts its choices, the opening reports the underlying error even if subsequent candidates were already cooling down. Debug events identify the failed phase and actual retry delay.

Established carrier reuse returns through the existing fast path. The candidate accepts the current configuration schema.

Regression coverage exercises resolver cancellation with a synthetic DNS dial, host and service address parity, cooldown bounds, canceled setup and error retention on carrier exhaustion.

## Local qualification

Baseline binary built from `3de9889`, SHA-256 `9942f9e48876c796b5183b2dbe58bf54b4f78b33dbc3d21e9455c247d4c0245a`. Candidate built from `b95ad37`, SHA-256 `3315e388a7323ae48308aadcf24b51c58c373471e2307cc3ea3424f8a4170346`. Both were built with Go 1.27.4 using the same `-trimpath -buildvcs=false` flags. The benchmark helper SHA-256 was `3a6f87d1ca5afe0b0059542f1a18fb6da0e867963f7288f78e0f0c3d8d4c5aa7`.

The shared test lock covered the full tests, each benchmark invocation, and namespace cleanup. The laptop was a 12-logical-CPU i5-13420H with 7.4 GiB RAM. The fixture used four adaptive carriers per pool on isolated veth links, default packet flags, null encryption and no FEC. Both tunnel processes used GOMAXPROCS 4, with CPU IDs 0–3 for the client, 4–7 for the server, and 8–11 for the target and load generators. The user reported light laptop activity late in the fixed-placement WAN runs. The recorded sample showed 96–97% aggregate CPU idle and zero swap I/O in the fresh intervals. The final follow-up preflight also showed zero active swap I/O.

The opening benchmark launch rejected the CPU range syntax before creating namespaces. The actual comparisons used comma-separated CPU IDs and preserved that failed launch. Receipt inspection also found that the original harness dropped the explicit worker override for ordinary listeners. The first comparison therefore used the default four server capture workers. The fixed-placement comparison explicitly set one capture worker via the conversation-listener fixture. Commit `60fce40` fixes the harness to apply explicit worker counts to all generated listeners. That commit changes only benchmark tooling.

| Workload | Baseline | Candidate |
| --- | ---: | ---: |
| Clean bulk, four capture workers, two runs | 2.56–2.63 Gbit/s | 2.34–4.68 Gbit/s |
| Clean bulk, fixed placement and one capture worker, two runs | 1.57–2.69 Gbit/s | 2.56–2.67 Gbit/s |
| Clean bulk, explicit two-worker functional fixture | 1.59 Gbit/s | 1.71 Gbit/s |
| Clean HTTP churn, four capture workers | 11,654 opens/s | 11,911 opens/s |
| Clean persistent HTTP, two workers and fixed placement | 45,544–47,137 req/s | 44,284–70,199 req/s |
| 10,000 established and verified TCP forwards, mixed bulk | 2.62 Gbit/s | 2.38 Gbit/s |
| Same 10,000 forwards, paired added latency p99 | 6.02 ms | 7.14 ms |
| Same 10,000 forwards, peak client and server RSS combined | 490.2 MiB | 496.6 MiB |
| Capped WAN bulk across three runs, 50/100 Mbit/s, 80 ms RTT, 0.3% loss | 76.0–78.7 Mbit/s | 77.1–80.8 Mbit/s |

The four-worker candidate run at 4.68 Gbit/s reached 38.18 ms added p99 under saturated bulk. The one-worker controls showed large saturated-bulk tails with both binaries (baseline 48.93–63.76 ms; candidate 43.39–48.81 ms). The first WAN pair differed sharply (2.28 ms baseline versus 492.93 ms candidate added bulk p99) at almost identical goodput. Two repeat seeds reversed the ordering, with baseline 537.04/134.34 ms and candidate 176.62/101.71 ms. These are real tail samples under the fixture's queue pressure. The tests give no repeatable code-related regression signal in bulk goodput or tail latency. The 10,000-connection pair measured about 9% less bulk throughput and 1.13 ms more added p99 on the candidate in that one comparison. Both completed every connection, and their worst sampled added latency was below 20 ms on that workload.

The first verified two-worker multi-listener run measured 76,679 versus 48,056 persistent HTTP requests/s. In the subsequent fixed-placement B/A/A/B repeat, the high-throughput sample switched to the candidate. The remaining candidate sample was 2.8% below the slower baseline run at comparable CPU use.

All 25 completed benchmark cases reported zero workload errors, clean process exit and firewall cleanup. The candidate passed a 16 MiB cold transfer, additional listener and client transfers, seven UDP datagrams up to 65,507 bytes, TCP half-close with 256 KiB verified, and control ping. The application and smux race suites, KCP suite, all-module vet, and 42 Python tests passed. Final root race and vet also passed, with ten race-enabled repetitions of the targeted regressions.

Raw receipts, YAML, executable hashes and host snapshots are in the main worktree under `build/reviews/reconnect-local-ef3awUJR`. These results qualify the isolated reconnect changes for a production canary. They measure local behavior and capacity for these workloads.
