package main

import (
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// resolveWorkspace canonicalizes both repo root and workspace, then requires
// the workspace to stay inside the repo. Symlink escapes are rejected.
// This is a path boundary only, not an OS sandbox claim.
func resolveWorkspace(repo, workspace string) (string, error) {
	if workspace == "" {
		return "", errors.New("empty workspace")
	}
	repoReal, e := filepath.EvalSymlinks(repo)
	if e != nil {
		return "", e
	}
	abs, e := filepath.Abs(workspace)
	if e != nil {
		return "", e
	}
	real, e := filepath.EvalSymlinks(abs)
	if e != nil {
		return "", e
	}
	st, e := os.Stat(real)
	if e != nil || !st.IsDir() {
		return "", errors.New("workspace must exist and be a directory")
	}
	rel, e := filepath.Rel(repoReal, real)
	if e != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", errors.New("workspace escapes repo root")
	}
	return real, nil
}

// resolveRepoRoot requires an explicit canonical repo root. It never falls
// back to the process cwd, which may be unrelated to the project.
func resolveRepoRoot() (string, error) {
	root := os.Getenv("POCKET_REPO_ROOT")
	if strings.TrimSpace(root) == "" {
		return "", errors.New("POCKET_REPO_ROOT is required in live mode")
	}
	real, e := filepath.EvalSymlinks(root)
	if e != nil {
		return "", e
	}
	st, e := os.Stat(real)
	if e != nil || !st.IsDir() {
		return "", errors.New("repo root must exist and be a directory")
	}
	return filepath.Clean(real), nil
}

func main() {
	port := os.Getenv("POCKET_PORT")
	if port == "" {
		port = "8787"
	}
	var rt *Runtime
	if base := os.Getenv("POCKET_RUNTIME_URL"); base != "" {
		u, e := url.Parse(base)
		if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"))) {
			log.Fatal("runtime must be loopback HTTP or HTTPS")
		}
		if os.Getenv("POCKET_ENABLE_LIVE") != "yes" || os.Getenv("POCKET_RUNTIME_AGENT") == "" {
			log.Fatal("live mode requires explicit opt-in and preconfigured restricted agent")
		}
		repo, e := resolveRepoRoot()
		if e != nil {
			log.Fatal("invalid repo root: ", e)
		}
		workspace := os.Getenv("POCKET_RUNTIME_WORKSPACE")
		resolved, e := resolveWorkspace(repo, workspace)
		if e != nil {
			log.Fatal("invalid runtime workspace: ", e)
		}
		workspace = resolved
		rt = &Runtime{Base: base, Auth: os.Getenv("POCKET_RUNTIME_AUTH"), Agent: os.Getenv("POCKET_RUNTIME_AGENT"), Location: workspace, Repo: repo, Journal: filepath.Join(repo, ".gate-a1", "journal.json"), Client: &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	}
	localSecret, e := localAuthSecret()
	if e != nil {
		log.Fatal("local auth misconfigured: ", e)
	}
	// Initialize the providersMu-guarded in-memory provider store before both
	// mode branches so private HTTPS and local HTTP share one initialized map;
	// never assign to a nil map in private mode.
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	if origin := os.Getenv("POCKET_PRIVATE_ORIGIN"); origin != "" {
		password := os.Getenv("POCKET_PRIVATE_PASSWORD")
		cert, key := os.Getenv("POCKET_TLS_CERT"), os.Getenv("POCKET_TLS_KEY")
		bind := os.Getenv("POCKET_PRIVATE_BIND")
		if !validPrivateOrigin(origin) || len(password) < 24 || cert == "" || key == "" || bind == "" {
			log.Fatal("private mode requires exact HTTPS origin, private bind address, TLS cert/key and 24+ character password")
		}
		host, _, err := net.SplitHostPort(bind)
		ip := net.ParseIP(host)
		if err != nil || ip == nil || !(ip.IsPrivate() || ip.IsLoopback() || (ip.To4() != nil && ip.To4()[0] == 100 && ip.To4()[1] >= 64 && ip.To4()[1] <= 127)) {
			log.Fatal("private bind must be a private/VPN or loopback IP")
		}
		log.Printf("OpenPocket private single-user HTTPS: %s", origin)
		log.Fatal((&http.Server{Addr: bind, Handler: protectRemote(newHandler(rt), origin, password), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 60 * time.Second}).ListenAndServeTLS(cert, key))
	}
	// providersMu-guarded in-memory provider BYOK store must be initialized
	// before both mode branches so private HTTPS and local HTTP share one
	// initialized map; never assign to a nil map in private mode.
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1

	addr := net.JoinHostPort("127.0.0.1", port)
	log.Printf("OpenPocket: http://%s (live=%v local-auth=%v)", addr, rt != nil, localSecret != "")
	log.Fatal((&http.Server{Addr: addr, Handler: protectLocal(newHandler(rt), localSecret), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 60 * time.Second}).ListenAndServe())
}
