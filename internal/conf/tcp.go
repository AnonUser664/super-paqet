// File tcp.go: encodes configured outer TCP flag cycles and optional wire-profile
// settings; these flags do not create an ordinary TCP connection unless handshake is enabled.

package conf

import (
	"fmt"
	"strings"
	"time"
)

// TCP keeps configured string cycles, their parsed outer flag combinations and the optional
// outer-wire fingerprint profile.
type TCP struct {
	// Configured local outer flag cycle strings before parsing.
	LF_ []string `yaml:"local_flag"`
	// Configured requested peer outer flag cycle strings before parsing.
	RF_ []string `yaml:"remote_flag"`
	// Parsed local flag cycle used by the packet encoder.
	LF []TCPF `yaml:"-"`
	// Parsed peer flag cycle sent through reliable inner setup.
	RF []TCPF `yaml:"-"`

	// Profile selects the outer TCP fingerprint: legacy preserves the original fabricated
	// counters, linux/windows emit stateful TCP headers. Handshake is independent.
	Profile string `yaml:"profile"`
	// Handshake enables an optional SYN/SYN-ACK/ACK (+FIN) outer TCP lifecycle.
	Handshake bool `yaml:"handshake"`
	// HandshakeTimeout bounds one client-side outer SYN handshake.
	HandshakeTimeout string `yaml:"handshake_timeout"`
	// Optional header overrides. Nil values use the selected profile defaults.
	TOS           *int  `yaml:"tos"`
	TTL           *int  `yaml:"ttl"`
	InitialWindow *int  `yaml:"window"`
	WindowScale   *int  `yaml:"window_scale"`
	MSS           *int  `yaml:"mss"`
	Timestamps    *bool `yaml:"timestamps"`
	SACK          *bool `yaml:"sack"`
	DF            *bool `yaml:"df"`
	// Padding adds a random 0..Padding outer payload padding suffix in a length-framed
	// payload; both endpoints must agree. Omitted keeps the built-in default, and an
	// explicit 0 disables the suffix.
	Padding *int `yaml:"padding"`
	// JitterMS adds an independent random 0..JitterMS delay before each raw packet emission.
	JitterMS int `yaml:"jitter_ms"`
	// Framing selects raw payloads or a 5-byte TLS-record-like outer frame ("raw" or "tls").
	Framing string `yaml:"framing"`

	// Prepared profile values consumed by the socket encoder; never YAML inputs.
	ProfileValue     string        `yaml:"-"`
	Legacy           bool          `yaml:"-"`
	TOSValue         uint8         `yaml:"-"`
	TTLValue         uint8         `yaml:"-"`
	InitialWindowVal uint16        `yaml:"-"`
	WindowScaleVal   uint8         `yaml:"-"`
	MSSValue         uint16        `yaml:"-"`
	TimestampsValue  bool          `yaml:"-"`
	SACKValue        bool          `yaml:"-"`
	DFValue          bool          `yaml:"-"`
	PaddingValue     int           `yaml:"-"`
	HandshakeDur     time.Duration `yaml:"-"`
}

// TCPF represents the individual fabricated outer TCP flag bits independently of a kernel TCP
// connection.
type TCPF struct {
	// Individual outer TCP flag choices packed into peer setup; KCP remains responsible for
	// reliability.
	FIN, SYN, RST, PSH, ACK, URG, ECE, CWR, NS bool
}

// setDefaults fills the performance-preserving opaque envelope: linux profile, SYN+ACK outer
// data flags, raw AEAD payloads and no outer padding. TLS-record framing and bounded padding
// remain explicit compatibility options. Omitted knobs inherit these values.
func (t *TCP) setDefaults() {
	if len(t.LF_) == 0 {
		t.LF_ = []string{"SA"}
	}
	if len(t.RF_) == 0 {
		t.RF_ = []string{"SA"}
	}
	if t.Profile == "" {
		t.Profile = "linux"
	}
	if t.HandshakeTimeout == "" {
		t.HandshakeTimeout = "2s"
	}
	if t.Framing == "" {
		t.Framing = "raw"
	}
	t.PaddingValue = 0
	if t.Padding != nil {
		t.PaddingValue = *t.Padding
	}
	// Profile defaults; explicit pointer fields override below in validate().
	switch t.Profile {
	case "legacy":
		t.TOSValue, t.TTLValue = 184, 64
		t.InitialWindowVal, t.WindowScaleVal = 65535, 8
		t.MSSValue = 1460
		t.TimestampsValue, t.SACKValue, t.DFValue = true, true, true
		t.Legacy = true
	case "windows":
		t.TOSValue, t.TTLValue = 0, 128
		t.InitialWindowVal, t.WindowScaleVal = 64240, 8
		t.MSSValue = 1460
		t.TimestampsValue, t.SACKValue, t.DFValue = true, true, true
	case "linux":
		t.TOSValue, t.TTLValue = 0, 64
		t.InitialWindowVal, t.WindowScaleVal = 64240, 7
		t.MSSValue = 1460
		t.TimestampsValue, t.SACKValue, t.DFValue = true, true, true
	}
	if t.TOS != nil {
		t.TOSValue = uint8(*t.TOS)
	}
	if t.TTL != nil {
		t.TTLValue = uint8(*t.TTL)
	}
	if t.InitialWindow != nil {
		t.InitialWindowVal = uint16(*t.InitialWindow)
	}
	if t.WindowScale != nil {
		t.WindowScaleVal = uint8(*t.WindowScale)
	}
	if t.MSS != nil {
		t.MSSValue = uint16(*t.MSS)
	}
	if t.Timestamps != nil {
		t.TimestampsValue = *t.Timestamps
	}
	if t.SACK != nil {
		t.SACKValue = *t.SACK
	}
	if t.DF != nil {
		t.DFValue = *t.DF
	}
}

