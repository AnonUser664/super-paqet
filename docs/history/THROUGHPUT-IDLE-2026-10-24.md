# Clean-link throughput recheck — 24 October 2026 (Tehran)

The earlier approximately 9% upload deficit **does not reproduce** in the
counterbalanced repeat. Both exact executables deliver effectively equal
throughput in this local clean-link profile. This supersedes interpreting the
earlier four runs as evidence of an inherent bandwidth cost of the stall fixes;
it does not erase their measurements or resolve the separate HTTP tail samples.

| Received application throughput | Old final.1 | Current stalls.1 | Current versus old |
|---|---:|---:|---:|
| Upload, mean of four runs | 5.901 Gbit/s | 5.923 Gbit/s | +0.38% |
| Download, mean of four runs | 4.149 Gbit/s | 4.168 Gbit/s | +0.46% |
| Upload, median | 5.911 Gbit/s | 5.908 Gbit/s | −0.04% |
| Download, median | 4.148 Gbit/s | 4.174 Gbit/s | +0.63% |

Differences this small are within the observed run variation; they are not a
new optimization claim. Upload ranges are 5.866–5.916 Gbit/s old and
5.893–5.982 Gbit/s current. Download ranges are 4.118–4.182 old and 4.115–4.210
current. All eight primary runs and both declared conditioning runs pass their
workload and owned-firewall cleanup gates. Unrelated firewall rules remain;
no namespaces remain after the matrix. No production host is accessed or changed.

## Exact comparison

The two executables are reused without rebuilding:

- Old `enterprise-2026.10.13-final.1`, SHA-256
  `df9b3ccb9e76d1f597f09165624dd5d0fdc66b920dc92bccefc0ecf7f63dc96f`.
- Current `enterprise-2026.10.24-stalls.1`, SHA-256
  `71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc`.
- Archived workload helper, SHA-256
  `25de9849977cbe567ce033d9df84109e34145728d2ea55a0fa0ad74d4835eba9`.

Each fixture uses the original clean-bulk arguments: eight measured seconds per
direction after two omitted warmup seconds, sixteen parallel TCP flows, null
encryption, SA/SA, four independent fixed source ports, conversation-aware
listener, two backend capture workers and adaptation enabled. Manual KCP
0/30/2/nc=1, 4096-segment window ceilings, MTU 1350, delayed bulk writes and
256-byte small-write flushing remain unchanged. ACK timestamps, credit hints
and adaptive mux buffers remain disabled. No emulated delay, loss, reordering
or bandwidth cap is introduced.

Client affinity is CPUs 0–3 with GOMAXPROCS 4; server affinity CPUs 4–7 with
GOMAXPROCS 2; generators/targets CPUs 8–11. The ordinary desktop remains running;
no applications, power governors or fan settings are stopped or changed. The
process inspection finds no other test/load generator. One outer machine-wide
test reservation covers telemetry, the entire matrix and fixture cleanup.

Before testing, the controller declares one old and one current conditioning
run, then the primary order **old/current/current/old/current/old/old/current**.
Every run gets its own output directory. Conditioning results remain available
and are labelled in advance; they are not removed after inspecting performance.
The A/B fixture uses the selected executable at both endpoints, as in the earlier
comparison; it is not a new capacity benchmark of the live mixed-version fleet.

## What the telemetry establishes

The initial old conditioning run reaches 8.849 Gbit/s upload while the laptop
has cold/turbo headroom. The following conditioning run reaches 5.639 Gbit/s.
The first monitored CPU's mean reported frequency falls from approximately
3.37 to 2.37 GHz between these phases. Package temperature reaches 99°C, the
TCPU sensor reaches approximately 100°C, and CPU 0's package thermal-throttle
counter increases by 242 and 144 within the respective sampled phases. These
package counters are shared hardware evidence; counts across CPUs must not be
summed as independent events. The cold result is not sustained capacity.

After conditioning, both versions settle near 5.9 Gbit/s upload, and alternating
their order does not reveal a persistent current-binary penalty. One-second host
samples preserve background process CPU deltas, core frequencies, thermal
counters, temperatures, CPU pressure and phase identity. Background desktop and
Codex/terminal activity is measured rather than assumed absent.

This confirms that the original 9–10% deficit is **not a reproducible inherent
cost in the matched clean-link repeat**. Laptop activity is a plausible
contributor to the earlier result. However, the earlier runs did not record
matching host telemetry, so neither the user's activity nor thermal state can
be identified as its exact historical cause. The observed thermal/clock effect
is an additional demonstrated source of substantial short-run variation.

No conclusion here extends to every WAN, CPU or workload, and the separate
earlier HTTP latency outliers are not requalified by an iperf repeat.

## Evidence

[Compact receipts](throughput-idle-2026-10-24.json) include every exact command,
per-run transfer/CPU figures, cleanup, executable/controller/harness hashes,
per-phase host aggregates and the post-run power policy/thermal sensor labels.
Full raw results, failed-gate location if any, controller logs and one-second
telemetry remain under
`build/throughput-idle-20261023T225829Z-825095/`. The experiment spans
23 October 22:58 UTC into 23:02 UTC, already 24 October locally. Existing
[stall qualification records](PRODUCTION-STALLS-2026-10-24.md) remain intact.
