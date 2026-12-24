# Linux engine configuration

The engine reads a strict YAML document of up to 16 MiB. The same schema is
accepted as a JSON object or a YAML string by [stdio control](CORE.md#linux-process-control).
The embedded Go and mobile clients have a [separate bounded schema](CORE.md#embedded-client-configuration).

## Start with an example

| Example | Use |
|---|---|
| [Raw server](examples/raw-server.yaml) and [raw client](examples/raw-client.yaml) | TCP-shaped KCP with explicit process, endpoint, wire, and reliability settings. |
| [Two-port server](examples/two-port-server.yaml) and [dual-port client](examples/two-port-client.yaml) | Independent VPS and customer admission budgets, fixed VPS source ports, and compact customer carriers. |
| [Native UDP server](examples/udp-server.yaml) and [native UDP client](examples/udp-client.yaml) | Kernel UDP underlay. The server also works with the embedded client using a UDP packet adapter. |
| [Raw IPv6 server](examples/ipv6-server.yaml) and [raw IPv6 client](examples/ipv6-client.yaml) | IPv6 route, interface, and next-hop overrides. |
| [Raw alternatives](examples/RAW-VARIANTS.md) | Pcap, dual-family addresses, source port strategies, recovery, FEC, encryption aliases, and wire settings. |

Set the environment variables named by `key_env` on both hosts. Replace the
documentation IPs, local interface and next-hop MAC with values for each host.
Start the listener before its peers. A forward binds on the peer host and
connects to its target from the listener host. A loopback target therefore
refers to the listener host.

```sh
super-paqet config validate -c conf.yaml
super-paqet config validate -c conf.yaml --json
super-paqet run -c conf.yaml
```

`run --check -c conf.yaml` uses the same preparation path. Validation
checks schema, defaults, discovery, and constraints. Use a transferred
payload to verify the resulting route, port and target. See [live reload](LIVE-RELOAD.md)
for changes to an active process.

## Process and forwards

| Field | Type / default | Meaning |
|---|---|---|
| `listeners` | List, empty | Incoming KCP endpoints. At least one listener or peer is required. |
| `peers` | Mapping, empty | Named outgoing endpoints; forward entries select these names. |
| `forwards` | List, empty | Local TCP/UDP binds and remote targets. |
| `limits` | Object | Admission, memory and timeout limits below. |
| `firewall` | Boolean, `true` | Own scoped firewall rules and recover dead-owner journals. |
| `metrics` | String, empty | Optional HTTP metrics/liveness bind; requires an explicit loopback IP. |
| `profiling` | Boolean, `false` | Add local pprof routes to the metrics HTTP server. Needs `metrics` to be useful. |
| `log` | Object | Structured logging and sampling below. |
| `reload` | Object | Automatic content polling/debounce; settings below. |

| Forward field | Default | Purpose and accepted values |
|---|---|---|
| `listen` | Required | Local host and port. Use an explicit loopback bind for a private forward. IPv6 uses brackets. |
| `peer` | Required | Name in the top-level `peers` map. |
| `target` | Required | Host and port 1–65535. The listener host resolves the name and dials it. |
| `protocol` | `tcp` | `tcp` opens a byte stream with directional close. `udp` carries complete datagrams through KCP/smux, including zero-length payloads, up to 65,507 bytes. |

TCP and UDP may share a local numeric port. Duplicate binds for the same
protocol are rejected. UDP forwarding is independent of the outer transport.

### Admission and timeouts

| Field under `limits` | Default | Meaning |
|---|---|---|
| `connections` | 200000 | Active handled-flow/stream admission limit (brief control streams also count). Admission is counted as flows are opened. |
| `pending_openings_per_peer` | `0` (automatic) | Client-side bound on unfinished TCP/UDP openings per peer, checked before the shared connection ceiling. With several configured peers: `min(4096, connections / (peer_count + 1))`, at least one. A single-peer engine keeps `connections`. Explicit positive values up to `connections` override the automatic choice. Established relays do not count against this opening budget. |
| `sessions` | 1024 | Accepted server carrier admission limit; outgoing pools have separate endpoint limits. |
| `memory_mib` | 0 | Optional soft Go runtime memory limit in MiB; zero leaves existing runtime/environment behavior. Excludes kernel socket buffers and other processes. |
| `open_timeout` | `10s` | Overall opening deadline; positive duration. The ownership release includes SYN submission in this budget. |
| `dial_timeout` | `5s` | Remote target dial deadline; positive and less than `open_timeout`. |
| `udp_idle` | `60s` | UDP flow inactivity/read deadlines; positive duration. |

Use any positive Go duration for the three timeout fields. `dial_timeout`
must be shorter than `open_timeout`. The process applies listener-specific
caps in addition to the global ceilings. Leave capacity for short control
streams and reconnects. A Go memory budget is soft and excludes kernel
socket memory. Changing a live nonzero limit back to zero restores the
inherited runtime memory limit.

### Logging and reload

| Field | Default | Purpose and values |
|---|---|---|
| `log.level` | `info` | Go slog level: `debug`, `info`, `warn`, `error` and signed level offsets such as `warn+1`. Higher levels reduce output. |
| `log.format` | `json` | `json` for log ingestion or `text` for human inspection. |
| `log.interval` | `10s` above debug, otherwise `1s` | Summary/sample cadence. Duration of at least 100 ms. |
| `log.flow_sample` | `1000` | Debug flow sampling divisor. Unsigned integer. `1` samples every eligible flow. `0` selects the default. |
| `reload.enabled` | `true` | Poll the file used with `run -c`. With `false`, send SIGHUP for explicit reload. Stdio applies configuration through requests. |
| `reload.interval` | `250ms` | File-content polling interval from 50 ms to 1 minute. |
| `reload.debounce` | `500ms` | Stable-content wait from 0 to 1 minute. An explicit reload bypasses the wait. |

## Listener and peer fields

| Field | Default | Meaning / constraint |
|---|---|---|
| `address` | Required | Concrete, resolvable endpoint IP and nonzero port. A listener uses a local assigned address. |
| `enc` | `aes-128-gcm` after precedence | Endpoint alias for encryption mode; see encryption below. |
| `key` | Empty | Inline shared secret; required for encrypted modes. |
| `key_env` | Empty | Read shared secret from this environment variable. Mutually exclusive with `key`. |
| `adaptive` | `true` | Enable the enterprise send-window/pacing/ACK/reordering/RTO-floor controller; receive adaptation follows this unless independently overridden. |
| `sessions` | `min(8, max(2, GOMAXPROCS))` | Initial outgoing KCP carrier pool size, 1–256. Slots connect on demand. |
| `max_sessions` | `min(256, max(sessions, 2 × GOMAXPROCS))` | Maximum outgoing carrier pool. Must be at least `sessions`. Defaults to `sessions` for fixed non-shared source ports or `adaptive: false`, unless set by `source_ports`. |
| `source_ports` | Optional list, empty | Peer-only ordered distinct ports, 1–65535, at most 256. Carrier i reserves entry i. Requires port 0 in the network address. Initial and maximum session counts cannot exceed the list. With a list, initial defaults to `min(list length, 8, max(2, GOMAXPROCS))`, maximum to list length. |
| `shared_source` | Boolean, `false` | Both listener and peer opt into independent KCP conversations on one peer source tuple. Permits multiple `sessions` with a fixed source port. Uses one physical receive socket/encoder/reservation per peer pool, distinct KCP/mux queues and schedules per lane. Requires FEC disabled and no `source_ports` list. Changing it replaces that endpoint. |
| `path_recovery` | Disabled | Optional verified source-tuple recovery for outgoing peers; details below. |
| `incoming_sessions` | 0 | Optional cap on incoming KCP carriers across all capture workers for this listener. Applies before carrier allocation. Zero uses existing process admission. |
| `compact_carriers` | false | Listener-only. Smaller initial KCP queues and transmit batches, small-packet buffers and a mux accept queue that grows on demand. A zero or omitted `kcp.smux_write_queue` uses 32 frames for this profile. Reliability windows and the wire protocol are unchanged. Changing this setting replaces the listener. |
| `incoming_streams` | 0 | Optional cap on in-flight openings and live relays for this listener, including short control streams. Zero uses existing process admission. |
| `packet_workers` | Listener `min(4, GOMAXPROCS)` for `packet`; otherwise 1 | Incoming packet workers, 1–64. A peer cannot use more than one; use multiple `sessions` for outgoing parallelism. Pcap and native UDP require 1. |
| `balance_transmit` | `false` | For packet listeners with at least two workers, assign each accepted KCP carrier a transmit socket in round-robin order. Receive fanout still follows the kernel's flow hash. Changing this setting replaces the affected listener. |
| `network` | Discovery plus defaults | Physical interface, source address, next-hop MAC, driver and outer flags. |
| `kcp` | Defaults below | Reliability, windows, packet size, encryption aliases and mux ceilings. |

`sessions` and `max_sessions` size outgoing peer pools. Set incoming capacity
with `incoming_sessions` and the process-wide `limits.sessions`. Per-listener
incoming limits must fit the corresponding process ceiling. The two-port
example exposes a starting configuration. See [measured limits](BENCHMARKS.md)
before sizing a deployment.

### Verified source-tuple recovery

| Field under `path_recovery` | Default | Purpose and values |
|---|---|---|
| `enabled` | `false` | Enable verified raw source-tuple recovery on an outgoing peer. |
| `preserve_connections` | `false` | Negotiate physical migration of an existing carrier. Requires enabled recovery, independent outgoing source ports, FEC disabled, and a conversation-aware listener with `shared_source: true`. |
| `stalled_after` | `15s` | Progress-stall evidence window, 10 s–10 min. |
| `retry_interval` | `15s` | Cooldown between recovery attempts, 10 s–10 min. |
| `probe_timeout` | `5s` | Time budget for candidate-path verification, 1 s–1 min. |

Recovery starts after progress and failure checks. It only switches to a
verified path. The preserving variant requires support at both ends. See
[raw alternatives](examples/RAW-VARIANTS.md#source-tuple-recovery) for paired
settings and [transport](TRANSPORT.md) for what recovery can preserve.

## Network and outer transport

| Field | Default | Meaning |
|---|---|---|
| `network.backend` | `packet` | `packet`: Linux AF_PACKET batch I/O/fanout. `pcap`: capture/injection fallback. `udp`: native kernel UDP on compatible peers and listeners. |
| `network.interface` | Discovered | Ethernet interface name, at most 15 characters, with a 6-byte MAC. |
| `network.ipv4.addr` | Discovered | Local `IP:port`; peer port 0 requests automatic reservation. |
| `network.ipv4.router_mac` | Discovered | Ethernet next-hop MAC, not the distant server's MAC on a routed path. |
| `network.ipv6.addr` | Discovered for IPv6 endpoint | Local `[IPv6]:port`. |
| `network.ipv6.router_mac` | Discovered | IPv6 next-hop MAC from NDP; can differ from the IPv4 next hop. |
| `network.pcap.sockbuf` | Client 4 MiB / server 8 MiB | Packet socket/capture buffer request in bytes, 1024–104857600. Used by both drivers. |
| `network.guid` | Empty | Legacy capture field; not required for this Linux deployment. |

For raw drivers, omit network overrides to use discovery for the selected
address family. Discovery looks up the peer route or listener default route,
then determines the interface, local address and next-hop MAC. It can probe
neighbor reachability. Explicit overrides are useful with policy routing or
multiple uplinks. IPv4 and IPv6 local addresses must use the same port when
both are configured. A raw listener's network port must match its endpoint
port. A peer with a fixed local port needs one carrier unless it uses
`shared_source`.

Native UDP uses the operating system's routing and socket bind. It accepts a
family-matching `ipv4.addr` or `ipv6.addr`, with port 0 on peers for a
kernel-assigned port. Use one packet worker and leave Ethernet, raw TCP,
spoofing, FEC and raw source-tuple recovery settings out.

To enable UDP specifically for direct clients, pair the [UDP client](examples/udp-direct-client.yaml)
with the [UDP listener](examples/udp-direct-server.yaml). Both ends select
`network.backend: udp`. An explicit UDP listener can share an IP and port with
one raw listener, and the two use separate sockets and may use different keys.
Open the UDP port in the host or provider firewall as needed. The transport is
chosen per peer. Local forwards still select the application protocol using
`forwards[].protocol`.

### Raw TCP envelope

| Field | Default | Meaning |
|---|---|---|
| `network.tcp.local_flag` | `[SA]` | Local outer flag cycle, up to 64 combinations. |
| `network.tcp.remote_flag` | `[SA]` | Requested outer flag cycle for the remote side, up to 64 combinations. |
| `network.tcp.profile` | `linux` | Outer header fingerprint: `linux`, `windows`, or `legacy` (original fabricated counters). |
| `network.tcp.handshake` | `false` | Optional SYN/SYN-ACK/ACK outer lifecycle; off preserves the zero-handshake design. |
| `network.tcp.handshake_timeout` | `2s` | Client-side outer SYN handshake deadline, 100ms–30s. |
| `network.tcp.tos` | Profile default (`0`; legacy `184`) | IPv4 TOS / IPv6 traffic class override, 0–255. |
| `network.tcp.ttl` | Profile default (`64`; Windows `128`) | IPv4 TTL / IPv6 hop-limit override, 1–255. |
| `network.tcp.window` | `64240` (legacy `65535`) | Advertised outer TCP window field, 1–65535. |
| `network.tcp.window_scale` | `7` (Windows/legacy `8`) | SYN window-scale option value, 0–14. |
| `network.tcp.mss` | `1460` | SYN MSS option value, 1–65535. |
| `network.tcp.timestamps` | `true` | Advertise/use TCP timestamps with clock progression and peer echo. |
| `network.tcp.sack` | `true` | Advertise SACK permitted in SYN frames. |
| `network.tcp.df` | `true` | Set IPv4 DF; non-DF frames use a per-flow incrementing IP ID. |
| `network.tcp.padding` | `0` | Compatibility random 0..N byte outer payload padding suffix, 0–256; uses a 2-byte length prefix and must match both ends. `0` disables it. Prefer AEAD `kcp.padding_bucket` for new profiles. |
| `network.tcp.jitter_ms` | `0` | Random 0..N ms delay before each outgoing raw packet, 0–1000. Prefer backend-independent `kcp.wire_jitter_ms`. |
| `network.tcp.framing` | `raw` | `raw` payloads or `tls` (5-byte TLS-record-like outer frame); both ends must match. Raw with the default AEAD cipher is the performance-preserving opaque default. |

Use uppercase `F S R P A U E C N` for FIN, SYN, RST, PSH, ACK, URG, ECE, CWR
and NS. Each cycle entry combines zero or more bits. Empty or omitted lists
take the default `[SA]`. Use matching profile, handshake, framing and padding
on both endpoints. These settings describe the outer envelope. The tunnel
still uses KCP for reliable delivery. `framing: tls` supplies record framing.
Select the KCP cipher to control encryption.

### Optional raw source addressing

These keys exist under both `network.ipv4.spoof` and `network.ipv6.spoof`.
Addresses and reply mappings must use the enclosing address family. Use
addresses managed by your deployment. With `assign: true`, the runtime can
change local address state. Ordinary clean shutdown restores state it owns.
Before enabling an outer handshake with an alternate peer source, configure
the receiving endpoint's static reply mapping.

| Field | Default | Meaning |
|---|---|---|
| `spoof.enabled` | `false` | Enable source-IP spoofing for this endpoint family. |
| `spoof.addresses` | Empty | Outgoing source-IP spoof pool; empty uses the configured family `addr` IP. Max 1024 entries. On a listener a pool selects one outgoing response source IP. |
| `spoof.mode` | `static` (one IP) / `random` (pool) | How each peer carrier (or listener resource) selects from the pool: `static`, `round_robin` or `random`. |
| `spoof.assign` | `true` | Automatically add configured/selected addresses to the interface while active and remove those it added on clean shutdown. |
| `spoof.reply_addr` | Configured `addr` IP | Real local address advertised to the peer for replies when outgoing source is spoofed. |
| `spoof.peer_replies` | Empty | Static `spoofed_source_ip: real_reply_ip` map for replies, useful before PADDR negotiation (for example with `handshake: true`). |

## KCP reliability and multiplexing

| Field under `kcp` | Default | Meaning / units |
|---|---|---|
| `mode` | `fast3` | `normal`, `fast`, `fast2`, `fast3`, `manual`. Presets override the manual knobs below. |
| `nodelay` | Manual integer 0 | Manual only: 0 normal timeout growth, 1 faster growth/floor behavior. |
| `interval` | Required in manual mode | Manual only: update interval, 10–5000 ms. Not the RTO or a fixed retry interval. |
| `resend` | Manual integer 0; presets 2 | 0 disables fast retransmit. 1 or 2 sets the gap-evidence threshold. |
| `nocongestion` | Manual integer 0; presets 1 | 0 native KCP congestion window enabled; 1 disabled. Enterprise adaptation is a separate controller. |
| `wdelay` | Manual `false`; preset-specific | Allow batching writes until KCP update. |
| `acknodelay` | Manual `false`; preset-specific | Immediate ACK behavior; adaptive bounded ACK scheduling also applies when enabled. |
| `mtu` | `min(1350, interface MTU − reserve)`; native UDP 1232 | Maximum KCP transport datagram size, 50–1500 bytes subject to overhead. On raw endpoints, reserve 80 bytes within the link MTU, plus 5 for TLS framing if enabled and 2 plus maximum padding if padding is enabled. Crypto/FEC and authenticated bucket overhead also consume this size. |
| `padding_bucket` | `0` | AEAD-only authenticated size quantum, zero or 64–2048 bytes. Small controls share a bucket and larger datagrams are quantized. Both endpoints must enable it before their first packet; zero preserves the original layout and overhead. |
| `wire_rate_bps` | `0` | Optional final-wire byte rate after FEC, AEAD and padding, including ACKs, retransmissions, parity and outer overhead. Zero disables it; low rates can delay protocol feedback. |
| `wire_jitter_ms` | `0` | Independent random 0..N ms delay per final datagram on raw, UDP and embedded paths, 0–1000. Zero preserves the batched fast path. |
| `sndwnd` | 32768 | Send-window ceiling in **segments**, 1–32768. Actual send window adapts when enabled. |
| `rcvwnd` | 32768 | Receive-window setting in segments, 1–32768. Not TCP's outer window. |
| `dshard` | 0 | FEC data shards. Set both shard counts to zero to disable FEC. |
| `pshard` | 0 | FEC parity shards; both counts must be 1–255 with sum ≤256 when enabled; match the pair at both ends. Adds wire bandwidth and CPU. |
| `block` | Selected encryption mode | Highest-priority encryption alias. |
| `enc` | Empty | Lower-priority encryption alias described above. |
| `key` | Rejected | Use endpoint `key`/`key_env`. |
| `smux_write_queue` | 0 | Local outgoing smux queue size per carrier in frames, 1–1024. Zero uses 32 with `compact_carriers` and 1024 otherwise. A smaller queue reduces memory when a carrier has few concurrent streams. |
| `smuxbuf` | 33554432 | Aggregate smux receive budget per carrier, bytes. |
| `streambuf` | 16777216 | Per-stream advertised receive-window ceiling, bytes. |
| `smuxkalive` | 2 | Keepalive interval, **integer seconds**. |
| `smuxktimeout` | 30 | Idle/no-inbound-traffic keepalive timeout, integer seconds. |
| `smux_recovery_grace` | 0 | Extra negotiated carrier recovery budget, **integer seconds**, 0–120. Disabled by default; requirements and costs below. |
| `smux_keepalive_jitter_ms` | 0 | Optional +/- millisecond jitter on each smux keepalive interval; must be nonnegative and smaller than both the interval and the timeout minus the interval, expressed in milliseconds. The first probe always receives a randomized startup phase, including with zero steady jitter. |
| `pause_idle_updates` | `false` | Skip periodic KCP flushes while a carrier has no outstanding data, ACKs or window probes. Protocol work rearms the normal update timer. Useful on listeners with many mostly idle carriers. |
| `small_write_flush` | 0 | Immediate-flush exception for logical KCP writes at or below this byte threshold, 0–65535. Keeps the selected preset's bulk batching and ACK policy. Zero disables it. May be reloaded in place. |
| `write_batch_ms` | 20 | Paced data-frame batching-time ceiling, effective 1–1000 ms. |
| `ack_delay_max_ms` | 20 | Adaptive ACK delay ceiling, effective 1–20 ms. |
| `ack_timestamps` | `true` | Optional inner ACK timestamps for peer scheduling/directional queue estimates. |
| `credit_hints` | `true` | Optional expedited inner WINS stream credit; reliable smux UPD fallback remains. |
| `adaptive_buffers` | Follows endpoint `adaptive` | Independent boolean override for stream receive-window adaptation. |

| Preset | `nodelay` | `interval` (ms) | `resend` | `nocongestion` | `wdelay` | `acknodelay` |
|---|---:|---:|---:|---:|---|---|
| `normal` | 0 | 40 | 2 | 1 | true | false |
| `fast` | 0 | 30 | 2 | 1 | true | false |
| `fast2` | 1 | 20 | 2 | 1 | false | true |
| `fast3` | 1 | 10 | 2 | 1 | false | true |
| `manual` | 0–1 | 10–5000 | 0–2 | 0–1 | boolean | boolean |

Positive keepalive intervals and timeouts use whole seconds. The timeout must
exceed the interval. Zero selects the defaults. Mux buffers must be 1024 to
2,147,483,647 bytes and `streambuf` cannot exceed `smuxbuf`. Encryption and FEC
headers reduce the available MTU. Validation requires enough room for at least
50 bytes beyond their overhead. Recovery grace requires FEC disabled and a
migration-capable endpoint. Use a preserving outgoing peer and a
`shared_source` listener with compatible grace settings.

### Cipher selection

Cipher selection checks `kcp.block`, endpoint `enc` and `kcp.enc` in that order.
The first nonempty value wins. The default is `aes-128-gcm`. Use a matching cipher and shared key at both
ends. `none` and `null` both accept an empty key and provide no cipher
authentication. They use different packet layouts.

| Value | Meaning |
|---|---|
| `aes-128-gcm` | Authenticated AES-GCM with a 128-bit key derived from the configured secret. |
| `aes`, `aes-128`, `aes-192` | AES packet cipher with 256-, 128-, or 192-bit derived key respectively. |
| `salsa20`, `blowfish`, `twofish`, `cast5`, `3des`, `tea`, `xtea`, `xor`, `sm4` | Compatibility cipher choices. Both ends must use the selected mode. |
| `none` | Plain payload with the legacy nonce and CRC envelope. |
| `null` | Plain payload with no cipher envelope. |
