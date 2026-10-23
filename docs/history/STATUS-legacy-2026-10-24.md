# Clean bulk recheck: earlier upload deficit not reproduced — 24 October 2026

Eight counterbalanced, otherwise-idle clean-link runs reuse the exact old/current
binaries and original settings. Mean received upload is **5.901 / 5.923 Gbit/s**
and download **4.149 / 4.168 Gbit/s**: both versions are effectively equal within
the observed variation. The earlier approximately 9% upload deficit is not a
reproducible fixed cost in this profile. New telemetry shows strong initial
thermal throttling and clock variation; earlier user activity is plausible but
cannot be confirmed as the exact historical cause without earlier host samples.
No code/configuration or production host changes. All cleanup gates pass.
See [the repeat design, all results and limits](THROUGHPUT-IDLE-2026-10-24.md).
The earlier independent HTTP tail samples remain unqualified by this bulk repeat.

# Client stall fixes deployed — 24 October 2026 (Tehran)

Clients **94.139.180.142 and 94.139.180.109** now run
`enterprise-2026.10.24-stalls.1`, runtime source
`89e1a5b6fc0c5e1848e1cb201dd2db7eb0694027`, executable SHA-256
`71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc`.
The three backends retain the compatible final.1 executable
`df9b3ccb9e76d1f597f09165624dd5d0fdc66b920dc92bccefc0ecf7f63dc96f`.
Client-only rolling restarts clear accumulated stale streams; application
process identities, all five configurations, SA/SA, adaptation, four distinct
source ports, worker counts and ten-second stall detection remain unchanged.

The update reclaims remotely reset failed-opening mux state and retries transient
initial migration capability failures with a bounded background exchange. All
24 authenticated rollout transfers pass across both protocols and all six client
forwards. Forced source/return-path blocking preserves held streams with an old
backend. Local bulk and saturation-tail tradeoffs are disclosed, not described
as universal speed improvements. The reported last-hour stalls are not all
causally attributed, and filtering is not proved. See the
[investigation, exact results and remaining paths](PRODUCTION-STALLS-2026-10-24.md).

All three live Reality targets now use `wikipedia.org:443`; fresh backend-loopback
and client checks pass. The older Myket failures below describe their dated
configuration. All five bounded observers run through **30 October 21:53 UTC**
under `/var/log/super-paqet-watch/stalls-20261023T215323Z`, with warning logging
and profiling disabled.

# Germany Reality diagnosis — 16 October 2026

Repeated backend-loopback Reality checks pass only 2/8, while Shadowsocks passes.
Germany's external Reality handshake target `myket.ir` resolves to .196 (TCP/TLS
impaired, many SYN-SENT sockets) and .22 (responsive). Isolated Reality using
pinned 185.120.222.22:443 passes 2/2 plus a fresh six-request recheck, with the same
credentials, SNI and server routing policy. The .196 variant passes 0/2; hostname
Myket passes 0/4. This points to the backend-to-handshake-target dependency, not
proof of client-to-backend raw-tunnel filtering. Precise DNS fallback and every
post-handshake failure are not fully attributed. No live Xray or tunnel setting
changed; pinned .22 remains a backend-only candidate. See the
[controls and remaining limits](GERMANY-REALITY-2026-10-16.md).

# Retired Germany address removed from active use — 16 October 2026

Germany uses only 91.107.251.85 for the raw tunnel; both clients forward Germany
applications to backend loopback. Current configs on all five active hosts contain
no retired secondary-address reference. Additional cleanup removes Germany's
obsolete SIT device, unused upstream-paqet startup/config files and 133 lingering
sockets tied to the deleted address. No tunnel or Xray process restarts and no
current configuration changes. Historical reports/rollback archives remain history;
do not restore them unchanged. See the [cleanup audit](RETIRED-GERMANY-IP-2026-10-16.md).

# All backends aligned to SA/SA — 16 October 2026

Germany now matches France/Finland: **SA outbound / SA return, null encryption,
port 29999, adaptation enabled and four independent client source ports**.
Germany uses 91.107.251.85; its obsolete unassigned .233 listener is removed.
Both clients retain Germany's backend-loopback application destinations.
All three backends' transport parameters match; their host addresses/interfaces
remain specific to each machine. Eight authenticated 1 MiB Shadowsocks transfers
pass through production port 8001 (four per client). Reality remains excluded
from acceptance at the user's direction. Germany's flag change replaces its
carriers; France/Finland configurations and carrier IDs remain unchanged.
No tunnel main process or Xray process restarted; warn logging and observers
remain active. See the [SA/SA rollout record](GERMANY-SA-ROLLOUT-2026-10-16.md).

# Germany Shadowsocks repair — 16 October 2026

Germany uses **91.107.251.85:29999, S outbound / PA return, null encryption and
four independent client source ports**. Both clients' Germany application targets
now use backend loopback (8001 → 127.0.0.1:8880; 9001 → 127.0.0.1:443).
116.202.177.233 is absent from the backend's current assigned IPv4 addresses;
its previous application targets timed out. Both clients pass four authenticated
1 MiB Shadowsocks transfers through their actual production port 8001.
Reality remains intermittently failing on the live carriers and **is excluded
from acceptance at the user's direction**. The exact cause is unresolved.
No backend configuration/binary, Xray/Nginx/WARP/DNS setting, France/Finland route,
worker count or adaptive setting changed. Client PIDs and all carrier IDs remain
unchanged; warn logging and existing observers remain enabled. See the
[Germany investigation, failed gates and accepted repair](GERMANY-PATH-2026-10-16.md).

