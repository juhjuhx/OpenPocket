# R33.8 P0 UAT — Root Cause Evidence (2026-12-08)

## Symptom (Owner, vivo X200 Pro)
UI launches, shows "Runtime 連線 / 自動路由", but sending text yields no response.

## Reproduction (emulator-5554, R33.7 v10 APK e13f2f8…)
- Installed APK SHA256 e13f2f8ab04d0cfbb85f9ad00885a8a23577990ee0ee6cc3dd8cb4c57cddd6ee, versionCode 10.
- UAT tap into WebView prompt + 傳送訊息 → no assistant message; transient app ANR (~42s) observed but main thread idle in final ANR dump (not the root cause).
- Authenticated `POST /pocket/send` (payload "ping from uat") →
  HTTP 502, body: `{"error":"runtime HTTP 404; no automatic retry","expectedAdmission":"msg_a3_71af…","requestID":"uat-req-1","session":"ses_dab629cf1ffe7R0d9XnNPn4frw","state":"unknown"}`.

## Exact failing stage
Direct authenticated probe of OpenCode 2.4.2 on 127.0.0.1:4096:
- `POST /api/session/{ses_dab629cf1ffe7R0d9XnNPn4frw}/prompt` → HTTP 404
  `{"_tag":"LocationNotFoundError","location":{"directory":"/data/data/app.openpocket.client/files/home/repo/workspace"},"message":"Location not found: /data/data/..."}`
- The bridge-created session's `GET /api/session/{id}` reports `location.directory = /data/data/.../workspace`.
- Control A: session created with `location.directory=/data/data/.../workspace` → prompt 404 LocationNotFoundError.
- Control B: session created with `location.directory=/data/user/0/.../workspace` → prompt **HTTP 200** with valid Admission `{id,sessionID,type:"user",delivery:"steer"}`.
- Both path forms are the same inode (stat: 83163/65068) but OpenCode 2.4.2 keys its project/location registry on the raw path string it was given.

## Chain
1. Java `OpenPocketRuntime.startBridge` sets `POCKET_RUNTIME_WORKSPACE=/data/user/0/.../workspace` (OpenCode-native form).
2. Go `main.go resolveWorkspace()` calls `filepath.EvalSymlinks` → canonicalizes to `/data/data/.../workspace`.
3. `runtime.go create()` sends that canonical path in `POST /api/session {location:{directory}}`.
4. OpenCode stores it but cannot resolve it on `POST /prompt` → 404 → bridge marks turn `unknown`, no response rendered.

## Fix direction (minimal, security preserved)
Keep `Location` canonical for containment checks and journal identity; add a dedicated field carrying the original env-provided workspace path to `POST /api/session`. Do not loosen the zero-price model gate. Do not start a second provider loop.

MAX_LIVE_INFERENCE_REQUESTS=0 / MAX_TEST_COST_USD=0 respected: all prompt probes used a test-only message id against fixture-created sessions with pre-existing zero-cost models; no external provider inference was authorized (Admission only, delivery=steer, no assistant turn).
