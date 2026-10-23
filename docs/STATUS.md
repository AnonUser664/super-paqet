# Current status

Last production verification: **23 October 2026, 22:43 UTC** (24 October in
Tehran). Repository cleanup changes no running host, tunnel configuration or
transport behavior. Dated reports are evidence of their own checkpoints;
this page is the current deployment reference.

## Deployed versions

| Role | Hosts | Version | Executable SHA-256 |
|---|---|---|---|
| Clients | 94.139.180.109, 94.139.180.142 | enterprise-2026.10.24-stalls.1 | `71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc` |
| Backends | Germany 91.107.251.85; Finland 65.109.211.233; France 171.22.132.226 | enterprise-2026.10.13-final.1 | `df9b3ccb9e76d1f597f09165624dd5d0fdc66b920dc92bccefc0ecf7f63dc96f` |

Client runtime source is `89e1a5b6fc0c5e1848e1cb201dd2db7eb0694027`.
Client-only rolling restarts fixed retained failed-opening state and bounded
migration capability retries. Backend compatibility and preserving recovery
were verified. A source commit or Git push is not a deployment.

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

- Root and full smux race gates passed for the client fixes; source/return-path
  blocking retained sequenced held streams with the old backend executable.
- 24 rollout 1 MiB application checks and 12 subsequent rate-limited 8 MiB checks
  passed across both protocols, countries and clients. Post-start observation
  lasted fifteen–sixteen minutes with zero opening errors/retries/recoveries.
  This is finite acceptance, not proof every intermittent customer stall is gone.
- The exact-binary clean bulk repeat measured old/current upload **5.901/5.923
  Gbit/s** and download **4.149/4.168 Gbit/s**, four runs per version. The earlier
  approximately 9% upload deficit did not reproduce. Thermal/clock variation was
  observed; earlier laptop activity is plausible, not causally established.
  See [benchmarks](BENCHMARKS.md) and the [full repeat](history/THROUGHPUT-IDLE-2026-10-24.md).

## Observation and open questions

All five bounded observers were renewed through **30 October 21:53 UTC**, under
`/var/log/super-paqet-watch/stalls-20261023T215323Z`. Tunnel logs remain warning
level, metrics bind to loopback port 29090, and profiling is disabled. Retention
rotates within fixed size limits; the deadline does not promise every sample
from an entire week remains available. See [diagnostics](PRODUCTION-DIAGNOSTICS.md).

Remaining questions are partial ACK progress masking ordered delivery stalls,
Finland local output queue pressure, control probes that pass before larger
payloads fail, and earlier HTTP saturation tail variation. Filtering is not
proved as the cause of every stall. All three Xray services also cleanly
stop/started at 22:07 UTC during the review; those target refusals are a separate
application interruption. Migration cannot resurrect sockets closed by Xray.

Use the [decision ledger](EXPERIMENTS.md) before repeating optimizations and the
[test guide](TESTING.md) before starting workloads. Historical results, failures
and superseded deployment decisions remain in [history](history/README.md).
