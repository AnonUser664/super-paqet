# Finland Reality diagnosis — 15 October 2026

Finland's Reality handshake depends on a target that Finland cannot currently
reach: `myket.ir:443`. This failure reproduces on backend loopback, bypassing
super-paqet completely. A separate Reality server with the same inbound settings
and credentials passes after changing only its target to `de.wikipedia.org:443`.
**This is a verified diagnostic candidate, not an applied production fix.**

## Evidence

Tests ran serially under the machine-wide test reservation. The existing laptop
Xray process belongs to v2rayN, not another benchmark; it was left untouched.
Application probes used the backend's existing Xray 26.3.27 executable, credentials
read in memory from its live configuration, an isolated loopback SOCKS listener,
and a verified 1,048,576-byte HTTPS response. No credential/config files were
written for the probes. These checks locate the failure; they are not throughput
benchmarks or a full client compatibility qualification.

| Placement | Settings | Result |
|---|---|---|
| Finland backend loopback port 443 | Existing Reality, SNI `de.wikipedia.org` | 8-second timeout, no response body |
| Finland backend loopback port 443 | Existing Reality, SNI `myket.ir` | 8-second timeout, no response body |
| Finland backend loopback port 8880 | Existing Shadowsocks | HTTP 200, verified 1 MiB |
| France backend loopback port 443 | Existing Reality, SNI `de.wikipedia.org` | HTTP 200, verified 1 MiB |
| Finland isolated `127.0.0.1:19443` | Reality target `myket.ir:443`, SNI `de.wikipedia.org` | 8-second timeout |
| Same isolated instance definition | Only target changed to `de.wikipedia.org:443` | Authenticated handshake and HTTP 200, verified 1 MiB |

The two isolated variants both use one live-configured user and a direct outbound;
all other settings match between the variants. Thus the successful variant does
not independently validate all production Xray routing, other users, fingerprints,
or server-name choices. Its first-byte time was 5.449 seconds: a functional
confirmation, not a latency improvement claim.

Direct TLS probes from Finland to the named Myket target time out with both
server names. DNS returns `178.216.250.196` and `185.120.222.22`. Separate IPv4
TCP/TLS checks with SNI `myket.ir` show a connection refusal to the former and a
five-second TCP connect timeout to the latter. A direct TLS 1.3 connection from
Finland to `de.wikipedia.org` succeeds with an X25519 key exchange and a valid
Wikipedia certificate. France reaches Myket and succeeds with SNI `myket.ir`;
its TLS-only `de.wikipedia.org` probe with ALPN restricted to `h2` receives
`no application protocol`, while its actual Firefox Reality probe succeeds.
Those are different ClientHellos; the TLS-only result is not treated as a failed
Reality control.

## Meaning and repair

REALITY uses its configured target during handshake processing, including for
valid clients; it is not merely an optional website used after authentication
fails. See the upstream [REALITY implementation](https://github.com/XTLS/REALITY/blob/main/tls.go).
A reachable Shadowsocks outbound therefore does not establish that Reality's
separate handshake dependency is reachable.

A tested repair candidate is changing **Finland's Reality target** from
`myket.ir:443` to `de.wikipedia.org:443`, initially with the verified
`de.wikipedia.org` client SNI. Keep UUIDs, keys, short IDs, port 443 and tunnel
settings unchanged. Other client SNIs/fingerprints still require qualification;
a single working SNI must not be presented as proof for every configured name.

The failed Myket connection does not identify who refuses or drops it: website
policy, routing, or filtering remain possible. There is no evidence here that
Finland's KCP path itself needs retransmission, MTU or source-port tuning.

No live Xray/Nginx/tunnel configuration was edited, and no customer service was
restarted. Temporary diagnostic listeners/processes were stopped. Applying the
candidate requires a separate Xray configuration change and activation; Finland
Shadowsocks shares the same Xray process and may be interrupted by a restart.

Sanitized results, exact executable hash, private receipt hashes and final cleanup
are recorded in [the evidence index](finland-reality-evidence-2026-10-15.json).
