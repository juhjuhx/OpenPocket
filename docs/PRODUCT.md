# OpenPocket R0 product / design contract

Goal: one fast shell for ordinary conversation, documents, and AI-assisted work. No forced model picker, no mandatory OpenPocket account, no terminal-centric default. Model identity and provider/price/route failures remain inspectable in settings/receipts (future implementation); user owns credentials and consents to data transfer.

## Visual system
- Material 1: 4/8px rhythm, generous keylines, 44px interactive minimum, restrained surface separation, system fonts, visible focus and reduced-motion support. Warm ivory #f8f7f2 / ink #242820 / moss #365d48. Dark #151916 / #edf1e9 / #b6d8b9. 150ms state transitions. No blur, no large card grids, no remote fonts.
- LazyVim: sparse welcome surface, shortcuts, command palette (Ctrl/Cmd+K), progressive disclosure. Desktop rail; mobile four-tab navigation. Keep visual language identical across both OS families, with native share/picker/storage bridges later.
- WorkBuddy and DHC lessons: task-first UI, artifact-centered workspace, do not hide permissions or uncertainty; avoid blocking UI with long jobs. Preview-only attachment lane presently. DHC-specific source implementation not copied or independently audited in this slice.

## Architecture
UI (HTML/CSS/JS) → Go bridge → original OpenCode 2 HTTP API → provider chosen by runtime. Android candidate: reuse ARM64 local runtime from Eslamasabry/opencode-mobile-next or other maintained port after source/license/build review. iOS: client connects to user-owned private runtime; do not promise bundled Linux shell on iOS. Native host packaging and pairing are not implemented. Prefer small Kotlin/Swift WebView host adapters; no universal C++ UI required.

## Routing policy
Catalog → eligibility (provider + explicit zero costs + status) → capability → sticky selection. Fail closed when catalog incomplete. Current implemented capability check only selects declared tool-call support for simple code-task keywords. Vision, context budgeting, latency profiling, cooldown integration, and safe cross-provider fallback are future work. No fallback when account-wide limit or 403; do not repeatedly retry. Never rerun a tool task with uncertain side effects. For future Agnes: only official user-owned auth/API key flow; no silent registration; verify official model and free-tier applicability first. No raw inference endpoint calls for OpenCode free models.

## Staged feature roadmap
R1 real runtime contract: exact pinned OpenCode version, catalog, 1 text prompt, stream/event reconnect, 403/429 behavior, billing verification, restricted tools and permission UI. R2 Android APK: existing runtime reuse, native lifecycle, SAF file picker, app private workspace, signed test APK. R3 iOS connected shell: private pairing, Keychain, TLS, same UI, Share Sheet, real iPhone Safari/WKWebView test. R4 workspace: attachment transfer with consent, PDF.js/Markdown/code preview as lazy-load optional modules, artifacts, session search, pagination, export. R5 capabilities: verified skills/MCP, research, data tools, local OCR, voice; preserve user approval and per-provider privacy/cost boundaries. R6 optional Agnes provider verified account/limits plus transparent route diagnostics. No public proxy.

## Performance gates (targets, not measurements)
First-party uncompressed UI <100 KiB; no remote font or framework; lazy load heavy viewers; test cold start, input latency, long histories, memory and power on physical Android and iPhone; separate UI and runtime memory. No claims of battery or boot speed before measurements.
