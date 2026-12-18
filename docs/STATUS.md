# Current status

The **14 December 2026** lifecycle rollout upgraded three clients and six
backends. The final authenticated transfer checks passed on all 36 direct
forwards and all 30 customer-facing Nginx routes. The historical YAML
snapshots predate the France replacement and GB addition. Verify live
inventory before using a snapshot for rollback.

The [18 November rollout](history/MIXED-LOAD-DEPLOYMENT-2026-11-18.md)
covered the original seven hosts. It recorded the ten-minute observation,
24 application checks and the rollback location for that deployment.

## Deployed versions

| Role | Hosts | Version | Executable SHA-256 |
|---|---|---|---|
| Clients | 94.139.180.109, 94.139.180.142; emergency 94.139.180.147 | enterprise-2026.12.14-lifecycle.1 | `0a512741d2e1de0721ffeefde2017c50f9f75ccf8b0e6fec6d43195091913071` |
| Backends | Germany DE1 91.107.251.85, DE2 91.107.148.109, Finland 65.109.211.233, France 5.196.27.174, Turkey 38.17.65.56, GB 57.129.200.222 | enterprise-2026.12.14-lifecycle.1 | `0a512741d2e1de0721ffeefde2017c50f9f75ccf8b0e6fec6d43195091913071` |

The executable was built from `3311ab6ffcf2d04c88f232aa1048d0f65176f7ab`. Each host
retains its previous executable in `/root/super-paqet/lifecycle-RtagYrfG/previous`.
Post-restart checks after the six backend upgrades required 24 transfer retries.
The final fleet and Nginx checks passed on the first attempt. Local deployment
receipts are in `build/rollouts/lifecycle-RtagYrfG/` and
`build/rollouts/lifecycle-ingress-C23HJngE/`.

## Candidate on main

The core APIs, two-listener admission and opt-in compact carrier profile are
available in source. The direct-client rollout remains open for production
qualification. See [Benchmarks](BENCHMARKS.md) for passing four-carrier cases,
the 24-carrier failures and the incomplete 20,000-carrier run.

## Active profile and forwarding

All countries use **SA outbound / SA return**, null encryption, backend port
29999, adaptive control and four independent client source ports. Stall detection
is ten seconds; recovery retry cooldown fifteen seconds. Client Go parallelism
is four, backend parallelism two; backend capture workers two. See the
[deployment guide](DEPLOYMENT.md) and [recorded configs](deployed/README.md).

| Country | Client Reality forward | Client Shadowsocks forward | Backend application ports |
|---|---:|---:|---|
| Germany DE1 | 9001 | 8001 | 443 / 8880, backend loopback targets |
| Germany DE2 | 9011 | 8011 | 443 / 8880 |
| Finland | 9002 | 8002 | 443 / 8880 |
| France | 9003 | 8003 | 443 / 8880 |
| Turkey | 9004 | 8004 | 443 / 8880, backend loopback targets |
| GB | 9005 | 8005 | 443 / 8880 |

The December lifecycle rollout passed 36 direct forwards and 30 ingress
routes. [Lifecycle record](history/RELAY-LIFECYCLE-2026-12-14.md)
