// Package netutil ports app/core/network.py: detecting the LAN IP so the phone
// can reach the server.
package netutil

import (
	"net"
	"strings"
)

// LocalIP returns the primary LAN IPv4 address, or 127.0.0.1 on failure.
//
// The original UDP-dial trick asks the kernel which source address it would
// use for a public destination, but on machines running a VPN / proxy TUN
// (e.g. Clash's "Meta" interface with policy routing) that answer is the TUN
// address (198.18.x.x), which phones on the LAN cannot reach. Prefer an
// RFC1918 address on a physical-looking interface first, then fall back to
// the routing trick.
func LocalIP() string {
	if ip := physicalPrivateIPv4(); ip != "" {
		return ip
	}
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "127.0.0.1"
	}
	defer conn.Close()
	if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
		return addr.IP.String()
	}
	return "127.0.0.1"
}

func physicalPrivateIPv4() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	var best string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if isVirtualInterface(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || !ip4.IsPrivate() || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			// Prefer 192.168/16 (typical home LAN), then 10/8, then 172.16/12.
			if best == "" || (ip4[0] == 192 && ip4[1] == 168 && !strings.HasPrefix(best, "192.168.")) {
				best = ip4.String()
			}
		}
	}
	return best
}

func isVirtualInterface(name string) bool {
	n := strings.ToLower(name)
	for _, p := range []string{"meta", "tun", "tap", "utun", "wg", "tailscale", "docker", "veth", "br-", "virbr", "lxc", "waydroid", "podman", "vmnet", "virtualbox", "zt"} {
		if strings.HasPrefix(n, p) || n == p {
			return true
		}
	}
	return false
}
