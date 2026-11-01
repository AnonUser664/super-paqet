# Deployment

Six hosts run enabled systemd services on the common **isolation.1** release:
clients .109/.142 and emergency .147, plus Germany/Finland/France backends. The
[2 November rollout](history/FLEET-ISOLATION1-2026-11-02.md) records the exact
binary, application gates, retained adverse tests and per-host rollback paths.
Current configs, application services, SA/SA profile and observer jobs are
preserved. Check [status](STATUS.md) for source/executable identities and limits.

## Topology

| Hosts | Role | Tunnel or forwarding ports |
|---|---|---|
| 91.107.251.85 | Germany backend | Tunnel 29999; loopback application targets 443/8880. |
| 171.22.132.226 | France backend | Tunnel 29999; application targets 443/8880. |
| 65.109.211.233 | Finland backend | Tunnel 29999; application targets 443/8880. |
| 94.139.180.109, 94.139.180.142 and emergency 94.139.180.147 | Multi-peer clients | TCP 9001/9002/9003 → country port 443; 8001/8002/8003 → country port 8880. |

Country order is Germany, Finland, France. Each country has four independently
reserved automatic client source ports; there is no relay through another backend.
Germany's application targets are 127.0.0.1:443/8880 on the backend. Finland and
France retain their current backend IP targets. Fresh authenticated Reality and
Shadowsocks checks pass through all three clients and all three countries; their live
Reality handshake targets now use Wikipedia. Earlier target failures remain
documented history, not current configuration.
The retired .14/.118 clients remain stopped and are not deployment templates.
Only Germany's .85 endpoint is active; its removed secondary address must not
be restored by copying historical snapshots or rollback configurations.

## Installed files

| File | Path | Mode |
|---|---|---|
| Binary | `/root/super-paqet/super-paqet` | 0755 |
| Configuration | `/root/super-paqet/conf.yaml` | 0600 |
| Service | `/etc/systemd/system/super-paqet.service` | 0644 |

The [recorded configs and unit](deployed/README.md) are deployment-specific;
use the [configuration guide](CONFIGURATION.md) for defaults and field meanings.
The release binary requires target-compatible libpcap.so.0.8/glibc. Its version
and hash are in [STATUS.md](STATUS.md).

## Selected settings

All country peers and incoming listeners use synchronized manual 0/30/2/nc=1
KCP settings, four independently sourced client carriers, 4096-segment window ceilings,
AF_PACKET with two workers per backend listener and one per client source socket,
MTU1350 and batched writes with small-write
threshold 256. Endpoint adaptation is enabled for send-window/pacing/ACK/reorder/
RTO control; receive-buffer adaptation and timing/credit extensions remain off.
Every client and backend sends SA / expects SA. Encryption
is quoted null. Host IP/interface/MAC values and role memory budgets remain distinct.
Logging is warn on every host; metrics are local and profiling is disabled.
Verified recovery preserves live sessions when supported, with a 10-second stall
threshold, 15-second retry interval and five-second probe budget. Logical carriers
are opened lazily inside the fixed four-slot pool.

Backends have two vCPUs/~4 GiB; clients four vCPUs/~8 GiB. Soft Go memory budgets
are 1,536 and 4,096 MiB respectively. The service uses LimitNOFILE 524288,
TasksMax 65536, automatic restart on failure, SIGHUP reload and owned firewall
cleanup on exit. `ProtectHome=read-only` permits the requested /root layout.
No CPU quota or affinity restriction was added.

## Validation, monitoring and rollback

The latest rollback bundle is retained on **each** host beneath
`/root/super-paqet/isolation1-20261101T214453Z/`:
`previous`, `conf.before.yaml` and the hash-guarded `rollback.py` script.
All six independent rollout timers are disarmed after acceptance. Restoring the
old executable restarts the tunnel and interrupts established connections.
The older bundles below are historical; prefer the latest verified bundle and
inspect hashes before running any restore script.

```sh
/root/super-paqet/super-paqet config validate --json -c /root/super-paqet/conf.yaml
systemctl status super-paqet.service
journalctl -u super-paqet.service -f
curl -fsS http://127.0.0.1:29090/healthz
```

Validate a staged config before atomic replacement. Automatic polling or
`systemctl reload super-paqet` reconciles it; check `config.applied` and revision
metrics. See [LIVE-RELOAD.md](LIVE-RELOAD.md) for affected-stream behavior.

The backend binary-alignment rollout retains the old executable and unchanged
config under `/root/super-paqet/fleet-stalls1-20261023T234423Z/` on Germany/Finland
and `/root/super-paqet/fleet-stalls1-20261023T235621Z/` on France. The emergency
client's installation/disable rollback script is under the latter path on .147.
All transient rollback timers are disarmed after acceptance. See the
[fleet receipt](history/fleet-stalls1-emergency147-2026-10-24.json) before reusing
any rollback; a backend process restore interrupts live connections.

Earlier configuration rollback bundles for Germany and the original clients are beneath
`/root/super-paqet/germany-sa-20261016T103900Z/`. France and Finland retain their
accepted `/root/super-paqet/rollout-20261016T095033Z/` bundles. Older archives are
historical evidence and can restore retired IPs; do not run them unchanged.
A full binary rollback requires
stopping the service, restoring binary/config/unit, daemon-reloading, restarting
and verifying authenticated application traffic. Detailed procedures are in
[OPERATIONS.md](OPERATIONS.md). Latest deployment cleanup removed its owned
staged files and temporary probes; it retained rollback and incident archives.

Finland's obsolete secondary-address startup drop-in was removed on 16 October.
Its current .211.233 address is managed by the existing host network setup.
Germany's obsolete secondary listener is also removed. Use only the current
[snapshot index](deployed/README.md), and inspect any historical restore script
before use so retired addresses and old client endpoints are not reintroduced.
