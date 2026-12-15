# C74-PACKAGE
Reconcile exact artifact lineage and plan cloud Android safely.

Read build.gradle, runtime-assets.lock.json, RUNTIME_LOCK.json, SBOM and source-offer. Verify public upstream artifact URLs and digests; identify missing pinned PRoot/talloc revisions, Alpine packages, Androc publisher, owner license decision. Do not run untrusted assets or publish binary on public Actions. Cloud bridge hash is candidate only; Android build needs exact verified runtime assets, fresh lock and old signing key. Prepare unsigned assembly and owner-local signing plan; require actual authorized private durable asset route and compliance decision before moving binary. Never upload signing material even to public CI secrets. Keep v18/v19 original bytes. Update R34_STATE with latest source vs APK identity and open gates, no false release. If no route, BLOCKED_PACKAGE; continue device probe and report.

Checks: state. Report commands, actual exits, observed output, CI URL, changed paths, blocker and next action. No blind retry.
