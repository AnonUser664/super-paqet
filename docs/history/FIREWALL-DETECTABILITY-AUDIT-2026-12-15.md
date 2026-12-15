# Firewall-detectability audit of `super-paqet`

**Date:** 2026-12-15
**Scope:** read-only review of the repository; no code, configuration or firewall changes were made. Reviewed the transport contract, packet encoder/decoder, KCP/smux configuration, engine/firewall code and the historical deployment snapshots in `docs/deployed/`. The report distinguishes **current wire behavior** from **recommended changes**; the recommendations are not yet implemented.

---

## 1. Executive summary

`super-paqet` is a **raw-TCP-shaped datagram tunnel**, not a TCP connection. KCP supplies reliability, while the outer Ethernet/IP/TCP headers are fabricated. That design is the source of both its strength and most of its detectability.

The largest detection risks, in order of likely impact:

| Priority | Finding | Why it is detectable |
|---|---|---|
| **Critical** | No real outer TCP handshake or state machine | Every tunnel begins with data packets carrying no preceding SYN/SYN-ACK/ACK. Sequence, acknowledgment, timestamp, window and options fields are fabricated and inconsistent with any real TCP stack. |
| **Critical** | Deployed configurations use `enc: 'null'` | KCP headers, smux framing, opening-control metadata, target hostnames and inner application bytes (including TLS ClientHello/SNI and HTTP) are visible in plaintext on the outer TCP payload. |
| **Critical** | Deployed flags are `SA` (`SYN+ACK`) on every packet | Every packet looks like a SYN-ACK with SYN options and `seq` cycling through `1..8`; this is a very strong protocol anomaly and can look like a stream of half-open/retransmitted connections. |
| **High** | Fabricated sequence/ack/timestamp arithmetic | Sequence increases by 128 per packet regardless of payload size; acknowledgment does not acknowledge received bytes; timestamps advance by packet count rather than time and never echo the peer; initial values derive from truncated wall-clock time. |
| **High** | Fixed/non-TCP-consistent headers | Constant TCP window `65535` despite SYN window scale `8`; DSCP EF/TOS `184` on every packet; fixed TTL 64; IPv4 DF with ID 0; IPv6 flow label 0; fixed TCP options; no ECN negotiation. |
| **High** | Timing and traffic-shaped fingerprints | KCP interval / write-batching / ACK delays create regular bursts; no jitter or padding; periodic smux keepalives; deterministic retry/backoff patterns; multiple persistent carriers to the same fixed IP and port. |
| **Medium-high** | No active-probe/connection-lifecycle behavior | Pure SYN or ACK probes receive no SYN-ACK/RST/response; the endpoint behaves like a filtered port, not like a listening TCP service. There is no FIN/RST lifecycle. |
| **Medium-high** | NAT/conntrack interaction | Local `notrack` rules hide packets from the host conntrack, but an upstream/CGNAT firewall sees out-of-state TCP packets. Stateful NAT/firewalls may classify them as `INVALID`, drop them, or time the flow out unexpectedly. |
| **Medium** | Payload format and sizes | Default KCP MTU 1350 gives unusual segment sizes; small encrypted control/ACK packets and full-size data packets form an application-revealing distribution. AEAD payloads are high-entropy but are not framed as TLS, HTTP, QUIC, or another common protocol. |
| **Medium** | Endpoint/topology pattern | Port `29999`, static VPS IPs, multiple carriers per peer, four sessions per country and long-lived flows make the traffic easy to cluster and block as a single service. |

The repository already documents that packet timing, rate, retransmission and byte-format equivalence change detectability and that local benchmarks do not establish censorship behavior in `docs/TRANSPORT.md`. That is an important qualification: the recommendations below should be validated with packet captures and real-path tests, not assumed to defeat every Iranian firewall product.

---

## 2. Current wire fingerprint inventory

### 2.1 Ethernet / IP envelope

From `internal/socket/codec_linux.go`, `internal/socket/send_handle.go`, and `internal/socket/raw_linux.go`:

