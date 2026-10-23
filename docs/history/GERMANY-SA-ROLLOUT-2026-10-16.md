# Common SA/SA transport profile — 16 October 2026

At the user's request, Germany now uses **SA outbound / SA return**, matching
France and Finland. Both active clients' Germany peers and Germany's active
listener change together. No runtime code or executable changes are involved.

| Backend | Active raw endpoint | Client/server flags |
|---|---|---|
| Germany | 91.107.251.85:29999 | SA/SA |
| Finland | 65.109.211.233:29999 | SA/SA |
| France | 171.22.132.226:29999 | SA/SA |

All three backend transport profiles are compared using their live configurations:
null encryption, adaptation enabled, two packet capture workers, four-session
settings, KCP 0/30/2/nc1, 4096-segment window ceilings, MTU1350, 4 MiB mux and
2 MiB stream buffers, small-write flush256, ACK timestamps/credit hints/adaptive
mux buffers disabled. Interface, source IP and gateway MAC remain host-specific.
Clients retain four independent source-port carriers per country and one capture
worker. Production warning logs, disabled profiling and existing bounded observers
are retained.

## Scope and rollout

Germany's unusable 116.202.177.233 listener is removed after live inventory again
confirms that IPv4 address is not assigned. Clients use only .85, and the earlier
[Germany target repair](GERMANY-PATH-2026-10-16.md) already moved their application
destinations to backend loopback. This avoids trying to recreate an obsolete bind
while replacing Germany's flag-dependent listener. No IP address or route is added.

Only three configurations change: Germany and clients .109/.142. France and
Finland configurations remain byte-identical and are not reloaded. Their client
peer definitions and forwards also remain unchanged. Application destinations
remain Germany loopback 443/8880 and the current Finland/France addresses and
ports. No Xray, Nginx, WARP, resolver or application credentials are changed.

Before activation, all candidates pass the deployed config-validation CLI and
all changed hosts have independent fifteen-minute rollback timers. Systemd apply
timers switch the three hosts at one UTC timestamp, without depending on an SSH
connection surviving the transition. A flag change replaces Germany's affected
carriers and can interrupt its established streams. The tunnel main processes
continue running; unrelated country resources are preserved.

Each backup directory contains `before.yaml` (exact previous file),
`candidate.yaml`, `meta.json`, `change.py`, and `original.yaml` (functional rollback
configuration). Germany's rollback restores S/PA on .85 while excluding the
already unusable .233 listener; it deliberately does not attempt to rebind an
unassigned IP. Clients' rollback files are their exact previous configuration.
Rollback timers are disarmed only after all functional and preservation gates.

## Acceptance and limits

Required acceptance is **four complete authenticated 1 MiB HTTPS transfers through
production Shadowsocks port 8001 on each client**, with HTTP200 and the exact
1,048,576-byte response size. Reality is excluded at the user's explicit direction;
no conclusion about its intermittent failures is inferred from Shadowsocks passes.
All tests are serialized with the machine-wide test reservation and keep their
own receipts and scoped cleanup.

The final gates compare unchanged tunnel PIDs/restart counts and Xray identities,
verify four distinct Germany source ports on both clients, compare unchanged
France/Finland carrier IDs using sorted metric records, and check the matching
transport settings on all three backends. Temporary probe executables are removed,
while rollback files and completed evidence are retained.

See [the activation and acceptance evidence](germany-sa-rollout-evidence-2026-10-16.json)
for exact hashes, service identities, source ports and results. These bounded
functional checks do not add a new throughput, customer-scale, reboot or
long-duration filtering guarantee. The unchanged final.1 runtime's earlier
qualification limits continue to apply.

Activation occurred at **10:41:22 UTC**. All eight required application transfers
passed. The common backend-settings comparison passed, and both clients retained
four distinct Germany source ports. Rollback timers were disarmed after acceptance;
probe executables were removed. Backups are retained on the three changed hosts
at `/root/super-paqet/germany-sa-20261016T103900Z/`.
