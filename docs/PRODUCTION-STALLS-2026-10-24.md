# Production stalls investigation — 24 October 2026 (Tehran)

The user reports repeated stalls on both clients and both protocols in the last
hour. This investigation starts at 23 October 21:47 UTC, already 24 October in
Tehran. It distinguishes application interruptions, transport recovery and
accumulated client state. Packet filtering is a hypothesis, not a measured cause
of every stall. Qualification and deployment receipts are indexed in
[the compact evidence](production-stalls-2026-10-24.json).

## Findings before changing the tunnel

All five tunnel services run the pinned `enterprise-2026.10.13-final.1` executable
(`df9b3ccb9e76d1f597f09165624dd5d0fdc66b920dc92bccefc0ecf7f63dc96f`),
with zero automatic restarts and no recorded cgroup OOM. Both clients retain four
independent source-port carriers per country, SA/SA, null encryption, adaptation
enabled, ten-second stall detection and fifteen-second recovery retry cooldown.
No flags, KCP tuning, firewall, application or system queue setting is changed
as an attempted workaround in this investigation.

Three days of available warning journals contain 32 successful carrier
recoveries across the two clients. Fifteen report preservation, fifteen report
`capability_unavailable`, one `capability_check_failed`, and one `no_live_carrier`.
There are also failed probes and three `path.migration_early_stall` signals on
client .142. Those signals identify a failed adopted path; they do not establish
what a firewall classified or prove censorship. Simultaneous SYN-submission and
receipt-timeout bursts occurred on earlier days. During the specific last hour
initially collected, no full carrier recovery was recorded: .109 has an opening
retry burst at 21:14 UTC, .142 at 21:47 UTC. Missing detailed samples limit exact
attribution of that hour's application stalls.

Germany has many application-target rejection warnings over the three-day
window. Client mux accounting retains approximately 148,000 (.109) and 166,000
(.142) Germany streams, while actual active forwards are only a few thousand
across all countries. This is not explained by customer concurrency alone.
The retained state inflates carrier load accounting, retains objects and can
prevent otherwise idle carrier retirement. Its contribution to each reported
stall has not been quantified.

Fresh low-cost observation shows traffic progressing on every country and no
new whole-carrier recovery in the first several minutes. Finland does show a
254-packet local-output-drop increment on one .109 carrier; its host `fq` queue
also has a cumulative per-flow limit history. This is a separate unresolved
pressure signal, not evidence to rotate all paths or change global queue limits.
Client tunnel CPU averages approximately 0.83 and 1.22 cores during that short
window, below their four-core budgets; backend averages are 0.24–0.32 cores.
Traffic mix and a short window do not establish maximum capacity.

Six authenticated backend-loopback controls and twelve authenticated forwarded
1 MiB HTTPS transfers pass before rollout: Reality and Shadowsocks through both
clients and all three countries. Each requires HTTP 200 and exactly 1,048,576
downloaded bytes, rather than just a TCP connect. All three live Reality
handshake targets are now `wikipedia.org:443`. The older Myket diagnoses remain
dated history and do not describe the current settings. These finite checks do
not disprove intermittent failures or test the user's external Nginx ingress.

The later final log refresh also establishes a separate application interruption:
all three managed Xray services cleanly stop/start at **22:07 UTC** (01:37 Tehran).
Finland, Germany and France stop at approximately 22:07:07, :09 and :16, with
target-refusal warnings at the same times. PIDs change, automatic restart counts
remain zero, and systemd records explicit stopping/starting rather than an OOM
or tunnel crash. The initiating operator/automation is not attributed. This
happens after the initial last-hour review and cannot explain every earlier
reported stall. None of this investigation's scripts restart the live Xray or
Nginx services. A dead destination TCP connection cannot be preserved by tunnel
source-port migration; clients reconnect after the application returns.

## Runtime changes and why they are narrow

### Reclaim a remotely reset failed opening

The original `smux.stream.Abort` returned immediately when its close signal had
already been closed. A remote reset closes that signal before a rejected-opening
caller can abort it. The caller then skipped `streamClosed`, leaving the mux map
entry, unread reply tokens and credit bookkeeping behind for the session's
lifetime. Ordinary `Close` already handled this ordering; the failed-opening
abort path did not.

Abort now always performs idempotent local stream cleanup before its already
closed return. A previously closed stream emits no new reset. No wire format,
flag cycle, data buffer size or healthy forwarding behavior is changed. Tests
reproduce one leaked entry on the old implementation, then exercise 512 rejected
openings with unread result bytes and a separate live stream on the fix. Stream
count returns to the held-stream baseline, receive tokens return, and the held
stream remains usable.

