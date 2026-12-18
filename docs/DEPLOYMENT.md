# Linux deployment

Choose a [configuration pair](CONFIGURATION.md#start-with-an-example). Use a
verified executable for the target architecture and check its native library
dependencies. Keep an executable hash and the matching configuration and unit
for each rollout. The last verified fleet is recorded in [Status](STATUS.md).

## Install

| File | Generic systemd layout | Recorded fleet layout |
|---|---|---|
| Binary (0755) | `/usr/local/bin/super-paqet` | `/root/super-paqet/super-paqet` |
| Configuration (0600) | `/etc/super-paqet/config.yaml` | `/root/super-paqet/conf.yaml` |
| Unit | [Generic unit](../deploy/super-paqet.service) | [Fleet snapshot](deployed/super-paqet.service) |

The generic unit reads optional key variables from
`/etc/super-paqet/environment`. Keep that file private. The generic unit hides
home directories. A root-home install needs a unit that can read its files.
Raw packet mode needs Linux Ethernet access and raw socket privileges. Owned
firewall rules also require network administration privileges. A native UDP
endpoint uses ordinary socket privileges appropriate to its bind.

## Stage and verify

1. Save the running binary, configuration and unit with their hashes. Check
   service state, routes, and application traffic before replacing anything.
2. Run `super-paqet config validate -c FILE` with the service's key
   environment and host network settings. Stage the matching unit and files.
3. Start listeners before their peers. Reload systemd when the unit changed.
   Use [live reload](LIVE-RELOAD.md) for supported configuration changes.
4. Verify the running executable, startup logs, local health endpoint if
   configured, and full authenticated replies through each forward. Record
   throughput, tail latency, errors, memory and CPU under expected workload.

Restoring a previous binary requires a process restart and interrupts its
carried streams. Follow [Operations](OPERATIONS.md) for rollback and cleanup.
