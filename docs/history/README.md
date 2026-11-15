# Research and deployment history

These are dated checkpoint records, not the current deployment guide. Start with
[status](../STATUS.md), [experiment decisions](../EXPERIMENTS.md) and
[benchmarks](../BENCHMARKS.md). All JSON receipts were relocated without changing
their bytes. Markdown links follow the new locations; descriptions and adverse
results remain historical. Original raw build paths can be looked up using the
[private artifact catalog](../ARTIFACTS.md).

## Investigations and decisions

- [Turkey backend and three-client live addition — 15 November](TURKEY-DEPLOYMENT-2026-11-15.md).

- [Six-host isolation.1 rollout and finite acceptance — 2 November](FLEET-ISOLATION1-2026-11-02.md).

- [France WARP OOM, recovered application controls and local admission-isolation guard — 2 November](FRANCE-INCIDENT-2026-11-02.md).

- [Recovery-readiness exploration, adverse gates and observer renewal — 30 October](EXPLORATION-2026-10-30-RECOVERY.md).

- [Production application health and recovery handoff fix — 30 October](PRODUCTION-REVIEW-2026-10-30.md).

- [First production-day review and timeout assessment](PRODUCTION-REVIEW-2026-10-24-DAY1.md).

- [Fleet alignment and emergency .147 — 24 October](FLEET-STALLS1-EMERGENCY147-2026-10-24.md).

- [Repository cleanup and validation — 24 October](REPOSITORY-CLEANUP-2026-10-24.md).

- [Acknowledgment bandwidth for verified 100 MB transfers](ACK-BUDGET-2026-10-13.md)
- [Verified upload on the 50 Mbit/s direction](ASYMMETRIC-UPLOAD-2026-10-13.md)
- [Benchmark evidence](BENCHMARKS-legacy-2026-10-24.md)
- [Independent KCP carrier recovery — 7 October 2026](CARRIER-RECOVERY-2026-10-07.md)
- [Clean-link unencrypted bulk measurements](CLEAN-LINK-CURRENT.md)
- [Client .118 external connectivity failure](CLIENT118-INCIDENT-2026-10-12.md)
- [Additional client deployment — 13 October 2026](CLIENT142-DEPLOYMENT-2026-10-13.md)
- [Repository consolidation](CONSOLIDATION-2026-10-12.md)
- [Branch consolidation and experiment decisions](CONSOLIDATION-2026-10-13.md)
- [Emergency replacement client](EMERGENCY-CLIENT109-DEPLOYMENT-2026-10-12.md)
- [Coordinated exploration after checkpoint 2be348d](EXPLORATION-2026-10-08.md)
- [Production-led exploration after opening.10](EXPLORATION-2026-10-12.md)
- [Selective exploration review — 13 October 2026](EXPLORATION-REVIEW-2026-10-13.md)
- [Final release — 13 October 2026](FINAL-DEPLOYMENT-REPORT.md)
- [Final production tradeoff review — 13 October 2026](FINAL-PASS-2026-10-13.md)
- [Finland 65.109.211.233 investigation — 16 October 2026](FINLAND-233-PATH-2026-10-16.md)
- [Finland replacement-IP checks, 2026-10-06](FINLAND-CHECK.md)
- [Finland Reality diagnosis — 15 October 2026](FINLAND-REALITY-2026-10-15.md)
- [France path investigation — 16 October 2026](FRANCE-PATH-2026-10-16.md)
- [Germany address and forward-target repair — 16 October 2026](GERMANY-PATH-2026-10-16.md)
- [Germany Reality follow-up — 16 October 2026](GERMANY-REALITY-2026-10-16.md)
- [Common SA/SA transport profile — 16 October 2026](GERMANY-SA-ROLLOUT-2026-10-16.md)
- [Selective exploration integration review — 8 October 2026](INTEGRATION-REVIEW-2026-10-08.md)
- [Two-worker paced latency investigation — 8 October 2026](LATENCY-2026-10-08.md)
- [Latency release rollout — 9 October 2026 (Tehran)](LATENCY-DEPLOYMENT-2026-10-09.md)
- [Live source-port migration qualification — 7 October 2026](MIGRATION-2026-10-07.md)
- [Migration deployment — 7 October 2026](MIGRATION-DEPLOYMENT-2026-10-07.md)
- [Capture-worker coverage — 8 October 2026](MULTIWORKER-2026-10-08.md)
- [Netherlands same-path diagnosis, 2026-10-06](NETHERLANDS-DIAGNOSIS.md)
- [Opening/backpressure production promotion, 12 October 2026](OPENING-DEPLOYMENT-2026-10-12.md)
- [Opening and local queue investigation — 9 October 2026](OPENING-FIX-2026-10-09.md)
- [Production follow-up — 8 October 2026, 10:22–10:29 UTC](PRODUCTION-FOLLOWUP-2026-10-08.md)
- [Customer-traffic incident, 6 October 2026](PRODUCTION-INCIDENT-2026-10-06.md)
- [Production observation — 7–8 October 2026](PRODUCTION-OBSERVATION-2026-10-07.md)
- [Production review — 8 October 2026 (Tehran)](PRODUCTION-REVIEW-2026-10-08.md)
- [Production log review — 9 October 2026, 15:46–15:49 UTC](PRODUCTION-REVIEW-2026-10-09.md)
- [Production review: 11 October 2026](PRODUCTION-REVIEW-2026-10-11.md)
- [Production review — 14 October 2026](PRODUCTION-REVIEW-2026-10-14.md)
- [Production stalls investigation — 24 October 2026 (Tehran)](PRODUCTION-STALLS-2026-10-24.md)
- [Receive processing and admission experiments — 8 October 2026](RECEIVE-PATH-2026-10-08.md)
- [Bounded recovery grace qualification — 8 October 2026](RECOVERY-GRACE-2026-10-08.md)
- [Retired Germany address cleanup — 16 October 2026](RETIRED-GERMANY-IP-2026-10-16.md)
- [Live source-tuple outage, 7 October 2026](SOURCE-TUPLE-INCIDENT-2026-10-07.md)
- [Clean bulk recheck: earlier upload deficit not reproduced — 24 October 2026](STATUS-legacy-2026-10-24.md)
- [Clean-link throughput recheck — 24 October 2026 (Tehran)](THROUGHPUT-IDLE-2026-10-24.md)
- [France and Finland tunnel rollout — 16 October 2026](TWO-COUNTRY-ROLLOUT-2026-10-16.md)

## Older source and deployment examples

- [Selective ACK branch journal](archive/exp-ack-20261013/EXPLORATION-2026-10-13.md).
- [Archived production exploration](archive/production-exploration-2026-10-12/94.139.180.109.yaml).
- [Retired host snapshots](deployed/README-legacy-2026-10-24.md).
- [Earlier proposed source-port configs](proposed-source-ports/README.md).
- [Relocation map](relocations-2026-10-24.json) from former checkout paths.
- [Cleanup receipt](cleanup-evidence-2026-10-24.json) for verified compaction.

Historical configs include removed IPs, retired hosts, obsolete flags/targets and
old observer deadlines. Never promote them into production without current-host
validation. Source history remains reachable through master and a local Git
bundle; rejected experiments are not silently promoted by preserving their code.
