#!/usr/bin/env bash
# R21-16: Build the headless OpenPocket product CLI (macOS, swiftc only).
# No Xcode, no XcodeGen, no iOS Simulator, no network, no credentials.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
SRC="$ROOT/mobile/ios"
OUT="$ROOT/dist/r21/bin"
EXE="$OUT/openpocket-cli"

mkdir -p "$OUT"

# Single-source CLI implementation plus the shared C1 core. No second adapter,
# context store, conversation store, or admission ledger is created here.
swiftc -O -o "$EXE" \
  "$SRC/C1Models.swift" \
  "$SRC/C1ProviderAPI.swift" \
  "$SRC/C1ContextHarness.swift" \
  "$SRC/C1Persistence.swift" \
  "$SRC/C1ProviderAdapter.swift" \
  "$SRC/C1Keychain.swift" \
  "$SRC/C1Client.swift" \
  "$SRC/C1AdmissionLock.swift" \
  "$SRC/cli/C1ProductCLI.swift"

echo "built: $EXE"
file "$EXE" || true
swiftc --version 2>/dev/null | head -1 || true
"$EXE" --help >/dev/null 2>&1 && echo "smoke: --help OK" || echo "smoke: --help FAILED"
