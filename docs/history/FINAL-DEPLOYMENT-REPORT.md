# Final release — 13 October 2026

The selected, qualified release is deployed on the four active hosts. See
[current status](../STATUS.md), [tradeoffs and qualification](FINAL-PASS-2026-10-13.md)
and [verified deployment evidence](final-deployment-evidence-2026-10-13.json).
Five authenticated application routes pass; the preexisting Finland Reality
loopback failure is retained as a separate dependency issue. Sections below
record earlier deployments and do not describe the current topology/version.

# Final deployment and measured qualification

## Current incident ownership release — 2026-10-07

The ownership.2 binary runs on all five hosts with four fixed adaptive carriers
per route, S outbound / PA return and null encryption. It adds safe queued-write
payload ownership, expired-work cancellation and bounded SYN/failed-opening
cleanup to the prior liveness fixes. All nine authenticated 1 MiB checks passed;
main Xray PIDs and tunnel configurations are unchanged. Rolling binary replacement
ended established tunnels and caused temporary opening failures on surviving
clients; these are retained in monitoring rather than erased.

Exact fixed-four local checks measured 4.479/4.836 Gbit/s clean bulk and reverified
100,000 held forwards after 30 seconds. That test used swap and does not establish
backend active-customer capacity. Changing-delay churn, asymmetric mixed load,
10k hold beside bulk/HTTP, UDP and half-close integrity passed. The matched older
liveness binary also passed fixed-four churn; the ownership fix is justified by
reproduced correctness/deadline defects, not a demonstrated normal-link speedup.

One-day collectors remain active until 7 October 20:18 UTC; definitive stall
attribution remains unfinished. See [status](../STATUS.md),
[incident report](PRODUCTION-INCIDENT-2026-10-06.md) and
[exact qualification](ownership-qualification-2026-10-07.json). Measurements below
belong to earlier executables/profiles.

## Earlier adaptive four-carrier checkpoint — 2026-10-06

The startup release is deployed on all five hosts. Every endpoint uses four
configured carriers, adaptive transport control, synchronized KCP settings,
AF_PACKET/one receive worker, S outbound / PA return and warning-level logging.
Country peer names are germany/finland/france; 171.22.132.226 is France.
The binary rollout restarted tunnel processes once; the final log/route update
applied live. Xray configurations/services were not changed.

Current version/source/hash, final topology/configs, cleanup and recovery archives
are recorded in [status](../STATUS.md), [snapshots](../deployed/README.md) and
[production evidence](production-deployment-evidence.json). These supersede the
older executable and profiles below. Test resources and historical owned backups
were removed, retaining complete current/previous recovery sets.

Local clean/loss-reorder/asymmetric/narrow-link regressions passed, as did the
full application race suite and vet. First 1 MiB time improved 2.34 → 1.44 seconds
in one matched four-session local comparison. Six-path receiver bulk measured
0.776 Gbit/s down / 0.956 Gbit/s up, in separate runs. The user clarified that
1 Gbit/s was an estimate, not an acceptance target or known host link capacity.

12000 held forwards passed final integrity checks and all 3072 authenticated
workers completed full requests. Extreme authenticated load nevertheless logged
308 opening timeouts on .14 → France and 25 server control EOF errors, with
4.6–7.0 second response means. These are unresolved follow-up issues, rather than
fixed failures hidden by successful worker counts. Same-size native internal
16 KiB requests passed with 87–115 ms means; controls do not conclusively assign
all authenticated delay to Xray/external traffic. Backend long-monitor SSH
failures limit resource evidence; short native monitors succeeded on all hosts.

The user requested final production operation now and further investigation on
a separate empty server. No additional configuration sweep or untested transport
change was promoted. This is a finite operational handoff with explicit limits.

## Earlier release qualification


