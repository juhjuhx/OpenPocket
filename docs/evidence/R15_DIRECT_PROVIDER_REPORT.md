# R15 — Direct Provider Product Closure Report

## Scope
R15 closes the four Reviewer defects in the iOS C1 candidate, corrects the
official-Android interop verdict, and converges C1 from an OpenCode Runtime
session client into a genuine Direct Provider. Owner approved the C1
architecture (m02124), declined Xcode installation, and did not authorize live
inference. Go core, Android product APK, Journal v2 and the R09 bridge are
frozen. No remote git operations, no new builders, no schedules.

## Baseline verification
- HEAD at round start: `178556ee9cac2956f665f4a68e6d5a3697b72688` (branch `builder/deepseek-r08`).
- Two worktrees intact (`/Users/huang/Desktop/OpenPocket` main @ `3a1b2c9`; `/Users/huang/Desktop/OpenPocket/OpenPocket-DeepSeek` active). `git fsck --full` exit 0.
- R14 delivery artifacts independently re-hashed and matched the Reviewer byte-for-byte: source `27677a04…c47c6`, bundle `325d90e8…ca664`, review `ea4fb156…30a92c`, RELEASE `e73cb031…700e55`.

## Official Android interop — verdict correction
Retains the real R14 findings (APK `073b36b8…98a9`, package `ai.opencode.mobilecode.debug`, loopback auth 401/401/200, isolated cost-0 session visible in Recents) but downgrades the SSE conclusion. `Empty reply` from `/api/event`, `/api/agent`, `/api/experimental/job` is not sufficient on its own to assert `API_VERSION_MISMATCH`. Final status: `OFFICIAL_INTEROP_PARTIAL` / `SSE_FAILURE_ROOT_CAUSE_UNCONFIRMED`. No Android lab re-run, no OpenCode upgrade, no OpenTunnel/V2 gateway, no official runtime credentials. Existing masked R14 screenshots/logcat/UI hierarchy were copied into `evidence/`; nothing was fabricated.

## Four Reviewer defects — RED then GREEN
See `R15_IOS_REVIEW_FIXES.md` for the per-defect root cause and fix. Summary:
1. Keychain `enum` with stored property → `final class` with typed OSStatus and correct SecItem update/add flow.
2. 2000-char history overflowed a 500-char budget → canonical serialized-payload budget, oldest-first trim.
3. 1000-char prompt reported 1006 → typed `.contextBudgetExceeded`, no silent truncation of user text.
4. Corrupt index silently overwritten → typed load/save errors, serialized writes, no overwrite.
RED log: `passed=1 failed=4`. GREEN log: `passed=37 failed=0`.

## Direct Provider convergence
- Single `@main` (`OpenPocketApp.swift`); `C1DirectProviderEntry` is a view, not a second app entry.
- Runtime-specific wire envelopes (`C1ProviderAPI.swift`) are kept only for offline decoding tests and removed from the Direct Provider execution path; no duplicate runtime client.
- `C1ProviderAdapter.swift`: HTTPS-only OpenAI-compatible chat-completions adapter with Bearer auth, config-supplied endpoint/model, SSE parsing, cross-origin redirect guard, typed 401/403/429/5xx/transport errors, no retry or paid fallback.
- `C1Client.swift`: @MainActor, one in-flight Task, `authorizeLive` + verified-price gate, `unknownOutcome` never auto-resends, real cancel, no silent `try?` on persistence results.
- `C1WorkbenchView.swift`: local conversation list/composer/cancel/export in Material 1 warm-white/moss-green, VoiceOver/Dynamic Type; no fake assistant replies.
- `build.sh` and `project.yml` updated; `tests/XCTestCases.swift` added for the future Xcode unit-test target; `tests/run-headless.sh` runs the portable Foundation assertion suite.

## Verification evidence
- `evidence/r15-red-baseline.log` — RED reproduction (`passed=1 failed=4`).
- `evidence/r15-green-core-final.log` — GREEN (`RESULT passed=37 failed=0`).
- Go: `go test -count=1 ./...` ok 2.874s; `go vet ./...` exit 0; `go build -trimpath` exit 0.
- Web: `node --check web/app.js` exit 0.
- Keychain/adapter/client: `swiftc -typecheck` exit 0 on their source sets.
- Toolchain: macOS 15.8.1, `xcode-select` → CommandLineTools only, `xcodebuild` unavailable, `xcodegen` missing, `simctl` unavailable → `IOS_TOOLCHAIN_BLOCKED`.

## Limits
No Xcode install per Owner → no simulator build, no IPA, no `.xcresult`.
No live provider → `PROVIDER_BLOCKED`, `LIVE_PROVIDER_VERIFIED` false.
No device → `DEVICE_BLOCKED`. Real permission gate and release readiness remain blocked.
This is source + headless contract verification, not an installable iOS app.
