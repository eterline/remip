package remip

import (
	"fmt"
	"net/http"
	"net/netip"
)

type HeaderParseFunc func(line string) (client netip.Addr, proxy []netip.Addr, ok bool)

type RemIP struct {
	lookupHeaders bool
	registry      map[string]HeaderParseFunc
	trustTo       []netip.Prefix
}

func NewRemIP() *RemIP {
	return &RemIP{
		lookupHeaders: false,
		registry:      nil,
		trustTo:       nil,
	}
}

func NewRemIPHeaders(reg map[string]HeaderParseFunc, trust ...netip.Prefix) (*RemIP, error) {
	if reg == nil {
		return nil, fmt.Errorf("RemIP: header registry is nil")
	}

	return &RemIP{
		lookupHeaders: true,
		registry:      reg,
		trustTo:       trust,
	}, nil
}

func (r *RemIP) proxyIsTrusted(ip netip.Addr) bool {
	if len(r.trustTo) == 0 {
		return true
	}

	for _, sub := range r.trustTo {
		if sub.Contains(ip) {
			return true
		}
	}

	return false
}

func (r *RemIP) ClientLookup(req *http.Request) *remoteInfo {
	remoteIP := extractRemoteIP(req.RemoteAddr)

	if r.lookupHeaders && r.proxyIsTrusted(remoteIP) {
		if r.registry == nil {
			panic("RemIP: header registry is nil")
		}

		for header, lookup := range r.registry {
			rawHeader := req.Header.Get(header)
			if rawHeader == "" {
				continue
			}

			rawHeader = clearSpaces(rawHeader)

			if client, chain, ok := lookup(rawHeader); ok {
				return &remoteInfo{
					Client:  client,
					Proxies: chain,

					Header:  header,
					Proxied: true,
					Trust:   true,
				}
			}
		}
	}

	// remote fallback
	return &remoteInfo{
		Client:  remoteIP,
		Proxies: nil,

		Header:  "",
		Proxied: false,
		Trust:   r.lookupHeaders,
	}
}

type remoteInfo struct {
	Client  netip.Addr
	Proxies []netip.Addr

	Header  string
	Proxied bool
	Trust   bool
}

func (i *remoteInfo) ClientIP() netip.Addr {
	return i.Client
}

func (i *remoteInfo) ProxyChain() []netip.Addr {
	return i.Proxies
}

func (i *remoteInfo) Proxy() bool {
	return i.Proxied || len(i.Proxies) > 0
}

func (i *remoteInfo) From() string {
	return i.Header
}

func (i *remoteInfo) Trusted() bool {
	return i.Trust
}
