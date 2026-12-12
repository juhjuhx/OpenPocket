# DECISIONS.md — OpenPocket Lite Architecture Decisions

Status: R24 draft. Records decisions made under goal OPENPOCKET-R24-R28-LITE-SERVICE-WORKSPACE (Round 1/256). Core architecture / data-format major changes / new external permissions still require review; approved small features do not require re-asking Owner.

## D-001: Lite service-router architecture (approved)

Decision: OpenPocket Lite is a thin service router, not a second Agent Runtime.
- Responsible for: UI, assistant & service entry, thin service routing, dialog & task presentation, platform adaptation, user preference + necessary state persistence, upstream permission presentation & return.
- Upstream owns: model inference, tool execution, Agent loop, context compression, model provider management.
- Rationale: goal explicitly states "不再自建第二套完整 Agent Runtime" (no second complete Agent Runtime) and "模型推論、工具執行、Agent loop、上下文壓縮、模型供應商管理，盡可能全部交給上游".
- Review status: approved by Owner (Lite direction); no re-ask required for implementation within approved scope.

## D-002: C1 Direct Provider retired from Lite core

Decision: C1 Direct Provider source fully removed from active build per R31-07 (commit 9d15957). C1 history preserved as archived evidence only (mobile/ios/C1*.swift, C1ProductCLI.swift, tests, build scripts deleted from working tree; Git history retained).
- Not Lite runtime; no iOS build/IPA (IOS_BUILD_DEFERRED_BY_OWNER; PROVIDER_BLOCKED).
- Admission ledger / price-proof gating retired to archive; Lite does not gate on unverifiable price proof.
- Review status: approved (RETIRED_BY_OWNER_DECISION); no re-ask required.

## D-003: No Provider Harness rebuild

Decision: No new provider harness built due to free-model unavailability.
- Rationale: goal prohibits "不得因免費模型不可用而重新建置 Provider Harness".
- Review status: approved (PROHIBITED); no re-ask required.

## D-004: Frozen R09 Android standalone APK path preserved

Decision: Frozen product APK `1ceec623…59e5` unchanged; OpenPocketRuntime + Go bridge local auth preserved.
- No code change in R24–R28 unless Owner approves.
- Review status: approved (FROZEN_BY_OWNER); no re-ask required.

## D-005: No live inference without Owner credential

Decision: PROVIDER_BLOCKED until Owner supplies legal zero-cost provider credential via formal App UI.
- Never via adb shell input text or pasted to AI conversation.
- MAX_TEST_COST_USD=0.00; MAX_OUTPUT_TOKENS=512; MAX_REQUEST_WALL_TIME_SECONDS=120.
- Review status: pending Owner input (PROVIDER_BLOCKED); blocked externally.

## D-006: No remote distribution in R24–R28

Decision: No GitHub push / merge / Actions / force-push / scheduled service.
- Local atomic commits only; dist/ artifacts not committed to Git.
- Review status: approved (GOVERNANCE); no re-ask required.

## D-007: iOS build deferred by Owner

Decision: INSTALL_XCODE=FALSE; INSTALL_IOS_SIMULATOR=FALSE; INSTALL_NEW_TOOLCHAIN=FALSE.
- iOS source-only; headless swiftc core tests only.
- Review status: approved (OWNER_DECLINED_XCODE); no re-ask required.
