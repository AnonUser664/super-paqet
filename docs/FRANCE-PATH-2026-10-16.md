# France path investigation — 16 October 2026

**Later rollout:** SA/SA/null is now deployed on both selected countries and both clients. The diagnostic chronology below predates activation; see the [deployment record](TWO-COUNTRY-ROLLOUT-2026-10-16.md). No proposed Xray change was applied.

Scope is backend **171.22.132.226** and its paths from the two active clients,
94.139.180.109 and 94.139.180.142. No other backend was probed or reconfigured.
The user reports all customer paths failing. This report separates the tunnel
carrier from destination proxy/DNS/egress dependencies.

## Packet delivery and actual KCP transfers

The complete paired-capture experiment delivered **1,176/1,176** tagged packets.
Every combination below delivered all three copies in both sizes and directions:

- Client/backend pairs: .109 ↔ France and .142 ↔ France.
- Backend ports: 22, 80, 443, 2052, 8880, 29999 and 41080.
- Flags: S, PA, SA, A, P, SAP and SEC.
- Payload sizes: 64 and 1,200 bytes; distinct test tuples per case.

Captures on both physical interfaces match packet markers. All three captures
report zero kernel drops. Synthetic frames follow the retained IPv4 DSCP/DF,
window and SYN/ordinary option layouts, but are not complete KCP sessions.
This excludes a complete IP-pair/port/flag block during this short experiment;
it does not qualify long-lived traffic against a stateful classifier.

Separate actual tunnel instances use the deployed executable, four independent
automatic source-port carriers, null encryption, existing adaptive settings,
MTU1350, manual KCP 0/30/2/nc1, one client capture worker, and **S outbound / PA
return**. They connect to France's existing port-29999 listener; live production
configs and processes remain untouched. A temporary HTTP responder binds only
backend loopback. Each client passes all checks with exact SHA-256 verification:

| Client | 64-byte download | 1 MiB download | 8 MiB download | 8 MiB upload |
|---|---:|---:|---:|---:|
| .109 | 0.481 s | 1.899 s | 2.695 s | 2.235 s |
| .142 | 0.358 s | 2.151 s | 2.777 s | 2.153 s |

These are sequential functional/integrity checks, including startup/HTTP overhead,
not capacity benchmarks. They establish that the current raw-KCP profile can
transfer sustained payload on fresh tuples. They do not independently qualify
all already-established production tuples or every customer's access network.

## Application failure outside the tunnel

The existing France Reality and Shadowsocks inbounds both fail two 1 MiB HTTPS
probes on **backend loopback**, bypassing super-paqet. The same application checks
through each client's existing 9003/8003 forwards also fail. Direct-to-backend
application controls fail their complete-body gate too; one .142 Shadowsocks
request receives HTTP 200 and only 13,668 bytes before its 30-second deadline.
Thus an open listener, a nonzero connection gauge, and occasional partial traffic
are not accepted as a healthy application path.

France's system resolver at 127.0.0.53 times out for speed.cloudflare.com,
myket.ir and de.wikipedia.org. Explicit UDP queries to 1.1.1.1 and 8.8.8.8 return
answers for all three. Ordinary hostname HTTPS probes fail during resolution;
an IP-address HTTPS control on physical net0 succeeds. The system resolver's
preferred global/per-link DNS configuration points to WARP's 127.0.2.2/127.0.2.3.

The live Xray config's first/default freedom outbound binds CloudflareWARP.
Its internal DNS uses 1.1.1.1 and 8.8.8.8. Customer logs contain widespread
resolution failures. WARP reports Connected/healthy, but its configured Include
policy contains a few private/Cloudflare ranges rather than a general Internet
route. An interface-bound IP HTTPS control through WARP times out while the
physical-interface equivalent succeeds. These observations concern present
behavior; the user states they did **not** recently change WARP settings.
A settings snapshot does not establish when or why the failure began.

