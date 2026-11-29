package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"
)

// Explicit work intent requires tool support; normal text uses the existing router.
func chooseTask(models []Model, sticky, text, intent string) *Model {
	switch intent {
	case "", "chat", "write", "research":
		return choose(models, sticky, text)
	case "work", "document":
		var best *Model
		for _, m := range models {
			if !m.Capabilities.Tools || !eligible(m) {
				continue
			}
			if m.key() == sticky {
				return &m
			}
			if best == nil {
				copy := m
				best = &copy
			}
		}
		return best
	default:
		return nil
	}
}

// Remote mode is deliberately single-user. The TLS listener is configured by the owner.
func protectRemote(next http.Handler, origin, password string) http.Handler {
	u, err := url.Parse(origin)
	expected := ""
	if err == nil && u.Scheme == "https" {
		expected = u.Host
	}
	want := sha256.Sum256([]byte(password))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if expected == "" || r.Host != expected || r.TLS == nil {
			http.Error(w, "invalid HTTPS host", 403)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != origin {
			http.Error(w, "origin rejected", 403)
			return
		}
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "cross-site rejected", 403)
			return
		}
		user, pass, ok := r.BasicAuth()
		got := sha256.Sum256([]byte(pass))
		if !ok || user != "pocket" || subtle.ConstantTimeCompare(want[:], got[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="OpenPocket private"`)
			http.Error(w, "authentication required", 401)
			return
		}
		clone := r.Clone(r.Context())
		clone.Host = "localhost"
		clone.Header.Del("Origin")
		clone.Header.Del("Authorization")
		next.ServeHTTP(w, clone)
	})
}
func validPrivateOrigin(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == "" && !strings.Contains(s, "\n")
}