| Layer | Current value | Detection concern |
|---|---|---|
| Ethernet | Selected local MAC as source; next-hop MAC as destination | Normal. No obvious tunnel-specific Ethernet signature. |
| IPv4 TOS/DSCP | `184` (`0xB8`), i.e. **DSCP EF / Expedited Forwarding**, ECN bits 0 | Unusual for general end-host traffic. Many ordinary TCP flows use TOS 0; EF marking may be remarked, queued differently, or used as a classifier clue. |
| IPv4 TTL | `64` | Normal for Linux but fixed for all packets and all OS profiles. |
| IPv4 flags/ID | DF set, ID field left 0 | Modern Linux often uses DF/ID 0, so not by itself conclusive, but combined with other anomalies it is part of a synthetic-header fingerprint. |
| IPv6 traffic class | `184` | Same DSCP EF anomaly. |
| IPv6 hop limit | `64` | Normal but fixed. |
| IPv6 flow label | **0** | Real Linux/most stack traffic frequently has a nonzero random flow label per flow. A permanently zero flow label is a weak but real fingerprint. |
| Checksums | Computed correctly by gopacket/encoder | No obvious checksum bug; checksum correctness is good. |
| Packet size | KCP MTU default/min configured `1350` | Max outer TCP payload is ~1350 rather than common Ethernet MSS values (e.g. 1448 with timestamps or 1460 without). Repeated exact/near-MTU sizes are a tunnel clue. |

### 2.2 TCP header and fabricated state

The central logic is `SendHandle.buildTCPHeader` in `internal/socket/send_handle.go` and `encodeHeader` in `internal/socket/codec_linux.go`.

#### Default `PA` behavior

* Flags: `PSH+ACK` on every packet by default (`conf.TCP.setDefaults`).
* Window: always `65535`, never reduced or updated.
* TCP timestamp option present on every non-SYN packet:
  * `tsVal = initial_time + (counter >> 3)`
  * `tsEcr = tsVal - (counter % 200 + 50)`
  * Timestamp value does not advance with elapsed time when idle; it advances only with packet count.
  * `tsEcr` is synthetic and does not echo the peer's timestamp.
* Sequence/ack:
  * `Seq = initial_time + (counter << 7)`
  * `Ack = Seq - (counter & 0x3ff) + 1400`
  * Sequence advances by 128 per packet regardless of actual payload length.
  * A payload larger than ~128 bytes overlaps the next fabricated sequence range; `docs/TRANSPORT.md` explicitly notes this limitation.
  * Sequence/ack have no relationship to received bytes or the remote peer's sequence space.
* Options: `NOP, NOP, Timestamp` (12 bytes of options; TCP header length 32 bytes).
* Initial seed `initial_time` is `uint32(time.Now().UnixNano() / 1e6)` — the lower 32 bits of Unix epoch milliseconds, shared by a `SendHandle` and its atomic `counter`.

#### SYN branch (`S` flag)

* SYN options: MSS `1460`, SACK permitted, Timestamps, NOP, Window Scale `8`.
* `Seq = 1 + (counter & 0x7)` → only 1–8.
* `Ack = 0` unless the configured flags also include ACK, in which case `Ack = Seq + 1`.
* SYN timestamp: `tsVal` from the same counter scheme, `tsEcr = 0`.
* If `SA` is configured on every packet (as in the deployed snapshots), **every packet uses the SYN branch**: SYN options and tiny cycling sequence numbers on every packet, with `SYN+ACK` flags. That is not a valid TCP conversation and is an especially strong fingerprint.

#### Additional state issues

* The counter/seed is shared across conversations in a `SendHandle`; in fanout mode the packet encoder is shared (`SharePacketEncoder`). Different clients/flows can therefore share or correlate counter progression.
* The TCP window never follows received/in-flight data.
* The SYN advertises window scale 8, but there is no negotiation and the later window field is a constant `65535`; a stateful observer sees an impossible/static window.
* Every ordinary packet has PSH set (`PA`). Real bulk TCP normally has PSH on selected segments, not every segment; pure ACKs have no payload and no PSH.
* No FIN/RST teardown packets are generated as part of a connection lifecycle.
* `decodeFrame` / `RecvHandle` only extract source address/port and TCP payload. They discard flags, sequence, acknowledgment, timestamps, window and options, so the receive path currently cannot maintain a TCP receiver state machine. The pcap path also drops zero-payload frames (`recv_handle.go`), which matters for a synthetic handshake/ACK exchange.

