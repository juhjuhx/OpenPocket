# R5-05 Provider credential storage verification (RG-333-02)

## Finding
- Pre-R5-04 builds (<=3e0a25b, shipped in r33.2/r33.3 APKs) defined
  `Auth string json:"auth,omitempty"` (server.go:49 @3e0a25b) and `saveProviders`
  marshalled the full ProviderConfig list to `<repo>/.gate-a1/providers.json`
  mode 0600 — the bearer token was persisted in plaintext to a workspace file
  that the Agent can read. This is the RG-333-02 P0 defect.

## Fix (commit f372253, already shipped in r33.4)
- `ProviderConfig.Auth` is now `json:"-"` (server.go:52): bearer tokens live in
  memory for the current process only and are never marshalled to disk.
- After process restart the credential must be re-entered by the Owner
  (in-memory only, no silent failure, POST/DELETE return real save errors).

## Verification (this round, synthetic credentials only)
- `go test -count=1 -run TestSaveProvidersNeverPersistsAuth ./` PASS (0.487s):
  - saveProviders() output for a provider carrying `sk-super-secret-bearer`
    contains no `Auth` key and no token substring;
  - loadProviders() reload yields empty Auth (fail-closed, no resurrection).
- Runtime em file mode: 0600 file, 0700 dir (defense in depth, not the fix).
- Device data migration: emulator acceptance for r33.4 used a clean
  uninstall+install (app-private storage wiped), so no legacy plaintext
  providers.json with `auth` field remains on the isolated test device.
- Real Owner devices upgrading from r33.3 may still hold the legacy file; the
  app never reads the `auth` field back into memory (json:"-" on load), and
  Owner instructions (INSTALL-ANDROID-zh-TW.md) must carry the one-time manual
  cleanup note.

## Status
- RG-333-02 RESOLVED in product code (r33.4). No second credential engine
  introduced; OpenCode native auth path retained.
