//go:build linux

// File spoof.go: selects per-carrier spoofed source addresses and autonomously configures the
// Linux sysctl, interface addresses and nonlocal port reservation needed for them.

package engine

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	mathrand "math/rand/v2"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"

	"paqet/internal/conf"
)

// selectSpoofNetwork replaces configured source IPs with a peer carrier's selected spoofed
// address while preserving ports, zones, MACs, flags and other wire settings.
func selectSpoofNetwork(n conf.Network, index int) conf.Network {
	n.IPv4 = selectSpoofAddr(n.IPv4, index)
	n.IPv6 = selectSpoofAddr(n.IPv6, index)
	return n
}

func selectSpoofAddr(a conf.Addr, index int) conf.Addr {
	if a.Addr == nil || !a.Spoof.Enabled || len(a.Spoof.IPs) == 0 {
		return a
	}
	var ip net.IP
	switch a.Spoof.ModeValue {
	case "static":
		ip = a.Spoof.IPs[0]
	case "round_robin":
		ip = a.Spoof.IPs[index%len(a.Spoof.IPs)]
	default: // random
		var b [2]byte
		idx := 0
		if _, err := rand.Read(b[:]); err == nil {
			idx = int(binary.LittleEndian.Uint16(b[:])) % len(a.Spoof.IPs)
		} else {
			idx = mathrand.IntN(len(a.Spoof.IPs))
		}
		ip = a.Spoof.IPs[idx]
	}
	if ip == nil {
		return a
	}
	a.Spoof.SourceIP = append(net.IP(nil), ip...)
	return a
}

type spoofSysctlState struct {
	path     string
	original string
	changed  bool
	refs     int
}

type spoofAddrKey struct {
	iface string
	ip    string
}

type spoofAddrState struct {
	ip    net.IP
	owned bool
	refs  int
}

var spoofHost = struct {
	mu      sync.Mutex
	sysctls map[string]*spoofSysctlState
	addrs   map[spoofAddrKey]*spoofAddrState
}{}

func initSpoofHostLocked() {
	if spoofHost.sysctls == nil {
		spoofHost.sysctls = make(map[string]*spoofSysctlState)
	}
	if spoofHost.addrs == nil {
		spoofHost.addrs = make(map[spoofAddrKey]*spoofAddrState)
	}
}

// spoofEnabledFor reports whether the address family owning ip has spoofing enabled.
func spoofEnabledFor(n conf.Network, ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.To4() != nil {
		return n.IPv4.Addr != nil && n.IPv4.Spoof.Enabled
	}
	return n.IPv6.Addr != nil && n.IPv6.Spoof.Enabled
}

type spoofRequest struct {
	iface  string
	ip     net.IP
	sysctl string
	assign bool
}

func spoofRequests(n conf.Network) []spoofRequest {
	var out []spoofRequest
	if n.Interface == nil {
		return out
	}
	add := func(addr *net.UDPAddr, sp conf.Spoof, sysctl string) {
		if addr == nil || !sp.Enabled {
			return
		}
		out = append(out, spoofRequest{
			iface: n.Interface.Name, ip: addr.IP, sysctl: sysctl, assign: sp.AssignValue,
		})
		if len(sp.SourceIP) > 0 && !sp.SourceIP.Equal(addr.IP) {
			out = append(out, spoofRequest{
				iface: n.Interface.Name, ip: sp.SourceIP, sysctl: sysctl, assign: sp.AssignValue,
			})
		}
	}
	add(n.IPv4.Addr, n.IPv4.Spoof, "/proc/sys/net/ipv4/ip_nonlocal_bind")
	add(n.IPv6.Addr, n.IPv6.Spoof, "/proc/sys/net/ipv6/ip_nonlocal_bind")
	return out
}

