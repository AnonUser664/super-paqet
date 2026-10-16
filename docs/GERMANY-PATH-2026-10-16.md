# Germany address and forward-target repair — 16 October 2026

**Later rollout:** Germany is now SA/SA on both clients and backend, matching
France/Finland; the unused .233 listener is removed. See the
[accepted flag rollout](GERMANY-SA-ROLLOUT-2026-10-16.md). The chronology below
describes the earlier target repair.

Germany's usable endpoint is **91.107.251.85**. The host's current kernel IPv4
address inventory contains that address but not **116.202.177.233**. Both clients
already connect their Germany raw carrier to .85, but their application forwards
still requested .233:443 and .233:8880. Backend logs show those destination dials
timing out, and client logs contain corresponding remote-target rejections.
This confirms a destination-address fault. A separate intermittent Reality failure
appears during production checks; the user subsequently excludes Reality from
this task's acceptance requirements.

## Controls and limits of attribution

From each active client, .85 answers all three ICMP probes and accepts ordinary
TCP on 22, 80, 443 and 8880. Closed ports 2052, 2096 and 41080 refuse connections.
An ordinary TCP connection to raw tunnel port 29999 times out; that is not a
functional KCP test, because its automatic firewall rules intentionally suppress
kernel TCP behavior.

For .233, both clients time out on every tested port (22, 80, 443, 2052, 2096,
8880, 29999 and 41080), with zero of three ICMP replies. The Germany host itself
also times out dialing .233:443/8880, while loopback and .85:443/8880 connect
immediately. Its configured SIT device mentions .233 as an outer tunnel source;
that metadata does not assign the IPv4 address to a local interface. The existing
raw listener still appears bound to .233, but this also does not prove the address
is assigned or routed: an already-open listener descriptor is insufficient evidence of current local
address assignment.
These observations do not identify an upstream censor or prove who currently
owns/routes .233. No address, route, WARP, resolver or provider setting was changed.

Both existing Germany applications pass authenticated 1 MiB HTTPS transfers on
backend loopback: Shadowsocks in 0.243 s and Reality in 0.355 s. These controls
bypass the tunnel. No Xray process/configuration or Nginx configuration was changed.

## Isolated transport and application comparisons

All tests hold the machine-wide test reservation, after checking other workloads.
They use the unchanged deployed final.1 executable, SHA-256
`df9b3ccb9e76d1f597f09165624dd5d0fdc66b920dc92bccefc0ecf7f63dc96f`,
adaptive control, four independent client source ports, manual KCP 0/30/2/nc1,
MTU1350 and 4096-packet windows. No heavy throughput/scale benchmark was run.

Separate temporary listeners on .85:41080 compare S outbound / PA return and
SA/SA, both with null encryption. Each profile passes all six checks: a checked
64-byte download, 1 MiB download and 1 MiB upload from each client. Full bodies
are verified by SHA-256; a bind, accepted connection or pong is not a pass.
Paired physical-interface captures and debug journals are retained privately.
Temporary units have bounded lifetimes and their listeners/captures/files are
removed by scoped cleanup. Neither profile is claimed universally filter-proof.

A second isolated client on each customer host uses the **existing production
.85:29999 listener and S/PA profile**, changing only its application destinations
to backend loopback. Reality and Shadowsocks each pass two full authenticated
1 MiB HTTPS transfers per client: **8/8 application transfers**. This supports testing the smaller fix on production rather than assuming a
profile tested on another port also works on the production listener. The two public protocols and both
client paths are tested, but not every customer account/SNI/fingerprint.

## Failed gates and interrupted exploration

The first target-only production attempt on .109 passes both Shadowsocks 1 MiB
transfers but fails both Reality transfers with an eight-second SSL connection
timeout. It is rolled back, and .142 remains untouched. A second attempt tests
Reality first: one transfer passes and two time out. The same-time backend
loopback Reality control passes (3.445 s). That attempt is also rolled back.
Carrier ACK progress continues and the client reports no opening-receive block;
these snapshots do not establish the precise cause of the TLS-level timeouts.
Fresh-carrier success alone must not erase or override these failed live gates.

A subsequent SA/SA/null application experiment on .85:41080 passes six Reality
and six Shadowsocks transfers from .109. The user then requests prioritizing
Shadowsocks and abandoning further Reality diagnosis. The owned experiment is
interrupted during .142's probe-binary upload, before that client's application
checks; it is incomplete, not a two-client pass. Its receipt records the lost
SSH connection during cleanup of .142. A later fresh connection stops its exact
owned unit and removes its exact partial staging directory. The backend sidecar
is stopped and removed by the original cleanup. No SA/SA profile is promoted.

The first Shadowsocks-only promotion passes four transfers on each client, but
its final check compares metrics emitted by an unordered Go map as ordered
lists. This incorrectly rejects .142 and rolls it back despite its passing
application checks. The helper is corrected to compare sorted metric rows;
.109's accepted deployment is retained, and only .142 is reapplied and retested.
The corrected .142 gate passes another four transfers and confirms the same
carrier IDs. Both failed qualification attempts and this helper error remain in
the evidence; none are rewritten as successful attempts.

## Production repair

Final activation and acceptance are recorded in [the evidence file](germany-path-evidence-2026-10-16.json).
Only the two Germany forward targets on each active client change:

| Client listener | Backend-side destination |
|---|---|
| 9001 | 127.0.0.1:443 |
| 8001 | 127.0.0.1:8880 |

The peer stays **91.107.251.85:29999, S outbound / PA return, null encryption,
four independent source ports**. Loopback refers to Germany after the tunneled
stream reaches that backend; it does not send the customer to the client itself.
France/Finland peer definitions and forwards remain unchanged. No backend tunnel
configuration or binary is replaced. The historical .233 raw listener is retained
in the backend configuration; it is not the selected client endpoint or the
application destination.

Candidates are validated with the deployed config-validation CLI, backed up and
protected by independent ten-minute rollback timers before atomic hot reload.
Under the user's revised scope, each client must pass **four Shadowsocks 1 MiB
transfers on its actual production port 8001**. Reality is explicitly excluded
from acceptance; its destination is corrected but reliable operation is not
claimed. Acceptance checks unchanged main PID,
restart count and all countries' carrier conversation IDs before disarming its
rollback timer. Probe binaries are removed; rollback configuration bundles remain.

These are bounded functional checks, not a long-duration filtering guarantee or
new capacity qualification. Finland's separately documented Reality target
failure remains outside this Germany repair.

The accepted deployments are `/root/super-paqet/germany-target-20261016T103125Z/`
on .109 and `/root/super-paqet/germany-target-20261016T103308Z/` on .142. Their
`original.yaml`, `candidate.yaml`, `meta.json` and `change.py` preserve rollback
material without application credentials. Both clients retain their original
main PIDs (274584 and 16954), zero automatic restarts and all peer conversation
IDs. Logging remains warn JSON, profiling remains disabled, and existing bounded
production observers continue collecting diagnostics. No runtime optimization or
new executable is part of this repair.