Updated 2026-10-06. The requested final release is deployed on the five active
hosts, with persistent enabled systemd services, rollback backups, live reload,
configuration validation, and owned-rule cleanup. The excluded backend was not
contacted. The Netherlands path was subsequently restored and qualified on both
clients using client S / backend PA flags and MTU1350, with the same binary,
original ports and four carriers. The exact cause of intervening filtering remains
unidentified; this is not an unconditional production-readiness claim.

The [latest Netherlands diagnosis](NETHERLANDS-DIAGNOSIS.md) records 24 profile
comparisons, 1024 checked connection-churn streams, a two-minute continuous soak,
8/8 complete 10 MiB Reality downloads, Germany regression checks, and post-cleanup
public acceptance. Older outage and burst measurements below are retained as
historical limits, not the latest reachability result. Current client/Netherlands
snapshots reflect the qualified profile.

## Executable and implementation

Version `enterprise-2026.10.06`, embedded release source `abf04f6` (main equivalent
runtime `97529dd`), binary SHA-256:

`47c61ac2919564da49b0958f4347f716af0fb443cf4b5a0d52c2cb89d056a419`

Every host runs `/root/super-paqet/super-paqet run -c /root/super-paqet/conf.yaml`.
The binary and live config hashes were fetched and checked after test cleanup;
config permissions are 0600. Services are enabled/active with zero automatic
restarts, healthy local metrics, and no degraded config transactions. Source
checkpoints are committed. The separate old timeout/outer-sequence experiments
are archived on `archive/pre-final-wire-experiments`, in a named stash; the main checkout excludes them.

The final release retains fabricated Ethernet/IP/TCP headers, configurable flags (generic default PA),
source-port reservations, raw capture/injection, and the original sequence/ACK
number algorithm. It adds independent KCP conversations on a shared verified
source tuple, bounded outstanding-segment indexing for fast-ACK processing,
static-mode carrier pressure sampling, improved adaptive RTT fallback, and an
optional small-write flush exception to bulk batching. The inner conversation
routing changes require both endpoints to enable `shared_source`; FEC is rejected
in shared mode because parity-only packets cannot identify their conversation.

Full root race/vet and fork suites passed. The indexed sparse-gap CPU benchmark
fell from approximately 16,000 to 92 ns/op; its reference differential test covers
ACK order, timestamps, cumulative removal, ring growth and sequence wrap. The
small-write threshold tests check bulk/default/vector behavior and byte order;
the final full KCP suite passed in 132.998 seconds.

## Final topology and resource settings

| Clients | Forward | Raw tunnel endpoint | Application target |
|---|---|---|---|
| Both .14 and .118 | 9001 | 91.107.251.85:29999, the assigned primary address of the German host | 116.202.177.233:2096 |
| Both .14 and .118 | 9003 | 171.22.132.226:29999 | 171.22.132.226:2096 |
| Both clients | 9002 | 65.109.249.222:29999, current Finland secondary address | 65.109.249.222:2096 |

Germany also retains its 116.202.177.233 listener. Public client ports remain
bound on all IPv4 interfaces. The application target and Reality credentials
have not been changed. There is no relay through an extra backend.

The measured eight-lane capacity configuration uses **eight independent KCP/mux lanes**, one fixed verified
source port, `shared_source: true`, and quoted `enc: 'null'`. All available Go
processors are usable; no CPU quota or affinity restriction was added.
Each backend has two vCPUs/~4 GiB RAM; each client has four vCPUs/~8 GiB RAM.
Soft Go memory limits are 1,536 MiB on backends and 4,096 on clients; kernel,
capture and other application memory is additional. Services have LimitNOFILE
524,288 and TasksMax 65,536. No global host networking/CPU tuning is left behind.

Germany retains pcap, MTU1350, a conservative normal-retry/manual 30 ms update
policy with immediate writes, and the selected small-write threshold 32.
At the earlier release checkpoint, Netherlands used AF_PACKET, MTU128, the original `fast` ACK/bulk batching
policy, **one packet receive worker**, and `small_write_flush: 0`. Independent
KCP, mux and relay work still uses the available processors. Two receive workers,
faster ACK profiles, larger MTUs and interactive flushes were not promoted on
the earlier Netherlands profile because authenticated stress exposed regressions.
The subsequent qualified profile uses MTU1350 and client S / return PA, four
lanes and windows 131/522 (client), 1044/1044 (backend). Its fast scheduling and
one receive worker remain. Reliability
adaptation remains disabled on these physical-path recovery profiles; generic
adaptive defaults retain separate virtual-link qualification.

