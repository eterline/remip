package parser_test

import (
	"net/netip"
	"reflect"
	"testing"

	"github.com/eterline/remip/parser"
)

func TestParseXForwardedFor(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		client string
		proxy  []string
		ok     bool
	}{
		{
			name:   "single ipv4",
			input:  "203.0.113.10",
			client: "203.0.113.10",
			ok:     true,
		},
		{
			name:   "single ipv6",
			input:  "2001:db8::1",
			client: "2001:db8::1",
			ok:     true,
		},
		{
			name:   "client and proxies",
			input:  "203.0.113.10, 10.0.0.1, 192.168.1.1",
			client: "203.0.113.10",
			proxy:  []string{"10.0.0.1", "192.168.1.1"},
			ok:     true,
		},
		{
			name:   "spaces everywhere",
			input:  "   203.0.113.10   ,    10.0.0.1   ",
			client: "203.0.113.10",
			proxy:  []string{"10.0.0.1"},
			ok:     true,
		},
		{
			name:  "empty",
			input: "",
			ok:    false,
		},
		{
			name:  "only commas",
			input: ",,,",
			ok:    false,
		},
		{
			name:  "invalid client",
			input: "abc, 10.0.0.1",
			ok:    false,
		},
		{
			name:  "invalid proxy",
			input: "203.0.113.10, nope",
			ok:    false,
		},
		{
			name:   "skip empty items",
			input:  "203.0.113.10, , 10.0.0.1",
			client: "203.0.113.10",
			proxy:  []string{"10.0.0.1"},
			ok:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, proxies, ok := parser.ParseXForwardedFor(tt.input)

			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v", ok, tt.ok)
			}

			if !ok {
				return
			}

			wantClient := netip.MustParseAddr(tt.client)
			if client != wantClient {
				t.Fatalf("client = %v, want %v", client, wantClient)
			}

			var wantProxy []netip.Addr
			for _, p := range tt.proxy {
				wantProxy = append(wantProxy, netip.MustParseAddr(p))
			}

			if !reflect.DeepEqual(proxies, wantProxy) {
				t.Fatalf("proxy = %v, want %v", proxies, wantProxy)
			}
		})
	}
}

func TestParseForwarded(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		client string
		proxy  []string
		ok     bool
	}{
		{
			name:   "simple ipv4",
			input:  "for=203.0.113.10",
			client: "203.0.113.10",
			ok:     true,
		},
		{
			name:   "ipv4 with proto",
			input:  "for=203.0.113.10;proto=https",
			client: "203.0.113.10",
			ok:     true,
		},
		{
			name:   "multiple entries",
			input:  "for=203.0.113.10, for=10.0.0.1",
			client: "203.0.113.10",
			proxy:  []string{"10.0.0.1"},
			ok:     true,
		},
		{
			name:   "ipv6 quoted",
			input:  `for="[2001:db8::1]"`,
			client: "2001:db8::1",
			ok:     true,
		},
		{
			name:   "ipv6 and proxy",
			input:  `for="[2001:db8::1]";proto=https, for=10.0.0.1`,
			client: "2001:db8::1",
			proxy:  []string{"10.0.0.1"},
			ok:     true,
		},
		{
			name:   "case insensitive",
			input:  "FoR=203.0.113.10",
			client: "203.0.113.10",
			ok:     true,
		},
		{
			name:   "ignore non-for params",
			input:  "proto=https;host=example.com;for=203.0.113.10",
			client: "203.0.113.10",
			ok:     true,
		},
		{
			name:   "quoted ipv4",
			input:  `for="203.0.113.10"`,
			client: "203.0.113.10",
			ok:     true,
		},
		{
			name:   "unknown then valid",
			input:  "for=unknown, for=203.0.113.10",
			client: "203.0.113.10",
			ok:     true,
		},
		{
			name:  "empty",
			input: "",
			ok:    false,
		},
		{
			name:  "no for parameter",
			input: "proto=https",
			ok:    false,
		},
		{
			name:  "invalid ip",
			input: "for=abc",
			ok:    false,
		},
		{
			name:   "invalid second hop ignored by parseFrdFor",
			input:  "for=203.0.113.10, for=unknown",
			client: "203.0.113.10",
			ok:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, proxies, ok := parser.ParseForwarded(tt.input)

			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v", ok, tt.ok)
			}

			if !ok {
				return
			}

			wantClient := netip.MustParseAddr(tt.client)
			if client != wantClient {
				t.Fatalf("client = %v, want %v", client, wantClient)
			}

			var wantProxy []netip.Addr
			for _, p := range tt.proxy {
				wantProxy = append(wantProxy, netip.MustParseAddr(p))
			}

			if !reflect.DeepEqual(proxies, wantProxy) {
				t.Fatalf("proxy = %v, want %v", proxies, wantProxy)
			}
		})
	}
}
