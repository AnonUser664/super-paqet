# France interruption and unfinished-opening isolation, 2 November 2026

Dates in operational evidence are UTC: this investigation ran on 1 November
at approximately 21:04–21:30 UTC, already 2 November in Tehran. France is
171.22.132.226; busy clients are 94.139.180.109 and 94.139.180.142.

Later promotion: the [six-host isolation.1 rollout](FLEET-ISOLATION1-2026-11-02.md)
subsequently deploys the guard. The incident-time state below remains historical.

## Result and deployment boundary

France recovered without an operator change during this investigation. Both
clients pass authenticated Shadowsocks application transfers; a France Reality
control also passes. The user independently confirmed recovery. No tunnel,
Xray, Nginx, WARP, DNS, firewall or routing configuration was changed, and no
production process was restarted by this investigation. Keep SA/SA, null
cipher, port 29999 and four independent client sessions.

All six tunnel processes still run source
`89e1a5b6fc0c5e1848e1cb201dd2db7eb0694027`, executable SHA-256
`71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc`.
The unfinished-opening guard described below is a **local candidate**, not a
production installation. The separate October 30 recovery-readiness candidate
has outstanding WAN qualification; this incident does not clear those gates.

## Evidence for a backend dependency interruption

France's kernel records a global out-of-memory event at **21:00:37 UTC**:
`warp-svc` PID 101696 was killed with anonymous RSS **3,339,460 KiB**, about
3.2 GiB, on a machine with 4,004,628 KiB physical RAM and no swap. WARP's systemd
unit uses `Restart=always`, has no memory ceiling, and restarted automatically
at that exact timestamp. At the later read its new PID was 516281, resource use
was about 131 MiB including its cgroup, and `warp-cli status` reported connected
and healthy. The tunnel process remained PID 4026028 with zero restarts and
roughly 58 MiB cgroup memory at the incident snapshot.

The active France Xray configuration still binds its default `freedom` outbound
to `CloudflareWARP` and uses WARP's DNS integration. Its own service last cleanly
stop/started at 19:17 UTC, separate from the later OOM. A WARP crash can therefore
interrupt customer egress even while the raw tunnel continues exchanging bytes.
The OOM is a confirmed failure and the strongest observed explanation for this
particular report; exact customer outage start/end was not captured. These
checks neither establish filtering as its cause nor rule out other intermittent
filtering events. SSH reachability alone does not prove a raw tuple works.

The last France transport recovery events in the collected client journals are
around 13:36–13:45 UTC, hours before this report. At the 21:06 snapshot both
clients have four live France sessions, no suspect/pending-recovery flags and
roughly 112–113 France streams. None of the six tunnel processes restarted or
hit an observed tunnel cgroup OOM. Client packet output/capture drop counters
and asynchronous log-drop counters are zero at that snapshot.

Do not change flags to treat a WARP memory failure. Limiting or fixing WARP's
own memory growth is separate backend maintenance: automatic restart restored
service here, but its unlimited unit still permits another host-level OOM.
No WARP policy, egress identity, memory limit or service upgrade was applied.

## Actual application controls

All run serially under the shared machine-wide test lock. Credentials are derived
from live Xray inbounds in RAM and supplied to disposable probe processes via
stdin. Production configs and processes are untouched. Local Xray connects over
an owned SSH TCP relay to the client's actual 800x/900x forward. Reported times
include that SSH path and TLS/application setup; they are functional checks,
not tunnel-only latency or bulk-throughput benchmarks.

| Check | UTC start | Result |
|---|---|---|
| France backend loopback Shadowsocks → Cloudflare | before 21:15:22 | HTTP 200, exactly 1,048,576 bytes; 0.127 s total |
| .109 → France, Shadowsocks 8003 → Cloudflare | 21:15:22 | HTTP 200, exactly 1,048,576 bytes; 2.709 s |
| .142 → France, Shadowsocks 8003 → Cloudflare | 21:15:26 | HTTP 200, exactly 1,048,576 bytes; 2.652 s |
| .109 → Germany, Shadowsocks 8001 → Cloudflare | 21:15:29 | HTTP 200, exactly 1,048,576 bytes; 2.576 s |
| .142 → Finland, Shadowsocks 8002 → Cloudflare | 21:15:32 | HTTP 200, exactly 1,048,576 bytes; 2.039 s |
| .109 → France, Shadowsocks → Google generate_204 | 21:17:23 | HTTP 204, successful TLS/request |
| .142 → France, Shadowsocks → example.com | 21:17:25 | HTTP 200, 577 bytes |
| .109 → France, Shadowsocks → de.wikipedia.org | 21:17:28 | HTTP 301, successful TLS/request; redirect not followed |
| .142 → France, Reality 9003 → example.com | 21:17:40 | HTTP 200, 577 bytes |

These checks cover client-local tunnel forwards. They do not test every customer
access network, public DNS record, Nginx entrypoint, app or destination. No
alternate flags/ports/ciphers were screened after the live route passed: there
was no reproducible raw-path failure against which to judge an improvement.

## Observed impact on healthy countries

