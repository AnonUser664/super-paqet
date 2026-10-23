# France and Finland tunnel rollout — 16 October 2026

The requested tunnel-only workaround is deployed on **both active clients**,
94.139.180.109 and 94.139.180.142, and backends **65.109.211.233** and
**171.22.132.226**. Both countries now use **SA outbound / SA return**, quoted
null encryption, port 29999, and four independent client source-port carriers.
No executable was replaced. Germany was not contacted or reconfigured.

The user explicitly chose **“Apply tunnel workaround only”** when asked about
repairing Finland Reality. Xray, its camouflage target/keys/users, Nginx, WARP
and DNS settings were therefore left unchanged. France's earlier DNS/WARP
failure did not reproduce in the immediate pre-rollout application controls:
its existing Reality and Shadowsocks services both passed. No earlier proposed
France Xray egress/target change was applied.

## Changes and activation

Finland's listener and configured source moved from the unavailable .249.222
address to its currently assigned primary **65.109.211.233**. Both clients'
Finland peer endpoints and application forward targets moved to the same IP.
The obsolete /etc/systemd/system/super-paqet.service.d/20-finland-address.conf
startup drop-in was backed up and removed, so a later restart does not re-add
.249.222. Existing DHCP/host networking continues to manage primary .211.233;
no interface address or route was changed, and no reboot test was performed.

Both clients and both selected listeners use [SA] for local_flag and remote_flag.
Four sessions/max_sessions, independent automatic sources, adaptive behavior,
worker counts, memory limits, KCP parameters, warning logging, profiling-off
and monitoring settings are unchanged. Germany's peer and forward definitions
are checked equal before/after; its four conversation IDs per client are also
unchanged through acceptance.

| Client port | Country | Raw peer | Application target |
|---|---|---|---|
| 9002 | Finland | 65.109.211.233:29999 | 65.109.211.233:443 |
| 8002 | Finland | 65.109.211.233:29999 | 65.109.211.233:8880 |
| 9003 | France | 171.22.132.226:29999 | 171.22.132.226:443 |
| 8003 | France | 171.22.132.226:29999 | 171.22.132.226:8880 |

The France SA/SA/null profile first passed isolated four-carrier 64-byte/1 MiB
download and 1 MiB upload checks from both clients on port 41080, without touching
the existing listener. Finland's earlier same-profile larger checks already
passed on port 29999. See the [Finland qualification](FINLAND-233-PATH-2026-10-16.md).

All four candidate configs passed the deployed CLI validator before activation.
Exact previous configs and the retired Finland startup drop-in are retained in
/root/super-paqet/rollout-20261016T095033Z/ on their respective hosts. Independent
20-minute rollback timers were armed before changes. Finland's backend accepted
its config at approximately **09:52:12 UTC**; France and both clients activated
through independent systemd timers at **09:53:13 UTC**, protecting completion if
the user's France-carried SSH control connection dropped.

Live reload replaced only the affected peer/listener generations. Existing
France/Finland streams can reconnect during that structural replacement. The
four tunnel process identities remain unchanged with zero automatic restarts:
Finland 508108, France 3389657, client .109 274584 and client .142 16954. Backend
Xray identities remain 545541 and 3424128, respectively.

## Live application acceptance

Probes read existing authentication material into memory, use temporary loopback
SOCKS clients and require HTTP 200 plus exactly 1,048,576 response bytes without
application request retries. No credential configurations are written to the
probe directory. These are application/functionality checks, not capacity or
maximum-throughput benchmarks.

| Existing live forward | .109 | .142 |
|---|---:|---:|
| Finland Shadowsocks, 8002 | 2/2 complete 1 MiB transfers | 2/2 complete 1 MiB transfers |
| France Shadowsocks, 8003 | 2/2 complete 1 MiB transfers | 2/2 complete 1 MiB transfers |
| France Reality, 9003 | 2/2 complete 1 MiB transfers | 2/2 complete 1 MiB transfers |
| Finland Reality, 9002 | Existing known failure remains | Existing known failure remains |

All **twelve required transfers** pass. Finland Reality also fails on backend
loopback immediately before deployment, and was explicitly excluded from the
acceptance gate at the user's direction. This rollout restores the requested
raw transport profile; it does not claim that the separate Reality target issue
was fixed. See the [Reality diagnosis](FINLAND-REALITY-2026-10-15.md).

All four distinct source ports per country are present on each client. Every
live config matches its staged SHA-256, config_degraded remains zero, and recent
journals contain no config rejection, rollback failure or cleanup failure. All
four rollback timers were disarmed only after the required application gates
and state checks passed. Temporary probe executables/directories were removed;
rollback bundles and the existing bounded production logs are retained.

The pinned binary remains enterprise-2026.10.13-final.1, SHA-256
**df9b3ccb9e76d1f597f09165624dd5d0fdc66b920dc92bccefc0ecf7f63dc96f**.
These finite controls establish deployment functionality, not long-term immunity
to stateful filtering, all client profiles, universal throughput, or continuous
thousands-user capacity on every link. Current snapshots are in
[deployed/](../deployed/README.md); the [sanitized evidence](two-country-rollout-evidence-2026-10-16.json)
records hashes, activation results, application gates, carrier identities and
cleanup, without publishing credentials or customer logs.

Final read-only checks additionally confirm all four tunnel units are enabled,
their observers remain active, rollback timers are inactive, and no staged probe
or France qualification files remain. One inherited production-modified boolean
in the private deploy receipt was incorrect; the original receipt is preserved
and the explicit correction is included in the evidence index. Activation
statuses and live configuration hashes, rather than that template default,
determine the deployment result.