func acquireSysctlLocked(path string) error {
	initSpoofHostLocked()
	if st := spoofHost.sysctls[path]; st != nil {
		st.refs++
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	st := &spoofSysctlState{path: path, original: strings.TrimSpace(string(b)), refs: 1}
	if st.original != "1" {
		if err := os.WriteFile(path, []byte("1\n"), 0644); err != nil {
			return fmt.Errorf("enable %s: %w", path, err)
		}
		st.changed = true
	}
	spoofHost.sysctls[path] = st
	return nil
}

func releaseSysctlLocked(path string) error {
	st := spoofHost.sysctls[path]
	if st == nil {
		return nil
	}
	st.refs--
	if st.refs > 0 {
		return nil
	}
	delete(spoofHost.sysctls, path)
	if !st.changed {
		return nil
	}
	if err := os.WriteFile(path, []byte(st.original+"\n"), 0644); err != nil {
		return fmt.Errorf("restore %s: %w", path, err)
	}
	return nil
}

func interfaceHasIP(iface string, ip net.IP) (bool, error) {
	i, err := net.InterfaceByName(iface)
	if err != nil {
		return false, err
	}
	addrs, err := i.Addrs()
	if err != nil {
		return false, err
	}
	for _, a := range addrs {
		var got net.IP
		switch v := a.(type) {
		case *net.IPNet:
			got = v.IP
		case *net.IPAddr:
			got = v.IP
		}
		if got != nil && got.Equal(ip) {
			return true, nil
		}
	}
	return false, nil
}

func runIP(args ...string) error {
	out, err := exec.Command("ip", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("ip %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func addInterfaceIP(iface string, ip net.IP) (bool, error) {
	present, err := interfaceHasIP(iface, ip)
	if err != nil {
		return false, fmt.Errorf("inspect interface %s: %w", iface, err)
	}
	if present {
		return false, nil
	}
	if ip.To4() != nil {
		if err := runIP("-4", "addr", "replace", ip.String()+"/32", "dev", iface); err != nil {
			return false, err
		}
	} else {
		if err := runIP("-6", "addr", "replace", ip.String()+"/128", "dev", iface, "nodad"); err != nil {
			return false, err
		}
	}
	return true, nil
}

func delInterfaceIP(iface string, ip net.IP) error {
	present, err := interfaceHasIP(iface, ip)
	if err == nil && !present {
		return nil
	}
	if ip.To4() != nil {
		return runIP("-4", "addr", "del", ip.String()+"/32", "dev", iface)
	}
	return runIP("-6", "addr", "del", ip.String()+"/128", "dev", iface)
}

func acquireAddrLocked(iface string, ip net.IP, assign bool) error {
	initSpoofHostLocked()
	key := spoofAddrKey{iface: iface, ip: ip.String()}
	if st := spoofHost.addrs[key]; st != nil {
		st.refs++
		return nil
	}
	st := &spoofAddrState{ip: append(net.IP(nil), ip...), refs: 1}
	if assign {
		owned, err := addInterfaceIP(iface, ip)
		if err != nil {
			return err
		}
		st.owned = owned
	}
	spoofHost.addrs[key] = st
	return nil
}

func releaseAddrLocked(iface string, ip net.IP) error {
	key := spoofAddrKey{iface: iface, ip: ip.String()}
	st := spoofHost.addrs[key]
	if st == nil {
		return nil
	}
	st.refs--
	if st.refs > 0 {
		return nil
	}
	delete(spoofHost.addrs, key)
	if !st.owned {
		return nil
	}
	return delInterfaceIP(iface, st.ip)
}

// acquireSpoofHost applies sysctl/interface configuration for one endpoint tuple and returns
// an idempotent release function. No-op when spoofing is disabled.
func acquireSpoofHost(n conf.Network) (func() error, error) {
	requests := spoofRequests(n)
	if len(requests) == 0 {
		return nil, nil
	}
	type acquired struct {
		sysctl string
		iface  string
		ip     net.IP
	}
	var done []acquired
	rollbackLocked := func() []error {
		var errs []error
		for i := len(done) - 1; i >= 0; i-- {
			errs = append(errs, releaseAddrLocked(done[i].iface, done[i].ip))
			errs = append(errs, releaseSysctlLocked(done[i].sysctl))
		}
		return errs
	}
	spoofHost.mu.Lock()
	for _, r := range requests {
		if err := acquireSysctlLocked(r.sysctl); err != nil {
			errs := rollbackLocked()
			spoofHost.mu.Unlock()
			return nil, errors.Join(append([]error{err}, errs...)...)
		}
		if err := acquireAddrLocked(r.iface, r.ip, r.assign); err != nil {
			errs := rollbackLocked()
			errs = append(errs, releaseSysctlLocked(r.sysctl))
			spoofHost.mu.Unlock()
			return nil, errors.Join(append([]error{err}, errs...)...)
		}
		done = append(done, acquired{sysctl: r.sysctl, iface: r.iface, ip: append(net.IP(nil), r.ip...)})
	}
	spoofHost.mu.Unlock()
	var once sync.Once
	var releaseErr error
	release := func() error {
		once.Do(func() {
			spoofHost.mu.Lock()
			defer spoofHost.mu.Unlock()
			var errs []error
			for i := len(done) - 1; i >= 0; i-- {
				errs = append(errs, releaseAddrLocked(done[i].iface, done[i].ip))
				errs = append(errs, releaseSysctlLocked(done[i].sysctl))
			}
			releaseErr = errors.Join(errs...)
		})
		return releaseErr
	}
	return release, nil
}

// listenTCPGuard binds a port reservation socket, optionally enabling Linux nonlocal bind for
// a spoofed source address without requiring a global sysctl.
func listenTCPGuard(addr *net.UDPAddr, port int, freebind bool) (*net.TCPListener, error) {
	lc := net.ListenConfig{}
	if freebind {
		lc.Control = func(network, address string, c syscall.RawConn) error {
			var opErr error
			if err := c.Control(func(fd uintptr) {
				if addr.IP.To4() != nil {
					opErr = unix.SetsockoptInt(int(fd), unix.IPPROTO_IP, unix.IP_FREEBIND, 1)
				} else {
					opErr = unix.SetsockoptInt(int(fd), unix.IPPROTO_IPV6, unix.IPV6_FREEBIND, 1)
				}
			}); err != nil {
				return err
			}
			return opErr
		}
	}
	network := "tcp6"
	if addr.IP.To4() != nil {
		network = "tcp4"
	}
	target := (&net.TCPAddr{IP: addr.IP, Port: port, Zone: addr.Zone}).String()
	l, err := lc.Listen(context.Background(), network, target)
	if err != nil {
		return nil, err
	}
	ln, ok := l.(*net.TCPListener)
	if !ok {
		l.Close()
		return nil, fmt.Errorf("unexpected listener type %T", l)
	}
	return ln, nil
}
