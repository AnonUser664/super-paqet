# Evidence and artifact retention

The [history index](history/README.md) records accepted and rejected work
and links to the complete tracked archive. Retrieve an archived file without
changing your checkout:

```sh
git show 48d4c5e2bd821cfca10bef21d2ff39b5f584a1d1:docs/history/throughput-idle-2026-10-24.json
```

Ignored `build/` output is checkout-local. In the working repository,
`build/qualification-receipts/2026-12-18-direct-client/` preserves the
direct-client and compact-carrier matrices. `build/releases/` holds
archived comparison executables with their identities in local manifests.
Verify hashes against receipts when selecting a baseline.

The original workstation also retained a private October archive under
`build/retained/`. Where available, use its extractor to locate or recover
one object:

```sh
python3 build/retained/extract.py --search 'abort-baseline-failing/receipt.json'
```

Keep unique test output directories. Record executable hashes, source identity,
workload arguments, CPU placement, acceptance limits, failed attempts and
cleanup. Delete disposable payloads and executables after verifying that
retained evidence covers the measurements and any repeatability needs.