# Applied France/Finland workaround — 16 October 2026

Both active clients (.109/.142) and France/Finland backends now use **SA/SA,
null encryption, port 29999 and four independent source-port carriers**.
Finland's listener/source, client peers and forward targets use 65.109.211.233;
the obsolete .249.222 secondary-address startup drop-in is removed. Germany's
configuration and carrier conversations are unchanged. All four tunnel processes
retain their PIDs with zero automatic restarts; the pinned final.1 binary is unchanged.

Finland Shadowsocks and France Shadowsocks/Reality pass twelve complete 1 MiB
application transfers across both clients. Finland Reality remains the independent
known failure, as the user explicitly requested the tunnel workaround only.
No Xray/Nginx/WARP/DNS changes were made. Rollback timers are disarmed after
acceptance, temporary probes removed, and production logging/observers retained.
See the [rollout and remaining limits](TWO-COUNTRY-ROLLOUT-2026-10-16.md).

# Finland .233 path investigation — 16 October 2026

65.109.211.233 is reachable from both active clients and has a working isolated
raw-KCP candidate: **SA/SA flags, null encryption, port 29999, four independent
source-port carriers**. Both clients pass all ten larger recheck gates, including
8 MiB upload/download bodies verified by SHA-256. S/PA and S/S controls fail;
AES and changing the port alone do not fix S/PA. Captures show severe selective
real-traffic loss on failed profiles, rather than a complete IP outage.
Finland DNS/WARP and backend Shadowsocks pass, unlike France's earlier failure;
Reality still fails independently on loopback with its Myket target unreachable.
Production still references .249.222, which is no longer assigned on this host.
No production config/service was changed; all test resources were cleaned up.
See the [profile comparisons and qualification limits](FINLAND-233-PATH-2026-10-16.md).

# France path investigation — 16 October 2026

France's current S/PA raw-KCP profile passes verified 8 MiB transfers in both
directions from both clients using four fresh source-port carriers. All 1,176
paired tagged probes pass across seven ports and seven flag combinations.
Existing Reality/Shadowsocks fail even on backend loopback. System DNS through
WARP times out while external DNS responds, and Xray's WARP-bound egress is
impaired. A two-field Xray workaround (physical egress plus a pinned existing
Myket target address) passes 5/5 Reality and 5/5 Shadowsocks isolated transfers.
It is **not applied**: the user was asked to confirm the egress-policy change.
No tunnel configuration/binary or live Xray/WARP/DNS service was changed.
See the [diagnosis and qualification limits](FRANCE-PATH-2026-10-16.md).

# Finland Reality diagnosis — 15 October 2026

The Reality failure reproduces on Finland backend loopback without the tunnel.
Its configured `myket.ir:443` target is unreachable from Finland in bounded
TCP/TLS probes. An isolated Reality instance with only the target changed to
`de.wikipedia.org:443` passes authentication and a verified 1 MiB transfer with
SNI `de.wikipedia.org`. Shadowsocks and France Reality controls pass. No live
Xray/Nginx/tunnel settings or processes were changed. This candidate is not yet
applied or qualified for all client SNIs/fingerprints. See the
[diagnosis and proposed repair](FINLAND-REALITY-2026-10-15.md).

# Latest production review — 14 October 2026

All five final.1 tunnel services remain active/enabled with the expected binary,
unchanged process identities, zero automatic restarts and zero cgroup OOM kills.
Both clients pass the ten expected Reality/Shadowsocks application paths; the
previously accepted Finland Reality exception remains on both clients. Logs and
bounded observers are healthy. No production changes were made.

The preceding day includes significant France opening-failure bursts around
13 October 17:54–18:00 and 19:53–19:57 UTC, plus later carrier recovery. ACK/data
progress continues in the larger bursts, so full-stall recovery alone does not
resolve their cause. Current samples are quiet, but historical stability is not
certified. See the [14 October production review](PRODUCTION-REVIEW-2026-10-14.md)
and [exact receipt](production-review-evidence-2026-10-14.json) for operator
restart attribution limits, preservation outcomes and remaining investigation.

# Current deployment status — 13 October 2026

The five active hosts run **enterprise-2026.10.13-final.1**, runtime source
`37904d6`, SHA-256
`df9b3ccb9e76d1f597f09165624dd5d0fdc66b920dc92bccefc0ecf7f63dc96f`:
clients **94.139.180.109** and **94.139.180.142**, Germany **116.202.177.233** (also its existing
91.107.251.85 listener), France **171.22.132.226**, Finland **65.109.249.222**.
The old .14/.118 clients remain stopped and were not restarted by this rollout.

Configs and systemd units are unchanged: four independent source-port carriers
per country, existing adaptive control, 200 ms learned reordering ceiling,
10s stall / 15s retry / 5s probe, S outbound / PA return, null encryption,
warning logs and profiling off. All existing 900x→backend 443 and 800x→8880
forwards are preserved. Customer connections reconnected during binary restarts.
Xray and Nginx identities/configuration were preserved. Exact running/disk hashes,
healthy enabled services and zero automatic restarts pass; rollback timers are
disarmed and backups retained.

