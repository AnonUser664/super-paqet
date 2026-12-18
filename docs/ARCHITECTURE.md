# Architecture and ownership

One Linux engine owns incoming listeners, outgoing peer pools and local
forwarding sockets. A peer can open several KCP carriers. Each carrier has
one smux session, and each TCP connection or UDP flow uses a separate smux
stream. The portable client exposes those streams directly over one
host-provided packet socket. [Embedding guide](CORE.md)

```text
application → TCP or UDP forward → peer pool → smux → KCP → packet driver
                                                             │
target      ← listener relay     ← listener  ← smux ← KCP ←───┘
```

| Source | Responsibility |
|---|---|
| [cmd](../cmd/) | Linux CLI, configuration validation and process control. |
| [internal/engine](../internal/engine/) | Admission, peer pools, flow opening/relay, recovery, resource ownership, reload and metrics. |
| [internal/conf](../internal/conf/) | Packet settings and KCP validation. Engine endpoint preparation supplies its own defaults. |
| [internal/socket](../internal/socket/) and [internal/tnet/kcp](../internal/tnet/kcp/) | Packet capture/injection, listener fanout, packet routing and transport adapters. |
| [internal/protocol](../internal/protocol/) | Inner opening controls, target encoding and datagram framing. |
| [core](../core/) | Portable client, socket factory and mobile bridge. |
| [KCP](../third_party/kcp-go/) and [smux](../third_party/smux/) | Reliable transport and stream multiplexing. |

## Resource lifetime

The engine prepares and stages a complete configuration before publishing a
new route view. TCP accepts retain their selected target and peer; UDP source
tuples retain their flow until idle expiry or closure. Peer removal closes its
carriers and streams. A listener owns its admission counters and capture
workers. Session limits operate separately from stream limits. Compact
carriers reduce initial storage for high-count listener workloads.

Packet capture can be shared across conversations. In raw packet mode,
receive fanout follows the kernel flow hash. With `balance_transmit` a
listener can choose an independent output worker for each accepted carrier.
Linux endpoint resources also own any reserved raw ports and firewall rules.
[Reload behavior](LIVE-RELOAD.md)

## Flow lifetime

An opening exchanges target status before relaying bytes. The retryable
opening variant uses a receipt, request identity and commit to cap duplicate
target setup. A healthy TCP relay preserves directional EOF so the opposite
direction can complete. UDP flows preserve message boundaries and expire
when idle. The embedded client publishes a replacement carrier after probing
it, and callers reopen flows when that carrier replaces an old one.

KCP controls ordering, recovery and send windows. Smux controls stream
buffers and flow control. Match wire and cipher settings across endpoints.
For the wire contract see [Transport](TRANSPORT.md).
