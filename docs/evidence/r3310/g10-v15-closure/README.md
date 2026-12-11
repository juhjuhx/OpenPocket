# G10 — R33.10 v15 closure evidence (2026-12-11)

All files captured from the real emulator (`emulator-5554`) and the real pinned
OpenCode 2.4.2 runtime; nothing here is a mock bridge.

| File | What it proves |
| --- | --- |
| `version.txt` | `dumpsys package` shows versionCode 15 / `r33.10-owner-candidate-final` after upgrade install over v14 |
| `procs.txt` | `libproot.so` + `libopencode2_bin.so` + `libopenpocket_bridge.so` running |
| `status.json` | `/pocket/status` snapshot: catalog available, eligible models > 0, `ready_for_submission=true` |
| `turn-v15.json` | `/pocket/messages` for the v15 release APK turn: assistant reply + `outcome=succeeded` |
| `turn-1-messages.json` | Same turn captured during the debug-build investigation |
| `device-opencode.json` | On-device `~/.config/opencode/opencode.json` that makes the fixture model routable |
| `cycles3.tsv` | 20/20 lifecycle cycles: bridge up every time, 10–34 s startup, 0 leftover processes |
| `regress.txt` | `go vet`, `go test -count=1`, `go test -race`, `go build` — all exit 0 |

## Root cause recorded here

The pinned OpenCode 2.4.2 catalog only publishes a model when the provider entry
carries an explicit zero `cost` object **and** the provider key is `opencode`.
A custom provider key (e.g. `fixture`) is listed by `/api/provider` but its
models never reach `/api/model`. The Go router only accepts `providerID`
`opencode`/`opencode-go`, so the device config must use `provider.opencode` with
`models.<id>.cost = {input:0, output:0, cache:{read:0, write:0}}`.

Separately, the first `/api/model` call right after `serve` starts returns an
empty list. That is a cold-start race, not a configuration error — the second
call returns the full catalog.
