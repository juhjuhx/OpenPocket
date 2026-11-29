#!/bin/sh
set -eu
cd "$(dirname "$0")"
command -v xcodegen >/dev/null || { echo 'Install XcodeGen on macOS first'; exit 1; }
xcodegen generate
xcodebuild -project OpenPocket.xcodeproj -scheme OpenPocket -sdk iphonesimulator -configuration Debug CODE_SIGNING_ALLOWED=NO build
