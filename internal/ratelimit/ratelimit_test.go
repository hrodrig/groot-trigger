package ratelimit

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hrodrig/groot-trigger/internal/config"
	"github.com/hrodrig/groot-trigger/internal/proxy"
)

func TestPerIPLimit(t *testing.T) {
	l := New(config.LimitSpec{Requests: 2, Window: time.Minute}, config.LimitSpec{}, proxy.ParseTrustedProxies(""))
	r := httptest.NewRequest(http.MethodPost, "/v1/collect", nil)
	r.RemoteAddr = "192.0.2.1:1"
	if !l.Allow(r) {
		t.Fatal("first should pass")
	}
	if !l.Allow(r) {
		t.Fatal("second should pass")
	}
	if l.Allow(r) {
		t.Fatal("third should fail")
	}
}

func TestGlobalLimit(t *testing.T) {
	l := New(config.LimitSpec{}, config.LimitSpec{Requests: 1, Window: time.Minute}, proxy.ParseTrustedProxies(""))
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.RemoteAddr = "192.0.2.1:1"
	if !l.Allow(r) {
		t.Fatal("first")
	}
	if l.Allow(r) {
		t.Fatal("global should block")
	}
}

func TestNilLimiterAllows(t *testing.T) {
	var l *Limiter
	if !l.Allow(httptest.NewRequest(http.MethodGet, "/", nil)) {
		t.Fatal("nil")
	}
	l = New(config.LimitSpec{}, config.LimitSpec{}, proxy.ParseTrustedProxies(""))
	if !l.Allow(httptest.NewRequest(http.MethodGet, "/", nil)) {
		t.Fatal("disabled")
	}
}

func TestPerIPMapCapped(t *testing.T) {
	l := New(config.LimitSpec{Requests: 100, Window: time.Minute}, config.LimitSpec{}, proxy.ParseTrustedProxies(""))
	l.perIP.maxKeys = 8
	for i := 0; i < 40; i++ {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		r.RemoteAddr = net.IPv4(192, 0, 2, byte(i)).String() + ":1"
		if !l.Allow(r) {
			t.Fatalf("allow %d", i)
		}
	}
	if n := l.perIP.len(); n > 8 {
		t.Fatalf("limiters=%d want ≤8", n)
	}
}
