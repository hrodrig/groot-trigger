package proxy

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientIPIgnoresForwardedWhenUntrusted(t *testing.T) {
	tp := ParseTrustedProxies("")
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.5:1234"
	r.Header.Set("X-Forwarded-For", "1.2.3.4")
	if got := ClientIP(r, tp); got != "10.0.0.5" {
		t.Fatalf("got %q", got)
	}
}

func TestClientIPUsesXFFWhenTrusted(t *testing.T) {
	tp := ParseTrustedProxies("10.0.0.0/8")
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.5:1234"
	r.Header.Set("X-Forwarded-For", "1.2.3.4")
	if got := ClientIP(r, tp); got != "1.2.3.4" {
		t.Fatalf("got %q", got)
	}
}

// Client spoofs leftmost XFF; Ingress appends the real client. Peel right→left
// through trusted hops so the spoofed prefix cannot bypass per-IP limits (C1).
func TestClientIPPeelsTrustedXFFFromRight(t *testing.T) {
	tp := ParseTrustedProxies("198.51.100.0/24,10.0.0.0/8")
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.5:1234"
	// spoofed, real-client, ingress-hop
	r.Header.Set("X-Forwarded-For", "1.2.3.4, 203.0.113.50, 198.51.100.7")
	if got := ClientIP(r, tp); got != "203.0.113.50" {
		t.Fatalf("got %q want real client", got)
	}
}

func TestClientIPRightmostWhenProxyOnlyAppendsRemoteAddr(t *testing.T) {
	tp := ParseTrustedProxies("10.0.0.0/8")
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.5:1234"
	r.Header.Set("X-Forwarded-For", "1.2.3.4, 203.0.113.50")
	if got := ClientIP(r, tp); got != "203.0.113.50" {
		t.Fatalf("got %q want rightmost untrusted", got)
	}
}

func TestClientIPUsesXRealIP(t *testing.T) {
	tp := ParseTrustedProxies("10.0.0.5")
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.5:9"
	r.Header.Set("X-Real-IP", "203.0.113.9")
	if got := ClientIP(r, tp); got != "203.0.113.9" {
		t.Fatalf("got %q", got)
	}
}

func TestParseTrustedProxiesSkipsBad(t *testing.T) {
	tp := ParseTrustedProxies("not-a-cidr, , 192.0.2.1")
	if tp.Empty() {
		t.Fatal("expected one net")
	}
	if !tp.ContainsIP(mustIP("192.0.2.1")) {
		t.Fatal("missing")
	}
	if tp.ContainsIP(nil) {
		t.Fatal("nil")
	}
}

func TestPeerIPBare(t *testing.T) {
	if peerIP("10.1.2.3") != "10.1.2.3" {
		t.Fatal("bare")
	}
}

func mustIP(s string) net.IP {
	ip := net.ParseIP(s)
	if ip == nil {
		panic(s)
	}
	return ip
}