The release fixes invalid ACK timing evidence while preserving arrival-order
sampling, and adds bounded opening-phase warnings and delivery/queue metrics.
Both experimental pacing changes and the 750 ms grace remain excluded. Root
race/vet, owning KCP tests, local impairment/mixed/recovery/reload gates and
20,000 held-and-verified real-host connections with concurrent three-country
traffic pass. Clean median upload/download is 6.41/4.94 Gbit/s locally. This is
finite qualification, not a guarantee of universal maximum performance or
100,000 continuously busy connections on the backend hardware.

**Five authenticated paths pass. Finland Reality fails before and after rollout
and in backend-loopback tests that bypass the tunnel; its Shadowsocks path and
controlled tunnel payload tests pass.** Its service/probe dependency requires
follow-up; no Xray changes were made to hide the failure. The release comparison
on a synthetic asymmetric link with loss/reordering is lower than control and
remains a documented optimization limit.

The newer clean 50/10 Mbit/s, 80 ms RTT, zero-loss/reordering measurements deliver
**40.701 Mbit/s upload against the 50 Mbit/s cap** and **7.992/7.961 Mbit/s
download against the 10 Mbit/s cap**, with verified 100 MB bodies. Both directions
use roughly 80% of their own ceilings. This does not demonstrate an asymmetry-only
fault or establish a universal expected efficiency. Confirmed captures still
contain 2.83 MB of repeated upload KCP payload and 8.71 MB of repeated download
payload; their triggers remain undiagnosed. Average ACK traffic does not exhaust
the reverse caps in these cases. See [latest benchmarks](../BENCHMARKS.md) and
[directional evidence](asymmetric-directions-summary-2026-10-13.json). These are
local measurements of the existing release, with no production change.

See the [final review and tradeoffs](FINAL-PASS-2026-10-13.md),
[exact-artifact gates](final-artifact-qualification-2026-10-13.json),
[real-host scale gate](final-real-scale-2026-10-13.json),
[deployment receipt](final-deployment-evidence-2026-10-13.json) and
[production diagnostic guide](../PRODUCTION-DIAGNOSTICS.md). Finite, bounded
observers retain production logs through 19 October; completed stability over
that future window is not claimed.

The [additional-client deployment](CLIENT142-DEPLOYMENT-2026-10-13.md) installs
this same pinned executable on .142, with all six forwards, four adaptive
source-port carriers per country, GOMAXPROCS=4 and a 4096 MiB memory budget.
Existing hosts were not reconfigured or restarted. Germany and France Reality
and Shadowsocks plus Finland Shadowsocks pass authenticated payload checks;
the user accepted the existing Finland Reality failure as an expected exception.
The new client's bounded observer retains logs through 20 October. Its exact
configuration and unit are in [deployed snapshots](../deployed/README.md).

The [independent exploration review](EXPLORATION-REVIEW-2026-10-13.md) retains
upload measurement support and corrected records. The experimental adaptive
window and retry-timer changes are excluded after matched impaired-link gates
failed; no runtime or dependency bytes change and no production deployment is
performed by that review. Sustained multiplexed synthetic impairment remains a
qualification limit, alongside the earlier documented performance limits.

# Earlier deployment status — 12 October 2026

All five hosts now run **enterprise-2026.10.12-opening.10** under enabled
`super-paqet.service`, runtime source `2d0e8d1`, SHA-256
`22b2f1ab66b625403048cc52743fb811ece853b2c84c771932c4e66de9091f7c`.
The existing configuration and tunnel unit bytes are preserved: adaptation on,
four independent source-port carriers per country, 10s stall / 15s retry / 5s
probe, S outbound / PA return, null encryption, warning logs and profiling off.
Existing 900x→2096 and 800x→8880 forwards remain. Both clients were observed
with all four distinct active source ports for every country.

All six Reality routes passed two authenticated 1 MiB downloads after promotion.
Running/disk hashes, healthy active/enabled services, unchanged Xray identities
and zero automatic restarts were verified. Rollback timers are disarmed and
previous binary/config archives remain. See the
[12 October rollout](OPENING-DEPLOYMENT-2026-10-12.md) and
[exact deployment/monitoring receipt](opening-deployment-evidence-2026-10-12.json).

The updated observer is enabled on all five hosts, collecting ten-second
metrics and warning journals until **19 October 2026, 08:01:28 UTC**, beneath
`/var/log/super-paqet-watch/opening10-20261012T080128Z/`. Actual journal records
and samples were verified. Files rotate within bounded storage; full-window
summary peaks/counter deltas persist. Earlier observation archives remain.
No completed seven-day stability result is claimed.

This is a user-authorized promotion of the measured checkpoint, with the
recorded lossy-link tail uncertainty and laptop swap/capacity limits retained.
Both rejected pacing experiments remain excluded. Consolidated source is on
`master` in `/home/shayan/Codes/super-paqet`; historical branches/worktrees are
preserved in private archives described by the
[consolidation record](CONSOLIDATION-2026-10-12.md).

# Pre-promotion qualification and deployment history