### 2.3 Payload and inner protocol

* Default encryption in current code is `aes-128-gcm` (`internal/engine/config.go`, `internal/conf/kcp.go`), which encrypts the KCP datagram with a per-packet random nonce. That hides KCP/smux structure well.
* However, **all historical deployment snapshots in `docs/deployed/*.yaml` use `enc: 'null'`** for listeners and peers. In null mode:
  * The KCP header is visible: conversation ID, command/opcode, fragment, window, timestamp, sequence, unacknowledged number, length.
  * smux framing and stream state are visible.
  * Inner control messages from `internal/protocol/protocol.go` are visible: MAGIC `0x50`, VERSION `0x01`, type byte, length, and for target opening requests the target hostname/port.
  * The forwarded application stream is visible too (e.g. TLS ClientHello/SNI, HTTP request lines, or the existing Xray/Reality handshake). That makes DPI classification trivial compared with AEAD output.
* Even with AEAD enabled, the outer payload is just random-looking bytes with no TLS/HTTP/QUIC record framing. A firewall that blocks “high-entropy unknown TCP protocol” or uses protocol whitelisting can still flag it.
* No payload padding or fixed-size policy. Small control frames and full-MTU data frames produce a distinctive size distribution.
* Opening handshake (`PTCPF`, `PTCP3`/`PUDP3`, request ID, commit byte) adds several small payload packets at session start; under null encryption these are directly readable.

### 2.4 Timing, concurrency and lifecycle

From `internal/tnet/kcp/kcp.go`, `third_party/kcp-go`, `internal/engine/adaptive.go`, `internal/engine/opening.go`, `internal/engine/peer.go`:

* KCP default mode is `fast3` in code (`nodelay=1`, interval `10ms`), while deployed snapshots use manual `interval: 30ms`; write batching defaults to `20ms`; ACK delay ceiling is `20ms`.
* KCP update/ACK behavior and batching create periodic packet trains rather than organic application timing.
* ACK timestamps/credit hints are disabled in deployed configs; that is fine functionally but does not change the outer fingerprint.
* smux keepalive defaults to a fixed interval (2 seconds in common configs; engine sets a timeout ceiling); periodic small keepalive frames are visible in timing and, under null encryption, in content.
* Multiple carriers (`sessions: 4`, `max_sessions: 4`) are established together; startup bursts and reconnects are not strongly randomized.
* Path recovery probes/retries use fixed intervals (`stalled_after: 10s`, `retry_interval: 15s`, deterministic exponential backoff in code), which can produce recognizable periodic flows.
* Default client source ports are selected from `32768..65535` in `internal/socket/socket.go` and `internal/engine/engine.go`; Linux’s usual ephemeral range often ends at `60999`, so the upper part of this range can be slightly unusual. The deployed snapshots also spread traffic across several fixed backend IPs, each with four source-port carriers.
* Server deployment uses `shared_source: true` and multiple KCP conversations on the same tuple; client deployments use four independent source ports. Under plaintext that exposes multiple KCP conversations on one tuple; with a future TCP state machine, shared-source lanes must share one outer TCP sequence space or be separated onto distinct tuples.

### 2.5 Firewall, NAT and active probing

From `internal/engine/firewall.go`:

Owned rules per address family install:

* raw `PREROUTING` → `CT --notrack` for inbound packets to the tunnel address/port;
* raw `OUTPUT` → `CT --notrack` for outbound packets from the tunnel source port;
* mangle `OUTPUT` → drop local kernel TCP RST packets from the tunnel source port;
* filter `INPUT` → drop packets to the tunnel port.

Consequences:

