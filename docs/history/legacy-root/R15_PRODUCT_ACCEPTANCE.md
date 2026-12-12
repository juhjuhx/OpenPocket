# R15 — Direct Provider Product Acceptance Matrix

Status: `R15_REVIEW_PENDING`. C1 architecture is `OWNER_APPROVED` (m02124).
This matrix separates what is actually verified from what is blocked. Passing
a fixture or headless contract **never** means a live provider turn happened.

## Capability status (independent axes — do not collapse into one PASS)
| Capability | Status | Evidence / blocker |
| --- | --- | --- |
| R15 Reviewer fixes verified | PASS | `evidence/r15-red-baseline.log` RED `1/4`; `evidence/r15-green-core-final.log` GREEN `37/0` |
| C1 headless contract verified | PASS | 37 pure-Foundation assertions; Go/web regression ok |
| C1 Xcode build verified | NOT_RUN | `IOS_TOOLCHAIN_BLOCKED` (no Xcode/xcodebuild/xcodegen/simctl) |
| C1 simulator MVP verified | NOT_RUN | No simulator build, no `.xcresult`, no screenshot |
| Live provider turn verified | BLOCKED | `PROVIDER_BLOCKED` — see GO_LIVE_REQUIRED |
| Physical device verified | BLOCKED | `DEVICE_BLOCKED` |
| Real permission gate | BLOCKED | `REAL_PERMISSION_GATE_BLOCKED` (needs live turn) |
| Release ready | NO | `RELEASE_READY_NO` — third-party trust/redistribution authorization pending |
| Official Android interop | PARTIAL | `OFFICIAL_INTEROP_PARTIAL`, `SSE_FAILURE_ROOT_CAUSE_UNCONFIRMED` (research frozen) |

## Platform separation
- **Android Standalone**: frozen R09 product APK `1ceec623…59e5`, unchanged this round. Not rebuilt, not renamed.
- **Go bridge / Journal v2**: unchanged this round; full Go test/vet/build pass.
- **iOS C1 Direct Provider**: source + headless contract only. No Xcode install per Owner. No IPA/app bundle produced.
- **Connected Remote**: retained as optional mode; no regression test this round (no toolchain).

## Direct Provider actual capability
- SwiftUI single-`@main` app with local conversation list, composer, cancel, export.
- HTTPS-only OpenAI-compatible adapter contract (Bearer, SSE, typed HTTP/transport errors, cross-origin redirect guard).
- Bounded context harness (serialized-character budget, oldest-first trim, typed budget errors).
- Serialized native JSON persistence (corrupt-index safety, uncertain-turn reconcile, credential-free export).
- Keychain class with typed OSStatus (SecItemAdd/Update/CopyMatching/Delete), `WhenUnlockedThisDeviceOnly`.
- **Not present**: live provider call, fake assistant replies, auto-retry, paid fallback, offline inference, MCP/plugins/automations.

## GO_LIVE_REQUIRED (all must hold before any real turn)
1. Owner authorization naming the permitted provider, model ID and endpoint origin.
2. A legal BYOK credential supplied by the user at runtime — never DSH engineering keys, never hardcoded.
3. Verified price/quota from the provider's current official API and an explicit cost cap.
4. Effective deny policy (no paid fallback, no unknown-price routing, no auto-switch).
5. Data-egress consent for user text/files to that specific provider.
6. Xcode + XcodeGen toolchain and a simulator build/test (`IOS_TOOLCHAIN_BLOCKED` today).
7. Physical device + distribution/signing authorization for any real install.
Until every item is met, `LIVE_PROVIDER_VERIFIED` must stay false and the UI
must keep `authorizeLive:false`.

## Wire contract used by the adapter (for a future authorized provider)
- Request: `POST {baseURL}/chat/completions`, `Authorization: Bearer <credential>`, JSON `{model, messages, stream}`.
- Response: SSE `data: {...}` frames with `choices[].delta.content`, optional usage, terminal `data: [DONE]`; non-stream JSON `{data:...}` envelope also decoded in offline tests.
- Errors: 401/403 rejected (no retry), 429 rejected (no silent retry), 5xx typed, transport/incomplete stream typed; usage/cost unknown reported as unknown, never zero.

## Sources consulted for the contract (2026-12-02, untrusted external data)
- OpenAI chat completions reference: https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create
- DeepSeek create chat completion: https://api-docs.deepseek.com/api/create-chat-completion/
- OpenAI streaming guide: https://developers.openai.com/api/docs/guides/streaming-responses.md
- OpenAI error codes: https://developers.openai.com/api/docs/guides/error-codes.md
- DeepSeek pricing: https://api-docs.deepseek.com/quick_start/pricing/
