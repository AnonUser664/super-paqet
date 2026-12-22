// Package mobile exposes primitive values and opaque flow handles for
// gomobile-style bindings. The host provides the underlay transport.
package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/netip"
	"strings"
	"time"

	"paqet/core"
)

// PacketSocket transports one complete KCP packet per call. Close must wake
// blocked calls. A zero deadline clears the corresponding socket timeout.
type PacketSocket interface {
	ReadPacket(dst []byte) (int, error)
	WritePacket(payload []byte) (int, error)
	SetReadDeadline(unixMilliseconds int64) error
	SetWriteDeadline(unixMilliseconds int64) error
	Close() error
}

// PacketDialer opens a connected packet transport for the requested endpoint.
// The host applies network selection and VPN socket protection before returning.
// It must bound the call by timeoutMilliseconds.
type PacketDialer interface {
	OpenPacketSocket(server string, timeoutMilliseconds int64) (PacketSocket, error)
}

// Tunnel controls one embedded client.
type Tunnel interface {
	Apply(configJSON string) error
	Ready() bool
	Probe() error
	Reconnect() error
	Open(network, target string) (Flow, error)
	Close() error
}

type tunnel struct{ client *core.Client }

func NewTunnel(dialer PacketDialer) (Tunnel, error) {
	if dialer == nil {
		return nil, errors.New("packet dialer is required")
	}
	client := core.NewClient(func(ctx context.Context, target netip.AddrPort) (net.PacketConn, error) {
		deadline, _ := ctx.Deadline()
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, context.DeadlineExceeded
		}
		socket, err := dialer.OpenPacketSocket(target.String(), max(1, remaining.Milliseconds()))
		if err != nil {
			return nil, err
		}
		if socket == nil {
			return nil, errors.New("packet dialer returned no socket")
		}
		return &packetConn{PacketSocket: socket, target: target, address: net.UDPAddrFromAddrPort(target)}, nil
	})
	return &tunnel{client}, nil
}

// Apply accepts a JSON object with server, key and optional MTU, timeout,
// authenticated padding-bucket and final-wire shaping fields. A failed
// replacement leaves the current tunnel live.
func (t *tunnel) Apply(configJSON string) error {
	cfg, err := decodeConfig(configJSON)
	if err != nil {
		return err
	}
	return t.client.Apply(context.Background(), cfg)
}

// Validate checks a peer configuration without requesting a packet socket.
func Validate(configJSON string) error {
	cfg, err := decodeConfig(configJSON)
	if err != nil {
		return err
	}
	return core.ValidateConfig(cfg)
}

func decodeConfig(configJSON string) (core.Config, error) {
	var input struct {
		Server        string `json:"server"`
		Key           string `json:"key"`
		MTU           int    `json:"mtu"`
		OpenTimeoutMS int64  `json:"open_timeout_ms"`
		PaddingBucket int    `json:"padding_bucket"`
		WireRateBps   uint64 `json:"wire_rate_bps"`
		WireJitterMS  int64  `json:"wire_jitter_ms"`
	}
	if len(configJSON) > 16<<10 {
		return core.Config{}, errors.New("peer configuration exceeds 16 KiB")
	}
	d := json.NewDecoder(strings.NewReader(configJSON))
	d.DisallowUnknownFields()
	if err := d.Decode(&input); err != nil || d.Decode(new(any)) != io.EOF {
		return core.Config{}, errors.New("invalid peer JSON configuration")
	}
	server, err := netip.ParseAddrPort(input.Server)
	if err != nil {
		return core.Config{}, errors.New("server must be an IP and port")
	}
	timeout, err := duration(input.OpenTimeoutMS)
	if err != nil {
		return core.Config{}, err
	}
	jitter, err := duration(input.WireJitterMS)
	if err != nil {
		return core.Config{}, err
	}
	return core.Config{
		Server: server, Key: input.Key, MTU: input.MTU, OpenTimeout: timeout,
		PaddingBucket: input.PaddingBucket, WireRateBps: input.WireRateBps, WireJitter: jitter,
	}, nil
}

func (t *tunnel) Ready() bool      { return t.client.Ready() }
func (t *tunnel) Close() error     { return t.client.Close() }
func (t *tunnel) Probe() error     { return t.client.Probe(context.Background()) }
func (t *tunnel) Reconnect() error { return t.client.Reconnect(context.Background()) }

func (t *tunnel) Open(network, target string) (Flow, error) {
	conn, err := t.client.DialContext(context.Background(), network, target)
	if err != nil {
		return nil, err
	}
	return &flow{conn: conn, tcp: network == "tcp"}, nil
}

// Flow is an open TCP stream or connected UDP flow.
type Flow interface {
	Read(dst []byte) (int, error)
	Write(payload []byte) (int, error)
	SetReadTimeout(milliseconds int64) error
	SetWriteTimeout(milliseconds int64) error
	CloseWrite() error
	Close() error
}

type flow struct {
	conn net.Conn
	tcp  bool
}

func (f *flow) Read(dst []byte) (int, error)      { return f.conn.Read(dst) }
func (f *flow) Write(payload []byte) (int, error) { return f.conn.Write(payload) }
func (f *flow) Close() error                      { return f.conn.Close() }

func (f *flow) CloseWrite() error {
	if c, ok := f.conn.(interface{ CloseWrite() error }); ok && f.tcp {
		return c.CloseWrite()
	}
	return errors.New("flow does not support half-close")
}

func (f *flow) SetReadTimeout(milliseconds int64) error {
	d, err := deadline(milliseconds)
	if err != nil {
		return err
	}
	return f.conn.SetReadDeadline(d)
}

func (f *flow) SetWriteTimeout(milliseconds int64) error {
	d, err := deadline(milliseconds)
	if err != nil {
		return err
	}
	return f.conn.SetWriteDeadline(d)
}

func duration(ms int64) (time.Duration, error) {
	if ms < 0 || ms > math.MaxInt64/int64(time.Millisecond) {
		return 0, errors.New("timeout milliseconds out of range")
	}
	return time.Duration(ms) * time.Millisecond, nil
}

func deadline(ms int64) (time.Time, error) {
	d, err := duration(ms)
	if d == 0 || err != nil {
		return time.Time{}, err
	}
	return time.Now().Add(d), nil
}
