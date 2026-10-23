# Repository cleanup — 24 October 2026

Completed local cleanup at the user's request. Production was not contacted or
changed, and runtime/test/module source bytes remain identical to `2000fba`.
Generated build output falls from approximately 9.4 GiB to 489 MiB, reclaiming
roughly 8.9 GiB. Source/docs/Git remain a small fraction of the checkout.

## Retention decisions

The complete [retention guide](../ARTIFACTS.md) explains exact copies versus
packet-prefix derivatives and recovery commands. Current/previous deployed
executables and the matched helper have stable copies under `build/releases/`.
Active libpcap/iperf/SSH tooling and pinned host identities remain available.
Read-only production helpers now live under `build/ops/`, without imports from
removed historical experiment directories.

Before removal, old generated trees and nested worktree/observation archives
were streamed into a private, deduplicated evidence archive. All 24,414 stored
objects were read back and hashed, index references verified, and source-file
metadata checked for concurrent modification before pruning. The catalog covers
68,253 original/virtual paths and retains failed, interrupted and setup attempts.
The 396,972,365-byte archive plus 3,653,338-byte compressed catalog replace the
loose experimental trees. A Git bundle preserves complete reachable source
history, including earlier branch ancestry.

Large captures intentionally retain each packet's time/order/wire length and
first 192 captured bytes; their full payload bytes are discarded. The catalog
preserves original hashes and derivative metadata. These derivatives cannot
revalidate full checksums, payload integrity or arbitrary complete ACK batches.
Small captures and ordinary logs/receipts/source/configs/profiles remain exact.
Old compiled binaries/caches/objects are removed with identity metadata; useful
release baselines remain separately executable.

## Documentation, code and tests

Dated investigations and unchanged JSON receipts now live in `docs/history/`.
Retired host/config proposals are separated from the five active snapshots.
Current status, benchmark summary, documentation map and deployed index are
rewritten around today's verified deployment rather than concatenating obsolete
states. The new [decision ledger](../EXPERIMENTS.md) indexes accepted/rejected
paths and reasons; [testing](../TESTING.md) records suite boundaries and shared
test-lock requirements. Old chronological status/benchmark/index pages remain
as labelled legacy snapshots. A relocation map preserves the old doc paths.

No meaningful test or runtime file was deleted to make the tree appear smaller.
The source audit found no justified dead runtime removal within this cleanup.
The Go forks' platform files, ownership tests, fault fixtures and regression
coverage continue to serve a purpose. Repeating the expensive unchanged Go/WAN
suites is unnecessary for documentation relocation; this is not a new runtime
or performance qualification.

## Validation

- 28 Python unit tests pass under the machine-wide lock.
- 652 relative documentation links pass; relocated JSON parses successfully.
- 132 relocated JSON/config/unit files match their old Git bytes exactly.
- Restoring the original failing abort regression receipt passes its stored
  hash check and still records a nonzero result; history was not rewritten.
- Current/previous releases execute their version commands; all three retained
  release/helper hashes match. Source bundle verification passes.
- Consolidated operational helpers parse/import without opening any connection.
- Runtime, regression-test, script and module source match the pre-cleanup tree.

[Compact cleanup and validation evidence](cleanup-evidence-2026-10-24.json)
records command outcomes, hashes and retention totals. Raw validation logs remain
in `build/cleanup-validation/`. The private evidence archive is ignored local
data, not committed to Git; future clones retain public reports/source but need
the local archive separately if those private observations are needed.
