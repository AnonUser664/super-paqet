# Current status

Latest production application review: **2 November 2026 (Tehran)**. France
recovered without operator changes. Its kernel killed WARP at 21:00:37 UTC on
1 November after about 3.2 GiB anonymous RSS; WARP restarted automatically.
Authenticated France Shadowsocks transfers through both busy clients and a
Reality control pass. Germany/Finland retained delivery during the event; all
six tunnel processes retain the expected stalls.1 executable and zero restarts.
See the [incident evidence and limits of the diagnosis](history/FRANCE-INCIDENT-2026-11-02.md).

A separate fault test reproduced global admission exhaustion by unanswered
openings to one peer. A local candidate adds a bounded pending-opening budget
per peer, shared by TCP/UDP, with metrics and live limit reload. Root race/vet
and repeated failure-isolation tests pass. **This guard is not deployed**;
production binaries/configs/application services remain unchanged. It does not
supply CPU/NIC isolation or clear the earlier WAN candidate's failed gates.

## Local recovery-readiness candidate

The [30 October exploration](history/EXPLORATION-2026-10-30-RECOVERY.md) adds
progress-gated capability retries, terminal refusal/ownership guards and clearer
readiness/sequence diagnostics. Native checks and final raw recovery pass, and
100,000 held forwards establish/verify/close without error. Clean bulk medians
remain about 5.870/4.138 Gbit/s. **Overall WAN qualification is not cleared:** a
primary asymmetric iperf result exchange fails, and an earlier severe-link startup
deadline remains unexplained despite successful repeats. The candidate is local;
no fleet tunnel upgrade is performed. This source checkpoint is not a release.

## Deployed versions

| Role | Hosts | Version | Executable SHA-256 |
|---|---|---|---|
| Clients | 94.139.180.109, 94.139.180.142; emergency 94.139.180.147 | enterprise-2026.10.24-stalls.1 | `71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc` |
| Backends | Germany 91.107.251.85; Finland 65.109.211.233; France 171.22.132.226 | enterprise-2026.10.24-stalls.1 | `71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc` |

Common runtime source is `89e1a5b6fc0c5e1848e1cb201dd2db7eb0694027`.
The release fixes retained failed-opening state and bounded migration capability
retries. All three backends are now updated as requested, and .147 is installed
with the same six forwards/four-carrier profile. Existing .109/.142 processes and
configs remain unchanged. See the [fleet rollout](history/FLEET-STALLS1-EMERGENCY147-2026-10-24.md).
A source commit or Git push is not a deployment.

## Active profile and forwarding

All countries use **SA outbound / SA return**, null encryption, backend port
29999, adaptive control and four independent client source ports. Stall detection
is ten seconds; recovery retry cooldown fifteen seconds. Client Go parallelism
is four, backend parallelism two; backend capture workers two. See the
[deployment guide](DEPLOYMENT.md) and [recorded configs](deployed/README.md).

| Country | Client Reality forward | Client Shadowsocks forward | Backend application ports |
|---|---:|---:|---|
| Germany | 9001 | 8001 | 443 / 8880, backend loopback targets |
| Finland | 9002 | 8002 | 443 / 8880 |
| France | 9003 | 8003 | 443 / 8880 |

All three live Reality handshake targets were `wikipedia.org:443` at verification.
The removed Germany secondary address and retired .14/.118 clients are historical
only. Do not restore their archived configs as current deployment templates.

## Latest verified results

- The 24 October twenty-hour review samples client peaks of 4,549/4,812 forwards,
  about 184 MiB RSS and mean tunnel CPU 0.87/0.86 cores. Current mux stream counts
  match active forwards. There is one preserving Finland recovery, completing
  about 0.376 s after its probe starts. Most remaining opening failures concern
  France while ACK progress continues. Shortening probe/retry caps would not
  have accelerated that successful event; a smaller silence threshold alone
  does not fix partial-progress detection. Current timeouts remain unchanged.
- Root and full smux race gates passed for the client fixes; source/return-path
  blocking retained sequenced held streams with the old backend executable.
- The earlier completed fleet rollout passes 48 authenticated 1 MiB transfers, including
  two rounds across all six forwards on .147 and renewed checks on .109/.142.
  Existing configs/application identities remain unchanged; all six run the exact
  common hash and enabled services with zero automatic restarts. Earlier client
  rollout also passed 12 rate-limited 8 MiB checks and fifteen–sixteen minutes
  of observation. Backend restarts interrupt paths; the existing client opening
  retry totals grow during the planned upgrade/reconnection window.
  This is finite acceptance, not proof every intermittent customer stall is gone.
- The exact-binary clean bulk repeat measured old/current upload **5.901/5.923
  Gbit/s** and download **4.149/4.168 Gbit/s**, four runs per version. The earlier
  approximately 9% upload deficit did not reproduce. Thermal/clock variation was
  observed; earlier laptop activity is plausible, not causally established.
  See [benchmarks](BENCHMARKS.md) and the [full repeat](history/THROUGHPUT-IDLE-2026-10-24.md).

## Observation and open questions

All six passive observers are upgraded and renewed through **6 November 2026,
18:29 UTC**, retaining their existing directories, warning-level journals,
ten-second cadence and bounded resources. Per-PID resource peaks now carry
coverage timestamps; Linux `VmHWM` is retained separately. Tunnel binary/configs,
PIDs and restart counts remain unchanged. See the
[observer-only renewal](history/EXPLORATION-2026-10-30-RECOVERY.md#observer-only-production-renewal)
and [diagnostics](PRODUCTION-DIAGNOSTICS.md). Retention is size bounded and does
not guarantee a full week of individual ten-second samples.

Remaining questions are partial ACK progress masking ordered delivery stalls,
Finland local output queue pressure, control probes that pass before larger
payloads fail, and earlier HTTP saturation tail variation. Filtering is not
proved as the cause of every stall. All three Xray services also cleanly
stop/started at 22:07 UTC during the review; those target refusals are a separate
application interruption. Migration cannot resurrect sockets closed by Xray.

Use the [decision ledger](EXPERIMENTS.md) before repeating optimizations and the
[test guide](TESTING.md) before starting workloads. Historical results, failures
and superseded deployment decisions remain in [history](history/README.md).
