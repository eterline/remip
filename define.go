package remip

import (
	"github.com/eterline/remip/parser"
)

// Provided header by external systems
// About: https://developers.cloudflare.com/fundamentals/reference/http-headers
const (
	ExtHeaderCFConnectingIP   = "CF-Connecting-IP"
	ExtHeaderCFConnectingIPv6 = "CF-Connecting-IPv6"
	ExtHeaderTrueClientIP     = "True-Client-IP"
)

// Default headers for requests
const (
	HeaderForwarded     = "Forwarded"
	HeaderXForwardedFor = "X-Forwarded-For"
	HeaderXRealIP       = "X-Real-IP"
)

var (
	DefaultRegistry = map[string]HeaderParseFunc{
		HeaderForwarded:     parser.ParseForwarded,
		HeaderXForwardedFor: parser.ParseXForwardedFor,
		HeaderXRealIP:       parser.ParseXRealIP,
	}

	CloudflareRegistry = map[string]HeaderParseFunc{
		ExtHeaderCFConnectingIP:   parser.ParseXRealIP,
		ExtHeaderCFConnectingIPv6: parser.ParseXRealIP,
		ExtHeaderTrueClientIP:     parser.ParseXRealIP,
	}
)