* Local kernel TCP stack is prevented from replying with RST/SYN-ACK, which is intentional.
* The host firewall rules are scoped and do not by themselves reveal the traffic externally, but the endpoint presents no normal TCP response to a SYN probe. A port scan sees a filtered/dropped port rather than a normal listening service.
* Upstream NAT/conntrack firewalls see SYN-less TCP payload packets. Many stateful firewalls mark them `INVALID` or fail to establish a NAT mapping until a real SYN is seen; this is both a reliability risk and a detection/blocking risk in Iranian ISP/CGNAT environments.
* No ICMP/error response is generated by the tunnel process; no FIN/RST lifecycle; no deliberate active-probe disguise.

---

## 3. How these map to likely Iranian filtering behavior

Without claiming a specific vendor, the traits above align with several common censorship/filtering mechanisms:

1. **Stateful TCP validation / conntrack filters**
   * Drop or rate-limit TCP segments that do not belong to an observed SYN/SYN-ACK/ACK connection.
   * Drop `INVALID` conntrack packets, especially at CGNAT/NAT boundaries.
   * Expect sequence/ack numbers to advance with payload and windows to track advertised flow control.
   * `super-paqet` currently violates all of these.

2. **TCP anomaly/header DPI**
   * Flag SYN/ACK flags on every packet (`SA` profile), SYN-less data, tiny SYN sequence numbers, constant window, impossible timestamp/ack progression, DSCP EF on every packet.
   * A real handshake plus a plausible OS fingerprint removes most of these signals.

3. **Protocol/entropy classification**
   * Plaintext KCP + smux + control metadata under `enc: 'null'` is directly signature-able; at minimum enable AEAD.
   * Even with AEAD, an unknown high-entropy protocol on a nonstandard port can be blocked by whitelist or “unknown TCP” heuristics; TLS-like framing or a real TLS/HTTP/QUIC outer envelope is stronger.

4. **Traffic-shape and behavioral classifiers**
   * Periodic KCP/smux packets, full-MTU segment trains, fixed keepalives, deterministic reconnect cadence and long-lived multiple carriers to one IP/port make flows easy to cluster.
   * Adding real TCP lifecycle and jittered pacing, keeping flows fewer/longer-lived or making them close realistically, and avoiding always-full-size frames reduces this.

5. **Active probing**
   * A censor can send a SYN or probe and observe that nothing responds. That is weaker than a real service. If you add a handshake, avoid creating an obviously synthetic SYN-ACK; a stateless SYN-cookie-like response plus bounded state, or a real decoy TLS service, is preferable.

6. **Endpoint reputation/blocking**
   * Fixed VPS IPs and port `29999` are easy to block or throttle independently of DPI. Standard ports (`443`, `80`, `8443`), multiple endpoints and fallback paths reduce blast radius; they do not fix packet-level fingerprints by themselves.

---

## 4. Recommended changes, prioritized

### Phase 0 — immediate, low-risk configuration changes (no code changes required)

These are the fastest improvements, assuming both ends and the running config are updated consistently and validated.

1. **Stop using `enc: 'null'`**
   * Use `aes-128-gcm` (or another existing AEAD/cipher) on both client and server.
   * Verify `kcp` key/key_env resolution and MTU/overhead; the default 1350 MTU leaves room for AEAD overhead, but check the actual `kcp` block.
   * This alone hides KCP/smux structure, opening metadata, target hostnames and inner TLS/HTTP bytes from passive DPI.

2. **Stop using `local_flag: [SA]` / `remote_flag: [SA]` on every packet**
   * The deployed `SA` profile is arguably the most extreme header anomaly: every packet is a SYN-ACK with SYN options and a sequence in `1..8`.
   * Use `PA` or `A` (test both) for normal traffic; avoid cycles containing `S`, `F`, `R`, `U`, `E`, `C`, `N` unless they are tied to a real handshake/profile.
   * This is only a partial fix because the underlying sequence/timestamp/options logic remains synthetic.

3. **Reduce conspicuous topology**
   * Prefer a common outer port such as `443`, `8443` or `80` where it does not conflict with a real local service; avoid `29999` if the port choice is free.
   * Consider fewer persistent carriers per peer (`sessions`) initially; four long-lived carriers per backend is not necessarily bad, but fewer flows reduce clustering and resource exposure. Do not disable recovery blindly; measure tradeoff.
   * Prefer source ports within the host’s actual ephemeral range (e.g. adjust allocator/config toward `32768..60999`) rather than using the whole `32768..65535`.
   * Keep FEC off (deployed configs already do); FEC headers/overhead create another recognisable pattern.

