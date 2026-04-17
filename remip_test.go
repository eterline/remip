package remip_test

import (
	"net/http"
	"net/netip"
	"testing"

	"github.com/eterline/remip"
)

func mockParser(header string) (netip.Addr, []netip.Addr, bool) {
	ip, err := netip.ParseAddr(header)
	if err != nil {
		return netip.Addr{}, nil, false
	}
	return ip, nil, true
}

type Info interface {
	ClientIP() netip.Addr
	ProxyChain() []netip.Addr
	Proxy() bool
	From() string
	Trusted() bool
}

type expect struct {
	client  netip.Addr
	proxies []netip.Addr
	header  string
	proxied bool
	trust   bool
}

func mustAddr(s string) netip.Addr {
	a, err := netip.ParseAddr(s)
	if err != nil {
		panic(err)
	}
	return a
}

func mustPrefix(s string) netip.Prefix {
	p, err := netip.ParsePrefix(s)
	if err != nil {
		panic(err)
	}
	return p
}

func check(t *testing.T, got Info, exp expect) {
	t.Helper()

	if got.ClientIP() != exp.client {
		t.Fatalf("ClientIP: got %v, want %v", got.ClientIP(), exp.client)
	}

	if got.From() != exp.header {
		t.Fatalf("Header: got %q, want %q", got.From(), exp.header)
	}

	if got.Proxy() != exp.proxied {
		t.Fatalf("Proxy: got %v, want %v", got.Proxy(), exp.proxied)
	}

	if got.Trusted() != exp.trust {
		t.Fatalf("Trusted: got %v, want %v", got.Trusted(), exp.trust)
	}

	if len(got.ProxyChain()) != len(exp.proxies) {
		t.Fatalf("ProxyChain length: got %d, want %d", len(got.ProxyChain()), len(exp.proxies))
	}
}

func TestClientLookup(t *testing.T) {
	reg := map[string]remip.HeaderParseFunc{
		"X-Forwarded-For": mockParser,
	}

	tests := []struct {
		name  string
		remip *remip.RemIP
		req   *http.Request
		exp   expect
	}{
		{
			name:  "no headers fallback",
			remip: remip.NewRemIP(),
			req: &http.Request{
				RemoteAddr: "1.1.1.1:1234",
				Header:     http.Header{},
			},
			exp: expect{
				client:  mustAddr("1.1.1.1"),
				proxies: nil,
				header:  "",
				proxied: false,
				trust:   false,
			},
		},
		{
			name: "trusted proxy uses header",
			remip: func() *remip.RemIP {
				r, _ := remip.NewRemIPHeaders(reg, mustPrefix("192.168.0.0/16"))
				return r
			}(),
			req: &http.Request{
				RemoteAddr: "192.168.1.10:1234",
				Header: http.Header{
					"X-Forwarded-For": []string{"8.8.8.8"},
				},
			},
			exp: expect{
				client:  mustAddr("8.8.8.8"),
				proxies: nil,
				header:  "X-Forwarded-For",
				proxied: true,
				trust:   true,
			},
		},
		{
			name: "untrusted proxy ignores header",
			remip: func() *remip.RemIP {
				r, _ := remip.NewRemIPHeaders(reg, mustPrefix("10.0.0.0/8"))
				return r
			}(),
			req: &http.Request{
				RemoteAddr: "192.168.1.10:1234",
				Header: http.Header{
					"X-Forwarded-For": []string{"8.8.8.8"},
				},
			},
			exp: expect{
				client:  mustAddr("192.168.1.10"),
				proxies: nil,
				header:  "",
				proxied: false,
				trust:   true,
			},
		},
		{
			name: "empty header skipped",
			remip: func() *remip.RemIP {
				r, _ := remip.NewRemIPHeaders(reg, mustPrefix("192.168.0.0/16"))
				return r
			}(),
			req: &http.Request{
				RemoteAddr: "192.168.1.10:1234",
				Header: http.Header{
					"X-Forwarded-For": []string{""},
				},
			},
			exp: expect{
				client:  mustAddr("192.168.1.10"),
				proxies: nil,
				header:  "",
				proxied: false,
				trust:   true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.remip.ClientLookup(tt.req)
			check(t, got, tt.exp)
		})
	}
}

func TestNewRemIPHeaders(t *testing.T) {
	_, err := remip.NewRemIPHeaders(nil)
	if err == nil {
		t.Fatalf("expected error for nil registry")
	}
}
