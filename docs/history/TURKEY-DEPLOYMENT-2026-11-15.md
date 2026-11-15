# Turkey backend addition, 15 November 2026

Turkey **38.17.65.56** is installed beside Germany, Finland and France. The
same existing `enterprise-2026.11.02-isolation.1` binary runs on the new backend:
source `1ec253e6f6bad13a513ff533634afa8dc8ae48a6`, SHA-256 `f6c9da0897f0b36f9b5f7203b18f8ecc037f2f2265f887c5f3843cea2f2acadf`. No application
runtime source or binary was rebuilt for this configuration-only addition.

## Active topology

All three clients — **94.139.180.109**, **94.139.180.142**, and emergency
**94.139.180.147** — now contain peer **`turkey`**, with:

| Local client listener | Destination reached on Turkey |
|---|---|
| TCP `0.0.0.0:9004` | `127.0.0.1:443` — existing Reality service |
| TCP `0.0.0.0:8004` | `127.0.0.1:8880` — existing Shadowsocks service |

The outer tunnel listens on **38.17.65.56:29999**, SA outbound / SA return,
null encryption, adaptive control and four independently reserved client source
ports. The profile retains ten-second stall detection, fifteen-second retry
cooldown, five-second probes and negotiated connection preservation. The old
country peers and six existing forwards are retained semantically unchanged.
Client executables and systemd units are unchanged. No Nginx public listener,
load-balancing rule, DNS record, Xray credential, Reality target or WARP policy
was changed; consumers can use the new 8004/9004 listeners directly or configure
their own frontend routing.

Turkey has two vCPUs and 4,009,856 KiB RAM. The backend uses eth0, observed
next-hop 38.17.64.1 and its observed MAC, two packet workers, GOMAXPROCS=2 and
a 1536 MiB soft Go memory budget. The existing client four-slot profiles are
copied for the new peer using each client's actual route/interface/next-hop.
The automatic unfinished-opening ceiling remains 4096 per peer with four
configured peers and the unchanged 200,000 process connection limit.

The binary/config are `/root/super-paqet/super-paqet` and
`/root/super-paqet/conf.yaml`; the enabled persistent unit is
`/etc/systemd/system/super-paqet.service`. Target-compatible libpcap.so.0.8 is
retained in `/root/super-paqet/lib`. Logs are warning-level JSON in the systemd
journal; metrics remain loopback-only at 127.0.0.1:29090, profiling disabled.
Automatic owned iptables handling is retained; no shared table was flushed.

## Identity and rollout boundary

Before password authentication to the new host, its ed25519 host key was
observed from the laptop and through the already pinned emergency client; both
observations match `SHA256:mXc4F5p8/AyKflCtyD/98VrVMOCfLQu1kTk1c4R8GIk`. That key is
retained in the private operations known-hosts file for future access.

The new backend binary and real config passed the public version/config-validation
commands and systemd unit validation before enable/start. Existing backend
services were not modified or restarted. On each client, the candidate config
was validated before atomic replacement and SIGHUP via `systemctl reload`.
Completion was checked using the new peer metric and increased config revision,
not the reload command's acknowledgement alone.

| Host | Tunnel PID before | PID after | Final config SHA-256 |
|---|---|---|---|
| 94.139.180.147 | 982403 | 982403 | 15082042411b9931b27746a9c61e44fcfbf79a664887f835dbb2d28aed1b49b3 |
| 94.139.180.109 | 1372976 | 1372976 | 939d4776c61fb23064dc3bf0e3848ea3826b84e1f52e966e58499608576400d6 |
| 94.139.180.142 | 1244416 | 1244416 | 6eb7f1af60849cc63fcb19452cc20a717536f284b55fc17631e191da368901e4 |
| 38.17.65.56 | new service | 10306 | aac7fc8478f943c398156407bba950c6096cb407a2ea8a13ba43e1d30f2536ee |

All client PIDs remain unchanged, and the previous Germany/Finland/France
conversation IDs and source ports match across the additive reload on every
client. Existing Xray/Nginx process identities match the before snapshots.
All four changed hosts run the expected exact executable. This addition does
not upgrade or retrospectively verify Germany/Finland; France supplied a
read-only profile and held-traffic control.

## Functional acceptance

All checks ran under the shared machine-wide test lock, with no other test
workload active. Authentication secrets were derived from live proxy settings
in memory and passed to disposable Xray processes via stdin. Proxy credentials
are absent from the public receipts and repository snapshots.

- Turkey backend-loopback authenticated Reality and Shadowsocks each download
  exactly 1 MiB over HTTPS before the tunnel is installed: **2/2 pass**.
- After each client reload, a fresh raw KCP ping and both authenticated Turkey
  forwards pass. A second complete three-client/two-protocol round also passes:
  **12/12 tunnel application checks**, each HTTP 200 and exactly 1,048,576 bytes.
- A rate-limited authenticated **2 MiB transfer on the existing France route**
  starts before each client reload and completes afterward, HTTP 200 and exactly
  2,097,152 bytes: **3/3 pass**, about 32.6–32.8 seconds each. The first body
  bytes are received before publishing the Turkey addition. These transfers,
  unchanged PIDs and retained carrier identities form the continuity gate.
- All checks pass on their first attempt. No timeout, failed gate, rollback or
  application-service restart occurred during this addition. Disposable local
  proxy processes, relay sockets and SSH channels were closed after the tests.

The local Xray probes reach actual client-local forward ports over owned SSH
TCP relays. Timings therefore include that access path; they do not measure
pure raw RTT. This does not test every customer ISP, destination or public
Nginx entrypoint. It does not qualify maximum Turkey link capacity, multiple
Gbit/s throughput or thousands of new Turkey customers. No stress benchmark
or packet-flag sweep was needed after the selected deployed profile passed.

## Rollback, logs and retained evidence

The new backend and every client config mutation were protected by independent
ten-minute rollback timers. All four timers were disarmed after acceptance.
Each host retains an owned bundle under `/root/super-paqet/turkey-20261115T161916Z/`.
Client `before.yaml` contains exact previous bytes; `rollback.py` atomically
restores them and live reloads only if the active hash still matches this
rollout's candidate. It does not restart the client or restore over a subsequent
external edit. Turkey's guarded script stops/disables only the new tunnel
service; the new files remain for diagnosis and Xray is untouched. Inspect
current hashes and dependencies before using a historical restore.

Warning journals and live metrics are available on the new backend and clients.
The older finite fleet observer window expired on 6 November and was not
silently renewed by this addition. No new profiling or observer job was created.

[Compact evidence](turkey-deployment-evidence-2026-11-15.json) retains the exact
hashes, host identity, client carrier identities, application/continuity results,
rollback timer state and raw-artifact hashes. Private configs, preflight records
and scripts remain under `build/rollouts/turkey-20261115T1614Z/` in the main
checkout. Public tunnel snapshots are in [deployed](../deployed/README.md).
