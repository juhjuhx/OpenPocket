# OpenPocket Lite — Canonical resume (2026-12-10)

**READY_FOR_AGENT_PICKUP / REQUEST_CHANGES / RELEASE_READY=NO**

Active branch: `fix/openpocket-r33-runtime-uat`. Last inspected remote `1a71c44dd3877b340225ca5163520f6b65864289` (R33.9 controller source review). Resolve current remote SHA again before any work; this document is not a substitute for live Git. R33.8 goal `goal-fa4c9e88-6e24-4bc6-ba34-f68e4c7b951d` is a superseded checkpoint, not a dispatch to rebuild v11.

## Evidence priority
1. Current remote branch SHA and local worktree/stash state.
2. [Independent R33.9 source review](docs/review/r33/R33_9_INDEPENDENT_SOURCE_REVIEW.md) and [Issue #1](https://github.com/juhjuhx/OpenPocket/issues/1).
3. Current STATE/TODO and actual build logs/artifacts.
4. Historical reports (including [R33.8 resume](docs/history/r33/R33_8_RESUME.md)); never use historical PASS to close a newer gate.

## Frozen identities
- R33.7 rollback source ref 5f8ef8b9f481dc67ebbf48635bcca841dfdca4fe, v10; historical.
- R33.8 product build ef4e88b, v11, final APK SHA256 08bd45e82d440df8c2a4e0d46d13c9ea6e7caabe04b9b59b6d31709d528c46cb; independently reviewed earlier, admission evidence only, physical UAT pending.
- R33.9 Builder 01964f628b1e6914f0f1d7ad004684a291ca0b1e, v12 reported APK SHA256 701b69d66c053689bcd754aa8e3c7162852da6e9fce1c5bfd35c8687ec772f50; [Builder report](https://github.com/juhjuhx/OpenPocket/issues/1#issuecomment-7520442194). Binary and raw results not supplied to independent reviewer.
- Existing test signer SHA256 7780da2615100897960292ffe9f2089a4998644905c1ab9e0e0b731c30a4bb92. Keep for owner upgrade; not commercial signing.

## Next action
Resume R33.10 integration closure, not R33.8. Fetch, inspect worktrees and local changes, preserve unique work, fast-forward only when ancestry allows. If local is ahead/diverged, reconcile without discarding work. Do not create a second product writer. Stop superseded goal only after saving its state; never stop unrelated processes. Read [TODO](TODO.md), [contract](docs/engineering/CONTRACT.md), [decisions](docs/product/DECISIONS.md), and independent review. Fix actual readiness/settings UI, wire event/log capture, real local deterministic fixture, SAF and resource checks; then clean source build v13+ if product changes, real APK and review ZIP, purge receipts, issue readback. No external live inference or paid fallback. Preserve R34/main, no force/history rewrite/Actions dispatch/public release. Physical phone and external live gates remain separate. No new build or local purge is claimed by this controller checkpoint.
