# R29_RISK_REGISTER.md — OpenPocket Lite R29 Risk Register

Status: R29 draft. Risks independently established; external blockers not misclassified as product defects.

| ID | Risk | Likelihood | Impact | Owner decision / mitigation | Status |
|----|------|------------|--------|-----------------------------|--------|
| R-01 | No legal zero-cost provider credential configured for C1 live Turn | High | Product live verification blocked | PROVIDER_BLOCKED; Owner to supply via formal App secure UI only | BLOCKED |
| R-02 | iOS native build unavailable (Xcode/simulator declined by Owner) | High | iOS C1 not simulator/device verified | IOS_BUILD_DEFERRED_BY_OWNER; iOS source-only | DEFERRED |
| R-03 | Android device runtime not physically verified | Medium | Android Standalone not device-accepted | DEVICE_BLOCKED; frozen R09 APK emulator-verified only | BLOCKED |
| R-04 | liquid/lfm-3-1.7b:free mandatory reasoning exhausts 128-token budget | Medium | C1 live Turn unknownOutcome | Replace unsuitable free model (R24/R29 direction); do not retry same model | NOT_RUN |
| R-05 | C1 admission ledger persisted as legacy single receipt (multi-receipt API present but not on disk) | Low | Restart replay ambiguity | Documented in R24-03; CLI send gated before POST | MITIGATED |
| R-06 | CLI profile retains R23 OpenRouter legacy config (untracked local data) | Low | Confusing default endpoint/model | LOCAL_ONLY, never published; excluded from PUBLISH | MITIGATED |
| R-07 | GitHub Actions verify.yml could run on future Draft PR | Low | CI quota consumption | verify.yml triggers on pull_request only; no auto-merge; Owner approval for PR | NOT_RUN |
| R-08 | External storage B003 not usable as OpenPocket target | Low | No migration target | EXTERNAL_STORAGE_NO_OPENPOCKET_ASSETS; canonical workspace on disk3s5 only | RESOLVED |

Product defects (not external blockers): none found in architecture audit (AD-01..AD-08 all INFO). No large-scale rewrite warranted.
