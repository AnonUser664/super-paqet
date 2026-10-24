# Fleet release alignment and emergency client — 24 October 2026

The user explicitly requested the latest qualified release on the three existing
backends as well as the two clients, then a new emergency client on
94.139.180.147. The runtime artifact is unchanged `enterprise-2026.10.24-stalls.1`,
source `89e1a5b6fc0c5e1848e1cb201dd2db7eb0694027`, SHA-256
`71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc`.
The preceding five-host baseline and the local fixes/qualification are in the
[stall report](PRODUCTION-STALLS-2026-10-24.md). This rollout does not rebuild or
retune transport code.

The compact [rollout receipts](fleet-stalls1-emergency147-2026-10-24.json) retain
all attempts, identities, gates, failures, rollback and cleanup. Successful
continuation does not erase an earlier failed gate. A backend process restart
necessarily loses in-memory KCP/mux state and its target sockets; migration
cannot preserve customer sockets across that process replacement. The existing
clients are left running and reconnect their affected paths.

## Preflight and emergency topology

The .147 SSH identity already exists in the user's pinned known-host file; unknown
keys are rejected. The host has four CPUs and about 8 GiB memory, Ubuntu 22.04,
with iproute2/iptables/systemd/Python already present. It has no existing tunnel
service or `/root/super-paqet` installation. Required forwarding ports, metrics
and temporary probe port are free. Existing Nginx listens on 80/443/10001–10003
and is neither edited nor restarted.

The installed emergency profile copies the actual current .142 YAML, updating
physical identity after route/neighbor discovery: ens160, source
94.139.180.147, gateway 94.139.180.1, next-hop MAC 58:8d:09:12:9e:00. Peer names
are germany/finland/france; flags SA/SA, null encryption, adaptation enabled,
four independent source slots per peer, 10-second stalls and 15-second retries.
Memory and parallelism match the four-CPU/~8 GiB client role. Application
forwarding is 9001/9002/9003 to country Reality 443, and 8001/8002/8003 to country
Shadowsocks 8880, with Germany targets on backend loopback. No domain or public
Nginx routing change is part of this request.

## Preserved failed/interrupted rollout attempts

The first attempt's twelve pre-update authenticated controls pass. Germany's
staged release passes version/strict config validation and starts healthy, but
an immediate .109 Shadowsocks check reaches its eight-second connect timeout.
The guard restores the previous backend executable. This gate was premature
for old client carriers after backend state was discarded; later attempts allow
75 seconds for ordinary carrier expiry/reconnection before acceptance. This is
an operator rollout adjustment, not a new runtime recovery optimization. The
failed result remains in `auth-20261023T233816Z`.

The second attempt upgrades and accepts Germany after all four application checks.
Finland's restart loses its SSH command acknowledgement. Its first immediate
rollback command cannot use the dead SSH session, so the independent on-host
timer remains its fallback. A later read-only check verifies Finland is actually
healthy with matching new running/disk hashes, zero automatic restarts and the
same Xray/Nginx identities. The lost acknowledgement is not evidence that the
new process failed. Rollback protection is renewed before adopting that upgrade.

A further resume exits when trying to stop an already garbage-collected old
transient timer. That setup failure changes no service; the next resume treats
an absent obsolete timer as benign. Backend access tries an ordinary .147 SSH
jump and pinned fallback routes; it does not alter host routing or tunnel flags.

## Completion and acceptance

All six instances now run stalls.1 with matching disk/running hashes and enabled
systemd services. Final audit spans **00:02:13–00:02:41 UTC on 24 October**.

| Host | Role | Accepted main PID |
|---|---|---:|
| 94.139.180.109 | Existing client | 919026 (unchanged) |
| 94.139.180.142 | Existing client | 774719 (unchanged) |
| 94.139.180.147 | Emergency client | 532643 |
| 91.107.251.85 | Germany backend | 1863466 |
| 65.109.211.233 | Finland backend | 1177615 |
| 171.22.132.226 | France backend | 4026028 |

The final resumed rollout passes **48/48 authenticated 1 MiB HTTPS transfers**:
twelve prechecks, twelve backend adoption/update checks across both original
clients, twelve emergency checks (two rounds across all six forwards), and twelve
final original-client checks. Each requires HTTP 200 and exactly 1,048,576 bytes.
Earlier attempts and their failures remain separately identified, not counted as
part of a clean 48/48 matrix. Gates use an isolated Xray client on loopback and
live backend credentials in memory/stdin; no authentication material is written
to the public receipts. This verifies the six tunnel forwards, not every public
Nginx/domain ingress or long-duration customer workload.

Backend config hashes and every existing Xray/Nginx process identity remain
unchanged. Client .109/.142 keep their PIDs and configs. All client peers expose
four distinct source slots per country. All six have zero automatic restarts and
zero connection-handling error totals in their current processes at acceptance.
The original clients record 280/101 opening transport retries respectively at
the acceptance snapshot; their totals include the planned backend restarts and
old-carrier reconnection. Do not report that disruption as an incident-free
upgrade or a new filtering event. The final audit finds no current-process
warning event since midnight and all original observer samples remain fresh.

Every new mutation is protected by an independent ten-minute systemd rollback
timer. All rollout timers are disarmed and none remain listed in the final
audit. Retained previous backend executables/configs/scripts are under
`/root/super-paqet/fleet-stalls1-20261023T234423Z/` on Germany/Finland and
`/root/super-paqet/fleet-stalls1-20261023T235621Z/` on France. The latter directory
on .147 retains its install unit and guarded disable rollback; it had no prior
tunnel binary to restore. Temporary uploaded probe directories and owned Xray
probe processes are removed on all three clients.

The new client is installed at `/root/super-paqet/super-paqet` and
`/root/super-paqet/conf.yaml`, owned by enabled `super-paqet.service`. It uses the
existing .142 service layout: GOMAXPROCS 4, LimitNOFILE 524288, TasksMax 65536,
restart-on-failure and owned firewall cleanup. Actual memory-derived soft heap
budget is 3975 MiB. Logging remains JSON warning level, metrics on loopback 29090,
profiling disabled and live reload enabled. Candidate CLI/config and systemd unit
validation pass before service activation; libpcap is shipped in the private
`/root/super-paqet/lib` directory.

The .147 bounded observer is enabled/active, with fresh ten-second samples under
`/var/log/super-paqet-watch/emergency147-20261023T235621Z`, through
**31 October 00:00:50 UTC**. Original five observer deadlines remain
**30 October 21:53:33 UTC**. Same 32 MiB sample file plus fifteen backups,
Nice 10 and 128 MiB observer memory bound apply; no continuous profiling is
turned on. No Xray, Nginx, WARP or routing settings are edited or restarted.

This release alignment changes no runtime source. Existing clean/impairment and
race qualification belongs to the exact reused artifact. Finite live acceptance
does not close the previously documented partial-progress, local queue-pressure
or HTTP tail investigation paths.
