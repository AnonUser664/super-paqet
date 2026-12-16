# Benchmark results and limits

Results belong to the named executable, host and workload. Local laptop rates
are not Internet capacity guarantees. Use [STATUS.md](STATUS.md) for deployment
identity, [TESTING.md](TESTING.md) for reproduction and [EXPERIMENTS.md](EXPERIMENTS.md)
for decisions. Earlier measurements remain in [history](history/README.md).

## Local capacity review — 16 December 2026

The [candidate measurements and open release gates](history/SCALE-2026-12-16.md) cover 200,000 held forwards, directional throughput, memory pressure and mixed-version recovery.

## Latest clean bulk comparison — 24 October

Exact old final.1 and deployed stalls.1 executables, reused without rebuilding:
SA/SA, null encryption, adaptation enabled, four independent source ports,
two capture workers, sixteen TCP flows, eight measured seconds after two omitted
warmup seconds, client/server Go parallelism 4/2 and fixed CPU affinity. Each
local fixture uses its selected binary at both endpoints. Two declared
conditioning runs precede eight counterbalanced measured runs.

| Received application throughput | Old final.1 | Current stalls.1 |
|---|---:|---:|
| Mean upload, four runs each | 5.901 Gbit/s | 5.923 Gbit/s |
| Median upload | 5.911 Gbit/s | 5.908 Gbit/s |
| Mean download, four runs each | 4.149 Gbit/s | 4.168 Gbit/s |
| Median download | 4.148 Gbit/s | 4.174 Gbit/s |

Means differ by less than 0.5%; this is parity within observed variation, not a
speedup claim. The earlier approximately 9% upload deficit did not reproduce.
Conditioning telemetry shows thermal throttling and substantial clock changes.
Earlier laptop activity is plausible but its historical effect cannot be
proved without earlier matching telemetry. Separate HTTP tail outliers are not
resolved by this bulk repeat. [Report](history/THROUGHPUT-IDLE-2026-10-24.md),
[exact receipts](history/throughput-idle-2026-10-24.json).

## Clean asymmetric single-stream measurement — 13 October

The earlier final.1 baseline, 50 Mbit/s upload / 10 Mbit/s download, nominal
80 ms RTT, no injected loss/reordering, exactly 100,000,000 verified bytes:

| Direction | Useful throughput | Cap utilization | Repeated KCP payload |
|---|---:|---:|---:|
| Upload | 40.701 Mbit/s | 81.4% | 2,830,282 bytes |
| Download | 7.961 Mbit/s; prior repeat 7.992 | 79.6–79.9% | 8,709,650 bytes |

Measured average reverse ACK bandwidth was not exhausted. Approximately 80%
is an observation of this cold workload, not a universal expected efficiency.
Loss/reordering added a penalty and repeated sends remain an attribution question.
This does not qualify many busy customers or a new runtime. See
[ACK accounting](history/ACK-BUDGET-2026-10-13.md),
[upload](history/ASYMMETRIC-UPLOAD-2026-10-13.md) and
[direction summary](history/asymmetric-directions-summary-2026-10-13.json).

## Recovery, concurrency and adverse results

The stalls.1 client passes sequenced held-stream recovery against the exact old
backend for all-original-source blocking and return-only blocking, with healthy
peers preserved. Root/full smux race suites and both client application protocols
passed the recorded rollout gates. See [the complete stall review](history/PRODUCTION-STALLS-2026-10-24.md).
Its first impaired-link iperf control failed to return results; a repeat passed.
That failure, initial bulk gap and adverse HTTP samples remain in the receipts.

Historical baseline qualification includes 20,000 held real-host forwards and
100,000 mostly idle local forwards, with some local runs using swap or different
session counts/profiles. These are not fresh 100,000-busy-user acceptance for
the current mixed-version fleet. Detailed workload, CPU/RAM, failed/interrupted
attempts and scope are in the [baseline review](history/FINAL-PASS-2026-10-13.md),
[integration](history/INTEGRATION-REVIEW-2026-10-08.md) and
[older benchmark collection](history/BENCHMARKS-legacy-2026-10-24.md).

## Native UDP qualification, 15 December 2026

The local native UDP candidate used four KCP carriers and AES-128-GCM on
isolated virtual links. A verified 1 MiB download completed in 15 ms on the
clean link and 1.55 s with 80 ms RTT, 0.3% loss and 50/100 Mbit/s caps. The
separate clean and impaired bulk workloads achieved 4.21 Gbit/s and
74.56 Mbit/s respectively. Both completed with zero workload errors. Clean
functional validation also covered a second client, 16 MiB transfers, UDP
datagrams and TCP half-close. The measured binary SHA-256 was
`963c77d85be9a2b157f1ce508d7c986a11606203bbb8a339ec9e435e7217f370`.

A separate run on commit `c7279e7` passed on a shared native UDP socket with
four KCP carriers. Following an intentional backend kill and restart, the
first transfer attempt succeeded in 132 ms after the harness's two-second
restart wait. That measures opening a new transfer after restart. The exact
binary SHA-256 was
`4c8d22f5cc9e213d1600bdc9bc7aab68da19a9e47a2ff9c0ebdfa0e76a58ab92`.
All fixture namespaces were cleaned up. The local receipts are under
`build/reviews/native-udp-o17vMim4` and
`build/reviews/native-udp-restart-0WKac3VM`.
