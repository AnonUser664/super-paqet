# Transport and interoperability

## Outer transport

Raw mode carries an independent KCP datagram in each Ethernet/IP/TCP-shaped
packet. The selected interface supplies the source MAC and the next hop
supplies the destination MAC. Port guards reserve tuples. KCP handles
delivery, retransmission and ordering. The optional outer handshake adds
lifecycle frames.

The current default is `profile: linux`, `handshake: false`, `local_flag: [SA]`,
`remote_flag: [SA]`, `framing: raw` and `padding: 0`. Together with the default
AES-128-GCM cipher this hides KCP content without adding stealth-shaping delay
or bandwidth. TLS-record framing and outer padding remain explicit compatibility
options. The two sides need compatible framing and padding. Use the actual peer configuration when
interoperating with archived builds. In the recorded mixed-version test the
compatible configuration used the legacy profile, raw framing and zero
padding. [Mixed-version recovery evidence](history/SCALE-2026-12-16.md#mixed-version-recovery)

Native UDP carries the same KCP and mux layers over kernel UDP sockets. Use
native UDP on both sides of that path. An inner UDP forward can use either
outer backend.

## Inner contract

Both endpoints need matching cipher/key and compatible KCP and smux framing.
Raw `tls` framing adds a record header. The KCP cipher supplies any encryption.
`none` retains legacy nonce/CRC framing and `null` omits it. Optional authenticated
`padding_bucket` sizing and final-wire shaping apply after FEC/encryption to data,
feedback, retransmissions and parity on raw, UDP and embedded paths. FEC is optional
on compatible independent raw endpoints. Set the same shard counts at both
ends. Optional ACK timestamps and credit hints change inner metadata.
Reliable smux credit updates remain available. Raw data-bearing outer flow
transitions are staged until packet authentication succeeds, so invalid input
cannot mutate sequence/timestamp/window state before KCP dispatch. Control-only
outer handshake frames retain their separate explicit compatibility behavior.

The engine supports single-attempt TCP/UDP opens and retryable openings with
receipts and an explicit commit. A retryable opening reuses its request
identity. Once committed, traffic is carried normally and a later transport
failure requires reopening. UDP uses length framing within its smux stream.
Both sides must support this project's extensions for directional EOF and
abort handling. The embedded API uses the single-attempt opening contract.

## Recovery

Opt-in source-tuple recovery verifies a replacement path. Preserving recovery
can move the same logical KCP carrier and smux session to a fresh physical
tuple when the remote listener still owns that state. Restarting a listener,
replacing its wire settings, or restarting the target app interrupts the
affected flows. A passing control probe should be followed by verified
application bytes. See [settings](CONFIGURATION.md#verified-source-tuple-recovery).
