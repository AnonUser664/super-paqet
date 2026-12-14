# Historical deployment snapshots

The eight recorded tunnel configurations predate the GB addition and France
replacement. The client YAML files still reference the retired French host. See [current status](../STATUS.md) for exact binary identities and the
last live verification. Repository cleanup does not reread or modify production.

| Host | Role | Snapshot |
|---|---|---|
| 94.139.180.109 | Client | [YAML](94.139.180.109.yaml) |
| 94.139.180.142 | Client | [YAML](94.139.180.142.yaml), [unit](94.139.180.142.service) |
| 94.139.180.147 | Emergency client | [YAML](94.139.180.147.yaml); same service layout as .142 |
| 91.107.251.85 | Germany | [YAML](91.107.251.85.yaml) |
| 91.107.148.109 | Germany DE2 | [YAML](91.107.148.109.yaml) |
| 65.109.211.233 | Finland | [YAML](65.109.211.233.yaml) |
| 171.22.132.226 | France (retired) | [YAML](171.22.132.226.yaml) |
| 38.17.65.56 | Turkey | [YAML](38.17.65.56.yaml), [unit](38.17.65.56.service) |

The [six-host rollout](../history/FLEET-STALLS1-EMERGENCY147-2026-10-24.md) records
validation, rollback and acceptance. The common profile is SA/SA, null encryption, port 29999, four independent client
source-port carriers, adaptation enabled and ten-second stall detection.
At capture time all eight hosts used the same enterprise-2026.11.18-mixed-load.1 executable.
[Current binary rollout](../history/MIXED-LOAD-DEPLOYMENT-2026-11-18.md) The
[15 November Turkey addition](../history/TURKEY-DEPLOYMENT-2026-11-15.md) updates
the three client snapshots and adds Turkey without client restarts. The
[2 November binary rollout](../history/FLEET-ISOLATION1-2026-11-02.md) preserves
these configurations and service units. Application
ports are 443 and 8880. The latest live Reality handshake targets were Wikipedia.

[Common tunnel unit](super-paqet.service) and [observer unit](super-paqet-watch.service)
record service layouts at their capture dates; use the [operations runbook](../OPERATIONS.md)
to validate the actual running unit before replacement. Observer deadlines and
paths are dated parameters, not permanent configuration.

Retired .14/.118 client and old Finland snapshots now live under
[history](../history/deployed/README-legacy-2026-10-24.md). Do not copy their old
IPs, target ports or flags into an active deployment. The repository generic
unit under `deploy/` uses a different installation layout.

On 24 November, DE2 joined the existing Germany Nginx upstreams on all three
ingresses. Loopback 9011 maps to DE2 Reality 443 and loopback 8011 maps to DE2
Shadowsocks 8880 through KCP port 29999. All three tunnel clients reloaded in
place. All three Nginx services restarted individually, with successful
authenticated probes of both direct DE2 forwards and both public ingress ports.
