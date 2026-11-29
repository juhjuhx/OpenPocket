# R2 change ledger

R1 import baseline `7824b87`; history preserved. R2 is local engineering closure, not a product release.

| Changed paths | Scope |
|---|---|
| main.go, router.go, runtime.go, server.go, policy.go | Separate startup, model selection, transport, HTTP/session, private access; remove r1.go; preserve single Go package. |
| closure_test.go, policy_test.go, main_test.go | Red/green JSON and registry regressions, price/route equivalence, response size, no replay on HTTP errors; retain old tests. |
| web/app.js, web/index.html | Wait for status, explicit unknown state, bounded preview history/files, poll failure pause/resume, attachment lifetime, no fake output. |
| tests/browser_smoke.py | DOM interactions; generated screenshots now dist only. |
| scripts/verify.sh, .github/workflows/verify.yml, .gitignore | Single local verification entry, PR/manual CI, concurrency; no remote CI execution. |
| AGENTS.md, TODO.md, PROMPT.md, README.md, docs/ | Canonical specs/research/review/architecture/receipts; superseded R1 documents and screenshots remain accessible via Git history. |

No global cache cleanup, no dependencies added, no runtime bundle, no remote changes. No Rust port: synthetic hotspot fixed in Go; no full-app speed claim.

## Gate A1（2026-11-29）

| Changed paths | Scope |
|---|---|
| `TODO.md`, `docs/evidence/GATE-A1.md` | A1 標記完成並附完整證據：Runtime v2.4.2/SHA256、官方來源、免費模型 synthetic prompt、cost=0 診斷、環境與阻斷。 |
| `docs/ARCHITECTURE.md` | 新增 A1 全域資料流／依賴前後／里程碑三張 Mermaid 圖與邊界說明。 |
| `docs/evidence/r2-a1-models.txt`, `r2-a1-synthetic.txt`, `r2-a1-stats.json`, `r2-a1-official-docs.md` | 原始模型目錄、synthetic 回應、真實 provider/model/cost 讀數、官方文件與授權摘錄。 |
| `docs/evidence/r2-local-verify-20261129.txt`, `r2-local-race-20261129.txt`, `r2-local-cover-20261129.txt` | 本機 Go 1.23.2 的 fresh verify/race/coverage 回執。 |
| `.gitignore` | 排除 repo-local 工具鏈 `.toolchain/` 與 A1 隔離工作區 `.gate-a1/`；未改全域環境。 |

Go/Web/Mobile 原始碼未變動；沒有 Runtime 封包、沒有付費切換、沒有遠端操作。
