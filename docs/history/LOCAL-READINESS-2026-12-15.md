# Local release review, 15 December 2026

## Scope and release gates

The runtime candidate is `6789307` on `audit/local-readiness-1215`, based on `dc5aba5`. The review covered the latest transport changes, startup validation, resource bounds, relay allocation, local regression suites and selected integration fixtures. No fleet changes were made.

Require successful build, vet and module suites, verified application bytes, zero workload errors, expected process exits, preserved unrelated firewall rules and clean fixture teardown. Compare throughput and added latency within each workload. There is no supplied numeric production latency or throughput target. Historical peaks are context only. Hold fleet rollout pending mixed-version transfer verification and a systemd lifecycle check. The current defaults change the record format from the deployed revision. Same-version startup, reload and successful transfers cannot demonstrate a rolling upgrade. No live traffic was used.

## Changes and limits

- Validate keepalive jitter before conversion and ensure even the longest interval fits below timeout. Restore the periodic ticker for zero jitter and reuse a timer when jitter is enabled.
- Reject raw-only settings on native UDP. Reserve the full configured record overhead in the raw MTU budget. Recheck existing configurations because these validations can reject previously accepted inputs.
- Bound flow eviction work. At 16,384 entries one least recently used entry leaves instead of resetting the table. A quiet active entry can still be evicted under sustained churn. A regression test covers the capacity boundary.
- Reuse two bytes of reader scratch per stream. In five 250 ms benchmark samples per version, median read cost for 0, 64, 1,400 and 65,507 bytes changed from 22.27, 24.40, 32.08 and 1,949 ns to 19.10, 22.00, 30.06 and 1,925 ns. The benchmark removed one heap allocation per read. This isolates record parsing and buffer recycling.

## Evidence

Local receipts are under the audit worktree's ignored `build/` directory. The shared reservation serialized all workloads. Go 1.27.4 on an i5-13420H with 12 logical CPUs and 7.4 GiB RAM. The candidate CLI SHA-256 is `0fd266f46b8c619c8d740328cb75192dd66a0039f3b1a7fe9ff9cbed172509d6`. The helper SHA-256 is `3e48a994d6c3b363b574a467b7e5f244ed554c8b854dcb83ebf7b90129067362`.

- `audit-hakh7H53` contains the initial tests, including uncached smux race and KCP passes. Both modules remained unchanged through the final build. A subsequent vet invocation saw a benchmark source copy inside build as another Go package. The failed log remains and the copy now has a .txt suffix.
- `recheck-Humzy3E5` contains final build, all-module vet, uncached application race results, 42 Python tests and the paired reader benchmark. The first namespace harness request for 500,000 descriptors exceeded the hard limit before setup.
- `link-35JUeOv3` contains the isolated runs, exact arguments and a harness copy adjusted for the checkout path and 65,535 descriptor limit. Private user, PID, mount and network namespaces isolated the links and /run. This cannot cover the host systemd unit or 100,000 held connections.
- Native UDP used four carriers, AES-128-GCM, 16 workers and four Go processors per tunnel with unrestricted CPU placement. Raw fixed runs used four adaptive carriers, one capture worker, null encryption, 24 workers and CPU sets 0–3, 4–7 and 8–11 for client, backend and workload. Both impaired fixtures used 40 ms each way, 0.3% loss, 50/100 Mbit/s caps and seed 1215.

| First run | Candidate | Historical reference |
|---|---:|---:|
| Native UDP clean bulk | 2.84 Gbit/s | 4.21 Gbit/s |
| Native UDP impaired bulk | 72.14 Mbit/s | 74.56 Mbit/s |
| Raw fixed clean bulk | 2.16 Gbit/s | 2.56–2.67 Gbit/s |
| Raw fixed impaired bulk | 75.71 Mbit/s | 77.1–80.8 Mbit/s |

References are the [native UDP results](../BENCHMARKS.md) and [reconnect review](RECONNECT-REVIEW-2026-12-15.md). The raw historical runs predate the merged transport defaults. Added bulk p99 was 49.82 ms clean and 108.14 ms impaired in the first fixed runs. The separate CI restart fixture recovered a verified 16 MiB transfer after three attempts and 20.65 s following the two-second restart wait. Live reload passed with process continuity.

## Balanced repeats and failed recovery gate

Each comparison ran reference, candidate, candidate, reference using the same helper. Two samples per variant cannot establish equivalence. CPU frequency and thermal state were uncontrolled.

| Fixture | Reference samples | Candidate samples |
|---|---:|---:|
| Native UDP bulk, Gbit/s | 2.808, 2.842 | 2.801, 2.822 |
| Native UDP HTTP, requests/s | 48,637, 40,591 | 40,353, 40,452 |
| Raw fixed bulk, Gbit/s | 2.073, 2.166 | 2.159, 2.144 |
| Raw fixed HTTP, requests/s | 53,113, 45,439 | 44,735, 45,145 |
| Raw fixed bulk added p99, ms | 9.61, 57.11 | 53.39, 64.77 |

The native reference in `paired-mZtb3DPZ` was the archived 4.21 Gbit/s binary, SHA-256 `963c77d85be9a2b157f1ce508d7c986a11606203bbb8a339ec9e435e7217f370`. The raw reference in `raw-ddG3RdCO` was rebuilt from clean main at `dc5aba5`, SHA-256 `7fc1472f582a15ff61a75566972537c7f64975f16bbb3bfbd8cbf9c65d8b8889`. Both references also missed the older throughput peaks. All 13 completed network benchmark cases reported zero workload errors and clean firewall teardown. HTTP throughput and raw tail latency remain concerns. Repeat with controlled thermal state and more samples before attributing the difference to code.

**Recovery failed.** The established-stream run in `paired-mZtb3DPZ/recovery` recorded 900 successful held exchanges, 176 successful healthy requests, one recovery event and clean teardown. The existing migration checker rejected the IPv4 envelope at `scripts/check_migration_wire.py:34`. Its earlier format assumptions differ from current defaults. Subsequent assertions never ran. Keep this failure open pending a decision on the supported wire contract and a passing compatibility run. The process exit status is in `paired-mZtb3DPZ/network-status`. The matrix continued recording outcomes independently of individual case failures.

The systemd test requires host privileges unavailable here. Extended stress schedules, all fault permutations, sustained capacity testing and production canary verification remain outstanding. This review does not clear deployment.
