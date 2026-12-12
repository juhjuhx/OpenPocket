# R29_STORAGE_REPORT.md — OpenPocket Lite R29 Storage Governance

Status: R29 draft. Phase 5 storage accounting per goal OPENPOCKET-R29.

## Before / after summary (R29 did not add build artifacts)

| Metric | Before R29 | After R29 | Delta |
|--------|-----------|-----------|-------|
| Canonical workspace (disk3s5 APFS) active size | tracked source only | tracked source only | 0 B |
| External B003 (NTFS) OpenPocket assets | none (no OpenPocket assets) | none | 0 B |
| archive/r19/ legacy build artifacts | retained (untracked, governance) | retained | 0 B |
| .openpocket-cli-data/ local CLI runtime data | retained (LOCAL_ONLY, contains credentials) | retained | 0 B |
| dist/ deliveries r19–r23 | retained | retained | 0 B |
| Migrated bytes | 0 B | 0 B | 0 B |
| Deduplicated bytes | 0 B | 0 B | 0 B |
| Cleaned bytes | 0 B | 0 B | 0 B |

Notes: logical bytes == physical allocation (no APFS clone/hardlink changes). No APK, runtime tar, or ZIP moved. No source moved. External storage B003 contains no OpenPocket assets (EXTERNAL_STORAGE_NO_OPENPOCKET_ASSETS=true); B003 not used as OpenPocket target; migrationRequired=false.

## Storage inventory key decisions

| Asset | Volume | Decision | Rationale |
|-------|--------|----------|-----------|
| /Users/huang/Desktop/OpenPocket (git repo) | disk3s5 | retain | Sole canonical source workspace; .git required |
| archive/r19/ | disk3s5 | retain untracked | Legacy build artifacts; governance excludes from commits |
| .openpocket-cli-data/ | disk3s5 | LOCAL_ONLY, never publish | Contains user CLI data incl. credentials |
| dist/r19–r23/ | disk3s5 | retain (untracked) | Historical deliveries; source identity reference |
| B003 OpenPocket folder | — | none | No OpenPocket assets found on external disk |

## Git history safety

- No force-push, no filter-repo, no history rewrite.
- Full local Git history preserved and uploaded (300 tracked files on remote main).
- Secrets scan: no actual secret values in tracked source or Git history (only documentation references).
- Large objects: none >1MB in history.
- .gitignore updated only via existing rules; dist/archive/gitignored paths not committed.
