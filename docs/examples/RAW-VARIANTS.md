# Raw endpoint variants

Apply these edits to the corresponding endpoint objects in the
[raw server](raw-server.yaml) and [raw client](raw-client.yaml). Full ranges
and defaults are in the [field reference](../CONFIGURATION.md).

| Variant | Changes |
|---|---|
| Automatic interface discovery | Drop the explicit interface and address-family object. Use a routable endpoint address. |
| Pcap capture | Set `network.backend: pcap` and `packet_workers: 1`. Omit `balance_transmit` or set it to false. `network.pcap.sockbuf` controls the capture budget. |
| Dual-family raw endpoint | Put both `ipv4` and `ipv6` under the same `network` and set their local port to the same value. Configure the next hop for each family and use the listener address appropriate to each peer. |
| Kernel UDP over IPv6 | Start with the [native pair](udp-server.yaml), use bracketed IPv6 endpoints, and replace the client's `ipv4` object with `ipv6: {addr: "[::1]:0"}` for a loopback test. |
| Kernel-selected source ports | Omit `source_ports` and use local port 0. |
| Fixed independent source ports | Set `source_ports` as shown in the [raw client](raw-client.yaml). Each port admits one carrier slot. |
| One fixed source port | Remove `source_ports`, set a nonzero port in the local address, and use `sessions: 1` and `max_sessions: 1`. |
| Multiple conversations on a fixed source port | Set `shared_source: true` on both ends. Remove `source_ports`, set the peer's fixed local port and choose `sessions` and `max_sessions`. Keep FEC disabled. |
| Raw with forward error correction | Use independent sources on both ends and configure, for example, `dshard: 10` and `pshard: 3` on both. |
| Alternate encryption alias | Remove `kcp.block` on both ends and use endpoint `enc: aes-128-gcm` or `kcp.enc: aes-128-gcm`. Use one shared-key source per endpoint. |
| Inline secret | Replace `key_env` with `key: "replace-with-the-peer-key"` on both ends. |
| Plain compatibility envelope | Set `network.tcp.profile: legacy`, `framing: raw`, `padding: 0` and `handshake: false` on both ends. Match cipher, KCP and flags to the existing peer. |
| TLS-prefix compatibility envelope | Set `framing: tls` and `padding: 32` explicitly on both ends. This retains the old marker/length format; it is not a real TLS handshake or the new default. |
| Authenticated size buckets | Use `enc: aes-128-gcm` and set `kcp.padding_bucket: 256` on both ends before opening traffic. Start with zero for performance controls; buckets add bandwidth and reduce usable MTU. |
| Final-wire shaping | Set `kcp.wire_rate_bps` and/or `kcp.wire_jitter_ms` on both endpoints. These cover every datagram and can delay ACKs/retransmissions, so keep them zero until a separate impairment/throughput test justifies the tradeoff. |
| Windows header profile | Set `network.tcp.profile: windows` at both ends and omit header overrides to obtain its defaults. The Linux engine still owns the raw sockets. |
| Outer handshake | Set `network.tcp.handshake: true` at both ends. The outgoing peer uses `handshake_timeout` for SYN setup. |

## Source-tuple recovery

Use a `shared_source: true` raw listener with FEC disabled. Use independent
outgoing sources on the peer, with source ports it can replace. Add the
following to the peer.

```yaml
path_recovery:
  enabled: true
  preserve_connections: true
  stalled_after: 15s
  retry_interval: 15s
  probe_timeout: 5s
```

Set `preserve_connections: false` when recovery can replace the carrier and the
host can reopen its flows. Add the same optional `smux_recovery_grace` in
seconds under both `kcp` objects to allow negotiated grace in preserving mode.
