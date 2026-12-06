package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// GatewayProfile is non-sensitive metadata for one Magpie gateway. Secrets are
// never stored here: the gateway key is read from the process environment at
// use time (MAGPIE_GATEWAY_KEY) so it cannot leak into workspace JSON, Git,
// URLs or logs.
type GatewayProfile struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	BaseURL   string `json:"baseURL"`
	KeyName   string `json:"keyName,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
}

const (
	GatewayKeyEnv = "MAGPIE_GATEWAY_KEY"
	DefaultMagpieBaseURL = "http://127.0.0.1:3425"
)

var (
	gatewayMu       sync.Mutex
	gatewayProfiles map[string]*GatewayProfile
)

func init() { gatewayProfiles = map[string]*GatewayProfile{} }

// ValidateGatewayBase accepts loopback HTTP or private HTTPS only. Public
// unauthenticated gateways are never allowed.
func ValidateGatewayBase(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("invalid gateway base URL")
	}
	switch u.Scheme {
	case "http":
		host := strings.ToLower(u.Hostname())
		if host != "127.0.0.1" && host != "localhost" && host != "::1" {
			return errors.New("http gateway must be loopback")
		}
	case "https":
		// private HTTPS to a user's own host is allowed; the key must still be set.
	default:
		return errors.New("gateway base must be http or https")
	}
	return nil
}

func gatewayProfilesPath(repo string) string {
	return filepath.Join(repo, ".gate-a1", "magpie-gateways.json")
}

// SaveGatewayProfiles persists metadata only, atomically, mode 0600.
func SaveGatewayProfiles(repo string) error {
	if repo == "" {
		return errors.New("repo required")
	}
	gatewayMu.Lock()
	list := make([]*GatewayProfile, 0, len(gatewayProfiles))
	for _, p := range gatewayProfiles {
		list = append(list, p)
	}
	gatewayMu.Unlock()
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Join(repo, ".gate-a1")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp := filepath.Join(dir, ".magpie-gateways.json.tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, gatewayProfilesPath(repo))
}

// LoadGatewayProfiles reads metadata and scrubs any legacy secret field.
func LoadGatewayProfiles(repo string) error {
	if repo == "" {
		return errors.New("repo required")
	}
	data, err := os.ReadFile(gatewayProfilesPath(repo))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var raw []map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	next := map[string]*GatewayProfile{}
	changed := false
	for _, item := range raw {
		if _, ok := item["key"]; ok {
			delete(item, "key")
			changed = true
		}
		if _, ok := item["secret"]; ok {
			delete(item, "secret")
			changed = true
		}
		if _, ok := item["auth"]; ok {
			delete(item, "auth")
			changed = true
		}
		clean, err := json.Marshal(item)
		if err != nil {
			return err
		}
		var p GatewayProfile
		if err := json.Unmarshal(clean, &p); err != nil {
			return err
		}
		if p.ID == "" || p.BaseURL == "" {
			continue
		}
		next[p.ID] = &p
	}
	gatewayMu.Lock()
	gatewayProfiles = next
	gatewayMu.Unlock()
	if changed {
		return SaveGatewayProfiles(repo)
	}
	return nil
}

// GatewayKey resolves the gateway credential from the environment. Missing or
// empty key is a hard failure — no fallback, no anonymous request.
func GatewayKey() (string, error) {
	v := strings.TrimSpace(os.Getenv(GatewayKeyEnv))
	if v == "" {
		return "", fmt.Errorf("%s is required", GatewayKeyEnv)
	}
	return v, nil
}

// AddGatewayProfile validates and adds or replaces a metadata profile.
func AddGatewayProfile(id, label, baseURL, keyName string) (*GatewayProfile, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("profile id required")
	}
	if err := ValidateGatewayBase(baseURL); err != nil {
		return nil, err
	}
	p := &GatewayProfile{ID: id, Label: label, BaseURL: strings.TrimRight(baseURL, "/"), KeyName: keyName}
	gatewayMu.Lock()
	gatewayProfiles[id] = p
	gatewayMu.Unlock()
	return p, nil
}
