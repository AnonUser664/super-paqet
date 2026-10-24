# Documentation

Start with [current status](STATUS.md). The application is a Linux KCP tunnel
inside paqet-style fabricated TCP packets; the outer stream is not kernel TCP.
One engine can listen for clients and forward through several named peers.

## Current guides

| Guide | Purpose |
|---|---|
| [Status](STATUS.md) | Last verified production versions, topology, logs and unresolved questions. |
| [Architecture](ARCHITECTURE.md) | Modules, ownership, concurrency, lifecycle and data paths. |
| [Transport contract](TRANSPORT.md) | Packet shape, transfer logic and why those behaviors must be preserved. |
| [Configuration](CONFIGURATION.md) | YAML fields, defaults, adaptation boundaries and manual overrides. |
| [Live reload](LIVE-RELOAD.md) | Validation command, file watching, change scope and rollback. |
| [Deployment](DEPLOYMENT.md) | Linux installation and the current service/topology. |
| [Recorded configs](deployed/README.md) | Five active host snapshots and current unit layouts. |
| [Operations](OPERATIONS.md) | Build, inspection, rollout, recovery and rollback. |
| [Production diagnostics](PRODUCTION-DIAGNOSTICS.md) | Counter interpretation, bounded logging and observer retention. |
| [Diagnostics reference](DIAGNOSTICS.md) | Instrumentation and individual workload procedures. |
| [Testing](TESTING.md) | Test ownership, locking, suites, namespace dependencies and coverage. |
| [Benchmarks](BENCHMARKS.md) | Current measured results with their exact workload limits. |
| [Experiment decisions](EXPERIMENTS.md) | Accepted/rejected approaches, reasons and paths not yet qualified. |
| [Artifact retention](ARTIFACTS.md) | What was compacted, what remains and how to recover old evidence. |

## Research and deployment history

The [history index](history/README.md) keeps dated reports, byte-identical JSON
receipts, failed gates and old deployment snapshots separate from current guides.
Historical IPs, protocol profiles, target failures and observer deadlines are
facts about their recorded dates. They are not current operating instructions.

Latest investigations:

- [24 October day-one log review and timeout decision](history/PRODUCTION-REVIEW-2026-10-24-DAY1.md).

- [24 October fleet alignment and emergency .147](history/FLEET-STALLS1-EMERGENCY147-2026-10-24.md).

- [24 October stall fixes and client rollout](history/PRODUCTION-STALLS-2026-10-24.md).
- [24 October idle throughput comparison](history/THROUGHPUT-IDLE-2026-10-24.md).
- [13 October final baseline tradeoffs](history/FINAL-PASS-2026-10-13.md).
- [13 October selective exploration decisions](history/CONSOLIDATION-2026-10-13.md).

Repository cleanup preserves the small runtime and regression suites. It removes
repeated generated payloads/binaries/caches after verified evidence retention;
it does not rewrite old failures as successful qualification or deploy changes.
