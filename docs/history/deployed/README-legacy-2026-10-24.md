# Client-only stall fixes — 24 October 2026 (Tehran)

The YAML snapshots below are unchanged by this update. Clients .142/.109 now
run stalls.1, SHA-256
`71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc`;
backends retain final.1, SHA-256
`df9b3ccb9e76d1f597f09165624dd5d0fdc66b920dc92bccefc0ecf7f63dc96f`.
All 24 authenticated rollout downloads pass, including Reality on all three
countries. Current Xray targets are Wikipedia; Xray settings are not stored in
these tunnel snapshots and were not edited by this update. See the
[stalls investigation and rolling acceptance](../PRODUCTION-STALLS-2026-10-24.md)
for source identity, adverse benchmark results, rollback and observer retention.
Older entries below retain their dated acceptance limits.

# Current common SA/SA profile — 16 October 2026

Current snapshots: [Germany](../../deployed/91.107.251.85.yaml), [Finland](../../deployed/65.109.211.233.yaml),
[France](../../deployed/171.22.132.226.yaml), [client .109](../../deployed/94.139.180.109.yaml) and
[client .142](../../deployed/94.139.180.142.yaml). All countries now use SA/SA, null encryption,
port 29999 and four independent client source ports. The backend transport
settings match after excluding host addresses/interface metadata. Germany's
unassigned .233 listener is removed and its application targets remain backend
loopback. The obsolete Germany snapshot filename is replaced with .85.
Four complete authenticated Shadowsocks 1 MiB transfers pass per client on
production port 8001. Reality remains unqualified by user direction. Rollback
protection, hashes and preservation checks are in the
[rollout record](../GERMANY-SA-ROLLOUT-2026-10-16.md). The sections below describe
earlier dated checkpoints and do not override this snapshot.

# Germany target repair — 16 October 2026

The two client YAML snapshots now contain Germany's accepted loopback targets:
port 8001 → backend 127.0.0.1:8880 and port 9001 → backend 127.0.0.1:443.
The raw peer remains 91.107.251.85:29999 with S outbound / PA return, null
encryption and four independent source ports. Four complete authenticated
Shadowsocks transfers pass on each client; intermittent Reality is excluded from
acceptance at the user's direction. No backend snapshot, binary, application
service, France/Finland peer or unrelated forward changed. See the
[Germany repair record](../GERMANY-PATH-2026-10-16.md) and its evidence for exact
live hashes, backups, qualification failures and cleanup. The Germany backend
snapshot retains an unused .233 listener; that address is not currently assigned.

# Current France/Finland rollout — 16 October 2026

The current tunnel-only rollout snapshots are:

- [Client 94.139.180.109](../../deployed/94.139.180.109.yaml)
- [Client 94.139.180.142](../../deployed/94.139.180.142.yaml)
- [Finland 65.109.211.233](../../deployed/65.109.211.233.yaml)
- [France 171.22.132.226](../../deployed/171.22.132.226.yaml)

Both countries use SA/SA, quoted null encryption and four independent client
source-port carriers. Finland's listener/source, both client peer endpoints and
both Finland application targets now use .211.233. France keeps its existing IP
and target ports. Germany was unchanged at this earlier rollout; see the later target repair above.
Adaptive settings, worker counts, warn logging and the pinned final.1 executable
remain unchanged. The obsolete Finland secondary-address startup drop-in was
removed; primary .211.233 remains managed by the existing host network setup.

Xray, WARP, DNS and Nginx were explicitly left unchanged. Finland Reality retains
its independent known failure; the user requested only the tunnel workaround.
The snapshot hashes are verified against the accepted live configuration.
See [the rollout record](../TWO-COUNTRY-ROLLOUT-2026-10-16.md) for acceptance and
remaining limitations. Prior .249.222 and .14/.118 files below are historical
snapshots, including the retired secondary-address drop-in, not active profiles.

# Current additional-client snapshot — 13 October 2026

