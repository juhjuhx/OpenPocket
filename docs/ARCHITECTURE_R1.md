# OpenPocket R1 | Architecture and closure contract

## Product
Task-first personal workspace: describe desired output, explicitly attach relevant data, watch actual execution status, save deliverables. Main UI hides model selectors; diagnostics must eventually expose actual route/provider and cost. Material 1 keylines, restrained elevation, 8dp spacing, system fonts, accessible touch targets, reduced motion. Mac Finder-like navigation and preview. No JS framework, no database server, no new inference engine. No public inference relay or shared free quota.

## Implemented topology
```mermaid
flowchart TD
 UI[Shared HTML CSS JS] --> G[Go HTTP bridge]
 G --> R[Free model filter + task classifier]
 R --> O[Original OpenCode 2 server]
 O --> P[Authorized provider]
 UI --> L[Browser-local preview task history and files]
 M[Android/iOS connected client source] -. private HTTPS .-> UI
```
The bridge is single-user, local loopback by default. Optional directly terminated TLS + exact origin + Basic Auth, bound to a private IP, for personal VPN use. The runtime receives prompts, not a simulated terminal. Adapter has an in-memory registry of bridge-created sessions. Explicit work/document intent requires tool capability, but does NOT grant tool permission. Runtime must independently enforce least privilege. No app-side permission approval protocol yet: do not run an unrestricted agent. Preview attachments are local; selected text can be added explicitly to a draft, with a user confirmation. No automatic transfer. Actual assistant text can be exported as Markdown. The bridge does not yet detect arbitrary generated workspace artifacts. Live history is not durable and a restarted bridge cannot resume old sessions. Status must remain unknown after ambiguous submission; do not replay.

## Work state and trust boundaries
| Phase | R1 implementation | Target |
|---|---|---|
| Draft | Browser task record, kind, prompt | Persistent task ID |
| Admit | Explicit send; fixed routes; session creation and model selection | idempotency key & journal |
| Execute | Runtime owns tool calls; poll messages | SSE with event cursor; permission requests |
| Verify | Actual idle outcome, no guessed success | acceptance and artifacts checks |
| Deliver | assistant text export | files/diffs/manifest with source & checksum |
| Resume | session in process memory | durable checkpoint & no replay of side effects |

Separate UI intent from permission. For attachments, classify type and size locally; treat file contents as untrusted data; no script execution; no arbitrary path interpolation. UI must not treat prompt injection detection as a sandbox. For real work: separate OS user/container, scoped workspace, deny arbitrary shell/network until approved, credentials only in runtime configuration, explicit egress consent; host-only credential store. Future tools use structured manifests, allowed paths, bounded input/output, validated results, human approval for risky effects. No arbitrary install/run of skills in this version.

## Routing
R1 checks live catalog on send, accepts only enabled OpenCode-family models with known zero input/output/cache costs across tiers, active/alpha/beta; stable model per session when compatible. Work and document require tools. No direct inference endpoint, auto paid route, quota circumvention, anonymous account pool or blind retry. Candidate named models are not hard-coded. Agnes 3.0 Flash is a planned account-authorized lane: confirm official URL/model ID/pricing and usage terms; user-configured provider inside OpenCode; separate opt-in/budget and provider identity. Never interpret missing price as free. No credentials in app frontend. In future add vision/context capability, bounded provider health cache, same-entitlement fallback only for known pre-admission failure and permitted quota; do not retry uncertain or side-effecting runs. OpenCode server itself may perform additional provider calls; route filtering is not billing enforcement.

## Fast-Anything optimization policy
Go remains the default. Measure CPU, allocations, UI input latency, startup and resident memory on target hardware. BenchmarkRoute is a small synthetic 100-model baseline; it is not actual inference throughput. If profiling identifies a significant deterministic hotspot (e.g. bounded file hashing, parsing or indexing), capture representative synthetic test inputs and outputs, implement a narrow Rust function, compare semantics/errors and benchmark total cost including FFI, memory, package size. Keep original implementation as fallback. Avoid Rust in I/O-bound provider calls; no unmeasured speed claims. No Rust compiler in this host; no Rust code was added merely for branding.

## Platform strategy
- Desktop: Go executable embeds the UI, starts browser endpoint. Linux amd64 native smoke; other binaries cross-compiled only. Not a native GUI installer.
- Android: connected Java WebView source, private HTTPS only. Optional local Termux/PRoot build route needs actual OpenCode runtime and Android testing; bundled runtime not implemented.
- iOS: SwiftUI/SFSafariViewController source, same web content. No local Linux/Bun runtime. Use Safari Add to Home Screen for first test. Actual device build/signing needs macOS/Xcode, developer credentials and platform review.

## Non-goals
No enterprise multi-user server, billing service, new language model, unrestricted tool agent, blanket import of private ChatGPT plugins, silent account creation, real APK/IPA claims without artifact verification. Do not fork or package a third-party binary without exact release hash and license/provenance checks.
