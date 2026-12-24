package auth

import (
	"crypto/subtle"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/labstack/echo/v4"
)

const (
	// headerProxySecret proves that the request comes from our own web server.
	headerProxySecret = "X-Garage-Proxy-Secret"
	// headerClientIP is the browser address as seen by that server.
	headerClientIP = "X-Garage-Client-IP"
)

// IPExtractor makes c.RealIP() safe to use in limits. X-Forwarded-For and
// X-Real-IP are ignored because anyone who reaches the API can send them. Only
// a caller that knows the shared secret may name another address.
func IPExtractor(proxySecret string) echo.IPExtractor {
	return func(req *http.Request) string {
		if proxySecret != "" && subtle.ConstantTimeCompare([]byte(req.Header.Get(headerProxySecret)), []byte(proxySecret)) == 1 {
			if address, err := netip.ParseAddr(strings.TrimSpace(req.Header.Get(headerClientIP))); err == nil {
				return address.Unmap().WithZone("").String()
			}
		}
		host, _, err := net.SplitHostPort(req.RemoteAddr)
		if err != nil {
			return req.RemoteAddr
		}
		return host
	}
}

// clientNetwork is the unit of the IP limits. One IPv6 customer normally has a
// whole /64, so counting single addresses would not limit anything.
func clientNetwork(ip string) (netip.Addr, bool) {
	address, err := netip.ParseAddr(ip)
	if err != nil {
		return netip.Addr{}, false
	}
	address = address.Unmap().WithZone("")
	if address.Is4() {
		return address, true
	}
	prefix, err := address.Prefix(64)
	if err != nil {
		return netip.Addr{}, false
	}
	return prefix.Addr(), true
}
