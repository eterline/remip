package remip

import (
	"fmt"
	"net"
	"net/netip"
	"strings"
	"unicode"
)

func ParseTrusted(inputs []string) ([]netip.Prefix, error) {
	result := make([]netip.Prefix, 0, len(inputs))

	for _, s := range inputs {
		if prefix, err := netip.ParsePrefix(s); err == nil {
			result = append(result, prefix)
			continue
		}

		addr, err := netip.ParseAddr(s)
		if err != nil {
			return nil, fmt.Errorf("invalid address or prefix: %s", s)
		}

		bits := 32
		if addr.Is6() {
			bits = 128
		}

		result = append(result, netip.PrefixFrom(addr, bits))
	}

	return result, nil
}

func MustParseTrusted(inputs ...string) []netip.Prefix {
	res, err := ParseTrusted(inputs)
	if err != nil {
		panic(err)
	}
	return res
}

func extractRemoteIP(remote string) netip.Addr {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}

	ip, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}
	}

	return ip
}

func clearSpaces(src string) string {
	bl := strings.Builder{}
	bl.Grow(len(src))

	for _, b := range src {
		if !unicode.IsSpace(b) {
			bl.WriteRune(b)
		}
	}

	return bl.String()
}