// validate parses bounded flag cycles once so hot packet writers use validated flag objects.
func (t *TCP) validate() []error {
	var errors []error

	if len(t.LF_) != 0 {
		t.LF = make([]TCPF, len(t.LF_))
		for i, fStr := range t.LF_ {
			f, err := strTCPF(fStr)
			if err != nil {
				errors = append(errors, err)
			}
			t.LF[i] = f
		}
	}
	if len(t.RF_) != 0 {
		t.RF = make([]TCPF, len(t.RF_))
		for i, fStr := range t.RF_ {
			f, err := strTCPF(fStr)
			if err != nil {
				errors = append(errors, err)
			}
			t.RF[i] = f
		}
	}

	if len(t.LF) == 0 || len(t.RF) == 0 {
		errors = append(errors, fmt.Errorf("at least one TCP flag combination required"))
	}

	maxTCPFLen := 64
	if len(t.LF_) > maxTCPFLen {
		errors = append(errors, fmt.Errorf("local_flag exceeds max %d", maxTCPFLen))
	}
	if len(t.RF_) > maxTCPFLen {
		errors = append(errors, fmt.Errorf("remote_flag exceeds max %d", maxTCPFLen))
	}

	profile := strings.ToLower(t.Profile)
	if profile != "legacy" && profile != "linux" && profile != "windows" {
		errors = append(errors, fmt.Errorf("network.tcp.profile must be legacy, linux or windows"))
	} else {
		t.Profile = profile
		t.ProfileValue = profile
		t.Legacy = profile == "legacy"
	}
	if t.TOS != nil && (*t.TOS < 0 || *t.TOS > 255) {
		errors = append(errors, fmt.Errorf("network.tcp.tos must be 0..255"))
	}
	if t.TTL != nil && (*t.TTL < 1 || *t.TTL > 255) {
		errors = append(errors, fmt.Errorf("network.tcp.ttl must be 1..255"))
	}
	if t.InitialWindow != nil && (*t.InitialWindow < 1 || *t.InitialWindow > 65535) {
		errors = append(errors, fmt.Errorf("network.tcp.window must be 1..65535"))
	}
	if t.WindowScale != nil && (*t.WindowScale < 0 || *t.WindowScale > 14) {
		errors = append(errors, fmt.Errorf("network.tcp.window_scale must be 0..14"))
	}
	if t.MSS != nil && (*t.MSS < 1 || *t.MSS > 65535) {
		errors = append(errors, fmt.Errorf("network.tcp.mss must be 1..65535"))
	}
	if t.Padding != nil && (*t.Padding < 0 || *t.Padding > 256) {
		errors = append(errors, fmt.Errorf("network.tcp.padding must be 0..256"))
	}
	if t.JitterMS < 0 || t.JitterMS > 1000 {
		errors = append(errors, fmt.Errorf("network.tcp.jitter_ms must be 0..1000"))
	}
	framing := strings.ToLower(t.Framing)
	if framing != "raw" && framing != "tls" {
		errors = append(errors, fmt.Errorf("network.tcp.framing must be raw or tls"))
	} else {
		t.Framing = framing
	}
	d, err := time.ParseDuration(t.HandshakeTimeout)
	if err != nil || d < 100*time.Millisecond || d > 30*time.Second {
		errors = append(errors, fmt.Errorf("network.tcp.handshake_timeout must be 100ms..30s"))
	} else {
		t.HandshakeDur = d
	}

	return errors
}

// strTCPF parses uppercase flag combinations so the wire encoder never has to interpret
// configuration strings.
func strTCPF(fStr string) (TCPF, error) {
	var f TCPF
	for _, ch := range fStr {
		switch ch {
		case 'F':
			f.FIN = true
		case 'S':
			f.SYN = true
		case 'R':
			f.RST = true
		case 'P':
			f.PSH = true
		case 'A':
			f.ACK = true
		case 'U':
			f.URG = true
		case 'E':
			f.ECE = true
		case 'C':
			f.CWR = true
		case 'N':
			f.NS = true
		default:
			return f, fmt.Errorf("invalid TCP flag '%c' in combination", ch)
		}
	}
	return f, nil
}
