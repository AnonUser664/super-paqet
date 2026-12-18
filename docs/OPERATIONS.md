# Operations

Use [Deployment](DEPLOYMENT.md) for installation paths and [Status](STATUS.md)
for recorded fleet identities. Substitute the actual unit and metrics bind for
a different installation.

```sh
systemctl status super-paqet.service
systemctl show super-paqet.service -p MainPID -p NRestarts
journalctl -u super-paqet.service --since '10 minutes ago' --no-pager
curl -fsS http://127.0.0.1:29090/healthz
```

Check the process executable and config hashes, then test the target service
from the listener host. Verify a complete authenticated payload through a
forward before classifying a failure. Compare both endpoints' logs and
counter deltas. [Diagnostics](DIAGNOSTICS.md) describes the signals.

For configuration-only updates, validate the staged file, atomically install
it, and confirm the applied revision. See [Live reload](LIVE-RELOAD.md) for
which edits replace endpoints.

## Rollback and cleanup

1. Identify the exact restore bundle and verify its binary, config and unit
   against the intended host. Historical bundles can contain retired addresses.
2. Stop the affected service. Restore the selected files with their original
   ownership and modes, reload systemd if the unit changed, and start.
3. Check startup, application replies and unrelated firewall rules.

Normal shutdown releases owned sockets and firewall rules. A dead owner's
journal can be recovered in the same network namespace by `firewall-cleanup`
or on later startup. The supplied unit calls cleanup in `ExecStopPost`.
Preserve unrelated rules and avoid persisting temporary tunnel chains.
Established flows need to reopen after process replacement.