Latest source candidate: `2d0e8d1`, executable SHA-256
`22b2f1ab66b625403048cc52743fb811ece853b2c84c771932c4e66de9091f7c`.
The [exact-artifact qualification](raw-batch-qualification-2026-10-12.json) passes
two clean/pressure pairs, repeated/reverse recovery, two-worker live reload and
a 120-second 100,000-connection hold, all with zero errors and clean owned teardown.
Median upload/download is **5.768/4.201 Gbit/s**; pooled bulk is **347.18 Mbit/s**,
small-request mean/p99 **113.17/183.5 ms**, within control limits. The eight-byte
raw batch allocation saving does not establish that it caused these finite rate
differences. The controller retains the preceding per-carrier policy; both pacing
experiments are rejected and absent. Warning-level metrics expose carrier losses.

50% reordering finishes without errors and within rate/small-latency allowances.
The short 2 Mbit/s, 5%-loss HTTP comparison has adverse p99 **579 versus 401 ms**.
A longer three-way control does not reproduce that difference: production and
candidate both measure **565 ms**, preceding candidate **554 ms**, with zero
errors. Preserve both, without pooling unequal-duration quantiles or claiming
universal latency equivalence. This is a **local candidate, not a production
rollout or unconditional release qualification**.

The [latest production refresh](production-followup-2026-10-12-late.json) through
23:50 UTC on 11 October verifies unchanged tunnel/config/Xray identities, healthy
services and zero automatic restarts. Selected journals have no new warnings or
failure-counter increments since 21:42 UTC. Client .118 adds 66 opening retries;
Finland adds 948 transmit-drop attempts and reaches 5,061 sampled active forwards.
These are retained signals, not an incident-free guarantee. Production is unchanged.

Preceding local feedback checkpoint: source `3d4387f`, executable SHA-256
`cd693a374a9f4ae3425a43138655920184d15b632b5fe0f9f20e48c99ffd3466`.
The [per-carrier output-pressure qualification](output-pressure-carrier-qualification-2026-10-12.json)
records two pooled-pressure pairs against the exact production executable:
combined bulk median **213.24 → 347.07 Mbit/s**, small-request mean
**1923.91 → 118.65 ms**, and p99 **3671 → 204.5 ms**, with zero errors.
Two clean pairs against the preceding local controller retain median upload
**5.54 → 5.66 Gbit/s** and download **4.21 → 4.23 Gbit/s**.
Asymmetric/reordered and symmetric-loss comparisons, repeated/reverse carrier
recovery, and two-worker live reload pass for the candidate. Its asymmetric
control has body timeouts, retained in the receipt; conditional body-latency
quantiles are consequently not an uncensored latency comparison.
Root race/vet, targeted library races and the full native library suite pass.
Direct production WAN comparisons pass on both shapes. The exact artifact also
opens and verifies 100,000 connections after a 120-second hold, with zero errors;
client/server peak RSS is about 1.65 GiB each, with swap in this laptop experiment.
240 ms RTT connection churn has unchanged mean/p99; two constrained-ACK pairs
retain 98.24% of production median upload. A bandwidth-change pair improves rate
and mean but raises bulk p99 from **2.319 to 3.263 seconds**. A reverse-order repeat
completes without errors but leaves two-pair bulk p99 at **3.127 versus 2.531
seconds** (+23.55%); this adverse result blocks a nonregression claim.
This candidate is **local and not deployed or release-qualified**.

The [queue-relief pacing ramp](pacing-recovery-models-2026-10-12.json) passes
deterministic temporal models and full root race/vet, but its
[three-way performance comparison](pacing-recovery-performance-2026-10-12.json)
fails: median throughput is 29.12 versus the prior candidate's 35.15 Mbit/s,
and mean/p99 worsen. The ramp and its runtime-only regression fixture have been
removed; the attempted source, failed gates and model receipts remain preserved.

The narrower [queue-probe pause](queue-probe-models-2026-10-12.json) also passes
models/race/vet but its [performance gate](queue-probe-performance-2026-10-12.json)
fails body p99 against the preceding candidate (+17.20%). It is removed too.
The current controller again matches the per-carrier feedback checkpoint above.

A [raw batch allocation follow-up](raw-batch-allocation-2026-10-12.json) reduces
single-packet allocation traffic from 80 to 72 bytes per call, with unchanged
reported allocation count and effectively unchanged follow-up syscall timing.
Real owned-socket payload/permanent-error checks, root race/vet and compiler
diagnostics pass; its exact-executable results and remaining interpretation limits
are recorded above.
No production binary, configuration, observer or Xray service changes were made.

The warning-level visibility follow-up exports each carrier's existing soft-loss
counter on `/metrics` and includes it in finite observer incident detection.
The [observer/race/vet checks](output-loss-observer-checks-2026-10-12.json) pass;
legacy absence, migrated labels, counter resets and process replacement are
covered. No packet-path counter/state or adaptive algorithm changes are added.

The [latest read-only production refresh](production-followup-2026-10-12.json)
through approximately 21:42 UTC on 11 October finds healthy services, unchanged
tunnel/config/Xray identities, zero automatic restarts, no selected journal
warnings or opening-error/retry counter increases since 20:30 UTC. Finland's
worker-0 transmit-drop count rises by 2,714; shared-worker totals cannot identify
the affected carrier. The candidate uses precisely attributed batch losses
rather than propagating that worker's pressure to other clients.

