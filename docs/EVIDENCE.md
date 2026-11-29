# Evidence / source ledger

2026-11-29. Public source reading; no copied upstream code. Reference candidates only, until licenses and pinned commits reviewed.

| Source | What it establishes |
| --- | --- |
| https://opencode.ai/v2/docs/api | V2 model/session/prompt/messages/interrupt schemas; prompt is queued, not synchronous completion; messages order/cursor; cost and capability fields. |
| https://opencode.ai/v2/docs/build/client | Official network client and runtime architecture. |
| https://opencode.ai/docs/models | Model catalog, free definition, selectable defaults, disabling free models. |
| https://opencode.ai/docs/console/api/inference/ | Free-tier chat only within OpenCode; other direct clients may receive 403. |
| https://github.com/anomalyco/opencode | Upstream runtime (MIT license previously inspected). |
| https://github.com/Eslamasabry/opencode-mobile-next | Android local runtime candidate; no binaries copied or built. |
| https://github.com/LakoMoor/opencode-android | Alternative runtime, PRoot/target SDK limitations. |
| https://github.com/Ebony-Vinyl/dsh-our-free-model/blob/main/README_EN.md | Dynamic catalog, fallback chains, availability, optional BYOK; inspected README; not installed. |
| https://github.com/Ebony-Vinyl/dsh-our-free-model/releases | Some upstream free direct lanes discontinued. Do not recreate disabled lanes. |
| https://github.com/AgnesAI-Labs/AgnesAI-Models/blob/main/MODEL_CATALOG.md | Vendor model catalog and OpenAI-compatible API convention. |
| https://github.com/1038lab/Agnes-AI/blob/main/references/api.md | Third-party description of agnes-3.0-flash; official live API/price/auth not independently tested. |
| https://www.lazyvim.org/keymaps | Discoverable keymaps and command shortcuts. |
| https://m1.material.io/layout/metrics-keylines.html | Material Design 1 layout grid/keyline inspiration. |
| https://intl.cloud.tencent.com/document/product/1316/84488 | WorkBuddy task-first interface and authorized file workspace reference. |

Open-source candidates for later use: PDF.js (Apache-2.0), marked (MIT), CodeMirror 6 (MIT), Lucide (ISC); verify exact versions/licenses and pin before adding. No dependencies added in R0. Screenshots are original UI, not copied designs.

Execution evidence: `go test -v ./...`, `go vet ./...`, `go build -trimpath`, `node --check web/app.js`, Chromium DOM fixture smoke. See VERIFY.txt. Direct Chromium navigation was blocked by administrator; actual browser transport/persistence not tested. Container DNS could not resolve opencode.ai; no real provider prompt or quota test. No GitHub repository creation endpoint, no matched OpenPocket installed repo, no external worker dispatched, no device or iOS signing host. Current package is source-only, plus offline preview and screenshots.
