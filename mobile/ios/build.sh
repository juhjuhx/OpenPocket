#!/bin/sh
set -eu
cd "$(dirname "$0")"
command -v xcodegen >/dev/null || { echo 'XCODEGEN_UNAVAILABLE: Install XcodeGen on macOS first'; exit 1; }
command -v xcodebuild >/dev/null || { echo 'IOS_TOOLCHAIN_BLOCKED: xcodebuild not found (Xcode required)'; exit 1; }
xcodegen generate
xcodebuild -project OpenPocket.xcodeproj -scheme OpenPocket -sdk iphonesimulator -configuration Debug CODE_SIGNING_ALLOWED=NO build
