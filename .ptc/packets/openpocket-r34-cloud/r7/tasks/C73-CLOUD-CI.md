# C73-CLOUD-CI
Add exact source bridge verification on free standard runners.

Compare current workflow to payload/verify.yml; if drift stop for reconciliation. Replace only verify.yml, preserving PR integration job. New job exact PR head, Go pinned 1.23.12, pinned action SHAs from observed CI, GOPROXY off, race/vet/ARM64 Linux bridge digest, no binary upload, no signing secrets, no cache. Review YAML before commit and push existing PR branch; path triggers CI. Both jobs must pass; exact checkout SHA and bridge digest recorded. No retry loop, no new daemon or external provider. If Actions workflow write denied, report and keep existing CI. This bridge build is not Android APK or device proof.

Checks: diff, workflow. Report commands, actual exits, observed output, CI URL, changed paths, blocker and next action. No blind retry.