4. **Validate the deployed config is really what is running**
   * The snapshots in `docs/deployed/` all show `enc: 'null'` and `SA`; confirm live configs before rolling changes, and update servers/listeners before clients if compatibility matters.

### Phase 1 — make the outer TCP envelope plausible (highest-impact code work)

Add an opt-in wire profile (preserve the existing baseline as a compatibility/test mode, since `docs/TRANSPORT.md` says the current timestamp/sequence progression is regression-tested).

1. **Implement a real outer TCP handshake and lifecycle per carrier/tuple**
   * Client: `SYN` → receives `SYN-ACK` → `ACK` → data.
   * Server: validates SYN, sends `SYN-ACK` with a random ISN, completes ACK; bounded/stateless cookie preferred.
   * Track both directions’ sequence/ack state.
   * Data packets advance `SEQ` by actual TCP payload bytes; `ACK` reflects received bytes from the peer; send pure ACKs where appropriate.
   * Close with `FIN`/`ACK` (and `RST` only in realistic error cases).
   * Avoid kernel RST/SYN-ACK interference; keep the existing `INPUT`/RST suppression rules, but ensure the userspace handshake runs before KCP consumes payload.
   * Handle zero-payload control packets in both raw and pcap receive paths (`decodeFrame` currently discards no-payload frames in the pcap path and does not expose header metadata).

2. **Choose one or more realistic OS/TCP fingerprints**
   * For Linux 6.x-like TCP:
     * random 32-bit ISN from CSPRNG (not `time`/packet counter);
     * SYN options in realistic order: MSS, SACK permitted, Timestamp, NOP, Window Scale (with a realistic scale, not necessarily 8);
     * subsequent packets only carry options negotiated in the handshake (Timestamp if negotiated, SACK blocks only when relevant);
     * realistic initial/ephemeral window and window scaling consistent between SYN and data; update advertised window as data is unacknowledged;
     * realistic window, TCP option padding (EOL/NOP) and header length;
     * PSH only on last/appropriate segments, pure ACK packets with no payload for acknowledgments;
     * ECN flags only if negotiated; do not set `NS/ECE/CWR/URG` casually.
   * Make the profile selectable (e.g. Linux, Windows, generic) and consistently used by both ends.
   * Avoid per-packet SYN or flag-cycle behavior in the stealth profile.

3. **Fix counters/timestamps**
   * Do not derive sequence numbers from truncated Unix epoch milliseconds.
   * Do not advance timestamps by packet count; use a real millisecond clock since connection start plus a random offset, and set `TSecr` to the peer’s most recent `TSVal`.
   * Do not share one global counter across unrelated flows/clients; maintain per-connection state, keyed by tuple/conversation.
   * Ensure no sequence overlap: sequence advancement must account for the full payload length.

4. **Align IP headers with the chosen fingerprint**
   * Default TOS/DSCP `0` (or configurable realistic values), not always EF/184.
   * Random/nonzero IPv6 flow label per flow if mimicking Linux.
   * Realistic IPv4 ID behavior for the selected OS/path.
   * Keep TTL/hop limit realistic; do not hardcode a universal tunnel signature.

5. **Fix segment sizes and padding**
   * Align KCP MTU / outer TCP segment size with a realistic MSS and header profile. For example, with Ethernet + IPv4 + TCP timestamps, a 1500-byte IP packet has max TCP payload ~1448; the current 1350 default is safe and conservative but still unusually small and constant. Choose a documented profile and test frame/MTU limits.
   * Coalesce or pad small KCP/smux control packets so the outer payload-size distribution does not expose constant small control frames; pad small handshake/opening records if needed.
   * Consider length-bucket padding if the ISP’s classifier uses size distributions. Tradeoff: bandwidth and latency.

