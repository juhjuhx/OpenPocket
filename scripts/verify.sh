#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")/.."
go version
node --version
go test -count=1 -v ./...
go vet ./...
node --check web/app.js
mkdir -p dist
go build -trimpath -o dist/openpocket .
