# R34 v19 — real device evidence

Device evidence below was captured on the earlier v19 build SHA256 `c5aae431aaad5349ee3d0b5a4c7d2f038b6d063bb434aebc856c39e5b3185421` (183,927,782 B).
The final delivery APK is `56688d9c6a95e10fe19f0327f8cf4a40ba7a581fe0337ba0b65a47bc188fea1b` (183,934,066 B, versionCode 19, same signer `7780da26…bb92`, v2 signature); it adds the R34-ROUTE/RESEARCH/EVIDENCE source changes validated by Go/DOM gates. Device E2E was NOT re-run on the final bytes.

Captured on emulator-5554 (Android 15 / SDK 35 / arm64-v8a), release APK, `adb root`
only to read the app's own bridge/runtime secrets from app-private storage.

| file | what it shows |
| --- | --- |
| `status.json` | mode=runtime, catalog available, 84 models / 11 eligible, ready=true |
| `settings.json` | `registry_status` all three registries `available`; agents/skills/websearch projected |
| `agents.json` | raw `/api/agent`: `pocket-chat` and `pocket-work` registered from our config alongside the built-ins |
| `messages.json` | bridge view of the turn: admitted → running → failed with a terminal outcome |
| `runtime-messages.json` | the runtime's own error: `provider.transport ECONNREFUSED` |
| `procs.txt` | libproot + libopencode2_bin + libopenpocket_bridge all alive |
| `tools-page.xml` / `tools-page.png` | Tools page rendering the live registry with "registered ≠ authorized" |

## What this proves
- The bridge starts in live mode and the runtime catalog is reachable (84/11, ready=true).
- The R34-07 registry projection works against the real runtime: 6 agents, 3 skills,
  5 websearch providers, each with an observed status.
- A real turn reaches the runtime: admission `msg_a3_1924341474efe18fdfda222419267819`,
  session `ses_d8c83a5e6ffeI9hl4SiaE079MU`, routed to `opencode/tidepool-alpha-free`.
- The R34-06 lifecycle fix works: the turn left `running` and reached a terminal
  `failed` outcome within the observation window instead of hanging forever.

## What this does NOT prove
- No model reply was produced. The runtime reports `provider.transport
  ECONNREFUSED` — the free provider endpoint is unreachable from this emulator,
  and no authorized provider is configured. `LIVE_PROVIDER_VERIFIED=NO`.
- Physical device install and public distribution are not covered.

## RG-R34-04 sanitization (2026-12-14)
The public `agents.json` originally carried raw upstream fields (`request`,
`permissions`, `system`-style instruction content). The raw bytes are retained
privately (not part of this public delivery; local SHA256
`2b1f924ad7abf90d…`, also recoverable from the source repository history) and the public file was replaced with an allowlisted
projection of `id/name/mode/hidden` only (SHA256 `2c7d9cc7ccf99d79…`, 9 agents).
No history rewrite was performed; the historical residual remains in the git
history of earlier commits and is reported, not erased. A scan of all public
JSON evidence for authorization/Bearer/password/apiKey/token keys returned no
matches. No actual credential value was found or emitted.

## R34-LIVE non-inference diagnosis (2026-12-14)
The earlier `provider.transport ECONNREFUSED` is explained, with no inference
request made:
- device route `10.0.2.0/24 dev wlan0 src 10.0.2.16`; ICMP to 8.8.8.8 succeeds
  (1 reply); no HTTP(S)_PROXY/NO_PROXY in the runtime process environment;
- `/api/config` shows the device's `opencode.json` still pins the old F05
  test-only fixture provider: `baseURL=http://127.0.0.1:4691/v1`,
  `model=opencode/fixture-deterministic`;
- no `adb reverse` mapping exists and no host fixture process is running, so
  `127.0.0.1:4691` has no listener on the device — hence the refusal.

This is a leftover loopback test artifact on the emulator, not a defect in the
product, a provider authorization failure, a 401/429/quota signal, or a network
outage on the device. No real provider was ever configured, so no authorized
live route exists. Per the R34-LIVE work order, no fixture was restarted to
fake a pass and no external inference was attempted.
LIVE_PROVIDER_VERIFIED=NO — exact blocker: no authorized free provider route.
