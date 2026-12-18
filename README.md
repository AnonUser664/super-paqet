# super-paqet

Super-paqet forwards TCP streams and UDP datagrams through KCP. The Linux engine
can listen on several ports and forward through named peers in one process. It
supports a TCP-shaped raw packet underlay and native kernel UDP.

The portable client opens flows through a host-supplied packet transport.
Use it from Go or through mobile bindings. Use the Linux process and its
stdio control protocol when the parent needs listeners, multiple peer pools,
or local forwarding binds.

| Start here | For |
|---|---|
| [Configuration guide](docs/CONFIGURATION.md) | Complete field reference, ready-to-adapt server/client pairs and transport variants. |
| [Embedding guide](docs/CORE.md) | Linux stdio, Go API, and Android host integration. |
| [Deployment](docs/DEPLOYMENT.md) | Installing and operating a Linux instance. |
| [Benchmarks](docs/BENCHMARKS.md) | Measured throughput, memory use and open scale qualification. |
| [Documentation index](docs/README.md) | Architecture, diagnostics, reload, tests, and engineering history. |

## Run a server and client

Copy the [raw server](docs/examples/raw-server.yaml) and
[raw client](docs/examples/raw-client.yaml), then fill in the addresses,
interface, next hop and shared key environment variable. Use the
[native UDP pair](docs/CONFIGURATION.md#start-with-an-example) for a loopback
smoke test without raw sockets.

Validate each file on the machine that will run it. Then start the server
and client with their respective configurations.

```sh
super-paqet config validate -c conf.yaml
super-paqet run -c conf.yaml
```

Raw mode requires a suitable Linux Ethernet path and privileges for packet
sockets. When the engine manages its raw firewall rules, it also needs
firewall administration privileges. Make a request through a configured
forward to check the full path.

## Source and release status

The Linux source uses the Go version in [go.mod](go.mod). Build and test
commands, native dependencies, and test coordination are in [Testing](docs/TESTING.md).
See [status](docs/STATUS.md) for the recorded fleet and current release limits.
The repository includes local forks of KCP and smux. See [LICENSE](LICENSE)
and the corresponding dependency directories for their licenses.