6. **Handle shared-source correctly**
   * With multiple KCP lanes on one tuple (`shared_source: true`), either:
     * expose one outer TCP connection/sequence space to the peer and multiplex KCP lanes inside it, or
     * use distinct source ports/tuples per carrier so each has an independent valid TCP state.
   * Otherwise a receiver will see interleaved sequence spaces on one apparent TCP connection, which is itself an anomaly.

### Phase 2 — payload camouflage and timing

1. **Outer payload framing/mimicry**
   * Minimum: always AEAD; consider a configurable outer framing layer that resembles a common protocol:
     * TLS record layer (5-byte record headers with realistic lengths, TLS 1.3-like handshake/record sizes); ideally a real TLS handshake with a realistic ClientHello/SNI/ALPN and certificate, or at least consistent record framing.
     * HTTP/2 or HTTP/1.1-like segmentation if appropriate.
     * Real TLS is stronger than fake TLS records because active probes and stateful DPI can validate handshake behavior.
   * Avoid leaving a custom `MAGIC 0x50 0x01` header visible; encryption hides it, but padding/coalescing also hides its packet-size signature.
   * Choose realistic cipher overhead/record sizes; random nonces are good for indistinguishability, but a bespoke “random bytes” payload is still not TLS/HTTP.

2. **Timing and traffic shaping**
   * Add optional randomized pacing/jitter around KCP output and ACK coalescing; avoid a strict 10/20/30 ms periodic lattice.
   * Randomize smux keepalive phase/interval or make idle behavior resemble TCP keepalive/close behavior.
   * Add jitter to startup carrier creation, reconnect backoff and recovery probes so multiple clients do not show synchronized bursts.
   * Avoid always sending full-MTU bursts; shape bursts according to measured application behavior.
   * Keep `ack_delay_max_ms`, `write_batch_ms` and KCP interval tunable for the stealth profile, but measure latency/throughput cost.

3. **Active probing and decoys**
   * With a real handshake, decide how the server behaves to arbitrary SYN probes: a normal listening-service SYN-ACK is less suspicious than silence, but must not allocate unbounded state. Use bounded state/stateless cookies and authentication after handshake.
   * Keep invalid packets from causing ICMP/RST responses or log-visible side channels.
   * Consider a real TLS/HTTP decoy listener on the same IP/port or a fallback path if the tunnel port is probed.
   * Multiple endpoints/ports and recovery paths reduce single-IP blocking risk, but should be part of deployment design rather than a replacement for packet realism.

---

## 5. Suggested architecture/code map for later implementation

If you implement a stealth wire profile, the main touch points are:

| Area | Files | Work |
|---|---|---|
| TCP frame encoding | `internal/socket/send_handle.go`, `internal/socket/codec_linux.go` | Replace global counter/time fabrication with per-flow TCP state; configurable TOS/DSCP, IPv6 flow label, options, window, sequence/ack/timestamp logic; padding. |
| Receive/decoding | `internal/socket/codec_linux.go`, `internal/socket/recv_handle.go`, `internal/socket/raw_linux.go` | Decode and expose TCP flags/seq/ack/options/timestamps; accept zero-payload SYN/ACK/ACK/FIN; track per-tuple receive state. |
| Connection orchestration | `internal/socket/socket.go`, `internal/tnet/kcp/dial.go`, `internal/tnet/kcp/listen.go`, `internal/engine/peer.go`, `internal/engine/opening.go` | Add handshake/state lifecycle around each carrier; handle shared-source sequencing; close with FIN/RST. |
| Config profiles | `internal/conf/tcp.go`, `internal/conf/network.go`, `internal/engine/config.go`, `internal/conf/prepare.go` | Add `wire_profile`/handshake/options/OS-profile/padding/timing fields while preserving baseline defaults/tests. |
| Timing | `internal/engine/adaptive.go`, `internal/tnet/kcp/kcp.go`, third-party smux/kcp knobs | Add jitter, coalescing, randomized keepalive/reconnect phase; avoid fixed cadence. |
| Firewall/NAT | `internal/engine/firewall.go`, docs | Verify interactions with handshake/cookie traffic, local kernel suppression, upstream conntrack/NAT; document external firewall requirements. |
| Payload framing | new socket/tnet wrapper, `internal/tnet/kcp/kcp.go` | Optional TLS-record/real-TLS-like outer framing; AEAD already available. |
| Docs/tests | `docs/TRANSPORT.md`, `docs/CONFIGURATION.md`, `internal/socket/*_test.go`, `scripts/netns_bench.py` | Golden captures for baseline and stealth profiles; stateful firewall/NAT/DPI surrogate tests; active-probe tests. |

