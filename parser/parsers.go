package parser

import (
	"net/netip"
	"strings"
)

func ParseXForwardedFor(line string) (client netip.Addr, proxy []netip.Addr, ok bool) {
	if line == "" {
		return netip.Addr{}, nil, false
	}

	start := 0
	first := true

	for i := 0; i <= len(line); i++ {
		if i != len(line) && line[i] != ',' {
			continue
		}

		part := line[start:i]
		start = i + 1

		if part == "" {
			continue
		}

		ip, err := netip.ParseAddr(part)
		if err != nil {
			return netip.Addr{}, nil, false
		}

		if first {
			client = ip
			first = false
		} else {
			proxy = append(proxy, ip)
		}
	}

	if first {
		return netip.Addr{}, nil, false
	}

	return client, proxy, true
}

func ParseForwarded(line string) (client netip.Addr, proxies []netip.Addr, ok bool) {
	if line == "" {
		return netip.Addr{}, nil, false
	}

	first := true
	entryStart := 0

	for i := 0; i <= len(line); i++ {
		if i != len(line) && line[i] != ',' {
			continue
		}

		entry := strings.TrimSpace(line[entryStart:i])
		entryStart = i + 1

		if entry == "" {
			continue
		}

		paramStart := 0
		for j := 0; j <= len(entry); j++ {
			if j != len(entry) && entry[j] != ';' {
				continue
			}

			param := strings.TrimSpace(entry[paramStart:j])
			paramStart = (j + 1)

			if len(param) < 4 {
				continue
			}

			// parse: "for="
			if (param[0]|0x20) != 'f' ||
				(param[1]|0x20) != 'o' ||
				(param[2]|0x20) != 'r' ||
				param[3] != '=' {
				continue
			}

			v := strings.TrimSpace(param[4:])
			v = strings.Trim(v, `"`)

			ip, ok := parseFrdFor(v)
			if !ok {
				break
			}

			if first {
				client = ip
				first = false
			} else {
				proxies = append(proxies, ip)
			}

			break
		}
	}

	if first {
		return netip.Addr{}, nil, false
	}

	return client, proxies, true
}

func ParseXRealIP(line string) (client netip.Addr, proxies []netip.Addr, ok bool) {
	ip, err := netip.ParseAddr(line)
	if err != nil {
		return netip.Addr{}, nil, false
	}
	return ip, nil, true
}
