#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p dist
for target in ${POCKET_TARGETS:-linux/amd64 linux/arm64 windows/amd64 darwin/arm64 darwin/amd64}; do
  os=${target%/*}; arch=${target#*/}; ext=; [ "$os" != windows ] || ext=.exe
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags='-s -w' -o "dist/openpocket-$os-$arch$ext" .
done
