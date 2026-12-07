#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"

echo "==> Building frontend..."
cd "$ROOT/frontend"
npm install
npm run build

echo "==> Copying dist into backend embed..."
DIST_DIR="$ROOT/backend/internal/api/dist"
mkdir -p "$DIST_DIR"
find "$DIST_DIR" -mindepth 1 ! -name '.gitkeep' -delete
cp -r "$ROOT/frontend/dist/"* "$DIST_DIR/"

echo "==> Cross-compiling binaries..."
cd "$ROOT/backend"
export CGO_ENABLED=0
OUT="$ROOT/dist-bin"
mkdir -p "$OUT"

GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "$OUT/mochikorov-windows-amd64.exe" ./cmd/mochikorov
GOOS=windows GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o "$OUT/mochikorov-windows-arm64.exe" ./cmd/mochikorov
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "$OUT/mochikorov-linux-amd64" ./cmd/mochikorov
GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o "$OUT/mochikorov-linux-arm64" ./cmd/mochikorov
GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "$OUT/mochikorov-darwin-amd64" ./cmd/mochikorov
GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o "$OUT/mochikorov-darwin-arm64" ./cmd/mochikorov

echo "==> Done. Binaries in $OUT"
ls -lh "$OUT"

cp "$OUT/mochikorov-linux-amd64" "$ROOT/mochikorov"