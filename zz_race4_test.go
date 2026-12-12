package main

import (
	"bytes"
	"net/http/httptest"
	"sync"
	"testing"
)

// Regression guard: all providers-map access must go through providersMu.
// Before the fix the handlers used the handler-local mu while load/save used
// providersMu, so concurrent POST + GET /pocket/settings raced on the map.
func TestProviderMapUsesSingleMutex(t *testing.T) {
	dir := t.TempDir()
	providers = map[string]*ProviderConfig{}
	nextProviderID = 1
	rt := &Runtime{Base: "http://127.0.0.1:4096", Auth: "x", Repo: dir}
	h := newHandler(rt)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(3)
		go func() {
			defer wg.Done()
			body := []byte(`{"provider":"p","endpoint":"https://e.invalid/v1","model":"m","auth":"t"}`)
			req := httptest.NewRequest("POST", "/pocket/providers", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			h.ServeHTTP(httptest.NewRecorder(), req)
		}()
		go func() {
			defer wg.Done()
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/pocket/settings", nil))
		}()
		go func() {
			defer wg.Done()
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/pocket/providers", nil))
		}()
	}
	wg.Wait()
}
