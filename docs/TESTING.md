# Test organization and coordination

Runtime and tests remain in their existing modules. Cleanup removes generated
test output and repeated compiled executables, not meaningful regression tests.
The root and two vendored transports are separate Go modules; a root `./...`
does not include their complete suites. No fresh throughput qualification is
implied by a documentation/artifact cleanup.

## Before every workload

Read [AGENTS.md](../AGENTS.md), inspect processes for tests/load generators,
and reserve the machine. No worktree may run overlapping performance tests.
The wrapper also detects known unlocked workloads and leftover namespaces.

```sh
ps -eo pid,comm,args | rg 'go test|iperf3|spq-bench|netns_bench|stress|recovery'
python3 scripts/with_test_lock.py -- go test -race ./...
```

Exit 75 means busy; wait or do non-test work. Never terminate another owner's
processes or delete their namespaces. For matrices, acquire one outer lock for
authentication, every child and cleanup; do not nest wrappers inside it. Put
`flock`/the wrapper outside sudo and enter passwords only at the actual prompt.
Heavy builds/profiling also need coordination with performance measurement.

## Native suites

| Location | Coverage |
|---|---|
| `cmd/` | CLI validation/version/firewall, benchmark accounting and histogram behavior. |
| `internal/conf/` | Strict config parsing, defaults, validation and discovery boundaries. |
| `internal/engine/` | Reload/lifecycle, opening ownership/retry/commit, relay and half-close, recovery and capability negotiation, observers and firewall ownership. |
| `internal/socket/` | Encoders/decoders, packet driver, batching, filters, checksums and fuzzing entry points. |
| `third_party/smux/` | Multiplexed ownership, flow control, cancellation/reset cleanup, credit handling, concurrency and large transfers. |
| `third_party/kcp-go/` | ARQ, RTT eligibility, reorder/pacing, virtual links, session migration, conversation routing, batching and output pressure. |
| `scripts/test_*.py` | ACK/wire accounting, namespace CLI checks, bounded observer behavior and shared-lock coordination. |

From a checkout with libpcap build dependencies installed:

```sh
python3 scripts/with_test_lock.py -- make vet test
python3 scripts/with_test_lock.py -- python3 -m unittest discover -s scripts -p 'test_*.py'
```

The full smux race suite includes multi-GiB transfers and takes minutes. KCP's
full suite has its own timeout in the Makefile. CI runs module checks and a Linux
namespace integration on its dedicated runner. Avoid broad repeated suites for
documentation-only changes; use checks appropriate to the change.

## Namespace and performance tools

Keep `build/iperf-local/` for iperf fixtures, and install Linux iproute2, iptables,
libpcap and the workload binary. `make build bench-build` creates disposable
current-checkout executables; these are not the pinned deployed release.

| Tool | Purpose |
|---|---|
| `scripts/netns_bench.py` | Clean, capped, loss/delay/reorder, mixed, held and integrity fixtures; explicit binaries/settings/affinity. |
| `scripts/stress_links.py` / `qualify_wan.py` | Serialized multi-profile matrices and schedules. |
| `scripts/path_recovery_bench.py` | Directional/whole-source failure, sequenced held streams, exact SA/SA or legacy S/PA wire checks, cleanup. |
| `scripts/live_reload_netns_test.py` | Live route/peer/config changes with unaffected-stream continuity. |
| `scripts/systemd_netns_test.py` | Isolated startup/shutdown/restart/firewall ownership. |
| `scripts/measure_ack_budget.py` | Verified upload/download payload and direction-specific ACK/repeat accounting. |
| `scripts/compare_receive_paths.py` | Explicit matched receive implementation comparisons. |
| `scripts/export_qualification.py`, `qualification_tail.py`, `summarize_bench.py` | Receipt export, sequential qualification completion and summaries. |

Example, after checking processes:

```sh
python3 scripts/with_test_lock.py -- sudo env LD_LIBRARY_PATH="$PWD/build/deploy-libs" \
  python3 scripts/netns_bench.py --enterprise --binary build/releases/stalls.1 \
  --benchmark-helper build/releases/spq-bench-static --block null \
  --sessions 4 --max-sessions 4 --conversation-listener --packet-workers 2 \
  --client-flag SA --server-flag SA --duration 8 --workers 16 \
  --output "build/experiments/clean-$(date -u +%Y%m%dT%H%M%SZ)"
```

This example is a tool invocation, not a reproduction of all production manual
KCP fields or a production-acceptance claim. Use the full receipt arguments for
an exact comparison. Supply a unique output directory; preserve failed gates and
interrupted attempts before retrying. Record conditioning, clock/thermal state
and balanced ordering for laptop throughput tests. Do not compare a cold turbo
sample with a warm/throttled sample as if only the executable differed.

## Measuring added TCP round-trip delay

Pass `--rtt-pairs 4` to the enterprise IPv4 namespace benchmark alongside
HTTP, bulk or held connections. The probe needs at least five seconds and
uses its own warmup. Each pair holds one direct and one forwarded TCP socket
to the same benchmark service. The first exchange opens and warms each pair.
During a hold, sampling starts after the generator reports establishment.

