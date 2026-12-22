# Embedding the tunnel core

Use the Linux process when the host needs multiple listeners, peer pools or
local forwards. Use the embedded client when the host already supplies a
packet transport and wants TCP streams or UDP flows through one KCP carrier.
The parent app owns routing, DNS, interface permissions, credential storage
and VPN policy.

| Host interface | Configuration | Data path |
|---|---|---|
| `super-paqet run --stdio` | [Full engine schema](CONFIGURATION.md) | Linux process owns listeners, peer pools and configured forwards. |
| `paqet/core` | `core.Config` | One carrier over the host's `net.PacketConn`. |
| `paqet/core/mobile` | JSON object | One carrier over the host's `PacketSocket`. |

## Linux process control

Start `super-paqet run --stdio` without `-c` or `--check`. The process starts
idle. Send one JSON object per line. Read one reply per request on stdout and
drain diagnostic logs on stderr. Correlate replies by `id`, a string of up to
128 bytes. The field may be omitted when correlation is unnecessary.

```jsonl
{"id":"status","method":"status"}
{"id":"validate","method":"validate","config":{"peers":{"gateway":{"address":"127.0.0.1:31000","key_env":"PAQET_KEY","sessions":1,"max_sessions":1,"network":{"backend":"udp"}}},"forwards":[{"listen":"127.0.0.1:18080","peer":"gateway","target":"127.0.0.1:8080"}]}}
{"id":"apply","method":"apply","if_revision":0,"config":{"peers":{"gateway":{"address":"127.0.0.1:31000","key_env":"PAQET_KEY","sessions":1,"max_sessions":1,"network":{"backend":"udp"}}},"forwards":[{"listen":"127.0.0.1:18080","peer":"gateway","target":"127.0.0.1:8080"}]}}
{"id":"stop","method":"shutdown"}
```

Set `PAQET_KEY` in the child's environment and start the [UDP listener](examples/udp-server.yaml)
for this example.

| Method | Fields and behavior |
|---|---|
| `status` | Reports the local engine state and current revision. Starts at revision 0. |
| `validate` | Requires `config`. Prepares a full configuration without allocating tunnel binds or applying firewall rules. Raw discovery may perform a neighbor probe. |
| `apply` | Requires `config`. Starts the engine or applies a full replacement configuration using [transactional reload](LIVE-RELOAD.md). Optional unsigned `if_revision` guards against concurrent controller edits. |
| `shutdown` | Requests teardown and waits for cleanup before replying. Closing input also initiates teardown. |

`config` can be a JSON object or a quoted YAML string, with a 16 MiB decoded
limit. Replies contain `version` (currently 1), `id`, `ok`, `running`,
`degraded`, `revision`, and an optional `error` code. A successful first
apply commonly returns:

```json
{"version":1,"id":"apply","ok":true,"running":true,"degraded":false,"revision":1}
```

Error codes are `invalid_request`, `unexpected_argument`, `unknown_method`,
`invalid_config`, `revision_conflict`, `startup_failed`, `apply_failed` and
`shutdown_failed`. Configuration errors on the pipe omit source text. Use
`config validate -c FILE` for detailed local validation. Treat `running` as
local process state. Verify a forwarded payload for end-to-end readiness.
For remote control, a host can bridge its own RPC service to stdio.

## Embedded client configuration

| Go field | Mobile JSON key | Values and purpose |
|---|---|---|
| `Server` | `server` | Required numeric IP and nonzero port. IPv6 text uses brackets. The host resolves the server if needed. |
| `Key` | `key` | Required nonempty shared secret for AES-128-GCM. Match the listener. |
| `MTU` | `mtu` | Optional integer packet budget. Zero or omission selects 1350 bytes. Validation accepts 78–1500 bytes with the fixed cipher. Set 1232 for the matching native UDP example. |
| `OpenTimeout` | `open_timeout_ms` | Go duration or integer milliseconds on mobile. Zero or omission selects ten seconds. Positive values bound carrier setup and flow opens. |
| `PaddingBucket` | `padding_bucket` | Optional AEAD size quantum, zero or 64–2048 bytes. Match the listener before the first packet. Zero preserves current performance. |
| `WireRateBps` | `wire_rate_bps` | Optional final-wire byte rate covering every datagram and transport overhead. Zero disables it. |
| `WireJitter` | `wire_jitter_ms` | Optional independent per-datagram jitter. Go uses a whole-millisecond duration; mobile uses integer milliseconds. Zero disables it. |

