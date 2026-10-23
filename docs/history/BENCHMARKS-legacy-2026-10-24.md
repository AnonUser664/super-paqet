# Benchmark evidence

## Latest clean asymmetric directional measurement — 13 October

The deployed final.1 executable was measured in isolated namespaces with
**50 Mbit/s upload, 10 Mbit/s download, nominal 80 ms RTT, no injected loss or
reordering**, and exactly 100,000,000 verified bytes per transfer:

| Direction | Useful throughput | Nominal cap | Utilization | Confirmed repeated KCP payload |
| --- | ---: | ---: | ---: | ---: |
| Upload | 40.701 Mbit/s | 50 Mbit/s | 81.4% | 2,830,282 bytes |
| Download | 7.961 Mbit/s; earlier repeat 7.992 | 10 Mbit/s | 79.6–79.9% | 8,709,650 bytes |

Virtual qdisc and capture drops are zero. ACK traffic averages 0.0443 Mbit/s
during upload and 0.0214 Mbit/s during the confirmed download, so average ACK
bandwidth exhaustion does not explain these particular results. Matching
approximately 80% utilization is encouraging but is not an expected constant or
proof that every remaining cost is normal. Repeated sends and the additional
loss/reordering penalty remain unresolved mechanisms. Their causes need evidence
before changing retransmission, pacing or feedback behavior.

These are cold single-stream measurements with the existing production runtime,
not a new release or a many-customer/steady-state capacity claim. The upload
includes the receiver's verification response. No production service was touched;
other agents' tests were serialized under the shared reservation. See the
[direction summary](asymmetric-directions-summary-2026-10-13.json),
[ACK report](ACK-BUDGET-2026-10-13.md) and
[upload report](ASYMMETRIC-UPLOAD-2026-10-13.md).

The sections below retain historical executable-specific qualification results;
their deployment labels refer to those checkpoints. Current deployment is in
[STATUS.md](../STATUS.md).

## Live migration qualification before deployment

`enterprise-2026.10.07-migration.3` preserves established streams during verified
source-port moves and adds bounded early-stall diagnostics. Clean receiver bulk
medians were 5.812/4.284 Gbit/s versus carrier.4 at 5.992/4.332. Recovery tests
retained all four held streams through directional, simultaneous and repeated
faults. All 10,000 held forwards verified beside mixed traffic; mixed throughput
varied substantially and the initial migration pair was slower. See the
[report](MIGRATION-2026-10-07.md) and
[receipts](migration-qualification-2026-10-07.json) for every result, including
four follow-up profiling runs. This records local qualification preceding the later [migration.4 rollout](MIGRATION-DEPLOYMENT-2026-10-07.md);
these measurements are not a busy-customer Internet capacity guarantee.

## Independent-source candidate, not deployed

The qualified `enterprise-2026.10.07-carrier.4` candidate measured median
5.881/4.183 Gbit/s clean upload/download in three alternating pairs against
recovery.1 at 3.531/3.236 Gbit/s. The baseline download range reached 5.192
Gbit/s, so the median comparison is not a speedup on every run. Both profiles
use fixed four-carrier pools, S/PA flags and client/backend Go parallelism 4/2.
At the 1 Gbit/s cap payload was essentially unchanged. Seeded WAN churn passed
without false recovery but did not establish a consistent speed improvement.
All 100,000 mostly idle forwards reverified; the laptop used swap. See the
[full report](CARRIER-RECOVERY-2026-10-07.md) and
[exact receipts](carrier-recovery-qualification-2026-10-07.json) for CPU/memory,
individual results, loss/reorder profiles and every fault case. These artifacts
do not change the existing production deployment.

## Current ownership executable

