# Retired Germany address cleanup — 16 October 2026

The user removed Germany's former secondary address. The current German tunnel
uses **91.107.251.85:29999, SA/SA, null encryption**, and both clients target
backend loopback for ports 443/8880. No active tunnel configuration uses the
retired address. All five active hosts are inventoried: Germany, France, Finland,
client .109 and client .142.

## Additional leftovers removed

A broader runtime and startup inventory finds references outside the current app:

- Germany's old `sit_de1` IPv6-over-IPv4 tunnel still names the removed address
  as its source and retired client .118 as its remote. It has zero received
  packets. Its exact endpoint identity is checked before deleting that device
  and its device-owned connected routes.
- The disabled, inactive `paqet-temp.service` references obsolete `/etc/paqet`
  files. The service definition, config and firewall script are archived privately,
  removed from their install paths, and systemd is reloaded. No old firewall rules
  remain installed, so no unrelated rule is deleted.
- 133 lingering TCP sockets on Xray retain the removed local address even after
  the address itself was removed. Their inspected application activity is hours
  old. Only TCP sockets whose source or destination is the exact retired address
  are destroyed using the kernel socket diagnostic interface. None remain after
  cleanup. Xray is not restarted, and current loopback/.85 sockets are untouched.

The private backup is
`/root/super-paqet/retired-address-20261016T110049Z/` on Germany. Its compressed
legacy-file archive can contain old credentials and is not copied into public
Git evidence. It is historical evidence, not a startup/restore instruction.
The German tunnel's installed config hash and main PID, and Xray PID 1283747,
are identical before and after cleanup. The working SA/SA profile is unchanged.

## Final verification and documentation

The final scan covers current tunnel configs, `/etc`, startup/generated systemd
and network files, cron spool, local executable/configuration locations, IPv4/IPv6
addresses/routes, kernel tunnels, TCP/UDP sockets and installed IPv4 firewall rules.
It reports no active use of the retired address on any of the five active hosts.
The follow-up functional gate is one complete authenticated 1 MiB Shadowsocks
HTTPS response through production port 8001 on each client. Tests hold the shared
machine-wide lock and remove only their owned temporary probes.

The deployment guide is updated to the current hosts, SA/SA profiles, application
ports, Finland address/drop-in status and recent rollback paths. Historical client
snapshots and proposal instructions are explicitly marked as unsuitable for
redeployment. Current deployed YAML contains no retired-address reference.

Historical reports, immutable receipts, rollback archives, shell history and
host-key identity records may still contain the old IP as text. They are not
active endpoints and are preserved rather than falsified. Old rollback scripts
must not be run unchanged: use the current accepted bundles listed in the
[deployment guide](../DEPLOYMENT.md). The stopped .14/.118 hosts were not contacted;
their historical files are not counted as active production configuration.
Provider-side DNS/control-plane records and external customer devices are outside
this host/repository audit. No reboot or public DNS ownership guarantee is claimed.

Exact changes and final gates: [cleanup evidence](retired-germany-ip-evidence-2026-10-16.json).