Observer snapshots bracketing the WARP kill cover approximately 20:58:34 to
21:02:35 UTC (241 seconds). Matching logical conversations across snapshots:

| Client | Germany received | Finland received | France received | Mean tunnel CPU | Ending tunnel RSS |
|---|---:|---:|---:|---:|---:|
| .109 | 762.385 MB | 647.993 MB | 39.707 MB | 0.995 core | 164,808 KiB |
| .142 | 1,549.934 MB | 668.355 MB | 6.275 MB | 1.204 cores | 174,660 KiB |

Byte values are decimal MB from per-session KCP received counters, not unique
customer useful bytes or an offered-load benchmark. Current client active totals
are approximately 3,406/3,137, far below the configured 200,000 connection limit.
Germany and Finland continued delivery; the collected evidence does not show
France causing a process-wide collapse. Shared CPU, NIC and global admission
limits still mean a single-process design cannot promise absolute performance
isolation under arbitrary traffic.

## Reproduced admission gap and local fix

Before this change, every accepted TCP/UDP forward immediately took one global
active slot and retained it throughout a potentially 15-second opening. A burst
to a wholly unanswered peer could exhaust the process connection ceiling and
reject another healthy peer, even though their KCP sockets/pools are separate.
This is a separate reproduced defect, not a claim that it caused this outage.

The deterministic baseline uses the real TCP/UDP accept path and real smux
sessions over an in-memory transport. With global capacity 32 and 64 attempts to
a silent peer, the healthy route is rejected (EOF). Preserve that failed gate.

The candidate reserves a per-peer unfinished-opening slot **before** global
admission. For multi-peer clients the default ceiling is
`max(1, min(4096, connections / (configured_peer_count + 1)))`. A one-peer engine
retains its previous connection ceiling. `limits.pending_openings_per_peer`
allows an explicit positive ceiling up to `limits.connections`; zero chooses the
automatic rule. TCP, UDP and every forward through the same peer share the
budget. Successful or failed opening releases it immediately. Established
relays retain only the original global active slot. Global admission rejection
also releases the provisional peer reservation.

Excess openings close/drop immediately, with a peer-specific counter and a
warning at most once per ten seconds. Capacity refusal is not transport failure
and does not rotate source ports. Reload preserves existing reservations/pools
and applies the new ceiling to future admission. There are no new timers,
queues, allocations or operations on established traffic. Per-peer gauges show
pending use, effective ceiling and total quota rejections.

This bounds unfinished client openings. It does not evict established failed
streams, reserve CPU/NIC bandwidth, isolate backend clients from each other or
bypass a globally full process. Tiny connection budgets and large explicit
opening ceilings may leave no useful headroom. A high-rate/high-RTT healthy peer
can also hit the automatic cap; configure a measured explicit ceiling when
necessary. Production rollout needs its own finite acceptance and client
restart plan; the current healthy fleet was left running.

## Local qualification and cost

- The original single-case baseline fails with active=32, accepted=32,
  rejected=33 and healthy EOF. An exact hashed baseline control also retains
  TCP, UDP and mixed failure results; see the compact JSON receipt.
- The first TCP candidate regression passes ten times under the race detector.
- Expanded TCP, UDP and mixed outage cases, concurrent 512-way admission,
  failed-global-admission rollback, limit validation and live reload/metric
  tests each pass ten race-enabled repetitions. The silent peer stays at ten
  pending openings with process limit 32 while the healthy peer echoes bytes.
  Closing the silent transport frees its pending and global slots while the
  healthy relay remains established.
- `go test -race ./... -count=1 -timeout=5m` passes; engine suite 7.949 seconds.
  `go vet ./...` passes. Transport forks are unchanged and were not rerun for
  this admission-only change.
- A same-binary admission microbenchmark measures approximately 15.24 ns per
  process-only admission versus 22.57 ns with the peer reservation, both zero
  allocation. This is about **7.3 ns per connection opening** on this laptop,
  not a claim about maximum churn or end-to-end throughput. Healthy established
  bulk processing is unchanged by the diff; no new WAN/bulk acceptance is claimed.
- Final packaged local candidate source is `3ed96d6c8385f8fa803b04822ae806922d95b842`,
  executable SHA-256
  `b6f479fc25b7bfc6103d3d99726cbaf0d8f7e30a5770817f881f1750d6a373c7`.
  Its public `config validate --json` command accepts automatic/explicit pending
  budgets and rejects negative/over-global budgets; all four checks pass.
  This executable was not uploaded or installed on any production host.
- Toolchain: `go1.27.0-X:nodwarf5 linux/amd64`; CPU i5-13420H. Performance screens
  are unpinned and reflect ordinary laptop conditions. No namespaces, qdiscs,
  production rules or remote probe binaries were installed for these checks.

Public compact evidence: [JSON receipt](france-incident-evidence-2026-11-02.json).
Private raw records remain in `build/reviews/review-20261101T210638Z/`,
`build/france-incident-20261101T210638Z/` in the main checkout and
`build/france-isolation-20261102/` in the implementation worktree. Raw configs
are private; never commit them or copy proxy credentials into a report. Owned
probe processes, relay sockets and SSH channels were closed after each matrix.
