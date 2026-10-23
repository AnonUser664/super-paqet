//go:build linux

// File migration_negotiation_test.go verifies that one lost capability reply
// cannot permanently disable preservation on a long-lived healthy carrier.
package engine

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xtaci/smux"
	"paqet/internal/protocol"
	"paqet/internal/tnet/kcp"
)

// TestMigrationNegotiationRetriesTransientFailure models a reset/lost token
// reply during setup. Retrying this idempotent control must not reopen a carrier.
func TestMigrationNegotiationRetriesTransientFailure(t *testing.T) {
	e := reloadFixture(t)
	cfg := smux.DefaultConfig()
	cfg.Version = 2
	cfg.HalfClose = true
	slot, server := openingCarrierConn(t, 4811, nil, cfg)
	c := slot.conn.Load()
	p := &peer{engine: e, endpoint: Endpoint{PathRecovery: PathRecoveryConfig{probeTimeout: time.Second}}}
	var attempts atomic.Int32
	server.SetDeadline(time.Now().Add(5 * time.Second))
	go func() {
		for {
			s, err := server.AcceptStream()
			if err != nil {
				return
			}
			var q protocol.Proto
			if q.Read(s) != nil {
				s.Close()
				return
			}
			n := attempts.Add(1)
			if n > 1 {
				(&protocol.Proto{Type: protocol.PMREPLY, Capability: [32]byte{17}, Status: 0}).Write(s)
			}
			s.Close()
		}
	}()
	e.negotiateMigration(p, c)
	if cap := c.Migration.Load(); cap == nil || cap.Token[0] != 17 {
		t.Fatal("transient token reply failure permanently disabled migration")
	}
	if n := attempts.Load(); n != 2 {
		t.Fatalf("capability requests %d, want 2", n)
	}
	if c.Session.IsClosed() {
		t.Fatal("capability retry replaced or closed the carrier")
	}
}

// TestMigrationNegotiationDeclineIsTerminal respects a healthy peer explicitly
// declining migration instead of repeatedly probing an unsupported protocol.
func TestMigrationNegotiationDeclineIsTerminal(t *testing.T) {
	e := reloadFixture(t)
	slot, server := openingCarrier(t, 4812)
	c := slot.conn.Load()
	p := &peer{engine: e, endpoint: Endpoint{PathRecovery: PathRecoveryConfig{probeTimeout: time.Second}}}
	var attempts atomic.Int32
	server.SetDeadline(time.Now().Add(5 * time.Second))
	go func() {
		for {
			s, err := server.AcceptStream()
			if err != nil {
				return
			}
			var q protocol.Proto
			if q.Read(s) == nil {
				attempts.Add(1)
				(&protocol.Proto{Type: protocol.PMREPLY, Status: 1}).Write(s)
			}
			s.Close()
		}
	}()
	e.negotiateMigration(p, c)
	if c.Migration.Load() != nil || attempts.Load() != 1 {
		t.Fatal("explicit migration decline was not respected")
	}
}

// TestMigrationNegotiationPreservesNewerCapability checks that a delayed setup
// response cannot overwrite a token/epoch already installed by another owner.
func TestMigrationNegotiationPreservesNewerCapability(t *testing.T) {
	e := reloadFixture(t)
	slot, server := openingCarrier(t, 4813)
	c := slot.conn.Load()
	p := &peer{engine: e, endpoint: Endpoint{PathRecovery: PathRecoveryConfig{probeTimeout: time.Second}}}
	newer := &kcp.MigrationCapability{Token: [32]byte{19}, Epoch: 7}
	go func() {
		s, err := server.AcceptStream()
		if err != nil {
			return
		}
		defer s.Close()
		var q protocol.Proto
		if q.Read(s) != nil {
			return
		}
		c.Migration.Store(newer)
		(&protocol.Proto{Type: protocol.PMREPLY, Capability: [32]byte{17}, Status: 0}).Write(s)
	}()
	e.negotiateMigration(p, c)
	if c.Migration.Load() != newer {
		t.Fatal("late negotiation overwrote a newer capability")
	}
}

// TestMigrationNegotiationStopsOnCancel bounds retry lifetime to the pool; no
// timer or background capability request survives its owning generation.
func TestMigrationNegotiationStopsOnCancel(t *testing.T) {
	e := reloadFixture(t)
	slot, server := openingCarrier(t, 4814)
	c := slot.conn.Load()
	ctx, cancel := context.WithCancel(e.ctx)
	defer cancel()
	p := &peer{engine: e, ctx: ctx, endpoint: Endpoint{PathRecovery: PathRecoveryConfig{probeTimeout: time.Second}}}
	go func() {
		s, err := server.AcceptStream()
		if err != nil {
			return
		}
		var q protocol.Proto
		q.Read(s)
		cancel()
		s.Close()
	}()
	started := time.Now()
	e.negotiateMigration(p, c)
	if time.Since(started) > 500*time.Millisecond || c.Migration.Load() != nil {
		t.Fatal("negotiation did not stop with its pool")
	}
}