## Repair qualification

A corrected control uses a private mount namespace with verified external-resolver
configuration. It keeps the existing Myket hostname, SNI de.wikipedia.org and live
credentials. Physical-interface egress plus working DNS passes Reality (1 MiB,
0.347 s) and Shadowsocks (1 MiB, 0.097 s). Physical egress alone passes Shadowsocks
but Reality fails with host DNS still unchanged. Returning to WARP egress with
the private resolver still fails Reality. One Shadowsocks WARP repetition passes;
other WARP repetitions fail. Thus WARP is impaired/intermittent in these samples,
not proven completely disconnected. Reported Connected status is insufficient.

The final concrete candidate copies the production DNS/routing/outbounds/policy,
retains the existing users' credentials, and changes two settings:

1. Outbound tag direct: streamSettings.sockopt.interface becomes net0 instead
   of CloudflareWARP. This changes the public egress used by those routes.
2. Reality inbound on 443: dest becomes **185.120.222.22:443**, one of Myket's
   current IPv4 addresses, instead of myket.ir:443. Existing serverNames, UUIDs,
   keys and short IDs remain unchanged. This bypasses the failing system lookup;
   it does not replace Myket with another camouflage site.

The candidate needs no host DNS, WARP policy or tunnel changes. It passes **5/5
Reality and 5/5 Shadowsocks** complete 1 MiB HTTPS transfers in isolated backend
loopback instances. Reality takes 0.277–0.322 s and Shadowsocks 0.086–0.136 s.
Server loopback ports differ from live; one configured user per protocol and SNI
de.wikipedia.org are tested. This is not an all-user/fingerprint/routing audit.
Pinning a target IP also requires future review if Myket changes its addresses.
A Wikipedia-target control passes too, but takes about 5.5 s and is not selected.

**Production remains unchanged pending the user's routing choice.** Applying this
candidate changes customer egress IP and requires activating the shared France
Xray process, briefly interrupting its connections. User confirmation was requested
for that routing-policy change after the concrete candidate passed. No new packet
flag profile or tunnel binary is proposed. A successful sidecar is not a deployed
restoration. The initiating cause of the DNS/WARP impairment is not established;
these measurements do not prove a new censorship classifier, a user config change,
or that the other backend IPs are completely blocked.

## Test coordination and incomplete attempts

Every active test matrix held the machine-wide reservation and checked for other
workloads. Outputs use unique private directories under
build/france-firewall-20261016/. Authentication remains interactive and in memory;
application configs enter child stdin rather than credential files.

Two early application controllers ended without valid receipts. An early raw
matrix lost its SSH control connection; its partial backend capture was recovered,
but was copied before timeout completion and is not used for the complete gate.
All interrupted receipts remain preserved. The laptop's ordinary route used the
user's proxy TUN; subsequent SSH control explicitly binds the physical source
address without changing the proxy, routes or customer services. The corrected
complete raw matrix is the 08:31:27 UTC run, not the interrupted one.

An initial repair matrix wrote an incorrectly escaped private resolver file.
Its observations are retained but excluded from the DNS repair gate. The corrected
matrix writes and records real newline-separated resolver directives. Private
mount namespaces, when used, change only the sidecar's /etc/resolv.conf view.
They do not modify host resolver settings.

## Final state and evidence

Final read-only checks find the original tunnel PIDs (France 3389657, client .109
274584, client .142 16954), zero automatic restarts and the pinned final.1 binary.
Tunnel configuration hashes match the initial snapshot. France's original Xray
PID 3424128 and command remain unchanged. All owned diagnostic listeners, units,
scripts and staged executables have been released; no
spq-france temporary files or france-check directories remain on the three hosts.

The [sanitized evidence index](france-path-evidence-2026-10-16.json) includes raw
matrix jobs/capture counts, checked payload hashes, application outcomes, candidate
edits and private receipt hashes. It excludes application secrets and raw logs.
