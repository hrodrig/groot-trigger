// Package auth validates the shared API key (constant-time).
package auth

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

// ExtractKey returns the presented API key from headers or form field api_key.
// The key is never read from the query string (SPEC §4). ParseForm errors
// (including http.MaxBytesError) are returned to the caller.
func ExtractKey(r *http.Request) (string, error) {
	if h := strings.TrimSpace(r.Header.Get("X-API-Key")); h != "" {
		return h, nil
	}
	if ah := strings.TrimSpace(r.Header.Get("Authorization")); ah != "" {
		const p = "Bearer "
		if len(ah) > len(p) && strings.EqualFold(ah[:len(p)], p) {
			return strings.TrimSpace(ah[len(p):]), nil
		}
	}
	if err := r.ParseForm(); err != nil {
		return "", err
	}
	// PostForm only — never query string (SPEC §4 / C4).
	return strings.TrimSpace(r.PostForm.Get("api_key")), nil
}

// Valid reports whether presented matches expected (constant-time when same length).
func Valid(presented, expected string) bool {
	if expected == "" {
		return false
	}
	a := []byte(presented)
	b := []byte(expected)
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare(a, b) == 1
}
