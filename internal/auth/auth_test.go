package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValid(t *testing.T) {
	if !Valid("abc", "abc") {
		t.Fatal("same key")
	}
	if Valid("abc", "abd") {
		t.Fatal("different")
	}
	if Valid("ab", "abc") {
		t.Fatal("length")
	}
}

func TestExtractKey(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.Header.Set("X-API-Key", "k1")
	got, err := ExtractKey(r)
	if err != nil || got != "k1" {
		t.Fatalf("x-api-key %q %v", got, err)
	}
	r2 := httptest.NewRequest(http.MethodPost, "/", nil)
	r2.Header.Set("Authorization", "Bearer k2")
	got, err = ExtractKey(r2)
	if err != nil || got != "k2" {
		t.Fatal("bearer")
	}
	r3 := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("api_key=k3"))
	r3.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	got, err = ExtractKey(r3)
	if err != nil || got != "k3" {
		t.Fatal("form")
	}
}

func TestExtractKeyIgnoresQueryString(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/v1/collect?api_key=from-query", strings.NewReader("api_key=from-body"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	got, err := ExtractKey(r)
	if err != nil || got != "from-body" {
		t.Fatalf("got %q err=%v want body key", got, err)
	}
	r2 := httptest.NewRequest(http.MethodPost, "/v1/collect?api_key=only-query", nil)
	got, err = ExtractKey(r2)
	if err != nil || got != "" {
		t.Fatalf("query-only key must be ignored, got %q err=%v", got, err)
	}
}
