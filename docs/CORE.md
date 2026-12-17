# Embedding the tunnel core

Super-paqet forwards bytes and datagrams for the parent app. Keep the parent
app responsible for device routes, DNS, interface permissions, credential
storage, user policy, and any VPN protocol carried inside the tunnel.

| Host | Interface |
|---|---|
| Linux process supervisor | `super-paqet run --stdio` |
| Go program | `paqet/core` |
| Android or other gomobile host | `paqet/core/mobile` |

## Linux process control

Start `super-paqet run --stdio` with pipes. Send one JSON object per line and
read one reply per request. Standard output carries replies and standard
error carries diagnostic logs. The process starts idle so the app can
provide the initial configuration through the pipe.

```json
{"id":"status","method":"status"}
{"id":"prepare","method":"validate","config":{"peers":{"gateway":{"address":"192.0.2.2:29999","key":"replace-with-the-peer-key","sessions":1}},"forwards":[{"listen":"127.0.0.1:18080","peer":"gateway","target":"127.0.0.1:8080"}]}}
{"id":"start","method":"apply","if_revision":0,"config":{"peers":{"gateway":{"address":"192.0.2.2:29999","key":"replace-with-the-peer-key","sessions":1}},"forwards":[{"listen":"127.0.0.1:18080","peer":"gateway","target":"127.0.0.1:8080"}]}}
{"id":"stop","method":"shutdown"}
```

`config` accepts a complete configuration as a JSON object or a YAML string.
A JSON object uses the same keys as the file configuration. `validate` checks
the candidate without binding listeners or applying firewall rules. `apply`
starts the engine or uses its existing transactional reload. Optional
`if_revision` checks that the controller is updating the expected revision.
A successful apply advances the revision. Follow the
[reload guide](LIVE-RELOAD.md) for changes that require endpoint replacement
and affect existing connections.

```json
{"version":1,"id":"start","ok":true,"running":true,"degraded":false,"revision":1}
```

`running` means the local engine is active. The engine can establish outgoing
carriers lazily when traffic arrives. Errors use stable codes such as
`invalid_request`, `invalid_config`, `revision_conflict`, `startup_failed`,
and `apply_failed`. Replies never include the supplied configuration. The
existing `config validate` command provides detailed validation for a local
file. `shutdown` waits for local resource cleanup before replying. Closing
stdin also initiates teardown. The supervisor should continuously drain
stdout and stderr, close stdin, and wait for child exit.

Use inherited pipes for local control. A host that needs gRPC can translate
its operations into this protocol or call the embedded Go API.

## Go API

Provide `core.NewClient(factory)` with a factory that returns a
`net.PacketConn` for the supplied numeric peer address. The socket transfers
ownership to the core and uses `*net.UDPAddr` as packet metadata. Provide a
packet connection that accepts `WriteTo` calls to that address. The factory
must choose and protect the socket route before handing it over.

- `Apply(ctx, cfg)` validates, establishes and probes a carrier before
  publishing it. A failed replacement leaves the current carrier available.
  Editing only the opening timeout retains live streams.
- `DialContext(ctx, "tcp", target)` opens a TCP stream with half-close support.
  `DialContext(ctx, "udp", target)` opens a connected UDP flow with message
  boundaries. A short UDP read discards the rest of that datagram. An
  interrupted record closes the flow to preserve framing.
- The server resolves the target name. The host resolves the server address
  using its own network policy.
- `Ready()` is a local state snapshot. `Probe(ctx)` asks the peer to respond.
  `Reconnect(ctx)` asks the factory for a fresh socket and probes it before
  replacing the carrier. A successful carrier replacement closes the old
  streams so the parent app can reopen them.
- `Close()` cancels setup and releases the active carrier and streams.

The embedded client uses one KCP carrier per instance and multiplexes its
flows. Configure the listener with AES-128-GCM, the same key, FEC disabled,
and compatible packet framing. Select an MTU that fits the chosen underlay.
When importing this repository from another Go module, retain its local
KCP and smux replacements in the consuming module or build workspace.

## Android host integration

The binding package exposes `NewTunnel(PacketDialer)`, `Validate`,
`Apply`, `Ready`, `Probe`, `Reconnect`, `Open`, and `Close`. The app
can use a JSON object such as:

```json
{"server":"192.0.2.2:29999","key":"replace-with-the-peer-key","mtu":1350,"open_timeout_ms":10000}
```

Build Java bindings from `./core/mobile` with `gomobile bind -target=android`
in an Android SDK/NDK environment. Run blocking calls off the UI thread.
The app supplies a `PacketDialer` and connected `PacketSocket`. Socket calls
exchange one KCP datagram at a time, apply the requested deadlines, and
wake blocked calls on close. Input/output byte arrays are borrowed for
the duration of the callback. Avoid keeping references to wrappers in
their implementing adapters. [Go mobile binding guide](https://go.dev/wiki/Mobile)

For a `VpnService` host, apply `protect()` to its actual underlay socket
before the first exchange. Call `Reconnect()` on a network change and
`Close()` when the service stops or its permission is revoked. The
parent app owns the TUN descriptor and routes.
[Android VPN service guide](https://developer.android.com/develop/connectivity/vpn)

The Linux raw packet listener expects the server's TCP-shaped packet
envelope. A compatible adapter must handle that envelope outside the
portable core. The Linux AF_PACKET backend needs `CAP_NET_RAW`.
An ordinary app's `VpnService` provides a TUN interface and socket routing
controls. Direct compatibility with the raw listener depends on having a
suitable host transport.
[Linux packet socket manual](https://man7.org/linux/man-pages/man7/packet.7.html)