All five hosts run **enterprise-2026.10.09-latency.1** under enabled
`super-paqet.service`. Runtime source `276c43a70873670a7e1665283620aba38594b1ab`,
SHA-256 `256cfc65daaa6596ff2b31e2863296a3182975faa71b1a746295cc6172231958`.
The release includes the selectively reviewed integration and direct-read latency
fix. The binary and tunnel unit/drop-ins retain the accepted deployment. On 11 October,
client configs added TCP ports 8001/8002/8003 to backend 8880 by live reload;
[six HTTP route checks](forward-8880-deployment-2026-10-11.json) pass with unchanged
process PIDs. Existing port-900x definitions remain. Transport configuration: four
independent automatic source slots per country, negotiated connection preservation,
**10s stall / 15s retry / 5s probe**, two backend capture workers, S outbound / PA
return, quoted null encryption, adaptation enabled, warning logs and profiling off.
Logical carriers activate lazily inside the four-slot pool.

All six routes passed two authenticated 1 MiB Reality downloads after rollout.
Actual-host config validation, exact running/disk hashes, unchanged backend Xray
process identities, active/enabled services and zero automatic restarts were
verified. Temporary rollback timers were disarmed and owned staged/probe files
removed; complete rollback archives remain. See the
[9 October rollout](LATENCY-DEPLOYMENT-2026-10-09.md),
[receipts](latency-deployment-evidence-2026-10-09.json) and
[accepted configuration snapshots](../deployed/README.md).
This finite check does not establish sustained full-capacity customer traffic or
one-day stability.

The original 24-hour observers completed at **2026-10-09 22:05:41 UTC**,
retaining about 8,560 samples per host beneath
`/var/log/super-paqet-watch/latency1-20261008T220541Z/`. The 10 October refresh
verifies the same running hashes/PIDs, active services, healthy endpoints and zero
automatic restarts. It includes additional opening errors and a Finland migration;
it is not an incident-free stability result.

All five observers were renewed through **2026-10-11 15:52:54 UTC** with separate
archives beneath `/var/log/super-paqet-watch/latency1-review-20261010T155254Z/`.
Successful metrics samples, active journal followers and unchanged tunnel/config/
binary/Xray identities were verified. Client .14 had no warnings in the selected
journal interval, a valid empty record rather than an observer failure.

That window has now completed. The [11 October review](PRODUCTION-REVIEW-2026-10-11.md)
finds substantial failed-opening bursts, France multi-carrier keepalive incidents,
and separate destination-port refusals. Tunnel PIDs/configuration/binary hashes
remain unchanged with zero automatic restarts. Xray identities changed outside
this investigation. New finite observers on all five hosts run through
**2026-10-12 16:38:30 UTC**, retaining separate archives and verified fresh samples.

The [opening investigation](OPENING-FIX-2026-10-09.md) remains a local candidate
on `fix/production-backpressure-20261009`. Its safe same-identity retry passes
race, delayed-backpressure and ownership tests; fixed one-carrier peers retain the
original handshake. Earlier candidate hold/migration/reload controls pass, and
new clean bulk/legacy-client compatibility controls pass. Two ordinary pooled
pressure pairs fail throughput/latency limits; a longer warmed reordering run also
reports eight response-body timeouts. These failed gates remain in the record.
At that earlier checkpoint, candidate source `a348c5c`, SHA-256
`076cbd29ca7c6eec46bf1e1c6001d3194eea9a5f875ee45b18c22bbd10f506a3`, is
**unqualified for production rollout**. Queue experiments were rejected and are
absent from this runtime. No candidate binary/configuration has been promoted to
the five hosts; adaptive established delivery is now a separate investigation.

Source `8e7140e` adds untimestamped RTT-variation handling and controller sample
epoch diagnostics. Its rebuilt local executable SHA-256 is
`70239e4684f9d276d0a653bfd11517e13c07b55ca42f930ebcdd1b883ae1d8c0`.
Race/vet/model regressions pass. Six warmed reordering comparisons finish without
workload errors; independent rate-cap, bottleneck and mixed-load qualification
remains incomplete. The earlier failed gates remain explicit; this executable
is also **not accepted for deployment**.

The independently capped WAN comparison remains diagnostic. Its first
asymmetric pair reports response-body timeouts in both versions; the second
candidate repetition also reports timeouts. These failures do not clear the
earlier gates. On 11 October at 17:06 UTC the operator reported concurrent
laptop use, with unspecified start time and workload. Local performance
comparisons from this session require controlled repeats before acceptance;
preserved failures still require investigation. Production is unchanged.

The twenty-run strict WAN matrix is complete, with four workload failures and
clean owned teardown in all twenty attempts. Quiet-window debug runs expose
thousands of possible spurious retries on a busy carrier. A local follow-up
adds those existing counters to debug samples, prevents timer-only ACKs from
inventing gap-delay evidence, and experiments with a finite 200 ms adaptive
reordering ceiling. Root race/vet, the full native KCP suite, and library race coverage excluding only
the two large echo workloads pass. Two matched asymmetric download pairs improve
median throughput by 18.44%; a loss-only pair shows similar delivery without
errors. The pooled-pressure gate still fails throughput/latency limits. A further
local low-RTT congestion-pacing candidate passes corrected model/race/vet checks,
but fails its standalone pooled latency comparison. The subsequent per-carrier
output-feedback candidate and its current coverage are summarized above.
The first full library race attempt hit its ten-minute deadline and remains a
failed receipt. Test fixtures now explicitly release their accepted carriers.
No new candidate has been deployed; see the
[continued investigation](OPENING-FIX-2026-10-09.md).

