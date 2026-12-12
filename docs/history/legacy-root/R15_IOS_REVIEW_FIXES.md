# R15 — iOS C1 Reviewer Defect Fixes (RED → GREEN)

Reviewer: ChatGPT. Builder: DSH (hy4-flash-free). Head round: `178556ee`.
Four deterministic defects were independently reproduced by the Reviewer and
fixed here with minimal, targeted edits. Evidence: `evidence/r15-red-baseline.log`
(RED `passed=1 failed=4`) and `evidence/r15-green-core-final.log` (GREEN
`passed=37 failed=0`). All tests are pure Foundation / Swift data-contract
assertions; no live provider, no credentials, no iOS simulator build.

## Defect 1 — Keychain enum with stored property
- **RED** (`swiftc -typecheck`, HEAD `178556ee`):
  - `mobile/ios/C1Client.swift:99:25: error: 'Keychain' cannot be constructed because it has no accessible initializers`
  - `mobile/ios/C1Client.swift:100:17: error: enums must not contain stored properties`
- **Root cause**: `enum Keychain { static let shared = Keychain() }` — enums cannot be instantiated or hold stored properties.
- **Fix**: new `mobile/ios/C1Keychain.swift` with `final class Keychain`, `import Security` (guarded by `canImport`), typed `KeychainError` carrying OSStatus. `write` does `SecItemCopyMatching` first and only enters `SecItemAdd` on `errSecItemNotFound`; existing items use `SecItemUpdate`. Verifies `SecItemAdd`/`SecItemUpdate`/`SecItemCopyMatching`/`SecItemDelete` status; keeps `kSecAttrAccessibleWhenUnlockedThisDeviceOnly`. No UserDefaults or raw-file password storage. No credential in export.
- **GREEN**: `swiftc -typecheck mobile/ios/C1Keychain.swift` exit 0; headless suite includes Keychain-contract checks.

## Defect 2 — Context budget counterexample A (retained history)
- **Counterexample**: `maxCharacters=500`, one 2000-char historical message, prompt `hello`.
- **RED**: old snapshot retained the full 2000-char message despite the 500 budget; `characterCount` disagreed with the retained payload.
- **Fix** (`C1Models.swift`, `C1ContextHarness.swift`): a single canonical `serializedPayload` (JSON encoding of the exact ordered message array) is the sole source for the snapshot, API payload and `characterCount`. Budget unit is explicitly **Swift Character count of the serialized payload** (not tokens, not UTF-8 bytes). History/excerpts are truncated oldest-first; no duplicate injection of the current prompt; messages with identical text are not wrongly de-duplicated across turns.
- **GREEN**: retained history within cap; `characterCount == serializedPayload.count`; API message array matches the snapshot.

## Defect 3 — Context budget counterexample B (oversized prompt)
- **Counterexample**: `maxCharacters=500`, 1000-char prompt.
- **RED**: old `characterCount = 1006` — the oversized prompt was silently serialized past the cap.
- **Fix**: `C1ContextHarness.snapshot` now `throws`; an oversized fixed instruction or current prompt throws typed `C1Error.contextBudgetExceeded(part:needed:allowed)` instead of deleting user text.
- **GREEN**: B throws `.contextBudgetExceeded(part: "current prompt")`; oversized instruction throws with `part: "fixed instruction"`.

## Defect 4 — Corrupt persistence index silently overwritten
- **Counterexample**: `conversations.json` contains non-JSON text.
- **RED**: old `load()` returned `[]`, `save()` returned `true`, and the index was overwritten to `["c"]`.
- **Fix** (`C1Persistence.swift`): converted to `final class` with a serial `DispatchQueue`. `loadResult()` distinguishes file-missing / valid-empty / corrupt-index / I-O error via typed `C1PersistenceError`; a corrupt index is never coerced to empty and `save` refuses success. Writes are serialized; on index-write failure the orphaned record is removed. `reconcileUncertainTurns` marks uncertain turns `unknownOutcome` exactly once and does not auto-resend. No `try?` swallows business errors.
- **GREEN**: corrupt index typed error; save refused and index unmodified; corrupt conversation identified; two concurrent saves keep both IDs; export contains no `authorization`/`password` fields.

## Additional Direct Provider hardening (R15 scope)
- `C1ProviderAdapter.swift`: HTTPS-only origin check; `C1OriginGuard` (URLSessionTaskDelegate) rejects redirects to a different scheme/host/port so a bearer token is never forwarded cross-origin. Typed 401/403, 429, 5xx and transport errors; no automatic retry or paid fallback. SSE frames parsed with final usage and request ID; UTF-8 across chunks handled.
- `C1Client.swift`: @MainActor, single in-flight `Task`, `send()` requires explicit `authorizeLive` + verified price + Keychain credential, unknownOutcome never auto-resends, `cancel()` actually cancels the task. Removed the `try? createSession` silent error swallow.
- `C1WorkbenchView.swift`: local conversation list → conversation → composer → cancel/export; Material 1 warm-white/moss-green/light-dark, VoiceOver + Dynamic Type. No fake assistant replies; `authorizeLive:false` so no live request is sent.
