// MIT License
//
// Copyright (c) 2016-2017 xtaci
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// File mux.go: defines mux configuration constraints and client/server session construction.

package smux

import (
	"errors"
	"fmt"
	"io"
	"math"
	"time"
)

// Config is used to tune the Smux session
type Config struct {
	// CompactAcceptQueue allocates incoming-stream slots on demand.
	CompactAcceptQueue bool
	// AsyncWindowUpdates coalesces stream credit updates in the session writer.
	// Readers keep draining when the opposite-direction carrier is backpressured.
	// The v2 wire format is unchanged; disabled preserves upstream read behavior.
	AsyncWindowUpdates bool
	// CreditHints uses optional KCP window-control hints in addition to the
	// reliable ordered credit frame. It never changes application delivery.
	CreditHints bool
	// TransportWriteLimit bounds data frames to the current carrier budget.
	// PrioritizeControl schedules control across streams before bulk data.
	TransportWriteLimit func() int
	// Enables bounded control-first scheduling without allowing unlimited data starvation.
	PrioritizeControl bool
	// AdaptiveReceive grows advertised stream windows from measured drain rate
	// and transport RTT. MaxStreamBuffer remains a hard advertised ceiling.
	AdaptiveReceive bool
	// Optional carrier RTT source used by receive-window adaptation.
	TransportRTT func() time.Duration
	// HalfClose treats FIN as a directional EOF. Both endpoints must enable it.
	// Disabled by default to preserve upstream behavior.
	HalfClose bool
	// SMUX Protocol version, support 1,2
	Version int

	// Disabled keepalive
	KeepAliveDisabled bool

	// KeepAliveInterval is how often to send a NOP command to the remote
	KeepAliveInterval time.Duration

	// KeepAliveJitter adds +/- random jitter to each keepalive interval; zero
	// preserves the fixed-interval baseline.
	KeepAliveJitter time.Duration

	// KeepAliveTimeout is how long the session
	// will be closed if no data has arrived
	KeepAliveTimeout time.Duration

	// WriteQueue limits each stage of the outgoing frame queue. Zero uses
	// the default. Small queues reduce retained memory for low-fanout carriers.
	WriteQueue int

	// MaxFrameSize is used to control the maximum
	// frame size to sent to the remote
	MaxFrameSize int

	// MaxReceiveBuffer is used to control the maximum
	// number of data in the buffer pool
	MaxReceiveBuffer int

	// MaxStreamBuffer is used to control the maximum
	// number of data per stream
	MaxStreamBuffer int

	// RecoveryGrace adds a finite extension only after EnableRecoveryGrace and
	// only while streams remain live. Zero preserves ordinary keepalive expiry.
	RecoveryGrace time.Duration
}

// DefaultConfig is used to return a default configuration
func DefaultConfig() *Config {
	return &Config{
		Version:           1,
		KeepAliveInterval: 10 * time.Second,
		KeepAliveTimeout:  30 * time.Second,
		MaxFrameSize:      32768,
		MaxReceiveBuffer:  4194304,
		MaxStreamBuffer:   65536,
	}
}

// VerifyConfig is used to verify the sanity of configuration
func VerifyConfig(config *Config) error {
	if config.WriteQueue < 0 || config.WriteQueue > maxShaperSize {
		return fmt.Errorf("write queue must be between 0 and %d", maxShaperSize)
	}
	if config.RecoveryGrace < 0 || config.RecoveryGrace > 2*time.Minute {
		return errors.New("recovery grace must be between zero and two minutes")
	}
	if !(config.Version == 1 || config.Version == 2) {
		return errors.New("unsupported protocol version")
	}
	if !config.KeepAliveDisabled {
		if config.KeepAliveInterval == 0 {
			return errors.New("keep-alive interval must be positive")
		}
		if config.KeepAliveJitter < 0 || config.KeepAliveJitter >= config.KeepAliveInterval {
			return errors.New("keep-alive jitter must be non-negative and smaller than the interval")
		}
		if config.KeepAliveTimeout < config.KeepAliveInterval {
			return fmt.Errorf("keep-alive timeout must be larger than keep-alive interval")
		}
		if config.KeepAliveJitter > 0 && config.KeepAliveJitter >= config.KeepAliveTimeout-config.KeepAliveInterval {
			return errors.New("keep-alive timeout must exceed the longest jittered interval")
		}
	}
	if config.MaxFrameSize <= 0 {
		return errors.New("max frame size must be positive")
	}
	if config.MaxFrameSize > 65535 {
		return errors.New("max frame size must not be larger than 65535")
	}
	if config.MaxReceiveBuffer <= 0 {
		return errors.New("max receive buffer must be positive")
	}
	if config.MaxReceiveBuffer > math.MaxInt32 {
		return errors.New("max receive buffer cannot be larger than 2147483647")
	}
	if config.MaxStreamBuffer <= 0 {
		return errors.New("max stream buffer must be positive")
	}
	if config.MaxStreamBuffer > config.MaxReceiveBuffer {
		return errors.New("max stream buffer must not be larger than max receive buffer")
	}
	if config.MaxStreamBuffer > math.MaxInt32 {
		return errors.New("max stream buffer cannot be larger than 2147483647")
	}
	return nil
}

// Server is used to initialize a new server-side connection.
func Server(conn io.ReadWriteCloser, config *Config) (*Session, error) {
	if config == nil {
		config = DefaultConfig()
	}
	if err := VerifyConfig(config); err != nil {
		return nil, err
	}
	return newSession(config, conn, false), nil
}

// Client is used to initialize a new client-side connection.
func Client(conn io.ReadWriteCloser, config *Config) (*Session, error) {
	if config == nil {
		config = DefaultConfig()
	}

	if err := VerifyConfig(config); err != nil {
		return nil, err
	}
	return newSession(config, conn, true), nil
}
