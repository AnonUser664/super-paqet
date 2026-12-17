//go:build linux

package engine

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
)

// Stdio uses newline-delimited JSON. Only protocol replies go to stdout.
type controlRequest struct {
	ID       string          `json:"id"`
	Method   string          `json:"method"`
	Config   json.RawMessage `json:"config,omitempty"`
	Revision *uint64         `json:"if_revision,omitempty"`
}

type controlReply struct {
	Version  int    `json:"version"`
	ID       string `json:"id"`
	OK       bool   `json:"ok"`
	Running  bool   `json:"running"`
	Degraded bool   `json:"degraded"`
	Revision uint64 `json:"revision"`
	Error    string `json:"error,omitempty"`
}

// RunStdio owns a process-mode engine. Closing the input stops the engine.
// A caller that cancels ctx owns closing the input to wake an outstanding read.
func RunStdio(ctx context.Context, input io.Reader, output io.Writer) (err error) {
	ctx, cancel := context.WithCancel(ctx)
	lines := make(chan []byte)
	readDone := make(chan error, 1)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(input)
		defer func() { readDone <- scanner.Err() }()
		scanner.Buffer(make([]byte, 4096), maxConfigBytes+4096)
		for scanner.Scan() {
			line := bytes.Clone(scanner.Bytes())
			select {
			case lines <- line:
			case <-ctx.Done():
				return
			}
		}
	}()

	var e *Engine
	var done chan error
	encoder := json.NewEncoder(output)
	defer func() {
		cancel()
		if done != nil {
			err = errors.Join(err, <-done)
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return nil
		case line, ok := <-lines:
			if !ok {
				return <-readDone
			}
			var req controlRequest
			reply := controlReply{Version: 1}
			decoder := json.NewDecoder(bytes.NewReader(line))
			decoder.DisallowUnknownFields()
			if decodeErr := decoder.Decode(&req); decodeErr != nil || len(req.ID) > 128 ||
				decoder.Decode(new(any)) != io.EOF {
				reply.Error = "invalid_request"
			} else {
				reply.ID = req.ID
				switch req.Method {
				case "status", "shutdown":
					if req.Config != nil || req.Revision != nil {
						reply.Error = "unexpected_argument"
						break
					}
					if req.Method == "shutdown" {
						cancel()
						if done != nil {
							err = <-done
							done = nil
						}
						if e != nil {
							reply.Revision = e.revision.Load()
							reply.Degraded = e.degraded.Load()
						}
						if err != nil {
							reply.Error = "shutdown_failed"
						}
						reply.OK = err == nil
						return errors.Join(err, encoder.Encode(reply))
					}
				case "validate", "apply":
					var revision uint64
					if e != nil {
						revision = e.revision.Load()
					}
					if req.Revision != nil && req.Method == "validate" {
						reply.Error = "unexpected_argument"
						break
					}
					if req.Revision != nil && *req.Revision != revision {
						reply.Error = "revision_conflict"
						break
					}
					raw, configErr := controlConfigBytes(req.Config)
					if configErr != nil {
						reply.Error = "invalid_config"
						break
					}
					cfg, parseErr := parseConfig(raw)
					if parseErr != nil {
						// YAML errors may quote source text containing secrets.
						reply.Error = "invalid_config"
						break
					}
					if req.Method == "validate" {
						break
					}
					if e != nil {
						if e.apply(cfg) != nil {
							reply.Error = "apply_failed"
						}
						break
					}
					ready := make(chan *Engine, 1)
					done = make(chan error, 1)
					go func(result chan<- error) {
						result <- run(ctx, cfg, func(engine *Engine) { ready <- engine })
					}(done)
					select {
					case e = <-ready:
					case startErr := <-done:
						done = nil
						if startErr != nil {
							reply.Error = "startup_failed"
						} else {
							return nil
						}
					}
				default:
					reply.Error = "unknown_method"
				}
			}
			reply.OK = reply.Error == ""
			if e != nil {
				reply.Running = true
				reply.Revision = e.revision.Load()
				reply.Degraded = e.degraded.Load()
			}
			if err := encoder.Encode(reply); err != nil {
				return err
			}
		}
	}
}

// controlConfigBytes accepts a JSON config object or a YAML string.
func controlConfigBytes(value json.RawMessage) ([]byte, error) {
	if len(value) == 0 {
		return nil, errors.New("configuration is required")
	}
	switch value[0] {
	case '"':
		var yaml string
		if err := json.Unmarshal(value, &yaml); err != nil {
			return nil, err
		}
		value = []byte(yaml)
	case '{':
	default:
		return nil, errors.New("configuration must be a JSON object or a YAML string")
	}
	if len(value) > maxConfigBytes {
		return nil, errors.New("configuration exceeds 16 MiB")
	}
	return value, nil
}
