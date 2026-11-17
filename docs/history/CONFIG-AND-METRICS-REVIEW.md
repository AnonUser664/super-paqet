# Local config and diagnostics review

Baseline commit `840812e`. All measurements ran on the local Linux laptop
with Go 1.27.4 and an i5-13420H. Each run held the shared test lock. The config
benchmark reads a warm regular file without starting a tunnel, parsing YAML or
changing the file. Each figure below is the median of three 200 ms runs.

| Config size | Read time before / after | Allocated bytes before / after | Allocations before / after |
|---|---:|---:|---:|
| 4 KiB | 5.35 / 2.71 µs | 10,976 / 4,680 | 15 / 6 |
| 1 MiB | 412 / 155 µs | 2,228,576 / 1,049,160 | 30 / 6 |

The reader uses the regular file size to allocate the snapshot once. It checks
the size limit first, checks EOF and compares file metadata after reading. The
watcher still hashes every snapshot, including files with identical mtimes.
Debouncing now holds only the pending digest between polls.

The metrics handler formerly held a peer read lock across HTTP writes. The
regression test observed the lock held during response output before the fix
and available afterward. A scrape now copies the peer's slot pointers before
sampling and writing. This costs one small slice per nonempty peer per scrape.
Disabling debug logging also releases the observer's references to previously
sampled sessions and sockets. The size of that retention depends on session
churn and was not quantified.

Root module race tests and vet passed. This run measured neither end-to-end
throughput nor customer latency. No production hosts or network namespaces
were used. Benchmark test binary SHA-256 values in run order:

- Baseline: `52c510f0224e33071eecb9421c0156ca612255b1810f7c7743b2b9f52702ba59`
- Snapshot candidate before the independent metrics lock fix: `6c3d380becb5214cf173bea4c1375a11de2612b652c2828faf311eaf34f3664f`
