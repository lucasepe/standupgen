#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WASM_DIR="$ROOT_DIR/wasm"
DIST_DIR="$WASM_DIR/dist"
PORT="${PORT:-8099}"
HOST="${HOST:-127.0.0.1}"
URL="http://${HOST}:${PORT}"

mkdir -p "$DIST_DIR"

cp "$WASM_DIR/index.html" "$DIST_DIR/index.html"
cp "$WASM_DIR/styles.css" "$DIST_DIR/styles.css"
cp "$WASM_DIR/app.js" "$DIST_DIR/app.js"

GO_ROOT="$(go env GOROOT)"
WASM_EXEC=""

if [[ -f "$GO_ROOT/lib/wasm/wasm_exec.js" ]]; then
  WASM_EXEC="$GO_ROOT/lib/wasm/wasm_exec.js"
elif [[ -f "$GO_ROOT/misc/wasm/wasm_exec.js" ]]; then
  WASM_EXEC="$GO_ROOT/misc/wasm/wasm_exec.js"
else
  echo "error: wasm_exec.js not found under GOROOT=$GO_ROOT" >&2
  exit 1
fi

cp "$WASM_EXEC" "$DIST_DIR/wasm_exec.js"

echo "Building app.wasm..."
(
  cd "$ROOT_DIR"
  GOOS=js GOARCH=wasm go build -o "$DIST_DIR/app.wasm" ./wasm
)

cleanup() {
  if [[ -n "${SERVER_PID:-}" ]]; then
    kill "$SERVER_PID" >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT

echo "Starting local server at $URL"
(
  cd "$DIST_DIR"
  python3 -m http.server "$PORT" --bind "$HOST" >/dev/null 2>&1
) &
SERVER_PID=$!

sleep 1

echo "Opening browser..."
if command -v open >/dev/null 2>&1; then
  open "$URL"
elif command -v xdg-open >/dev/null 2>&1; then
  xdg-open "$URL" >/dev/null 2>&1 &
else
  echo "warning: no browser opener found; open $URL manually" >&2
fi

echo "WASM demo is running."
echo "Press Ctrl+C to stop the server."
wait "$SERVER_PID"