Recorded configs and unit are in [deployed/](../deployed/README.md).
The complete source guide is [CONFIGURATION.md](../CONFIGURATION.md). Live safe
reliability changes and edit-impact rules are in [LIVE-RELOAD.md](../LIVE-RELOAD.md).
Use `config validate -c /root/super-paqet/conf.yaml --json`, then atomically
replace the file. Automatic polling applies it; `systemctl reload super-paqet`
requests immediate reconciliation. Check `config.applied` and config revision
metrics for completion. Structural peer/listener changes interrupt only the
affected endpoint, and process replacement still ends established streams.

## Measured results

Subsequent isolated clean-link tests of this exact executable measured
**3.50–3.74 Gbit/s upload and 3.08–3.10 Gbit/s download** with null encryption
and eight initial shared lanes. Those runs exclude the 100k hold/HTTP workload
and are detailed in [CLEAN-LINK-CURRENT.md](CLEAN-LINK-CURRENT.md). The gap from
the historical 7.854 Gbit/s upload peak remains unattributed across changed
runtime, cipher and carrier configurations.

| Workload | Result | Scope |
|---|---|---|
| Exact final binary: 100k forwards | 6.952 s ramp, 120 s soak, all 100,000 verified, zero errors | Laptop namespaces; predominantly idle connections |
| Bulk alongside that 100k hold | 2.084 Gbit/s, HTTP 1,168 req/s, p99 histogram upper bound 32.768 ms | Adaptive unencrypted shared-source fixture, not conservative deployment profile |
| Earlier shared/null isolated bulk | 3.933 Gbit/s upload, 2.970 download; duplex 1.829+1.849 | Earlier shared implementation; separate binary boundary |
| Final eight-lane deployed hold | 4,096 forwards per client, **8,192 verified**, zero errors | Both backends; HTTP/churn/bulk alongside hold |
| Deployed 256-worker HTTP/churn | Zero forwarding errors; roughly 1,700–2,200 HTTP req/s and 580–1,020 churn req/s per route/client | Final eight-lane stage; deadline cancellations excluded |
| Final deployed tunnel memory | Clients ~153/155 MiB peak RSS; backends ~184/225 MiB | 8k hold and measured load; excludes test generators/kernel/Xray |
| Authenticated 10 MiB downloads | Latest repaired Netherlands profile passed 8/8; earlier PA four-lane recheck passed 0/4 per client | Full VLESS/Reality/Vision, finite bulk checks |
| Public-domain complete 1 MiB | Latest post-cleanup 9001 and 9003 both passed; earlier PA Netherlands timed out at 12 s | Laptop → deir.cloudnet1.ir |
| Authenticated burst, 32 workers/client | 1,024/1,024 passed | 256 requests on each of four paths |
| Authenticated burst, 64 workers/client | Germany 1,024/1,024; Netherlands **1,020/1,024** | Four Netherlands SSL connect timeouts, no retry masking |

The final 100k fixture used about 1.83 GiB peak RSS per tunnel and approximately
1.90/2.32 GiB RSS+swap client/server. The laptop swapped under that load. Its
explicit temporary backlog increase from 1,000 to 65,536 was restored, test
namespaces were removed, and unrelated firewall rules survived.

Seven final-binary shared/null/fast/small-write-32 virtual profiles passed:
random loss, reordering, harsh jitter/loss, asymmetric rates, ACK-limited duplex,
outage and pcap functional/restart. The final fast/interactive reload test also
passed 256 active streams through 18 edit checkpoints on 20/70 ms directional
delay, 20/50 Mbit/s caps, 0.3% loss and 5% reorder. Unaffected streams had no
errors; half-close release, descriptor stability and owned-rule cleanup passed.

