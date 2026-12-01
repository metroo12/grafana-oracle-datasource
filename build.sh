#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
npm install --no-audit --no-fund
npm run typecheck
npm run build
go mod tidy
go test ./...
os="${TARGET_OS:-linux}"; arch="${TARGET_ARCH:-amd64}"
ext=""; if [[ "$os" == "windows" ]]; then ext=".exe"; fi
CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -o "dist/gpx_oracle_${os}_${arch}${ext}" ./pkg
printf '\nBuilt unsigned plugin in dist/\n'
