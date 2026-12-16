#!/bin/sh
set -eu
[ "$(uname -s)" = Linux ]
[ "$(go env GOVERSION)" = go1.23.12 ]
[ -z "$(git status --porcelain -uno)" ]
[ "$(git rev-parse HEAD)" = "${ACCEPTED_C91_SHA:?verify exact CI SHA first}" ]
out=.toolchain/r33-assets/jniLibs/arm64-v8a/libopenpocket_bridge.so
[ ! -e "$out" ] && [ ! -L "$out" ] || exit 2
here=$(dirname "$0")
python3 -B "$here/../checks/pins.py" donor .toolchain/r33-assets
tmp=$(mktemp -d)
trap 'rm -f "$tmp/bridge"; rmdir "$tmp"' EXIT
GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -ldflags='-s -w -buildid=' -o "$tmp/bridge" .
python3 -B "$here/../checks/pins.py" bridge "$tmp/bridge"
(set -C; cat "$tmp/bridge" > "$out")
python3 -B "$here/../checks/pins.py" assets .toolchain/r33-assets
