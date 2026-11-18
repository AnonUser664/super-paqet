# Performance and coverage audit

Local candidate `6239350` compared with `840812e` on Linux amd64. The
baseline and candidate were built with Go 1.27.4. The changes are in stream
storage, queue indexing, config polling, instrumentation and test tooling.
These results do not describe a deployment.

## What changed

- smux originally allocated two slices before a stream received its first
  byte. Its receive queue now allocates storage on the first frame and carries
  one allocator handle per queued frame. A single offset tracks the consumed
  prefix of the head frame. Partial reads, queue wrap, growth, release of pooled
  buffers and the public allocator's full size range have regression tests.
- The smux allocator uses integer bit operations to choose its buffer class.
  The code still returns the smallest sufficient power-of-two capacity.
- KCP's FIFO queues now advance a single index with a comparison at the end
  of the slice. This supports the non-power-of-two capacities that occur after
  growth. The ordered, full, gap and reverse-order receiving tests distinguish
  the queue operation itself from the rest of receive processing.
- The metrics endpoint takes a snapshot before HTTP writes, reuses label text
  and samples five Go runtime counters for heap and collection statistics.
  The previous full memory snapshot stopped application goroutines on every
  scrape. Dropping the debug log level also releases sampled session and socket
  references. Config polling reads a regular file into one sized allocation.
  [Previous config and metrics measurements](CONFIG-AND-METRICS-REVIEW.md)
- Recovery now rejects nonregular and oversized journal files before trying
  to decode or apply them. The observer bounds metadata reads, releases old
  samples with zero backups configured, and parses labelled counters fewer
  times. The qualification exporter rejects failed warmups and invalid
  receiver rates. The half-close benchmark fixture shares its immutable reply
  and bounds the request and response it reads.

## Local comparison

Each smux variant ran four times in interleaved order on logical CPUs 0, 2, 4
and 6, one hardware thread from each performance core. GOMAXPROCS was 4 for
both endpoints in the same process. Bulk uses an ordinary TCP loopback carrier.
The echo fixture checks the response bytes across 32 logical streams. Its
reported time is for a whole round. The footprint fixture includes construction
and recycling, and reports cumulative allocation per iteration.

| Median result | Baseline | Allocator only | Receive queue only | Both |
|---|---:|---:|---:|---:|
| Bulk, µs per 128 KiB | 30.54 | 30.36 | 30.05 | 29.98 |
| 32-stream echo round, µs | 202.74 | 201.33 | 197.83 | 197.19 |
| Idle stream construction, ns | 234.1 | 232.3 | 190.1 | 184.9 |
| 16-frame burst and recycle, ns | 1,038 | 1,011 | 810 | 782 |

With both changes an idle stream allocates 848 bytes in six allocations
(previously 944 in eight). A one-frame stream allocates 864 bytes in seven
allocations (previously 944 in eight). A 16-frame burst allocates about
1,089 bytes in ten allocations (previously 1,841 in fourteen).

An earlier, unpinned run on this laptop **did** lose roughly 5% on bulk.
Its two baseline results were 2,194 and 2,153 MB/s, and its candidate results
were 2,056 and 2,060 MB/s. That run was interrupted after benchmarking and its
temporary directory disappeared. The pinned repeats did not reproduce the loss.
Placement, clock speed, background load and reboot effects were not isolated
from one another. This establishes a repeatable allocation saving and leaves
the effect on bulk throughput on other machines uncertain.

KCP queue turnover cost fell from 13.97 to 13.37 ns for a small ring and
from 15.24 to 14.15 ns for a large non-power-of-two ring. Both versions used
zero allocations per operation. The current receive path improved on the
ordered, full and gap fixtures. Reverse-order input changed from 15.37 to
15.43 µs per fixture run. Some historical heap-only comparison cases also
slowed. A FIFO microbenchmark is insufficient to predict WAN throughput.

## Combined transport and live heap

The loopback fixture ran KCP over ordinary UDP with smux v2, a 256-packet
window and a 10 ms KCP update interval. In baseline/candidate/candidate/baseline
order, a 32 MiB transfer passed its SHA-256 check in each run. Useful throughput
was 3.03, 4.28, 4.20 and 3.89 Gbit/s respectively. Across 200 small echoes
after warmup, baseline p99 was 49 µs in both runs and candidate p99 was 40 and
37 µs. Two short runs per binary leave substantial throughput uncertainty.
The fixture measures a single clean host and excludes WAN loss and asymmetry.

A separate fixture held 100,000 open logical streams at each end of an
in-process pipe. Across two runs per binary the average post-GC heap increase
for both endpoints fell from 193.56 MB to 174.36 MB, a 19.20 MB reduction.
Each run transferred and verified data on 101 sampled streams. Application
forwarding state, operating-system sockets and kernel buffers contribute
additional memory in a deployment.

