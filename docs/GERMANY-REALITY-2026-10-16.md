# Germany Reality follow-up — 16 October 2026

This diagnosis follows the accepted common SA/SA rollout and retired-address
cleanup. The user reports that Reality remains broken but Shadowsocks is enough,
and asks for an evidence-based explanation useful for later filtering diagnosis.
No production Xray, Nginx, WARP, DNS, tunnel configuration or runtime is changed.

## Direct controls before inferring filtering

Germany's Reality port 443 retains `myket.ir:443` as its external handshake target.
The earlier supplied user UUID is still present; the derived public key matches
the supplied link, empty short-ID remains allowed, and `de.wikipedia.org` remains
an allowed SNI. The test uses that SNI, Firefox fingerprint, and the first current
configured user/flow. No credentials are stored in public evidence.

Eight authenticated requests to **backend 127.0.0.1:443** pass only twice. Six
fail with an eight-second SSL connection timeout. Successful 64 KiB HTTPS
responses start after about 3.35 seconds. This bypasses super-paqet, the clients,
Nginx ingress and the client-to-backend raw packet path. Backend Shadowsocks passes
its equivalent control in about 0.159 seconds. Therefore the current Reality
failure has a backend-side component; a client-to-Germany filter is not necessary
to reproduce it. This does not prove that every historical failure had that cause,
or exclude an additional transport problem.

The repeated backend control corrects an earlier attribution risk: a single
successful backend request is insufficient to label later tunneled TLS timeouts
as carrier-state failures. The earlier reports preserve their original finite
samples; this follow-up supersedes that inference with repeated controls.

The upstream [REALITY server implementation](https://github.com/XTLS/REALITY/blob/main/tls.go)
dials its configured destination during handshake processing and uses that target
connection. Thus a functioning Xray listener and reachable tunnel do not guarantee
a working Reality handshake when the external target is impaired. The configured
destination and the client SNI are separate settings; changing tunnel flags does
not remove that dependency. Upstream main is explanatory source, not proof that
every line matches the deployed Xray release; executable hashes are recorded.

## Controlled follow-up and limits

All application probes run under the machine-wide test lock after process checks.
Requests are deliberately small, with eight-second connection/TLS and eighteen-
second total deadlines. A pass requires HTTP200 and exactly 65,536 response bytes,
not a listening socket, pong, certificate or successful SOCKS accept.

Dependency tests check resolved target addresses and their TLS responses, while
isolated loopback Reality comparisons retain the current server policy/outbounds,
credentials, SNI and fingerprint and vary the external handshake target. Temporary
configs enter subprocess stdin and are not installed. Diagnostic logs are bounded
and secrets redacted. The final evidence records complete and failed requests,
cleanup and scope; live customer services remain unchanged.

The dependency inventory completes on Germany, then its optional client expansion
stops because the clients do not have backend-only `warp-cli`. That helper failure
is recorded as incomplete client dependency qualification, not a failed target
probe or a successful two-client dependency matrix.

The first isolated target matrix cannot start its server because the copied
production configuration includes an API listener on occupied port 62889. All four
rows are startup failures, not target-connectivity results. The retry disables
only that isolated API listener; customer services are never stopped to free a port.
Both attempts remain in the evidence.

## Results and explanation

| Placement / handshake target | Full 64 KiB responses passed |
|---|---:|
| Existing backend Reality on loopback, Myket hostname | 2/8 |
| Existing production Reality, client .109 | 0/6 |
| Existing production Reality, client .142 | 0/6 |
| Backend and both client Shadowsocks controls | 3/3 |
| Isolated backend Reality, Myket hostname | 0/4 |
| Isolated backend Reality, Wikipedia hostname | 3/4 |
| Isolated backend Reality, pinned Myket 185.120.222.22 | 2/2 |
| Fresh isolated instance, same pinned address recheck | 6/6 |
| Isolated backend Reality, pinned Myket 178.216.250.196 | 0/2 |

The direct Germany resolver returns both Myket IPv4 addresses. Ordinary TCP/TLS
controls to .196 time out; .22 completes TCP in about 80 ms and TLS in about
167–176 ms, with both Myket and Wikipedia SNI. Both resolved Wikipedia addresses
complete TLS in about 41–45 ms. The pending-socket inventory shows many kernel
`SYN-SENT` connections from Germany to .196. An isolated Reality log also reports
`failed to dial dest` with a connection refusal to .196; responsiveness can vary
between refusal and timeout. This is evidence of an impaired **Germany-to-target**
leg, not proof of which network/device causes it.

Pinned .22 retains the same server policy/outbounds, client credentials, flow,
SNI and fingerprint. Only the handshake destination changes between the running
isolated variants. Its six-request recheck has no failures; complete responses
take 0.271–0.311 seconds. This is a verified **backend-only repair candidate**,
not a production deployment or a full client-path acceptance claim.

The Wikipedia-target variant retains a failed first request followed by three
fast successes; it is not declared a clean alternative. Some failed Myket rows
also reach TLS handshake/readClientFinished success internally before EOF or
failure to finish the application exchange. Thus the precise latency/failure of
every row cannot be attributed solely to DNS answer ordering. Possible target
selection, fallback timing and target post-handshake behavior remain details for
further study; the log does not justify asserting a particular resolver algorithm
or a specific caching bug. The pinned comparison establishes the practical
importance of target choice without inventing that missing detail.

The leading explanation is **an unreliable external Reality handshake dependency**.
Regional filtering, routing loss, destination firewall policy and Myket endpoint
failure are possible causes of that leg's impairment. This investigation does not
identify a censor or establish raw-KCP/SA flag detection. A raw flag change cannot
repair an ordinary TCP dial made separately by the backend Xray process.
The fact that the customer's SNI says Wikipedia does not change a server `dest`
that still says Myket.

The earlier guess that failures were related to old carrier state is not supported
as the primary explanation by these new repeated loopback controls. A separate
transport issue is not excluded, but the demonstrated backend failure should be
fixed/controlled before further transport-filter attribution. No additional WAN
capture or fresh-carrier matrix is needed to establish this backend-only failure;
this pass narrows its scope after the loopback reproduction rather than claiming
such captures were completed.

No production application setting is changed. All isolated servers/clients stop,
the transferred client probe files are removed, and final config/service-identity
checks are recorded in [the evidence](germany-reality-evidence-2026-10-16.json).
For future incidents, repeat multiple backend-loopback checks, test each resolved
external handshake-target address, and distinguish the backend-to-target leg from
the raw client-to-backend carrier before interpreting a TLS timeout as filtering.

Final audit confirms all three tunnel configuration hashes, main PIDs/restart
counts, the Germany Xray identity and all client country carrier IDs unchanged.
Observers remain active, owned client probe directories are absent and no isolated
port-19443 listener remains. No repair candidate has been applied to production.
