# Local artifacts and retention

The 24 October cleanup reduces `build/` from approximately **9.4 GiB to 489 MiB**.
The source tree, meaningful tests and JSON qualification records are retained.
No production host is accessed or modified by this cleanup. The
[cleanup receipt](history/cleanup-evidence-2026-10-24.json) records verification,
hashes, counts and original byte totals.

## Remaining local layout

| Path | Purpose |
|---|---|
| `build/releases/stalls.1` | Exact currently deployed fleet executable; SHA-256 `71d9c3a1b9cf55e244848630cdf07fab22af5bd68a8e5921b8e22ce960a410dc`. |
| `build/releases/final.1` | Previous backend/client executable, retained for comparison/rollback; SHA-256 `df9b3ccb9e76d1f597f09165624dd5d0fdc66b920dc92bccefc0ecf7f63dc96f`. |
| `build/releases/spq-bench-static` | Archived matched workload helper; identity is in `build/releases/manifest.json`. |
| `build/deploy-libs/` | Target-compatible libpcap for pinned release execution/builds. |
| `build/iperf-local/` | Local iperf dependency expected by namespace fixtures. |
| `build/deploy-venv/` | Existing private SSH/YAML/crypto tooling environment. Regenerable, retained for immediate operational use. |
| `build/deploy-known-hosts` | Existing pinned SSH host identities. Never replace with automatic acceptance of unknown keys. |
| `build/ops/` | Consolidated read-only fleet collector and bounded SSH helpers, independent of old experiment directories. |
| `build/retained/` | Private compact evidence, path catalog, verified extraction tool and source-history bundle. |

`build/` remains ignored by Git. A clone does not include local binaries,
libraries, operational credentials/config snapshots or the private archive.
Tracked code and docs contain reproduction instructions and compact public
receipts, not a substitute copy of every private artifact. Use `make build
bench-build` for current-checkout disposable executables; they are distinct from
the exact deployed binaries above.

## What was preserved and removed

The original generated trees contain 26,396 regular files totaling
9,862,191,905 bytes. Old worktree archives include nested copies, so the catalog
indexes **68,253 original or virtual archive paths**. Content addressing reduces
those to **24,414 unique retained objects** in a roughly 379 MiB zstd archive.
The complete compressed index is about 3.5 MiB.

- Receipts, logs, source controllers, historical configs, profiles, traces and
  source bundles are retained byte-for-byte, including failed/setup/interrupted
  attempts. Repeated contents share one stored object; their paths remain distinct.
- Generated executables and caches/compiled objects are removed with their
  original sizes/hashes recorded. The current/previous release and matched
  workload helper have separate verified copies under `build/releases/`.
- Fifteen old worktree/observation containers are cataloged and expanded into
  retained members instead of leaving many nested duplicate directory trees.
- **280 large classic-pcap files are replaced by prefix derivatives**, retaining
  every packet's timestamp, order, original wire length and up to its first
  192 captured bytes. Original file hashes, captured lengths, packet counts and
  derivative hashes remain in the index. Small captures remain exact.

Prefix derivatives preserve useful headers and timing, but they are **not the
original captures**. They cannot reverify complete payload integrity, checksums,
all batched ACK contents or arbitrary later packet bytes. Snapshots may still
contain partial payload/config information; the archive stays private and must
not be uploaded publicly. Previously exported byte/ACK/integrity results remain
exact historical receipts; rerun the workload if full raw-payload analysis is
needed. This is deliberate retention reduction authorized by the cleanup,
not a claim the discarded bytes remain recoverable.

Every archive object was read back and SHA-256 verified, every catalog reference
was checked, and original metadata was checked for concurrent modification
before removing generated trees. A local Git bundle also preserves reachable
source history. Historical absolute paths in old receipts are original execution
locations; they are no longer expected to exist as loose directories.

## Find and restore one historical object

The current private snapshot is `build/retained/20261023T231856Z/`:

```sh
python3 build/retained/extract.py --search 'abort-baseline-failing/receipt.json'
python3 build/retained/extract.py \
  --path 'build/production-stalls-20261024/abort-baseline-failing/receipt.json' \
  --output /tmp/spq-old-abort-receipt.json
```

The output must be a new file. Restoration verifies the stored hash/size and
uses mode 0600. Catalog entries for pruned binaries/caches contain metadata only;
the extractor refuses to pretend they are retained bytes. Pcap restoration prints
the derivative warning. Search reveals old paths/configs; review what you share.
Coordinate expensive archive scans with [test locking](TESTING.md).

Future inspection uses `build/deploy-venv/bin/python build/ops/collect.py`, which
prompts for the SSH password and writes a unique private `build/reviews/` folder.
It does not restart or reconfigure services. Old deploy controllers in the
archive are historical evidence, not an endorsed current deployment command.

## Keep future output bounded

Use unique `build/experiments/<date>-<purpose>/` directories. Record executable
hash, clean source identity, full args/profile/placement, outcomes, failed gates,
cleanup and acceptance limits. Export a compact report/receipt before compaction.
Never overwrite failed runs to produce a clean comparison. Delete bytecode and
rebuildable payloads/binaries when no active owner uses them. Keep only useful
release baselines; distinguish header-only derivatives from full captures.

Current docs live directly under `docs/`; dated investigations, unchanged JSON
receipts, original branch journals and retired host snapshots live under
`docs/history/`. Use [the decision ledger](EXPERIMENTS.md) before repeating a
rejected approach. Regression tests remain near the code they protect; a test
covering old bugs is not obsolete merely because its implementation is fixed.
