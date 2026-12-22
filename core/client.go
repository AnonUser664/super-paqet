// Package core opens TCP streams and UDP flows through a super-paqet listener.
// Hosts provide the underlay packet socket and retain ownership of VPN policy.
package core

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	kcp "github.com/xtaci/kcp-go/v5"
	"github.com/xtaci/smux"

	"paqet/internal/carrier"
	"paqet/internal/conf"
	"paqet/internal/protocol"
	"paqet/internal/tnet"
)

// PacketFactory creates one packet socket carrying KCP datagrams to the server.
// A successful call transfers socket ownership to Client. The factory must
// honor cancellation and apply the host's route and socket-protection policy
// before returning. The remote uses *net.UDPAddr metadata regardless of framing.
type PacketFactory func(ctx context.Context, remote netip.AddrPort) (net.PacketConn, error)

// Config describes one peer. The server must use matching packet framing and
// AES-128-GCM with the given key. The host resolves the server address.
type Config struct {
	Server      netip.AddrPort
	Key         string
	MTU         int
	OpenTimeout time.Duration
	// PaddingBucket authenticates size quantization and must match the listener.
	// Zero preserves the original layout. WireRateBps and WireJitter shape every
	// final datagram; their zero values retain the unshaped fast path.
	PaddingBucket int
	WireRateBps   uint64
	WireJitter    time.Duration
}

type generation struct {
	config Config
	mux    *smux.Session
}

func (g *generation) ready() bool {
	return g != nil && !g.mux.IsClosed() && g.mux.EndCause().Reason == ""
}

// Client owns a carrier and its streams. Apply and Close may race with Dial.
type Client struct {
	factory PacketFactory
	life    context.Context
	cancel  context.CancelFunc
	mu      sync.Mutex
	current atomic.Pointer[generation]
}

func NewClient(factory PacketFactory) *Client {
	life, cancel := context.WithCancel(context.Background())
	return &Client{factory: factory, life: life, cancel: cancel}
}

// ValidateConfig checks settings without opening sockets.
func ValidateConfig(cfg Config) error {
	_, _, err := prepare(cfg)
	return err
}

func prepare(cfg Config) (Config, conf.KCP, error) {
	var settings conf.KCP
	if !cfg.Server.IsValid() || cfg.Server.Addr().IsUnspecified() || cfg.Server.Port() == 0 || cfg.Key == "" {
		return cfg, settings, errors.New("server needs a concrete IP and port, and key is required")
	}
	if cfg.OpenTimeout == 0 {
		cfg.OpenTimeout = 10 * time.Second
	}
	if cfg.OpenTimeout < 0 {
		return cfg, settings, errors.New("open timeout must be positive")
	}
	if cfg.WireJitter < 0 || cfg.WireJitter%time.Millisecond != 0 {
		return cfg, settings, errors.New("wire jitter must be a nonnegative whole-millisecond duration")
	}
	if cfg.MTU == 0 {
		cfg.MTU = 1350
	}
	settings = conf.KCP{
		Key: cfg.Key, Block_: "aes-128-gcm", MTU: cfg.MTU, Mode: "fast3",
		PaddingBucket: cfg.PaddingBucket, WireRateBps: cfg.WireRateBps,
		WireJitterMS: int(cfg.WireJitter / time.Millisecond),
		HalfClose:    true, AdaptiveBuffers: true, PauseIdleUpdates: true,
		Smuxktimeout_: 30, SmuxWriteQueue: 32,
	}
	return cfg, settings, conf.PrepareKCP(&settings, "client")
}

// Apply probes a new carrier before publishing it. A failed apply preserves the
// current carrier. Changing only the opening timeout retains existing streams.
// Replacing the carrier closes its old streams. Reapplying after a failure
// reconnects a closed carrier. A host socket/path change can use Reconnect.
func (c *Client) Apply(ctx context.Context, cfg Config) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	cfg, settings, err := prepare(cfg)
	if err != nil {
		return err
	}
	return c.replace(ctx, cfg, settings, false)
}

// Reconnect probes a new host socket even when the settings are identical.
func (c *Client) Reconnect(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	current := c.current.Load()
	if current == nil {
		return errors.New("no configured carrier")
	}
	cfg, settings, err := prepare(current.config)
	if err != nil {
		return err
	}
	return c.replace(ctx, cfg, settings, true)
}

