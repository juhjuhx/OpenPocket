# R33.10 v16/v17 closure evidence

Two consecutive Android builds were exercised on emulator-5554 (b1_avd,
android-35, arm64-v8a). Each was installed as an **upgrade over the previous
version with app data preserved** (`adb install -r`), and each ran the real
chain: Android WebView → Go bridge (127.0.0.1:8787) → pinned OpenCode 2.4.2 →
isolated loopback fixture provider (127.0.0.1:4691) → assistant reply →
journal → rendered UI.

## `e2e/` — v17 (current candidate)

| file | what it shows |
| --- | --- |
| `status-v17.json` | `/pocket/status`: mode=runtime, 84 catalog models / 11 eligible, `ready_for_submission=true` |
| `messages-ui-turn.json` | a turn typed into the WebView composer and sent with the UI button |
| `messages-cancel.json` | a turn interrupted via `POST /pocket/stop` → `outcome=interrupted` |
| `error-paths.txt` | refusal contract: empty text 400, wrong content type 415, bad request ID 400, unknown session 404, unauthenticated 401 |
| `restart.txt` | app force-stopped and relaunched: bridge secret stable, journal still holds 6 tasks |
| `diagnostic-export-saf.zip` | the archive actually written through the Android document picker |
| `ui-tasks-view.xml`, `ui-assistant-reply.png` | the reply rendered in the UI |
| `fixture-requests.log` | fixture-side trace: one create + one prompt per turn |
| `device-opencode.json` | on-device provider config (router-eligible `opencode` provider) |

## `e2e-v16/` — the same chain on the v16 build

Kept because v16 was the first build with F06–F11 and its two fixture turns
(ALPHA / BETA) are the reference for "two unique fixture turns".

## `cycles.tsv` — lifecycle

20/20 cycles reached a listening bridge. Startup 10–29 s, mean 12.8 s, and
**zero** leftover runtime processes after each force-stop.

## `scripts/`

The exact lifecycle and resource scripts that produced `cycles.tsv` and the
resource samples, so the numbers can be reproduced.

## Resource window — `resource30.tsv`

31 samples at 60 s intervals (t=60 s … t=1860 s) on the final v17 APK, with a
real fixture turn every 5 minutes:

| metric | value |
| --- | --- |
| RSS | 204,840 – 205,616 KB (delta **776 KB** over 30 min) |
| file descriptors | 242 – 243 |
| threads | 50 – 51 |
| native children | 3, constant for the whole window |
| turns completed | 6 |
| samples where the app was gone | 0 |

No growth trend in RSS, descriptors or threads, and the three runtime
processes (PRoot / OpenCode / bridge) stayed up for the entire window.

## Commands that produced this evidence

```
# Go (bridge + tests)
export PATH=/Volumes/B003/OpenPocket-Dev/toolchains/go/bin:$PATH
go vet ./...                                  # exit 0
go test ./... -count=1                        # ok openpocket 6.5s
go test ./... -count=1 -race                  # ok openpocket 8.6s
go build ./...                                # exit 0

# Android JVM unit tests (17 tests, 0 failures)
JAVA_HOME=/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home \
  ./gradlew :app:testDebugUnitTest

# Web DOM regressions (headless Chromium against the real web/app.js)
python3 tests/r3310_f06_readiness_dom.py      # PASS
python3 tests/r3310_f12_settings_render_dom.py # PASS
python3 tests/r3310_settings_dom.py           # PASS

# Gradle asset gate (negative test)
mv .toolchain/r33-assets/assets/runtime/rootfs.tar.zst{,.hidden}
./gradlew :app:verifyRuntimeAssets   # FAILED: assets/runtime/rootfs.tar.zst: MISSING
mv .toolchain/r33-assets/assets/runtime/rootfs.tar.zst{.hidden,}
```
