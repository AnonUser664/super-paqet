# Benchmark results and limits

Results apply to the stated binaries, workloads and resource budgets.
[Testing](TESTING.md) explains how to reproduce a comparison.

## Dual-listener candidate, 17–18 December 2026

| Local workload | Result |
|---|---|
| Four VPS carriers and 10,000 direct carriers pooled across 100 source sockets | Compact customer mode reduced server peak RSS from 1.34 to 0.97 GiB. It delivered 1.20 Gbit/s each way with all customer replies verified. Customer p99 rose from 18.6 to 30.5 ms. |
| Four-carrier VPS-only clean comparison | Candidate averaged 4.50 Gbit/s upload (+1.3%) and 3.95 Gbit/s download (−1.5%), within the 5% regression limit for this comparison. |
| 10,000 direct carriers pooled across 250 source sockets | The customer-only control passed. Mixed load caused timeouts. Go soft memory budgets prevented the earlier fixture kills and failed to restore delivery. |
| 24 active VPS carriers and 10,000 direct carriers | 6,790 customer flows timed out. |
| 20,000 direct carriers with concurrent VPS fixture | All direct flows opened. The same-host fixture stopped at its memory guard before verification finished. Server RSS peaked at 1.73 GiB. |

The full mixed topology remains unqualified. The generator and tunnel ran
on a shared host, and customer conversations reused outer source sockets.
The local summaries and executable manifests are under
`build/qualification-receipts/2026-12-18-direct-client/`.

## Earlier baselines

- The matched October clean directional repeat averaged 5.923 Gbit/s upload
  and 4.168 Gbit/s download for the recorded stalls build. These were short,
  uncapped directional tests. [Exact repeat](history/THROUGHPUT-IDLE-2026-10-24.md)
- The December three-minute run with 100,000 held application forwards
  verified every forward at 2.099 Gbit/s bulk and 11.66 ms added p99 after a
  smux change. The three-minute 200,000-forward cases missed retention.
  [Scale review](history/SCALE-2026-12-16.md)
- With 80 ms RTT and 50/10 Mbit/s caps, the clean single-stream controls
  verified 100 MB at 40.7 and 8.0 Mbit/s. Reverse ACK traffic did not explain
  the rate gap. [ACK accounting](history/ACK-BUDGET-2026-10-13.md)

A held application forward is a stream inside a carrier. Capacity for held
forwards and capacity for independently active KCP clients require different tests.
