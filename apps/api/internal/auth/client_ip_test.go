package auth

import (
	"net/http/httptest"
	"testing"
)

func TestIPExtractorTrustsOnlyTheSharedSecret(t *testing.T) {
	const secret = "proxy-test-secret-that-is-at-least-32-bytes"
	for _, test := range []struct {
		name, configured, sent, clientIP, want string
	}{
		{name: "web server", configured: secret, sent: secret, clientIP: "203.0.113.7", want: "203.0.113.7"},
		{name: "wrong secret", configured: secret, sent: "guess", clientIP: "203.0.113.7", want: "192.0.2.1"},
		{name: "no secret sent", configured: secret, clientIP: "203.0.113.7", want: "192.0.2.1"},
		{name: "no secret configured", clientIP: "203.0.113.7", want: "192.0.2.1"},
		{name: "damaged address", configured: secret, sent: secret, clientIP: "203.0.113.7, 1.1.1.1", want: "192.0.2.1"},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", nil) // RemoteAddr is 192.0.2.1:1234
			req.Header.Set("X-Forwarded-For", "198.51.100.1")
			req.Header.Set("X-Real-IP", "198.51.100.2")
			req.Header.Set(headerProxySecret, test.sent)
			req.Header.Set(headerClientIP, test.clientIP)
			if actual := IPExtractor(test.configured)(req); actual != test.want {
				t.Fatalf("client address = %s, want %s", actual, test.want)
			}
		})
	}
}

func TestClientNetwork(t *testing.T) {
	for ip, want := range map[string]string{
		"203.0.113.7": "203.0.113.7", "::ffff:203.0.113.7": "203.0.113.7",
		"2001:db8:1:2:aaaa::1": "2001:db8:1:2::", "2001:db8:1:2:bbbb::2": "2001:db8:1:2::",
	} {
		if actual, ok := clientNetwork(ip); !ok || actual.String() != want {
			t.Errorf("clientNetwork(%s) = %s, %v; want %s", ip, actual, ok, want)
		}
	}
	if _, ok := clientNetwork("unknown"); ok {
		t.Error("an unknown address must not be accepted")
	}
}

func TestValidPhone(t *testing.T) {
	for phone, want := range map[string]bool{
		"+48501002003": true, "+12025550123": true,
		"+480501002003": false, "+4850100200": false, "+485010020030": false, "501002003": false,
	} {
		if validPhone(phone) != want {
			t.Errorf("validPhone(%s) = %v", phone, !want)
		}
	}
}
