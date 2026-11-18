# Public ingress and fleet recheck, 18 November 2026

While 94.139.180.142 was unreachable, .109 and .147 returned host-unreachable
for its SSH and public TCP ports. The Turkish backend timed out on those ports.
After connectivity returned, .142 still had tunnel PID 1838749 and zero
automatic restarts. Its Nginx master PID and deployed binary and config also
matched. This identifies a reachability incident while the processes stayed
up. The exact provider-side cause remains unverified.

All seven services subsequently returned healthy status, ran the same
mixed-load.1 executable and retained their rollout PIDs, unit hashes, and
tunnel configuration hashes. The bounded five-minute journal sweep found
zero fatal tunnel events. All 24 authenticated 128 KiB HTTPS transfers through
client-local tunnel forwards passed.

DNS for `ss.cloudnet1.ir` and `deir.cloudnet1.ir` resolved through
`i.cloudnet1.ir` to .109, .142 and .147 during the recheck. The emergency
client .147 already had Turkey's local tunnel forwards. Its public Nginx
configuration lacked port 10004 for Turkey Shadowsocks and the Turkey SNI
routes on port 443. Two existing .147 public probes also timed out during the
first pass. Those existing routes passed all later checks.

The repair copied just the missing Turkey directives from .109 to .147.
Nginx passed its configuration test and reloaded gracefully. The master and
tunnel PIDs stayed the same. All eight .147 routes passed authenticated
transfers through local Nginx and from the Turkish backend outside the client
subnet. All eight public routes on .109 and .142 passed from the same external
vantage. DNS records, tunnel units and Xray were outside the repair.

The prior .147 stream configuration is retained in
`/root/super-paqet/ingress-parity-20261118T141914Z/stream.conf.before`.
The raw receipts are under `build/rollouts/` in the main checkout.
The public probes cover all three DNS-advertised IPs from one external network.
