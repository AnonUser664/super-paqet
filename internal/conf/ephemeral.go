// File ephemeral.go: follows the host's configured TCP ephemeral range for automatic source
// port selection while retaining a conservative Linux fallback.

package conf

import (
	"os"
	"strconv"
	"strings"
	"sync"
)

var (
	ephemeralOnce               sync.Once
	ephemeralLow, ephemeralHigh = 32768, 60999
)

// EphemeralRange reports the local ephemeral port range used when no explicit source port is
// configured.
func EphemeralRange() (int, int) {
	ephemeralOnce.Do(func() {
		b, err := os.ReadFile("/proc/sys/net/ipv4/ip_local_port_range")
		if err != nil {
			return
		}
		f := strings.Fields(string(b))
		if len(f) != 2 {
			return
		}
		lo, e1 := strconv.Atoi(f[0])
		hi, e2 := strconv.Atoi(f[1])
		if e1 != nil || e2 != nil || lo < 1024 || hi > 65535 || lo > hi {
			return
		}
		ephemeralLow, ephemeralHigh = lo, hi
	})
	return ephemeralLow, ephemeralHigh
}