The [9 October production log review](PRODUCTION-REVIEW-2026-10-09.md) covers about
17.6 hours. Original PIDs, executable/config hashes and Xray identities remain;
there are no automatic restarts, sampled OOM/task-limit events or capture drops.
The record is not incident-free: France had three preserving carrier recoveries
and three rejected probes across the clients; .118 accumulated 3,387 opening
retries and ten errors in Finland warning bursts. A full mux receive buffer
coincided with those errors. Finland had 45,876 driver transmit queue drops.
All live suspect/recovery-pending/opening-blocked gauges were zero. No production
change or new end-to-end probe was made; slow-consumer opening behavior and queue
pressure remain concrete follow-up work.

## Earlier investigation and local qualification

The [8 October production review](PRODUCTION-REVIEW-2026-10-08.md) covers the
first three hours of the earlier window: all twelve authenticated transfer checks passed,
with no process restarts or OOM events. France suffered a roughly minute-long
carrier incident; four migrations retained sessions and two used replacement
after the originals disappeared. Production settings remained unchanged at that checkpoint. That report did not
complete the full day and was not an incident-free stability pass.

## Reviewed integration candidate

The [selective integration review](INTEGRATION-REVIEW-2026-10-08.md) qualifies
packet checksum/dispatch/output batching, pooled small UDP records, fewer TCP
relay syscalls and bounded credit metadata. The cached backpressure hint uses
one existing pressure word. It preserves payload snapshots and excludes exp1
read batching after completing and rejecting that experiment. Native local
candidate source `c1aee36`, SHA-256
`2962659362143ade1aec169f06991000b2f49e06f791d5adeb2a70db50831ee2`.
This was local source qualification; its selected changes are now included in
the latency.1 deployment above.
See [all integration receipts](integration-qualification-2026-10-08.json),
including adverse results, fixture corrections and finite acceptance limits.

The [two-worker coverage audit](MULTIWORKER-2026-10-08.md) confirms actual traffic
on both workers in 36 earlier comparisons and adds eight mixed-load comparisons,
native live reload and race-instrumented live reload. Correctness and cleanup
pass, but paced mixed HTTP p99 rises **6 → 10 ms** across the new two-pair medians;
the first paced pair has matched role clocks and misses the latency allowance.
The [direct-read follow-up](LATENCY-2026-10-08.md) clears this local latency gate:
two-pair integration comparisons measure mean **1020 → 940 µs** and p99
**7.5 → 6 ms**; independent receive.4 comparisons pass the original allowance.
Runtime source `8f1ca0f`, native SHA-256
`8b538459fa7252afbd38a32161bf69dd2f7270ffc537ea519b0718c244f1209e`.
Two-worker uncapped bulk medians stay within 0.3%, while churn, representative
WAN, 10,000 held flows and native/race live reload pass correctness. The short
adverse reordering result remains visible beside its longer favorable repeat.
See [all 40 follow-up workloads](latency-qualification-2026-10-08.json).
This local qualification preceded the accepted latency.1 fleet deployment above.

## Recovery-grace candidate

The newer [receive-processing investigation](RECEIVE-PATH-2026-10-08.md) retains
that candidate's bounded recovery grace and adds a locally tested receive-only
optimization. Both experimental admission policies were reverted. Three
CPU-controlled pairs measured 3.887 to 4.648 Gbit/s median upload and 3.315 to
3.381 Gbit/s download. WAN comparisons were still in progress at that checkpoint.
Selected receive/recovery changes were subsequently reviewed and integrated;
see the integration and latency rollout above.

At that checkpoint the candidate was locally qualified and **not deployed**.
It adds first-cause
warning diagnostics and optional, bounded mux recovery grace after migration
negotiation. Default zero retains ordinary keepalive expiry. Production configs
and executables remain unchanged. See the
[qualification and regression controls](RECOVERY-GRACE-2026-10-08.md) and
[receipts](recovery-grace-qualification-2026-10-08.json).

A read-only production check at **2026-10-08 00:55 UTC** found all five original
processes active, zero restarts and identical running binary hashes. France had
another nonpreserving recovery at 23:11 UTC after two failed probes. At 00:20 UTC,
seven France probes were later discarded without source replacement; the live
pending/suspect metrics were zero at the check. Warning-only logs do not expose
the exact discard cause. This is not an incident-free stability result.

The [10:22–10:29 UTC production follow-up](PRODUCTION-FOLLOWUP-2026-10-08.md)
extends archive coverage to about fifteen hours. All original process identities
and config/binary hashes remain unchanged; all twelve authenticated downloads
passed. No later path recovery or error growth occurred, but a full client-side
Finland mux receiver caused 576 opening retries. A narrowly scoped admission
hint for that backpressure is now under local qualification. Production is
unchanged; the one-day observer still ends at 19:14 UTC.

## Qualification and deployment before migration.4