The current release and five-host topology are recorded in [STATUS.md](../../STATUS.md).
[94.139.180.142.yaml](../../deployed/94.139.180.142.yaml) and
[94.139.180.142.service](../../deployed/94.139.180.142.service) are the new client's installed
configuration and tunnel unit. They use the same final.1 executable and runtime
settings as the existing client .109, adapting only host interface/IP/gateway MAC
and its 4096 MiB memory budget. Four country carriers use independent source ports;
GOMAXPROCS=4, one capture worker, S outbound / PA return, adaptation on and warn
JSON logs. The six forwards target country ports 443 and 8880. See the
[deployment report](../CLIENT142-DEPLOYMENT-2026-10-13.md) and
[receipt](../client142-deployment-evidence-2026-10-13.json) for authenticated
checks, expected Finland Reality exception and the observer deadline.

The files and description below are historical 12 October snapshots; the old
.14/.118 clients remain stopped. For .109's current configuration, see its
[recorded replacement-client profile](../archive/production-exploration-2026-10-12/94.139.180.109.yaml).
The dated snapshot reports must be read with current status, particularly the
later move of Reality targets from 2096 to 443.

# Recorded production configuration

All five hosts run **enterprise-2026.10.12-opening.10**, runtime source
`2d0e8d10c13a79a6b71668fc91aa8fb6a94af7b1`, executable SHA-256
`22b2f1ab66b625403048cc52743fb811ece853b2c84c771932c4e66de9091f7c`.
These YAML files remain byte-for-byte identical to the live configurations
verified at the [12 October promotion](../OPENING-DEPLOYMENT-2026-10-12.md);
the [receipt](../opening-deployment-evidence-2026-10-12.json) records hashes,
service identities and authenticated route checks. Configuration comments from
earlier releases describe provenance rather than the current executable.

Both clients have country peers `germany`, `finland`, `france`, with four slots
per country, separate automatically reserved source ports, negotiated live-session
preservation and **10s stall / 15s retry / 5s probe** budgets. All four distinct
active source ports per country were verified on both clients after promotion.
Carriers activate lazily; recovery and restart can rotate ports. Identical reload
retains effective reservations.

Backend listeners use two capture workers, matching their two-vCPU hosts; clients
retain one capture worker and their existing Go worker budgets. Germany retains
both 116.202.177.233 and 91.107.251.85 listeners; clients use the latter. France is
171.22.132.226; Finland is 65.109.249.222. Customer ports 9001/9002/9003 forward
to the respective backend's 2096 target. TCP 8001/8002/8003 bind on all IPv4
interfaces and target Germany/Finland/France port 8880 respectively. The latter
checks returned HTTP 404 responses, proving HTTP reachability; they are not an
authenticated proxy-session qualification for port 8880. Both authenticated
1 MiB Reality downloads passed on each 900x route.

All endpoints retain **S outbound / PA return**, quoted null encryption, manual
KCP base 0/30/2/nc=1, 4096-segment ceilings, MTU1350, small-write threshold 256
and adaptation enabled. Recovery grace remains zero. Adaptive receive buffers,
ACK timestamps and mux credits remain off. IP/interface/MAC values and role
memory limits remain deployment-specific. Logging is warn; profiling is off;
metrics listen only on loopback. Backend Xray identities and tunnel unit bytes
remained unchanged during promotion.

`super-paqet.service` is enabled on all five hosts. Finland retains
`65.109.249.222-address.conf` as
`/etc/systemd/system/super-paqet.service.d/20-finland-address.conf` to restore its
assigned secondary IPv4 before binding. No reboot test was performed.

Each host retains the previous binary/config and restore script at
`/root/super-paqet/rollback/20261012T074131Z-opening/`; earlier rollback archives
also remain. Rollback order is clients first, then backends. Temporary rollback
timers were disarmed, and owned staged/probe files were removed.

`super-paqet-watch.service` is enabled on all hosts and collects ten-second
metrics plus warning journals until **19 October 2026, 08:01:28 UTC**, beneath
`/var/log/super-paqet-watch/opening10-20261012T080128Z/`. Journal records and
metric samples were verified without changing tunnel PIDs or configuration.
Sample files rotate within 1 GiB and warning journals within 64 MiB, with
full-window summary peaks and counter deltas. Existing observer archives remain.
The fixed deadline survives observer restart/reboot; create a new dated window
to extend collection after expiry. See [diagnostics](../../DIAGNOSTICS.md).

Local performance and capacity limits remain in the
[exact-executable qualification](../raw-batch-qualification-2026-10-12.json).
This finite deployment check does not establish sustained customer capacity or
universal lossy-link latency equivalence.
