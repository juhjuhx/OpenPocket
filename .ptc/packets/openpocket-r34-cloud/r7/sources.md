# Evidence
- https://github.com/juhjuhx/OpenPocket/compare/448a030...36f856b — four commits; security regression restored, new session agent selection.
- https://github.com/juhjuhx/OpenPocket/actions/runs/49521392147 — actual job 152461550281: six AgentWire and nine evidence negative subtests passed, Go 1.23.12, Node 24.22.3, checkout PR merge 9086502. No Android build.
- https://github.com/juhjuhx/OpenPocket/blob/36f856bfe8505aa1d4baa3eadbd7f38dd118df79/server.go#L616 — registry 404 bypass; reused session no agent validation; journal update ignored.
- https://github.com/juhjuhx/OpenPocket/blob/36f856bfe8505aa1d4baa3eadbd7f38dd118df79/runtime.go#L143 — creation response lacks agent check.
- https://github.com/anomalyco/opencode/blob/fc31a485317970bcf6be7b431a9830aaef875731/packages/core/src/plugin/skill/opencode/api/session.md — session create/get agent and POST /api/session/{id}/agent; prompt cannot set session agent.
- https://docs.github.com/en/actions/concepts/billing-and-usage — standard public runners free compute; https://docs.github.com/en/actions/reference/limits — 6 h hosted job limit, concurrency limits.
- https://github.com/juhjuhx/OpenPocket/blob/36f856bfe8505aa1d4baa3eadbd7f38dd118df79/mobile/android/app/build.gradle — local keystore and pinned runtime assets required; no proof of cloud full Android build.
- Previous R6 package SHA256 cb1000a94fa91e29eef1917b21c2bf0b2d39539a3c3200838c9d02710a759bc0; history remains separate, do not upload unreviewed archives.