The deployed `enterprise-2026.10.07-ownership.2` binary is
`37743f5acfd9ec8f83c40e4d5a951a3062bf8197f4c9278ca2e7f3fc3dd6c585`.
Explicit fixed-four, production-buffer local checks measured 4.479/4.836 Gbit/s
clean receiver bulk, reverified 100,000 mostly idle forwards after 30 seconds,
and passed changing-delay churn and asymmetric mixed load. The 100k run used
swap. A separate 10k hold beside HTTP/bulk delivered 3.888 Gbit/s without swap.
All nine authenticated deployed checks passed. One-day observation is unfinished.
See [status](../STATUS.md) and [exact receipts](ownership-qualification-2026-10-07.json)
for parameters, resources, retries and expected deadline cancellations.

Historical liveness receipts omitted `max_sessions` and allowed pool growth.
They remain measured results of that profile and are not fixed-four proof.

## Earlier executable and configuration evidence

Measurements below describe finite workloads on identified hardware and configurations.
The retained executable's SHA-256 is
`47c61ac2919564da49b0958f4347f716af0fb443cf4b5a0d52c2cb89d056a419`.
The [release evidence](final-deployment-evidence.json) retains the final-stage
checks; [clean-link evidence](clean-null-current-evidence.json) retains the exact
executable's isolated unencrypted measurements.

## Earlier release results

| Workload | Observed result | Scope |
|---|---|---|
| Isolated null bulk | Upload 3.50–3.74 Gbit/s, download 3.08–3.10 Gbit/s | Eight shared carriers, eight streams, 30 measured seconds plus five omitted startup seconds. |
| Simultaneous duplex | 1.75–1.84 + 1.76–1.88 Gbit/s | Concurrent one-way tests; every receiver stream carried bytes. |
| Local 100k mostly idle forwards | All 100,000 verified, 6.952 s ramp, 120 s soak, zero errors | Laptop namespaces; swapping occurred. |
| Bulk and HTTP beside 100k hold | 2.084 Gbit/s; 1,168 HTTP req/s; p99 upper bound 32.768 ms | Mixed load, not an isolated bulk test. |
| Deployed capacity stage | All 8,192 held forwards verified, zero forwarding errors | Earlier eight-carrier cohort, before the current Netherlands outage. |
| Authenticated burst at 32 workers/client | 1,024/1,024 passed | Earlier four-route deployment measurement. |
| Authenticated burst at 64 workers/client | Germany 1,024/1,024; Netherlands 1,020/1,024 | Four Netherlands TLS timeouts remain failures. |
| Latest Netherlands controls | Current 0/4, previously working 0/4, upstream null 0/4 | Authenticated 1 MiB requests; severe loss between captured interfaces. |

Seven final-binary virtual profiles passed: random loss, reordering, harsh
jitter/loss, asymmetric rates, ACK-limited duplex, outage and pcap restart.
Reload continuity passed 256 active streams through 18 edit checkpoints with
20/70 ms directional delay, 20/50 Mbit/s caps, 0.3% loss and 5% reorder.
Root race/vet and fork suites passed at the recorded release checkpoint.

A saturated virtual 1/100 Mbit/s duplex configuration with timing/credit
extensions disabled left an upload stream with zero measured bytes, including a
longer repeat. This is a known failed gate, not universal asymmetric-link support.

## Resources and measurement limits

The laptop has an Intel i5-13420H, 12 logical CPUs and about 7.4 GiB RAM. Both
endpoints and generators share it. Clean bulk averaged roughly 1.7–2.3 occupied
CPU cores per tunnel and less than 60 MiB peak RSS with no tunnel swap.
The 100k hold peaked near 1.83 GiB RSS per tunnel; RSS plus swap reached roughly
1.90/2.32 GiB client/server. Kernel sockets and generators are additional.
Deployed 8k-load tunnel RSS peaked around 153–225 MiB.

Rates are received application payload, excluding tunnel overhead. HTTP p99
values are logarithmic histogram upper bounds. Duplex uses concurrent one-way
iperf clients; historical iperf `--bidir` role-order measurements are not accepted.
Seeded live runs still vary with scheduling; virtual-clock KCP tests check exact
repeatability. Local capacity does not establish real-host WAN throughput,
100k busy customers, multi-day stability or universal production readiness.

