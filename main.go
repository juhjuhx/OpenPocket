package main

import (
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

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
		workspace := os.Getenv("POCKET_RUNTIME_WORKSPACE")
		if abs, e := filepath.Abs(workspace); workspace == "" || e != nil {
			log.Fatal("live mode requires a repo-local workspace via POCKET_RUNTIME_WORKSPACE")
		} else {
			cwd, e := os.Getwd()
			if e != nil || (abs != cwd && !strings.HasPrefix(abs, cwd+string(os.PathSeparator))) {
				log.Fatal("runtime workspace must be inside the current repo, not the home directory or another project")
			}
			if st, e := os.Stat(abs); e != nil || !st.IsDir() {
				log.Fatal("runtime workspace must exist and be a directory")
			}
			workspace = abs
		}
		rt = &Runtime{Base: base, Auth: os.Getenv("POCKET_RUNTIME_AUTH"), Agent: os.Getenv("POCKET_RUNTIME_AGENT"), Location: workspace, Client: &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	}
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
	addr := net.JoinHostPort("127.0.0.1", port)
	log.Printf("OpenPocket: http://%s (live=%v)", addr, rt != nil)
	log.Fatal((&http.Server{Addr: addr, Handler: newHandler(rt), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 60 * time.Second}).ListenAndServe())
}