**Compatibility note:** `docs/TRANSPORT.md` explicitly treats the current SYNs/options/sequence/timestamps as the tested baseline. Keep the legacy encoder as a profile/default so existing packet-capture regression tests and interoperability remain valid, and make the realistic mode opt-in per endpoint pair. Sending different profiles on two ends would break the wire contract; both endpoints must agree, and mixed old/new deployments need explicit capability negotiation or a staged rollout.

---

## 6. Validation plan before claiming reduced detectability

1. **Packet-level golden tests**
   * Capture both directions with `tcpdump`/`scripts/netns_bench.py --capture`.
   * Assert: handshake order, no SYN-less data, sequence advances by payload bytes, ACK echoes peer state, timestamps progress with clock/echo correctly, options match profile, window is coherent, no overlap, realistic sizes, flags lifecycle, no plaintext KCP metadata when encrypted.

2. **Stateful firewall/NAT surrogate**
   * In disposable network namespaces, test against:
     * conntrack rules dropping `INVALID` TCP state;
     * `MASQUERADE`/DNAT with conntrack;
     * stateful `ESTABLISHED,RELATED` + NEW rules;
     * strict TCP flag/options filters;
     * idle-timeout behavior.
   * Existing `scripts/netns_bench.py` and `scripts/stress_links.py` are suitable harnesses; respect the test-lock coordination requirement from `AGENTS.md` before running tests.

3. **DPI-surrogate inspection**
   * If available in the environment: Suricata/Zeek/nDPI/`tshark` feature extraction; compare against real host TCP traffic to the same destination.
   * Look specifically for:
     * `enc:null` plaintext KCP/smux/SNI visibility;
     * SYN-less/first-packet behavior;
     * `SA` flags and sequence cycling;
     * DSCP EF, MTU 1350, fixed window/options;
     * packet-size and inter-arrival distributions;
     * keepalive/burst cadence;
     * port/IP clustering.

4. **Active-probe and failure tests**
   * Send SYN, ACK-only, garbage, replayed valid-looking packets, and port scans; verify intended response/no response, no unbounded state, no RST leakage.
   * Test process restart/SIGKILL firewall cleanup remains correct with the new lifecycle.

5. **Real Iranian path measurement**
   * Use multiple ISPs/paths and compare before/after against a control (e.g. existing Xray/TLS path) and across time of day.
   * Measure packet loss, retransmission, latency/jitter, stall frequency, throughput, connection open success, and IP/port reachability.
   * Treat any result as evidence for the tested paths/profiles only, consistent with the repository’s own qualification caveats.

---

## 7. Bottom line

The most valuable first changes are not exotic crypto or new transports:

1. **Enable AEAD encryption on the deployed configs** — currently `enc: 'null'` exposes KCP/smux and inner application metadata.
2. **Eliminate the `SA`-on-every-packet profile** — it is a blatant TCP anomaly.
3. **Implement a real, random-ISN TCP handshake and sequence/ack/window/timestamp state machine per outer carrier**, with realistic OS options and no SYN-less data.
4. **Normalize IP/TCP fields** (DSCP, IPv6 flow label, window scaling, options, flags, MTU/sizes, padding).
5. **Add jitter, coalescing and irregular timing**, and avoid obvious fixed-port/multi-carrier patterns where operationally possible.
6. **Optionally add TLS-like or real-TLS outer framing** as a stronger second layer of protocol camouflage.

The current implementation is intentionally optimized for raw-packet KCP performance and preserves an upstream-derived packet contract. A separate opt-in “stealth/fingerprint-realistic” profile is the cleanest way to improve firewall detectability without discarding the existing tested transport.