## Latency and unresolved limits

The original controlled warm HTTP medians were approximately 121–124 ms.
Immediate-write German measurements were 86–98 ms, and later final-path samples
were about 71–73 ms. Link conditions changed between samples, so the entire
later reduction cannot be attributed to code alone. The controlled initial
comparison supports roughly **27–36 ms** saved by removing write-cycle waits.
New-connection medians also improved by about 58–73 ms in that comparison.

Earlier Netherlands MTU128 batching measurements had warm medians approximately
122–123 ms and new-connection medians approximately 245 ms. Low-concurrency
larger-MTU/microflush results looked faster, but burst qualification rejected
those changes. A blanket 40 ms improvement without tradeoffs was **not** achieved
on Netherlands and is not claimed.

The earlier four SSL timeouts at 64 workers/client and subsequent complete
Netherlands download failures triggered the resumed path diagnosis.
The new profile passed the finite workload linked above; the older authenticated
64-worker request gate has not been rerun identically. A post-cleanup public-domain retest also exceeded the 12-second deadline
on Netherlands while Germany passed; this is recorded as a failed check. Direct backend Xray controls passed, while ordinary client-to-backend
VLESS controls failed, so neither aggregate TCP reachability nor a localhost
Xray test attributes the remaining tail conclusively. Packet capture previously
showed valid failing raw traffic leaving clients without arriving at the server;
that does not prove a particular provider/firewall/DPI mechanism. One-worker
Netherlands and the German primary alias restored forwarding. The two-worker
Netherlands physical-path regression is unresolved; default multi-worker paths
retain their generic tests, not qualification on this host.

A virtual 1/100 Mbit/s duplex configuration with peer timestamps and credit hints
disabled left one upload stream without measured receiver bytes, including a
longer retry. This is a known failed gate for that configuration. Enabled-feature
profiles pass; the guide must not promise the disabled-telemetry fallback is
optimal on saturated asymmetric paths.

These results establish finite forwarding/capacity behavior. They do not prove
100k busy customers, gigabit throughput on these two-vCPU backends, multi-day
sustained service, universal detectability invariance, or an absolute maximum
across every network. Qualification beyond the latest finite repaired-path workload remains open.

## Cleanup and rollback

Owned test forwards, IPv6/alternate-port probes, transient HTTP/hold/legacy
processes, test files and the tagged benchmark INPUT rule were removed. Temporary
AES diagnostics were reverted; final configs contain no keys. Backend pprof is disabled; client pprof remains enabled by the later diagnostic
edit. Local health/metrics and structured info logs remain enabled.
No excluded host, Xray service, WARP configuration or unrelated firewall rule was
modified by cleanup.

Each rollout retained a mode-0700 directory beneath `/root/super-paqet/rollback`
with the previous binary, config and unit. The final binary rollout backup is
`/root/super-paqet/rollback/20261006T002600Z-final` on each host. Stop the
service, copy all three saved files back, run `systemctl daemon-reload`, then
start it and verify the hash, config and real application path. Backups and
previous working executables are retained for operator rollback.

The full sanitized report is [final-deployment-evidence.json](final-deployment-evidence.json).
Superseded reports and experimental logs were removed from the checkout;
committed history remains available in Git. Current failed gates remain recorded
in this report and [BENCHMARKS.md](../BENCHMARKS.md).

## Subsequent Finland replacement

The new secondary address 65.109.249.222 now runs this same release and the
Netherlands S/PA, null, MTU1350, four-lane profile. Client port 9002 points to it.
Its finite qualification passed 1024 checked churn echoes, a two-minute
sixteen-stream soak, four complete 10 MiB Reality downloads, post-cleanup/regression
checks and external domain/both-client-IP requests. The prior 65.109.211.233
profile check failed and remains recorded. Current state is in
[STATUS.md](../STATUS.md) and [the Finland report](FINLAND-CHECK.md).