The median heap-counter scrape fell from 6.56 µs to 0.38 µs, with a new cost
of one 208-byte allocation per scrape. In the candidate bulk CPU profile,
Linux syscalls accounted for 55.8% of sampled CPU time and memory copies for
12.2%. In its sampled allocation profile the write scheduler and its list
nodes accounted for 84% of allocated bytes. That identifies a candidate
for a separate scheduler experiment with fairness and tail-latency tests.

## Verification and scope

The automated inventory covered 487 tracked files and identified 1,733 Go
functions, methods and closures, including tests and platform-specific code.
Manual inspection concentrated on changed code and profiled paths. A complete
manual review of every function remains open.

Application and smux race tests passed. All three modules passed vet, the
KCP coverage suite passed, and all 36 Python tests passed. The benchmark
fixture verified an exact 256 KiB half-close reply and rejected oversized
input. Statement coverage was 54.2% for the cross-package application run,
88.6% for smux and 88.5% for KCP. The KCP coverage command reused a cached
result. These runs leave mixed WAN workloads and long-duration behavior under
customer traffic unqualified.

The local experiment directory is `build/audit-resume-8UTgsVqL/` in the
review worktree. It retains fixture sources, commands, compiler reports, raw
profiles, the file inventory and the per-function coverage index.
[Benchmark samples and executable hashes](performance-audit-evidence.json)

## Write scheduler follow-up

The follow-up at `253e32a` replaces boxed heap operations with typed
operations and incorporates the round-robin link into each pooled stream entry.
Each pending stream still gets one write per turn. New streams join at the
insertion end, including when the current round has passed the first stream.
The existing class ordering, sequence wrap and 16-control burst limit still
apply. Dequeue removes payload and owner references before a heap slot or stream
entry can be reused.

Compared with `f86a584` on the same four physical cores, four runs per binary
gave the following medians. The queue fixture enqueues two writes per stream
and drains all of them per round.

| Measurement | Prior audit candidate | With scheduler change |
|---|---:|---:|
| Queue turnover, 32 streams | 9.15 µs, 192 allocs/round | 4.22 µs, 0 allocs/round |
| Queue turnover, 256 streams | 77.48 µs, 1,537 allocs/round | 35.18 µs, 0 allocs/round |
| Single-stream smux bulk over TCP | 4,356 MB/s, 12 allocs per 128 KiB | 4,475 MB/s, 0 allocs per 128 KiB |
| 32-stream smux echo round | 200.93 µs, 304 allocs/round | 195.50 µs, 110 allocs/round |

The scheduler accounted for about 85% of sampled allocations in the baseline
bulk profile and fell below the sampling threshold in the follow-up. The
candidate still averaged around 1–2 allocated bytes per bulk iteration, so
the benchmark's rounded zero allocations per iteration is a rate.

Mixed load ran 16 continuously writing streams split evenly between directions
and one verified 128-byte echo stream with probes scheduled every 2 ms. The
TCP loopback median across eight runs per binary moved from 38.18 to 39.05 Gbit/s
combined bulk and from 403 to 398 µs p99. The short KCP-over-UDP loopback runs
used 256-packet windows and 10 ms updates. Across four runs per binary,
combined bulk moved from 6.13 to 5.94 Gbit/s and echo p99 from 30.47 to
30.93 ms. Throughput and tail latency varied across runs.

The follow-up extended each KCP run to about eight seconds with 4,000 verified
echoes and four runs per binary. Baseline median bulk was 6.32 Gbit/s and the
candidate was 6.26 Gbit/s. Median echo p99 moved from 30.68 to 30.52 ms, and
CPU time per GiB from 3.30 to 3.29 seconds. Median peak RSS was 22,348 KiB
and 22,064 KiB respectively. The individual baseline bulk rates ranged from
6.12 to 8.18 Gbit/s. These runs support the scheduler allocation reduction,
with KCP throughput and latency differences small relative to run-to-run
variation.

The application and full smux suites passed uncached with the race detector.
Vet passed across the application, smux and KCP modules. The tests used
ephemeral loopback sockets. The local receipts in `build/audit-shaper-O9lTqTso/`
retain the fixtures, commands, profiles, failed harness attempts and reruns.
The binaries in the evidence record identify the scheduler implementation
under measurement. The final commit tightened test assertions and clarified
a comment after the initial benchmark build.
[Scheduler samples and executable hashes](write-scheduler-evidence.json)

[Mixed-load latency and KCP buffer follow-up](MIXED-LOAD-LATENCY-REVIEW.md)
