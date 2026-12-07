#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"

echo "==> [1/4] Building frontend..."
cd "$ROOT/frontend"
npm install
npm run build

echo "==> [2/4] Copying dist into backend embed..."
DIST_DIR="$ROOT/backend/internal/api/dist"
mkdir -p "$DIST_DIR"
find "$DIST_DIR" -mindepth 1 ! -name '.gitkeep' -delete
cp -r "$ROOT/frontend/dist/"* "$DIST_DIR/"

echo "==> [3/4] gomobile bind -> mochikorov.aar"
if ! command -v gomobile >/dev/null 2>&1; then
  echo "    installing gomobile..."
  go install golang.org/x/mobile/cmd/gomobile@latest
  "$(go env GOPATH)/bin/gomobile" init
fi
GOBIN="$(go env GOPATH)/bin"
export PATH="$GOBIN:$PATH"

AAR_DIR="$ROOT/android/app/libs"
mkdir -p "$AAR_DIR"
cd "$ROOT/backend"
"$GOBIN/gomobile" bind -target=android -androidapi=21 -o "$AAR_DIR/mochikorov.aar" ./mobile

echo "==> [4/4] Gradle assembleDebug"
cd "$ROOT/android"
if [ -x ./gradlew ]; then
  ./gradlew assembleDebug
else
  gradle assembleDebug
fi

APK="$ROOT/android/app/build/outputs/apk/debug/app-debug.apk"
echo "==> Done. APK: $APK"
ls -lh "$APK"