```json
{"server":"127.0.0.1:31000","key":"replace-with-the-peer-key","mtu":1232,"open_timeout_ms":10000}
```

Mobile configuration accepts a single JSON object up to 16 KiB and rejects
unknown fields. Optional padding and final-wire shaping use the same KCP
implementation and listener settings as Linux. The embedded client uses AES-128-GCM, no FEC, one KCP carrier
and smux v2. Both endpoints need matching packet framing. Use the native UDP
listener with an ordinary UDP socket. A raw listener requires a host adapter
that supplies its TCP-shaped envelope.

## Go integration

Pin a checkout of this repository. Its Go module path is `paqet`. In the
consumer's `go.mod` or build workspace, select that checkout and its two
protocol forks. Dependency modules' own `replace` directives do not carry
into the consumer's main module.

```go
require paqet v0.0.0

replace paqet => ../super-paqet
replace github.com/xtaci/kcp-go/v5 => ../super-paqet/third_party/kcp-go
replace github.com/xtaci/smux => ../super-paqet/third_party/smux
```

This function opens the [native UDP listener](examples/udp-server.yaml) using an
unconnected packet socket. The caller owns the returned client and flow.

```go
import (
    "context"
    "net"
    "net/netip"

    "paqet/core"
)

func openTunnel(ctx context.Context, key string) (*core.Client, net.Conn, error) {
    factory := func(ctx context.Context, peer netip.AddrPort) (net.PacketConn, error) {
        var sockets net.ListenConfig
        return sockets.ListenPacket(ctx, "udp4", "0.0.0.0:0")
    }
    client := core.NewClient(factory)
    err := client.Apply(ctx, core.Config{
        Server: netip.MustParseAddrPort("127.0.0.1:31000"),
        Key: key,
        MTU: 1232,
    })
    if err != nil {
        client.Close()
        return nil, nil, err
    }
    flow, err := client.DialContext(ctx, "tcp", "127.0.0.1:8080")
    if err != nil {
        client.Close()
        return nil, nil, err
    }
    return client, flow, nil
}
```

The packet factory receives the numeric peer address. Apply socket protection
or network selection there before returning the socket. The core takes
ownership on successful handoff. Reads must identify the remote with
`*net.UDPAddr` metadata and writes must accept that address via `WriteTo`.
Use a family-appropriate socket for IPv6.

| Operation | Contract |
|---|---|
| `ValidateConfig` | Checks the embedded configuration without opening sockets. |
| `Apply` | Probes a new carrier before publishing it. Failed replacement preserves the existing carrier. A timeout-only edit keeps a healthy carrier and its streams. |
| `Ready` and `Probe` | `Ready` reports a locally open, previously probed carrier. `Probe` verifies live peer response. |
| `Reconnect` | Requests a fresh socket and probes before switching. A successful replacement closes old flows. Reopen them in the host. |
| `DialContext` | `tcp` returns a byte stream with `CloseWrite`. `udp` returns a datagram-preserving flow. A short UDP read discards the suffix. An interrupted frame closes the flow. |
| `Close` | Cancels setup and releases active sockets and flows. Create a new client to start again. |

## Android and mobile bindings

Generate bindings with `gomobile bind -target=android ./core/mobile` in a
configured Go mobile and Android toolchain. Call `mobile.Validate` for
configuration checks, and `NewTunnel(PacketDialer)` to create the host
adapter. Run blocking calls outside the UI thread.

The host implements `OpenPacketSocket(server, timeoutMilliseconds)` and
returns a connected `PacketSocket`. Read and write callbacks exchange one
complete KCP packet per call and borrow buffers only for the callback.
Socket deadline callbacks receive **absolute Unix milliseconds**, where
zero clears the deadline. Close must wake blocked operations. For the returned
application flow, `SetReadTimeout` and `SetWriteTimeout` instead accept
**relative milliseconds**, with zero clearing the deadline. `CloseWrite` is
available on TCP flows.

In a `VpnService` host, protect the underlay socket before sending and keep the
TUN descriptor and routing policy in the parent. Call `Reconnect` after a
network change and `Close` on service shutdown. The portable core exchanges
KCP datagrams. Android and Windows host integration still needs a compatible
underlay adapter and platform-specific validation.