The earlier migration candidate `enterprise-2026.10.07-migration.3` is locally
qualified and **not deployed**. It adds opt-in preservation of established
KCP/mux/TCP state during a verified source-port move and bounded early-stall
diagnostics. Both clients and backends need the new runtime for preservation.
Its [report](MIGRATION-2026-10-07.md) and
[receipts](migration-qualification-2026-10-07.json) retain 12 fault scenarios,
17 primary workloads, four profiling repeats and five config validations.
Clean median receiver bulk was 5.812/4.284 Gbit/s upload/download versus
carrier.4 at 5.992/4.332. The first mixed-load pair was slower; repeated profiling
runs varied substantially in both versions. These are finite local tests, not a
production filtering or busy-customer capacity guarantee.

The previous independent-source release `enterprise-2026.10.07-carrier.4` is
locally qualified and **not deployed**. It uses four distinct client source ports, carrier-scoped
verified recovery and 15-second stall/retry defaults. The exact executable,
behavior, performance ranges, failure tests and limits are in the
[candidate report](CARRIER-RECOVERY-2026-10-07.md) and
[receipts](carrier-recovery-qualification-2026-10-07.json).
Proposed five-host configurations are in
[proposed-source-ports/](proposed-source-ports/README.md); the historical versions
and configurations below preceded the accepted migration.4 rollout.

Before migration.4, both clients ran recovery.1 and the three backends retained ownership.2.
Verified source-tuple recovery is enabled on every outgoing client peer. The
server wire protocol is unchanged, so backend and Xray restarts were unnecessary. All six routes retain four
shared-source KCP carriers (`sessions: 4`, `max_sessions: 4`), adaptation enabled,
client S / backend PA flags, quoted null encryption, AF_PACKET with one receive
worker and MTU1350. France is 171.22.132.226.

## Pre-migration.4 release and topology

Client version `enterprise-2026.10.07-recovery.1`, runtime source
`efa095aacb2417246c4ae9aa568f03c119d19cf1`, SHA-256:

`5718f1c4e87f3e91bb9ca2399d3debdf5c7e4b3f8773e40cc8ebc2b94f757465`

Backend version `enterprise-2026.10.07-ownership.2`, linked runtime source
`fe0151e57d7962783007a7c885962e2f1083641f`, SHA-256:

`37743f5acfd9ec8f83c40e4d5a951a3062bf8197f4c9278ca2e7f3fc3dd6c585`

The client executable is retained at
`build/incident-20261006/super-paqet-recovery`; the backend executable is
`build/incident-20261006/super-paqet-ownership`. Subsequent documentation and
observer commits do not change this executable. The raw Ethernet/IP/TCP packet
shape and sequence/ACK behavior remain preserved.

| Client port, on both .14 and .118 | Peer | Raw endpoint | Application target |
|---|---|---|---|
| 9001 | germany | 91.107.251.85:29999 | 116.202.177.233:2096 |
| 9002 | finland | 65.109.249.222:29999 | 65.109.249.222:2096 |
| 9003 | france | 171.22.132.226:29999 | 171.22.132.226:2096 |

Clients are 89.45.68.14 and 89.45.68.118. Germany retains its second local
116.202.177.233 listener. Client .14 uses source ports 29998/29996/29997.
Client .118 uses 29998/29994/29995 after the 7 October source-tuple recovery;
see [incident evidence](SOURCE-TUPLE-INCIDENT-2026-10-07.md).
The working raw tunnel port is 29999, superseding the initial 2052 request.
Germany administration uses SSH through France, with Finland as a fallback.

All available processors are usable: two vCPUs/~4 GiB per backend, four
vCPUs/~8 GiB per client. No CPU quota or affinity restriction is installed.
LimitNOFILE is 524288 and TasksMax 65536; soft Go memory limits are 1536/4096 MiB
by role. Admission ceilings are safeguards, not measured capacity guarantees.
Services are enabled systemd units with failure restart, live config reload,
validation and owned firewall cleanup. [Recorded configurations](../deployed/README.md)
have warn logging and profiling off. One-day diagnostics temporarily enable
sampled debug logs and loopback profiling; their guarded timer returns to those
baseline settings while preserving the revised adaptive profile.

## Fixes and rollout

Continued observation caught a France opening failure burst without a process
restart: 645 client .118 opening errors and 74 server control errors at
22:18–22:20 UTC on 6 October. The captured client stack showed 204 SYN-submission
waiters and 39 failed-opening close waiters. Independently, deterministic tests
reproduced caller scratch-buffer reuse after a timed-out mux write and expired
queued frames still reaching the carrier.

The release owns queued payload bytes until caller and sender release them,
skips expired queued frames and refunds only unsent credit. SYN submission now
shares the opening's reserved receipt deadline; failed new streams locally abort
without another 30-second control-close wait. A busy carrier and its established
forwards survive a failed new opening. Successful PTCPF setup retains normal
close semantics, bounded by the unpublished carrier's setup context. Previously
verified controller/mux/GC/raw-queue fixes remain included. These are confirmed
code defects and fixes, not proof of the original transport stall's cause.