### Retry a transient initial migration negotiation

Previously, one lost/reset token response could leave a long-lived carrier
without a preservation capability forever. That made a later otherwise successful
source-port recovery close established customer streams. Initial negotiation now
has at most three background attempts on that same carrier, each bounded by the
configured probe timeout, with one- and two-second pauses capped by that timeout.
An explicit decline stops immediately; owner cancellation or carrier closure
stops the work. This adds no required round trip to customer openings.

Atomic first-install preserves an already newer capability/epoch if an old reply
arrives late. Debug events show negotiation retries and success; one warning
`path.migration_unavailable` records exhausted live negotiation. Tokens remain
unlogged. There is no YAML change and no change to stall/retry thresholds.

This addresses a demonstrated failure mode, not all reasons for the fifteen
historical unavailable capabilities. It cannot restore application TCP sockets
closed by Xray restarts, recover a lost backend process, or repair a whole-IP
outage by changing only a source port.

## Local qualification and preserved adverse results

Every workload is serialized under the machine-wide test lock after a process
check. Experiments have unique output directories. Exact commands, hashes,
CPU placement, settings and cleanup results are retained in the evidence index.
The candidate is `enterprise-2026.10.24-stalls.1`, runtime source
`89e1a5b6fc0c5e1848e1cb201dd2db7eb0694027`, executable SHA-256
`71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc`.

- Root race suite and vet pass. Full vendored smux race suite passes, including
  the existing large-transfer tests; that run takes approximately 551 seconds.
  Focused reset/abort race regressions pass ten repetitions. Retry tests cover
  transient failure, explicit decline, cancellation and delayed older replies.
- Four clean bulk runs alternate control/candidate ordering with production-like
  null encryption, four sessions, two packet workers and adaptation enabled.
  Received upload is 5.390/4.931 Gbit/s on the control and 4.769/4.625 on the
  candidate; download is 3.517/3.242 versus 3.276/3.279 Gbit/s. Paired medians are
  about 9% lower upload and 3% lower download on the candidate. This is not a
  throughput improvement claim, nor proof of identical peak performance.
  A subsequent [eight-run matched idle repeat](THROUGHPUT-IDLE-2026-10-24.md)
  does not reproduce that deficit: means are 5.901/5.923 Gbit/s upload and
  4.149/4.168 Gbit/s download, old/current. New thermal/clock telemetry shows
  why short runs need conditioning and balanced ordering. Earlier measurements
  remain here as observed results, not a confirmed permanent bandwidth cost.
- The 100/20 Mbit/s, nominal 80 ms RTT, jitter/loss/reordering bulk control first
  fails to return iperf's final result. That failure is preserved, not excluded
  silently. A unique repeat passes at 60.39/12.58 Mbit/s upload/download; the
  candidate passes at 56.36/12.19 Mbit/s. Do not attribute the first failure to a
  fix without reproducing its cause. Independent HTTP churn on that WAN passes
  without errors on both versions: about 66.5/67.0 requests/s and 718/688 ms p99.
- Short clean saturation HTTP results are variable. The first candidate run is
  slower than its control (11.0k vs 19.3k requests/s, p99 11.75 vs 2.125 ms).
  Reversed-order warmed repeats give candidate 14.5k/10.7k vs control 12.5k/12.1k
  requests/s; candidate p99 is 9.75/3.875 ms vs control 3.125/3.125 ms. All have
  zero request errors. The candidate is not uniformly faster, and the adverse
  tail sample is not erased by warmup or presented as a pass on every latency
  metric. The production decision must weigh these local saturation tails
  against correcting unbounded retained state; no hot forwarding algorithm was
  retuned to chase this measurement.
  At two workers with warmup, control/candidate p99 is 0.875/1.125 ms, with zero
  errors; completed request rates are 5.89k/4.66k per second. Lower light-load
  capacity and the 0.25 ms tail difference are retained as measurements, not
  described as a throughput win.
- SA/SA fault injection with the new client and the exact deployed old backend
  passes all-established-source blocking and return-only blocking. Five total
  preserving carrier moves retain established, uniquely sequenced 4 KiB
  exchanges. Both cases have zero held-stream errors and zero healthy-peer
  errors, with unrelated firewall rules preserved and owned namespaces removed.
  Packet checks validate actual SA/SA flags, options, sequence/ACK constraints
  and fresh-source first packets. The SA return shape cannot prove a retained
  PA-only backend seed; the checker reports that field as unavailable rather
  than claiming the PA assertion passed.

