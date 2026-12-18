# Current status

The **14 December 2026** lifecycle rollout upgraded three clients and six
backends. The final authenticated transfer checks passed on all 36 direct
forwards and all 30 customer-facing Nginx routes. The historical YAML
snapshots predate the France replacement and GB addition. Verify live
inventory before using a snapshot for rollback.

The [18 November rollout](history/MIXED-LOAD-DEPLOYMENT-2026-11-18.md)
covered the original seven hosts. It recorded the ten-minute observation,
24 application checks and the rollback location for that deployment.

## Deployed versions

| Role | Hosts | Version | Executable SHA-256 |
|---|---|---|---|
| Clients | 94.139.180.109, 94.139.180.142; emergency 94.139.180.147 | enterprise-2026.12.14-lifecycle.1 | `0a512741d2e1de0721ffeefde2017c50f9f75ccf8b0e6fec6d43195091913071` |
| Backends | Germany DE1 91.107.251.85, DE2 91.107.148.109, Finland 65.109.211.233, France 5.196.27.174, Turkey 38.17.65.56, GB 57.129.200.222 | enterprise-2026.12.14-lifecycle.1 | `0a512741d2e1de0721ffeefde2017c50f9f75ccf8b0e6fec6d43195091913071` |

The executable was built from `3311ab6ffcf2d04c88f232aa1048d0f65176f7ab`. Each host
retains its previous executable in `/root/super-paqet/lifecycle-RtagYrfG/previous`.
Post-restart checks after the six backend upgrades required 24 transfer retries.
The final fleet and Nginx checks passed on the first attempt. Local deployment
receipts are in `build/rollouts/lifecycle-RtagYrfG/` and
`build/rollouts/lifecycle-ingress-C23HJngE/`.

## Local candidate

Commit `b923190` includes the reconnect changes and rejects unsupported
control messages at the header. The application race suite and vet passed
locally. The canary on live traffic is pending. The performance receipts
cover the reconnect binary built from `b95ad37`.
[Reconnect review](history/RECONNECT-REVIEW-2026-12-15.md)

## Direct-client candidate

The opt-in `compact_carriers` listener passed a local test with four VPS
carriers and 10,000 direct carriers pooled across 100 source sockets. Peak
server RSS fell from 1.34 GiB to 0.97 GiB. The candidate sustained 1.20 Gbit/s
in each direction with zero customer timeouts. In the matched VPS-only
comparison, upload increased 1.3% and download decreased 1.5%, within the
5% regression limit.

The full topology remains open for production qualification. With 24 VPS
carriers and 10,000 direct carriers, 6,790 customer flows timed out. The
20,000-carrier trial established all direct flows, then reached the same-host
fixture memory guard before verification finished. These results cover a
local candidate. The fleet still runs the version recorded above.

## Active profile and forwarding

All countries use **SA outbound / SA return**, null encryption, backend port
29999, adaptive control and four independent client source ports. Stall detection
is ten seconds; recovery retry cooldown fifteen seconds. Client Go parallelism
is four, backend parallelism two; backend capture workers two. See the
[deployment guide](DEPLOYMENT.md) and [recorded configs](deployed/README.md).

| Country | Client Reality forward | Client Shadowsocks forward | Backend application ports |
|---|---:|---:|---|
| Germany DE1 | 9001 | 8001 | 443 / 8880, backend loopback targets |
| Germany DE2 | 9011 | 8011 | 443 / 8880 |
| Finland | 9002 | 8002 | 443 / 8880 |
| France | 9003 | 8003 | 443 / 8880 |
| Turkey | 9004 | 8004 | 443 / 8880, backend loopback targets |
| GB | 9005 | 8005 | 443 / 8880 |

Earlier verification of the original three backends recorded Wikipedia
handshake targets; Turkey retains its existing Xray settings.
The removed Germany secondary address and retired .14/.118 clients are historical
only. Do not restore their archived configs as current deployment templates.

## Latest verified results

- The 18 November binary rollout passed 24/24 authenticated application checks after ten minutes. [Fleet evidence](history/MIXED-LOAD-DEPLOYMENT-2026-11-18.md)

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