func (c *Client) replace(ctx context.Context, cfg Config, settings conf.KCP, force bool) error {
	if c.life.Err() != nil {
		return net.ErrClosed
	}
	ctx, cancel := context.WithTimeout(ctx, cfg.OpenTimeout)
	defer cancel()
	stop := context.AfterFunc(c.life, cancel)
	defer stop()
	if err := ctx.Err(); err != nil {
		return err
	}
	if previous := c.current.Load(); !force && previous.ready() &&
		previous.config.Server == cfg.Server && previous.config.Key == cfg.Key && previous.config.MTU == cfg.MTU &&
		previous.config.PaddingBucket == cfg.PaddingBucket && previous.config.WireRateBps == cfg.WireRateBps &&
		previous.config.WireJitter == cfg.WireJitter {
		c.current.Store(&generation{cfg, previous.mux})
		return nil
	}
	if c.factory == nil {
		return errors.New("packet factory is required")
	}
	var id [4]byte
	if _, err := rand.Read(id[:]); err != nil {
		return err
	}
	packet, err := c.factory(ctx, cfg.Server)
	if err != nil {
		return err
	}
	if packet == nil {
		return errors.New("packet factory returned no socket")
	}
	session, err := kcp.NewConn4(binary.LittleEndian.Uint32(id[:]), net.UDPAddrFromAddrPort(cfg.Server), settings.Block, 0, 0, true, packet)
	if err != nil {
		packet.Close()
		return err
	}
	if err := carrier.Configure(session, &settings); err != nil {
		session.Close()
		return err
	}
	mux, err := smux.Client(session, carrier.MuxConfig(&settings, session))
	if err != nil {
		session.Close()
		return err
	}
	if err := probe(ctx, mux); err != nil {
		mux.Close()
		return fmt.Errorf("probe peer: %w", err)
	}
	if err := ctx.Err(); err != nil {
		mux.Close()
		return err
	}
	if previous := c.current.Swap(&generation{cfg, mux}); previous != nil {
		previous.mux.Close()
	}
	return nil
}

// Ready reports whether a previously probed carrier is still locally open.
func (c *Client) Ready() bool {
	current := c.current.Load()
	return current.ready() && c.life.Err() == nil
}

// Probe confirms that the current peer can answer a tunnel control request.
func (c *Client) Probe(ctx context.Context) error {
	current := c.current.Load()
	if current == nil || c.life.Err() != nil {
		return net.ErrClosed
	}
	ctx, cancel := context.WithTimeout(ctx, current.config.OpenTimeout)
	defer cancel()
	return probe(ctx, current.mux)
}

func probe(ctx context.Context, mux *smux.Session) error {
	stream, err := exchange(ctx, mux, protocol.Proto{Type: protocol.PPING}, func(r io.Reader) error {
		var reply protocol.Proto
		if err := reply.Read(r); err != nil {
			return err
		}
		if reply.Type != protocol.PPONG {
			return errors.New("unexpected peer probe reply")
		}
		return nil
	})
	if err != nil {
		return err
	}
	stream.Abort()
	return nil
}

// Close cancels pending carrier setup and releases every active stream.
func (c *Client) Close() error {
	c.cancel()
	c.mu.Lock()
	defer c.mu.Unlock()
	if current := c.current.Swap(nil); current != nil {
		err := current.mux.Close()
		if !errors.Is(err, io.ErrClosedPipe) && !errors.Is(err, net.ErrClosed) {
			return err
		}
	}
	return nil
}

// DialContext opens a TCP stream or connected UDP flow to a destination
// resolved by the server. TCP streams implement CloseWrite. UDP reads and
// writes preserve datagram boundaries and concurrent calls are serialized.
func (c *Client) DialContext(ctx context.Context, network, target string) (net.Conn, error) {
	current := c.current.Load()
	if current == nil || c.life.Err() != nil {
		return nil, net.ErrClosed
	}
	addr, err := tnet.NewAddr(target)
	if err != nil {
		return nil, err
	}
	kind := protocol.PTCP2
	switch network {
	case "tcp":
	case "udp":
		kind = protocol.PUDP2
	default:
		return nil, net.UnknownNetworkError(network)
	}

	ctx, cancel := context.WithTimeout(ctx, current.config.OpenTimeout)
	defer cancel()
	stream, err := exchange(ctx, current.mux, protocol.Proto{Type: kind, Addr: addr}, func(r io.Reader) error {
		var status [1]byte
		if _, err := io.ReadFull(r, status[:]); err != nil {
			return err
		}
		if status[0] != 2 {
			return errors.New("peer did not acknowledge the tunnel opening")
		}
		if _, err := io.ReadFull(r, status[:]); err != nil {
			return err
		}
		if status[0] != 0 {
			return errors.New("peer could not open the target")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if kind == protocol.PUDP2 {
		return &datagramConn{Stream: stream}, nil
	}
	return stream, nil
}

func exchange(ctx context.Context, mux *smux.Session, request protocol.Proto, readReply func(io.Reader) error) (*smux.Stream, error) {
	stream, err := mux.OpenStreamContext(ctx)
	if err != nil {
		return nil, err
	}
	if deadline, ok := ctx.Deadline(); ok {
		stream.SetDeadline(deadline)
	}
	stop := context.AfterFunc(ctx, func() { stream.Abort() })
	err = request.Write(stream)
	if err == nil {
		err = readReply(stream)
	}
	if !stop() || ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		stream.Abort()
		return nil, err
	}
	stream.SetDeadline(time.Time{})
	return stream, nil
}
