# Added TCP delay under load, 14 December 2026

The lifecycle candidate ran in isolated Linux network namespaces. All three
100,000-forward workloads on this executable established, reverified and closed
every held TCP connection with zero reported errors. The 20 ms maximum added
round-trip goal failed under mixed load and on impaired links.

The [probe](../TESTING.md#measuring-added-tcp-round-trip-delay) pairs direct
and forwarded application requests over four persistent socket pairs. It uses
the same target, client namespace and bottleneck for both. The workload
represents established TCP traffic. It excludes proxy encryption, external
providers, new-connection handshakes and customer devices. In particular,
100,000 held connections do not simulate 100,000 busy customers. Both
directions, generators and targets shared one 7.4 GiB laptop. All 100,000
runs used a 4,400 MiB systemd MemoryHigh setting on the fixture group and
used swap. Neither swapping nor CPU scheduling was isolated as a cause.

## Lifecycle candidate

| Scenario | Probes | Median added ms | p99 added ms | Maximum added ms | Above 20 ms |
|---|---:|---:|---:|---:|---:|
| Clean, one HTTP worker | 2,354 | 0.077 | 0.176 | 0.338 | 0 |
| 80 ms RTT, one HTTP worker | 268 | 0.083 | 0.285 | 0.342 | 0 |
| Clean, eight bulk workers, 6.60 Gbit/s | 1,894 | 2.236 | 6.543 | 12.221 | 0 |
| 25,000 held | 2,328 | 0.109 | 0.291 | 0.657 | 0 |
| 100,000 held | 5,013 | 0.110 | 0.398 | 8.453 | 0 |
| 100,000 held, mixed 1.17 Gbit/s | 5,568 | 0.284 | 19.312 | 43.446 | 53 |
| 100,000 held, mixed 2.26 Gbit/s | 4,101 | 3.763 | 21.390 | 312.331 | 50 |
| 80 ms RTT, 100 Mbit/s, 0.3% random loss each way, eight HTTP workers | 258 | 0.109 | 154.028 | 154.108 | 8 |
| 80 ms RTT, saturated 100 Mbit/s, 440 packets | 158 | 0.061 | 208.032 | 215.467 | 27 |

The mixed workloads used eight persistent HTTP workers and eight 1 MiB
download workers. The moderate run inserted 45 ms after each worker's
download and completed 355,004 small HTTP requests in 16 seconds. The
unrestricted run completed 29,756. Both used an 18-second hold. The plain
100,000 hold ran for 15 seconds after a 7.21-second ramp. Check absolute
latencies too. In the capped 440-packet test, the bridge recorded 13,946
drops and direct p99 itself reached 683 ms. Loss on an ordered stream can
delay later bytes while the receiver waits for missing data. The time paired
probes spend waiting reduces sample counts during stalls.

## Experiments and decisions

- Pacing A reduced startup and periodic probe multipliers, used a steady
  multiplier of one and reduced the send rate at elevated repeat traffic.
  At 440 packets it reduced drops to 1,852 and 2,118, but added p99 was
  still 207 and 221 ms. At 1,200 packets throughput fell from 69.79 to
  64.50 Mbit/s. Rejected.
- Pacing B preserved the normal steady multiplier, limited probes on longer
  paths and backed off on elevated repeat traffic. The 1,200-packet run
  improved added p99 from 198 to 1.25 ms but lost 7.8% throughput. On
  500 Mbit/s with 20 ms RTT, goodput fell from 378 to 360 Mbit/s. The
  asymmetric 50/10 Mbit/s case still showed 356 ms added p99. Single
  comparisons with substantial variability do not justify a default change.
- Moving setup and logging away from the parked relay shrank the compiled
  relay frame from 1,064 to 488 bytes. Peak resident plus swapped memory
  changed from 1,921,860 to 1,859,564 KiB on the server and from 1,921,844
  to 1,950,852 KiB on the client. Mixed 100,000 p99 was 49.55 ms and
  goodput 2.23 Gbit/s. The patch was withdrawn. Host memory pressure and
  different session placement limit any causal comparison.

## Receipts

The local worktree retains each run under `build/reviews/paired-<id>/` with
arguments, executable hashes, configuration, raw probe summaries, qdisc
counts and cleanup. All 26 fixtures reported clean rule removal and zero
workload errors. The final namespace list was empty. All ran serially with
four sessions, adaptive control, null encryption, two backend capture
workers, default fixture packet settings, Go parallelism 4/2 and scheduler
placement on CPUs 0–11. Each ordinary workload ran eight seconds.

| Directory suffix | Coverage |
|---|---|
| jo742_ko | Clean, delayed and bulk |
| e_s0gkgx | 25,000 held, saturation and loss |
| i44hq06t | 100,000 held |
| ypcuh3jq | 100,000 mixed |
| 0sbukr7n | 100,000 mixed with a bulk pause |
| fzzgculb | Pacing A and controls |
| 1d_p5yz6 | Pacing B and controls |
| bkemtc26 | Smaller stack frames |

The retained runtime hash is
`41adf3a5509b6e48f8163b68bc9319c2813d23344c5e7a1170864066e764fb01`.
Experimental overlays and the withdrawn patch are under `probe-gain-k8vaasz5`,
`probe-bounded-ywnm8o92` and `stack-xqt_5q27`. The final engine race suite
and 42 Python tests passed in `paired-check-wo9xwgd_`.
