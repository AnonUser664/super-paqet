# Mixed-load binary rollout, 18 November 2026

All seven production services run `enterprise-2026.11.18-mixed-load.1`, built from
`12908d33575bf1ea1c623fcb14252943e7cc66f7` with executable SHA-256 `a03e267a4068de7073f586a3b8f9f863fa41291a0f378f17a373defd5418b77f`. The rollout touched the
binary only. The live config and systemd unit hashes matched their preflight
values on every host. Binary restart interrupts established connections.

The emergency client served as the first canary against the original backends.
Each backend was restarted separately. The emergency client reconnected after
each replacement and verified that country's application routes before the
rollout advanced. The other clients were then restarted individually.

After the last replacement, 21 fleet samples over
10 minutes checked running and installed hashes, health, stable service
PIDs and restart counters, OOM counters, and config and unit identity. After
that window, **24/24** authenticated 128 KiB HTTPS downloads passed
through Shadowsocks and Reality across all three clients and all four backends.
The fatal journal check found zero matches. The [local performance
review](https://github.com/AnonUser664/super-paqet/blob/48d4c5e2bd821cfca10bef21d2ff39b5f584a1d1/docs/history/MIXED-LOAD-LATENCY-REVIEW.md) describes the scope of the previous
benchmarks.

Rollback timers protected each binary replacement and remained armed during
observation. All timers were disarmed after the final checks. Each host
retains the previous executable and a hash-guarded rollback script in
`/root/super-paqet/mixed-load-20261118T040040Z/`. The raw rollout receipt and built binary are
under `build/rollouts/mixed-load-sffeFjpw/` in the local checkout.
[Compact fleet evidence](mixed-load-deployment-evidence-2026-11-18.json)