The [clean-link report](CLEAN-LINK-CURRENT.md) explains the unresolved gap from
historical peaks. The [Netherlands report](NETHERLANDS-DIAGNOSIS.md) explains the
current path failure. Those path-failure and tuning-pause statements describe that earlier checkpoint;
current reachability and incident work are recorded in STATUS.md.

## Reproduction

```sh
python3 scripts/with_test_lock.py -- make build bench-build
python3 scripts/with_test_lock.py -- make vet test
python3 scripts/with_test_lock.py -- sudo python3 scripts/netns_bench.py --enterprise --binary build/super-paqet \
  --block null --shared-source --sessions 8 --workers 8 \
  --duration 30 --warmup 5 --iperf --output build/clean-bulk
python3 scripts/with_test_lock.py -- sudo python3 scripts/stress_links.py --binary build/super-paqet \
  --duration 20 --profile --output build/wan-matrix
python3 scripts/with_test_lock.py -- sudo python3 scripts/live_reload_netns_test.py --binary build/super-paqet \
  --streams 128 --cycles 12
```

Bulk scripts expect iperf3 at `build/iperf-local/bin/iperf3`; that locally installed
3.20 tool is retained. To rebuild it from upstream source, use its standard
configure/make/install workflow with prefix `$PWD/build/iperf-local`.
Tests need Linux root access, iproute2, iptables, libpcap and the built workload
utility. Each run writes new evidence under its chosen ignored build directory.
For the exact retained deployment executable, use the command in the clean-link
report and its compatibility-library environment where needed.

### Reordering with a bandwidth ceiling

`netns_bench.py --strict-rate` and `compare_receive_paths.py --strict-rate`
install an independent parent TBF token bucket and a child netem impairment
queue. Netem's immediate reordering path can bypass its own rate-delay
calculation; a single `netem rate ... reorder ...` queue therefore does not
establish a strict link ceiling. See the
[kernel implementation](https://github.com/torvalds/linux/blob/master/net/sched/sch_netem.c).
Earlier such receipts remain valid named fault experiments, but must not be
presented as proof of throughput within a physical bandwidth cap.

Strict mode requires positive rates in both directions, including scheduled
epochs. Omitted reverse rates inherit the forward rate. The parent permits a
bounded burst of at least 16 KiB or one millisecond of configured traffic;
the child retains the packet-queue limit and all delay/loss/reordering settings.
Scheduled changes update both layers and retain the hierarchy. All shaping is
inside the disposable namespaces; production and host qdiscs are unchanged.
Receipts identify `strict_rate` and preserve final qdisc counters. Compare both
executables with the same shaping mode; older and strict receipts describe
different link models and cannot be pooled into one performance median.

```sh
python3 scripts/with_test_lock.py -- sudo python3 scripts/netns_bench.py \
  --binary build/super-paqet --bridge --strict-rate --rate-mbit 100 \
  --delay-ms 40 --jitter-ms 20 --reorder 50 --queue-packets 4096 \
  --sessions 4 --packet-workers 2 --duration 30 --seed 806 \
  --output build/reorder-strict-unique
```

## Netherlands repaired-path check

The resumed [path diagnosis](NETHERLANDS-DIAGNOSIS.md) qualified the selected
S/PA, null, MTU1350 profile on the original tuples: 1024 checked TCP churn echoes
(64 workers per client), sixteen continuous two-minute streams without retry,
eight complete 10 MiB Reality downloads and four post-cleanup 1 MiB downloads.
Germany and public-domain regression checks passed. This is an additional finite
WAN repair gate; it does not resolve the deferred clean-link historical throughput
gap or substitute for a thousands-of-busy-customers qualification.

The same Netherlands profile subsequently passed the equivalent finite
connection-churn and two-minute echo-soak gate on Finland 65.109.249.222, with
four full 10 MiB Reality downloads and final public/regression checks.
[Measurements and older failed-IP control](FINLAND-CHECK.md).
