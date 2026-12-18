# Six-host isolation.1 rollout, 2 November 2026

The user explicitly requested deploying the latest source to all production
hosts. The completed rollout installs **enterprise-2026.11.02-isolation.1**, source `1ec253e6f6bad13a513ff533634afa8dc8ae48a6`,
executable SHA-256 `f6c9da0897f0b36f9b5f7203b18f8ecc037f2f2265f887c5f3843cea2f2acadf` on all six existing hosts. Operations ran on
1 November UTC, already 2 November in Tehran. No new server was added.

## Installed fleet and preserved settings

| Host | Previous → final tunnel PID | Health | Unchanged config SHA-256 |
|---|---|---|---|
| 91.107.251.85 | 1863466 → 2432943 | ok | 70f95f0c702bd940835f27c11f1ab343c64ba15bbc807eac807754ce6d9cd181 |
| 65.109.211.233 | 1177615 → 1836071 | ok | dbe230b664b68f1db07016abc80187617a8c7ba436fd02ae6ef9c2601418e9c3 |
| 171.22.132.226 | 4026028 → 519403 | ok | 8a38687af7b3453bf4a4337a1d6d50711a7b3232d5cc631866e18e99e618b800 |
| 94.139.180.147 | 532643 → 982403 | ok | cdc2765c1904cd17571a6beae09505ff10acce08877743c25a97aade9c998792 |
| 94.139.180.109 | 919026 → 1372976 | ok | 6d7cf00787ca7be83e2675f1ebb47bf6a479a47773eb6c952ab8597197fe4647 |
| 94.139.180.142 | 774719 → 1244416 | ok | 144db49b3e9ca3ef352df06040fce083463888a333e670d781bb160de92f4558 |

All final disk and running executable hashes match the release. Systemd units
remain enabled, observer jobs remain active, configurations/unit contents and
Xray/Nginx process identities match their preflight snapshots. Logging remains
warning level, metrics loopback-only, profiling disabled. SA/SA, null encryption,
port 29999, adaptive control, four independent client source slots, capture
worker counts and GOMAXPROCS placement remain unchanged. No Xray, Nginx, WARP,
DNS or network policy is modified. The retired hosts/IPs are untouched.

