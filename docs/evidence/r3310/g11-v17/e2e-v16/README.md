# v16 Android E2E evidence (R33.10 F06–F12 closure)

Device: emulator-5554 (b1_avd, android-35, arm64-v8a), APK versionCode 16
(`r33.10-owner-candidate-v16`), installed as an upgrade over v15 (data preserved).

Chain verified: Android WebView UI → Go Bridge (127.0.0.1:8787) → pinned
OpenCode 2.4.2 → isolated loopback fixture provider (127.0.0.1:4691) →
assistant reply → journal → rendered UI.

## Files

| file | what it shows |
| --- | --- |
| `status.json` | `/pocket/status`: mode=runtime, catalog 84 models / 11 eligible, ready_for_submission=true |
| `messages-ses_*.json` | two distinct fixture turns (ALPHA / BETA), both `outcome=succeeded` |
| `messages-ui-turn.json` | turn submitted from the WebView UI, `FIXTURE-REPLY[...]` returned |
| `diagnostics.zip` | real SAF-payload diagnostic bundle, 6 entries, manifest 5/5 verified |
| `device-opencode.json` | on-device provider config (router-eligible `opencode` provider) |
| `bridge.log`, `opencode.log`, `logcat.txt` | runtime logs for the session |
| `ui-tasks-view.xml`, `ui-assistant-reply.png` | UI state rendering the assistant reply |
| `v16-e2e-fixture-requests.log` | fixture-side request trace (one create + one prompt per turn) |

## Turn evidence

Three unique turns, each a distinct requestID, distinct session, distinct text:

1. `cr-v16-e2e-101` → `V16-E2E-ALPHA` → `FIXTURE-REPLY[Reply with exactly: V16-E2E-ALPHA]`
2. `cr-v16-e2e-102` → `V16-E2E-BETA` → `FIXTURE-REPLY[Reply with exactly: V16-E2E-BETA]`
3. `req-02ec7442…` (submitted through the WebView UI) → `V16-UI-OK` →
   `FIXTURE-REPLY[Reply_with_exactly:V16-UI-OK]`, rendered in the UI as 已完成.

Event chain per turn (from `diagnostics.zip:request-trace.jsonl`):
`BRIDGE_RECEIVED → ROUTER_ACCEPTED → SESSION_CREATED → TURN_SUBMITTED →
RUNTIME_ADMISSION (200) → JOURNAL_UPDATED`.

Zero external inference: every request in the fixture trace has
`"model": "tidepool-alpha-free"` or the fixture model on `127.0.0.1:4691`.