An early patch-application attempt failed; its misleadingly named
`abort-fixed-race` directory contains failures of the still-unpatched code.
An earlier wrong-directory test selection ran no new tests and is not counted
as qualification. Completed, failed and interrupted/setup attempts remain local.

## Client-only rolling deployment

Both clients now run stalls.1. Client .142 is updated first, then .109, with an
independent ten-minute rollback timer armed before each atomic executable
replacement. Before stopping a working process, the staged binary passes version
and strict configuration validation on that host. Config hashes are checked
against the initial review and again immediately before replacement. Each
client tunnel is restarted once to apply the binary and release the old maps;
this disconnects its old forwards and is not a hitless process upgrade.

Each client passes two full rounds of its six authenticated 1 MiB application
downloads with a thirty-second observation pause. All **24/24** pass. Accepted
PIDs are **774719 (.142)** and **919026 (.109)**, with no automatic restart during
acceptance. Running and disk hashes match the candidate, health is OK, config
degradation is zero, all countries expose four distinct source ports, and the
observer remains active. Client application process identities and config
hashes remain unchanged. The rollback timers are disarmed only after acceptance;
old executable/config and guarded rollback scripts remain under
`/root/super-paqet/stalls-20261023T222554Z/` on each client.

A subsequent route-complete check passes **12/12** rate-limited 8 MiB downloads,
one per protocol/country/client, taking approximately sixteen seconds each at
512 KiB/s. This verifies a held application transfer beyond a quick handshake
without saturating customer links; it is not an hours-long stall soak or a
measurement of available throughput. Isolated probe processes and uploaded
probe executable directories are removed on both clients after the checks.

At the pre/post samples, .142 changes from 167,653 retained mux entries / 1,999
active forwards to 1,011 / 1,011; .109 from 149,322 / 2,168 to 934 / 934.
Heap samples change from about 297/184 MiB to 19/23 MiB respectively, but live
concurrency also differs after customer reconnection, so this is not a controlled
per-connection memory benchmark. The regression tests establish the cleanup
ordering fix; a short healthy post-restart sample alone would not do that.

The three backend processes keep the exact old executable and are not restarted:
the fixes concern outgoing failed-opening cleanup and client negotiation. Old
backend compatibility and preserving recovery are qualified locally. Backend
Xray/Nginx/WARP settings and all tunnel configurations remain untouched.

The final fleet refresh is at **22:43 UTC**. Both client running hashes still
match, automatic restart counts remain zero, and their new process warning
journals are empty. Across approximately fifteen (.109) and sixteen (.142)
minutes of post-start samples, opening retries, errors, recovery attempts and
dropped logs all remain zero. Active forwards / mux entries are **1,390/1,390**
and **1,708/1,708**, respectively. Mean tunnel CPU is about 0.73/0.70 cores;
heap samples are 32/37 MiB. This is customer-load observation with different
traffic mixes, not a controlled performance comparison. All five are healthy
and enabled, with no cgroup OOM event or fresh local-output-drop increment in
the post-rollout sample windows. Backend error totals are flat after 22:30 UTC;
the eight old-tuple keepalive expirations on each backend match the intentional
client restarts, not eight new path failures. Detailed observers are fresh.

## Observation and remaining investigation

The older finite detailed observers had expired before the reported incidents.
All five are renewed through **30 October 21:53 UTC**, sampling every ten seconds
under `/var/log/super-paqet-watch/stalls-20261023T215323Z`. The service uses Nice 10,
128 MiB memory limit and bounded rotated samples (32 MiB plus fifteen backups).
Warning-level tunnel journaling remains enabled; debug packet/flow logging and
continuous CPU profiling are not enabled. This is a scheduled on-host observer,
not a claim an interactive agent will continuously watch the machines for a week.

The next incident should be correlated against opening phase timeouts, ordered
send backlog, ACK progress, remote receive-window closure, local output drops,
application process identity and exact UTC timestamps. Any ACK-byte progress
currently protects a carrier: selective progress behind an older ordered hole
could mask an application-visible stall. This remains an unqualified detection
improvement opportunity. Tiny candidate probes also do not establish sustained
large-payload delivery. Neither question is solved by blindly rotating ports or
changing flags. The Finland local queue signal needs isolated pressure controls
before a host-wide queue/pacing change. No new packet-flag search or external
filter characterization was necessary to reproduce the two local defects.

Deployment and its post-rollout application checks are recorded separately in
the evidence index; a committed or locally passing candidate alone is not a
production deployment or proof that every future stall is eliminated.
