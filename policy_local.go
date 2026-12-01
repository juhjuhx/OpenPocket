package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"os"
	"strings"
)

// Android Standalone local-auth mode.
//
// The native host generates a high-entropy secret per install, keeps it in
// app-private storage, and passes it to this process through the environment
// only. The secret is never written to web assets, URLs, storage APIs, logs or
// the OpenCode child process. The OpenCode runtime secret is a separate value
// (OPENCODE_SERVER_PASSWORD) and must not be reused here.
//
// Scope: the workbench shell (/ , /index.html, /app.js, /style.css) stays public
// because it carries no user data; every /pocket/* endpoint requires the
// credential. A WebView therefore loads the shell normally and is challenged
// once, by its own realm, on the first API call.
const (
	// localAuthRealm is dedicated to this service so a WebView can tell it
	// apart from any other loopback listener before handing over a credential.
	localAuthRealm = `Basic realm="OpenPocket local"`

	localAuthUser = "pocket"

	// localSecretMinLen keeps a misconfigured host from shipping a guessable
	// credential. 32 bytes of base64url entropy is ~43 characters.
	localSecretMinLen = 24
)

// localAuthSecret resolves the local-auth configuration.
//
// POCKET_LOCAL_AUTH unset/empty  -> desktop mode, no local credential required.
// POCKET_LOCAL_AUTH=required      -> POCKET_LOCAL_PASSWORD must be present and
//                                    long enough, otherwise startup fails.
func localAuthSecret() (string, error) {
	mode := strings.TrimSpace(os.Getenv("POCKET_LOCAL_AUTH"))
	switch mode {
	case "":
		return "", nil
	case "required":
		secret := os.Getenv("POCKET_LOCAL_PASSWORD")
		if strings.TrimSpace(secret) == "" {
			return "", errors.New("POCKET_LOCAL_AUTH=required needs POCKET_LOCAL_PASSWORD")
		}
		if len(secret) < localSecretMinLen {
			return "", errors.New("POCKET_LOCAL_PASSWORD must be at least 24 characters")
		}
		return secret, nil
	default:
		return "", errors.New("POCKET_LOCAL_AUTH must be unset or required")
	}
}

// protectLocal gates every /pocket/* request on a Basic credential.
//
// An empty secret means desktop mode: the handler is returned unchanged, so
// existing local and remote behaviour is preserved exactly.
func protectLocal(next http.Handler, secret string) http.Handler {
	if secret == "" {
		return next
	}
	want := sha256.Sum256([]byte(secret))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !localProtectedPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		user, pass, ok := r.BasicAuth()
		got := sha256.Sum256([]byte(pass))
		if !ok || user != localAuthUser || subtle.ConstantTimeCompare(want[:], got[:]) != 1 {
			w.Header().Set("WWW-Authenticate", localAuthRealm)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"local authentication required"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// localProtectedPath reports whether a path carries user data and must be
// authenticated. The static shell is deliberately excluded.
func localProtectedPath(p string) bool {
	return p == "/pocket" || strings.HasPrefix(p, "/pocket/")
}

// checkAuthModes keeps the three deployments from being combined by accident.
// A single process is either a desktop bridge, an Android local-auth bridge, or
// a private HTTPS bridge; mixing them would leave a credential path unclear.
func checkAuthModes(localSecret, privateOrigin string) error {
	if localSecret != "" && privateOrigin != "" {
		return errors.New("local auth and private remote mode are mutually exclusive")
	}
	return nil
}
