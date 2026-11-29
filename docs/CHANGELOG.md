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