This release includes the [pending-opening isolation guard](https://github.com/AnonUser664/super-paqet/blob/48d4c5e2bd821cfca10bef21d2ff39b5f584a1d1/docs/history/FRANCE-INCIDENT-2026-11-02.md)
and [recovery-readiness ownership/retry fixes](https://github.com/AnonUser664/super-paqet/blob/48d4c5e2bd821cfca10bef21d2ff39b5f584a1d1/docs/history/EXPLORATION-2026-10-30-RECOVERY.md).
With the unchanged three-peer/200,000-connection configs, the new default bounds
unfinished TCP/UDP openings at **4096 per peer**, before global admission.
Successful openings immediately release this quota; established relays still
use the ordinary process connection limit. Per-peer pending/limit/rejection
metrics and rate-limited `peer.opening_capacity` warnings expose saturation.
An unusually large healthy burst may need an explicit measured opening ceiling.
This is not absolute CPU/NIC/memory isolation or a cure for backend WARP crashes.

## Rollout and application acceptance

All six old processes were checked and all 18 authenticated 1 MiB application
controls passed before mutation. The candidate was uploaded to each host,
checked by hash and run through its public `version` and `config validate`
commands against the actual unchanged config before the first restart.

The emergency client .147 was the first upgraded canary. Its six forwards passed
against the old backend release. Germany, Finland and France were then replaced
one at a time; fresh source-tuple pings verified each new backend. The idle
emergency client was deliberately restarted once more after those backend
restarts to avoid waiting for its stale conversations to expire; its six
application forwards passed against the new backend release. The two busy
clients were then replaced one at a time with their own six-forward controls.
Backend restarts necessarily interrupt established customer streams; these
connections cannot survive loss of the backend process's KCP state.

Final checks repeat both protocols across all three countries on all three
clients; all **18/18 final checks pass**. Across preflight, canary, intermediate
and final phases, **60/61 authenticated application checks passed**, each
requiring HTTP 200 and exactly 1,048,576 downloaded bytes. These use disposable
local Xray clients with credentials held only in RAM/stdin, injected over owned
SSH TCP relays into actual client-local 800x/900x forwards. They do not verify
every public Nginx entrypoint, customer ISP or destination. Probe processes,
sockets and SSH channels are cleaned up. No probe binary/config was installed
on customer hosts.

Any unsuccessful first attempt remains part of the count above; the controller
allows one explicitly recorded retry before rejecting a route. Retained failed
application attempts:

- 94.139.180.109 → germany shadowsocks, after: exit 28, 0 bytes, timing ['0.000000', '30.002219'].

A successful retry does not identify the cause of a cold-start timeout. Final
route controls and the following observation decide deployment acceptance;
initial failures are not erased or counted as successful transfers.

A further 60-second finite observation checks stable final tunnel PIDs, health,
zero unexpected systemd restarts, unchanged application identities/configs/units,
and active observers. The existing ten-second production observers continue
through 6 November 18:29 UTC with their bounded journals/resource evidence.
Those observations are finite acceptance, not a one-day reliability claim.

## Rollback

Every replacement was protected by an independent ten-minute systemd rollback
timer. All six timers were disarmed after their acceptance gates. No rollback
was needed. Each host retains its prior executable, config snapshot and guarded
rollback script under:

`/root/super-paqet/isolation1-20261101T214453Z/`

`previous` is the old stalls.1 executable, `conf.before.yaml` is the unchanged
config and `rollback.py` restores the old executable only if this rollout's
new hash is still installed, then restarts the tunnel. The script does not
restore a retired IP/config or alter application services. Inspect current
hashes before use; a rollback restart also interrupts established streams.
Only this attempt's timer names are stopped, and older evidence is preserved.

## Exact-release local qualification and retained adverse attempts

The release comes from a clean implementation worktree at `1ec253e6f6bad13a513ff533634afa8dc8ae48a6`. Root race
checks and vet passed there. The initial main-checkout root invocation also
walked ignored historical `.go` fragments beneath `build/` and failed to compile
those fragments, while the actual runtime packages passed. Its failed log is
retained; no application defect is inferred from that artifact-discovery error.

The first package linked the laptop libpcap.so.1 ABI and was never deployed.
Its clean check passed, one asymmetric iperf download result exchange failed,
and a separate candidate repeat passed. A baseline comparison and an old-backend
recovery attempt could not start because the retained old executable required
libpcap.so.0.8, absent from that test environment's search path. These setup and
runtime failures are retained in the receipt; they are not recast as successes.

The final exact package is linked against the retained server-compatible
libpcap.so.0.8, with the fixture loader path explicitly set for both versions.
Its predeclared finite gates all pass:

| Exact package gate | Outcome |
|---|---|
| Clean null, SA/SA, four sessions, client/server GOMAXPROCS 4/2 | Receiver upload 7.796 Gbit/s, download 4.865 Gbit/s; six measured seconds per direction |
| Strict 50/10 Mbit/s caps, lossless 80 ms RTT | Receiver upload 39.932 Mbit/s, download 8.127 Mbit/s; eight measured seconds per direction |
| Repeated source-tuple fault against old stalls.1 backend | Four held sequenced 16 KiB streams preserved; zero held errors; healthy peer 176 successful exchanges |
| All source tuples faulted against new backend | Four held sequenced 16 KiB streams preserved; zero held errors; healthy peer 176 successful exchanges |

Both recovery gates verify two backend capture workers, retained logical
carriers, unchanged healthy siblings, owned-rule cleanup and four-carrier
ceiling. Namespace/qdisc/firewall changes are confined to owned fixtures and
cleanup receipts pass. The shared machine-wide lock covers builds, tests,
production probes and child cleanup. No concurrent agent test was interrupted.

These short unpinned laptop measurements are release screens, not proof of an
improvement over prior throughput or target-host capacity. The earlier
intermittent result-exchange failure remains unexplained; successful final gates
and live acceptance do not resolve every adverse October 30 WAN experiment or
prove every censorship pattern is recoverable. France's WARP memory growth
remains a separate unresolved production dependency issue.

[Compact non-secret evidence](fleet-isolation1-evidence-2026-11-02.json) records
all host hashes, exact qualification commands, outcomes, application receipts,
timer state and private artifact hashes. Raw local evidence remains under
`build/rollouts/peer-isolation-20261101T2136Z/`. The exact deployed executable is
retained at `build/releases/isolation.1`; source checkpoints and deployment
acceptance are distinct records.
