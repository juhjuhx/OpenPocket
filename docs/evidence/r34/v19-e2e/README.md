# R34 v19 — real device evidence

APK `OpenPocket-R34-ARM64-v19.apk`, SHA256 `c5aae431aaad5349ee3d0b5a4c7d2f038b6d063bb434aebc856c39e5b3185421`,
183,927,782 B, versionCode 19, signer `7780da26…bb92` (APK Signature Scheme v2).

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
