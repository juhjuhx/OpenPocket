#!/bin/sh
# Headless core verification: XCTest CLI is unavailable (no Xcode), so the
# pure-Foundation contracts are compiled into an assertion runner with swiftc.
set -eu
cd "$(dirname "$0")/.."
OUT="${TMPDIR:-/tmp}/c1-headless-$$"
swiftc -o "$OUT" \
  C1Models.swift C1ProviderAPI.swift C1ContextHarness.swift C1Persistence.swift \
  C1ProviderAdapter.swift C1Client.swift C1AdmissionLock.swift tests/main.swift
"$OUT"
rm -f "$OUT"