The helper sends matching small HTTP requests in alternating order, checks
the complete response bodies and subtracts direct elapsed time from forwarded
elapsed time for each pair. It pauses 10 ms between exchanges. The per-mode
`rtt-*.log` and `results.json` record microsecond quantiles and the number of
pairs above 20 ms. A timeout, unexpected EOF or malformed response fails the
probe. Check `over_20ms` separately from process success.

For a mixed hold, `--mixed-bulk-gap-ms` spaces out each of the eight bulk
workers' 1 MiB downloads. A zero gap saturates the fixture. The eight small
request workers continue at full speed. Read the observed rate from the
bulk result. A request gap does not enforce an exact bit rate.

Both sockets share the emulated bottleneck. A delayed direct reply can yield
a negative difference. Compare both absolute distributions and the paired
differences. This closed-loop test samples established application traffic.
It excludes connection establishment, external proxy processing and device
latency. A stalled pair also issues fewer samples, so check the per-connection
counts and maxima before interpreting a percentile.

## Recovered historical fixtures

Old absolute paths in receipts describe original placement. They may have been
removed by cleanup. [Artifact recovery](ARTIFACTS.md) maps those paths to private
retained objects. Restored scripts/configs are historical source, not safe current
deployment instructions. Packet-prefix derivatives do not certify full payload
integrity or allow complete checksum/ACK accounting to be rerun.

## Verifying large held populations

Use `--connection-limit` to set the admission ceiling on both fixture endpoints.
Reserve space above the held population for simultaneous load, probes and control
streams. A 200,000 hold with the default 200,000 admission limit leaves no room
for the mixed workload. The December capacity run used 210,000 for this fixture.
This option does not change application defaults.

The hold runner verifies every requested connection before and after the hold.
Inspect the establishment, verification and closure reports in `results.json`.
Enterprise hold runs also retain immediate endpoint counters in
`{client,server}-hold-metrics.txt`. After the load generator exits, the harness
allows 30 seconds for both endpoints to reach zero active connections and at
most two pending segments per carrier. Inspect `hold_drain_seconds` and
`{client,server}-hold-drained-metrics.txt` together with the process logs.
A drain timeout fails the run. Compare abort and error counters before and
after shutdown even when the generator verifies all sockets.

The load generator, target, kernel socket state and tunnel processes
consume additional memory. A swap-heavy fixture can demonstrate successful
verification while missing a latency target. Retain memory and swap peaks,
process limits, CPU placement and pressure data with the results.

### Exercising held sockets during mixed load

Add `--hold-sweep` to an enterprise `--mixed --hold N` run of at least 20 seconds
using a current helper. Each ramp worker becomes a probe worker during the hold.
Probe assignments start 10% into the hold and span 75% of its duration. A
distinct 16-character identifier must come back on the same socket before
the last two seconds. No worker reconnects a failed socket. The harness
requires one `sweep_verified` count equal to N and independently checks the
normal final verification. A pass demonstrates one additional round trip per
socket distributed across the load interval. It cannot exclude shorter stalls
between probes or establish continuous traffic capacity on every stream.

For the 200,000-connection experiment the relevant arguments were
`--hold 200000 --connection-limit 210000 --workers 64 --duration 180 --mixed --hold-sweep --rtt-pairs 3 --ramp-timeout 360`.
Allow enough time for the ramp, complete hold and final verification. Record
swap activity and the actual tunnel and helper hashes when comparing runs.

## VPS bulk with independent customer carriers

The dual-port fixture runs one Linux server process with two raw TCP listeners.
The VPS port uses the regular multi-carrier iperf workload. The customer port
uses AES-128-GCM and distinct source ports, one KCP conversation per
generated client. A separate client namespace and a bridge isolate generator
capture from VPS traffic while both ports receive on the same server interface.

With the candidate and benchmark helper built, use a fresh output directory
for each case. Apply the same durations, CPU placement, flags, and bridge
topology to each comparison.

```sh
python3 scripts/with_test_lock.py -- sudo python3 scripts/netns_bench.py \
  --bridge --dual-port --direct-carriers 1024 --direct-flows-per-carrier 2 \
  --direct-sweep --direct-write-queue 32 --sessions 4 --packet-workers 2 \
  --iperf --iperf-directions upload download --workers 16 --duration 8 \
  --warmup 2 --output build/bench-two-port-1024
```

Compare a VPS-only run, an idle second listener, and matching customer counts
with the default or smaller send queue. The fixture verifies all requested
customer flows at establishment and after the VPS workloads. `--direct-sweep`
also checks each flow during the hold. Compare directional received goodput,
server RSS/CPU, and cleanup. Add `--direct-pause-idle-updates` in a separate
run to measure the customer port's idle timer behavior. Qualify sustained
active-device capacity with a longer, heavier mixed workload.
