package parser

import (
	"net"
	"net/netip"
	"strings"
)

func parseFrdFor(v string) (netip.Addr, bool) {
	if v == "" {
		return netip.Addr{}, false
	}

	lv := strings.ToLower(v)
	if lv == "unknown" || strings.HasPrefix(v, "_") {
		return netip.Addr{}, false
	}

	if strings.HasPrefix(v, "[") {
		end := strings.IndexByte(v, ']')
		if end == -1 {
			return netip.Addr{}, false
		}

		ip, err := netip.ParseAddr(v[1:end])
		return ip, err == nil
	}

	if ip, err := netip.ParseAddr(v); err == nil {
		return ip, true
	}

	host, _, err := net.SplitHostPort(v)
	if err == nil {
		ip, err := netip.ParseAddr(host)
		return ip, err == nil
	}

	return netip.Addr{}, false
}