Client .14 was canaried with three authenticated checks before the remaining
hosts were rolled with backups and conditional rollback timers. All nine
post-rollout authenticated 1 MiB checks passed across both client IPs and the
public domain. All main Xray PIDs stayed unchanged. Binary replacement restarted
tunnels and ended established streams on the replaced host; existing clients
also recorded temporary opening failures during server replacement. Client .14's
261 errors belong to that rollout interval and remain visible, rather than being
cleared. Post-rollout counter growth remains monitored.

## Qualification of the ownership transport base

All checks below explicitly bound the outgoing pool at four and use null
encryption, MTU1350, production 4 MiB/2 MiB mux buffers and the deployed manual
adaptive reliability parameters. Namespace tests use the default PA/PA outer
flags; public acceptance verifies the deployed S/PA paths. Local cleanup and
unrelated-rule preservation passed.

| Workload | Result | Scope |
|---|---|---|
| Clean uncapped bulk, 16 streams | Receiver 4.479 Gbit/s upload / 4.836 Gbit/s download | Separate five-second local runs; baseline liveness binary 4.486/4.901 on identical fixed-four parameters. |
| 256-worker churn, RTT 80 → 180 → 80 ms, 100 Mbit/s | 55,512 successful requests, zero workload/client/server errors; 121 carrier retries | 60 seconds; mean 276 ms, p99 histogram upper bound 460 ms. Baseline also passed, so this does not establish a normal-link speed improvement. |
| 2,000 held forwards with asymmetric mixed traffic | All reverified, zero workload/client/server errors; 42.90 Mbit/s bulk | 10/100 Mbit/s, 160 ms RTT, 0.5% loss, jitter, 1% reorder. |
| 10,000 held forwards with HTTP and bulk | All reverified, zero workload/client/server errors; 3.888 Gbit/s bulk | 30-second hold, shared clean laptop link; peak tunnel RSS about 274/304 MiB, no fixture swap. |
| 100,000 held forwards | 5.64 s ramp, 30 s hold, all reverified, zero workload/client/server errors | Mostly idle retention; laptop swapping occurred. |
| TCP/UDP functional integrity | Multi-target 16 MiB checks, seven UDP sizes through 65,507 bytes, TCP half-close and ping passed | Disposable local links, plus HTTP/bulk workload. |

Root full race/vet, full mux race (490.171 seconds)/vet and repeated deterministic
ownership/cancellation/credit regressions passed. [Exact receipts](ownership-qualification-2026-10-07.json)
retain hashes, parameters, resources, internal retries, workload deadline
cancellations, cleanup and deployment verification. Single samples on a shared
laptop are not statistical guarantees or backend WAN capacity measurements.
The 100k test peaked near 1.71/1.77 GiB client/server RSS; separate sampled swap
peaks were about 216/591 MiB. Generators, kernel sockets and other applications
are additional. It does not prove 100k simultaneously busy Xray customers.

Earlier liveness fixtures started with four carriers but omitted `max_sessions`
and permitted growth; churn reached fourteen client carriers. Their real results
remain in [historical liveness receipts](liveness-qualification-2026-10-07.json),
with the corrected scope. They do not qualify a fixed-four pool. The benchmark
now defaults the maximum to the explicit initial count.

## Historical observation before migration.4

Before migration.4, independent ten-second collectors were scheduled until approximately
**2026-10-07 20:18 UTC**. They have been superseded by the fresh window above;
their evidence remains available. Durable summaries retain peaks and within-PID counter deltas across
raw-log rotation and observer restarts; twelve profile slots preserve late-day
capture coverage. Incidents additionally capture bounded qdisc, socket, netstat
and softnet metadata. Observer updates preserve the original end time and do not
restart the tunnel. `completed` marks normal observer completion. Collection
does not itself alert an operator or repair a failure. Temporary diagnostics
previously had a guarded warning-log restore timer; that obsolete timer is now
disarmed, and migration.4 already uses warning logs with profiling off.

The full-day observation is **unfinished**. Paired captures and same-binary
fresh-source tests confirmed selective tuple loss during the .118 France episode.
The dropping device/trigger and causes of other historical episodes remain
unproven. [Verified recovery evidence](SOURCE-TUPLE-INCIDENT-2026-10-07.md) records
the scoped repair and tests. Finland transmit queue drops were observed on the earlier
release and remain monitored; no host qdisc policy was changed. Ordered KCP
carrier head-of-line blocking and the ordinary established-stream 30-second
control-close timeout remain. Preserve incident spools and recovery sets.

See the [incident report](PRODUCTION-INCIDENT-2026-10-06.md),
[deployment guide](../DEPLOYMENT.md), [live reload](../LIVE-RELOAD.md) and
[operations runbook](../OPERATIONS.md). Earlier measurements qualify their named
executables and workloads, not every production load or future failure mode.


## Client source-tuple recovery qualification

The recovery.1 executable passed persistent source-tuple loss, whole-peer outage
and one-conversation loss with four carriers. Independent-peer identities and
requests survived; failed probes preserved the old pool. A selective tuple fault
recovered about 38 seconds after injection. Root race/vet and reload/progress/
cancellation regressions passed. With recovery enabled, clean null bulk measured
4.534/4.831 Gbit/s and changing-delay churn completed 10,535 requests with zero
workload errors. [Exact receipts](path-recovery-qualification-2026-10-07.json)
include successful and insufficient/failed external-origin comparisons.
