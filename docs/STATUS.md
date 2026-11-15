# Current status

Latest topology update: **15 November 2026**. Turkey **38.17.65.56** is the
fourth backend, using the existing isolation.1 release. All three clients now
forward **9004 → Turkey 443** and **8004 → Turkey 8880** through peer `turkey`.
Twelve authenticated tunnel application checks and three existing-France
continuity transfers pass; client PIDs and old carrier identities are retained
through live reload. Xray/Nginx/WARP settings are untouched. See the
[Turkey rollout and rollback record](history/TURKEY-DEPLOYMENT-2026-11-15.md).

The latest binary release remains **enterprise-2026.11.02-isolation.1**.
The [original six-host rollout](history/FLEET-ISOLATION1-2026-11-02.md) records
its exact local qualification and retained adverse attempts; Turkey installs
the same executable. The release adds per-peer unfinished-opening admission
and recovery-readiness ownership/retry fixes. The previous WARP memory failure
and intermittent asymmetric iperf exchange remain documented limitations;
this topology addition does not claim to repair them.

## Deployed versions

| Role | Hosts | Version | Executable SHA-256 |
|---|---|---|---|
| Clients | 94.139.180.109, 94.139.180.142; emergency 94.139.180.147 | enterprise-2026.11.02-isolation.1 | `f6c9da0897f0b36f9b5f7203b18f8ecc037f2f2265f887c5f3843cea2f2acadf` |
| Backends | Germany 91.107.251.85; Finland 65.109.211.233; France 171.22.132.226; Turkey 38.17.65.56 | enterprise-2026.11.02-isolation.1 | `f6c9da0897f0b36f9b5f7203b18f8ecc037f2f2265f887c5f3843cea2f2acadf` |

Common runtime source is `1ec253e6f6bad13a513ff533634afa8dc8ae48a6`.
The original six hosts retain their earlier binary rollback bundles. Turkey
retains an installation rollback; all three clients retain their pre-Turkey
config bytes. All rollout timers are disarmed after acceptance. The source code
and deployment records are committed separately. A Git push is not a deployment.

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
| Turkey | 9004 | 8004 | 443 / 8880, backend loopback targets |

Earlier verification of the original three backends recorded Wikipedia
handshake targets; Turkey retains its existing Xray settings.
The removed Germany secondary address and retired .14/.118 clients are historical
only. Do not restore their archived configs as current deployment templates.

## Latest verified results

- The 15 November Turkey addition passes 2 backend-loopback controls, 12 tunnel
  application controls and 3 held France transfers. No existing client or
  backend tunnel is restarted; Turkey is the only new process. Existing peers,
  source ports, six old forwards and application identities are retained.

- The 2 November rollout passes all six forwards on all three clients before and
  after replacement. Exact-package local clean/asymmetric and old/new backend
  recovery checks pass; earlier adverse attempts are retained in the rollout
  record. New default unfinished-opening capacity is 4096 per peer for these
  unchanged three-peer configs; established traffic has no new packet-path work.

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

The earlier six finite observer windows expired on **6 November 2026,
18:29 UTC**. The Turkey addition does not renew them. Warning-level systemd
journals and loopback metrics continue on the services; historical observer
directories retain their bounded evidence. Per-PID resource peaks now carry
coverage timestamps; Linux `VmHWM` is retained separately. That historical renewal preserved tunnel binary/configs,
PIDs and restart counts. See the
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
