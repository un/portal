#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
MOCK_PID=""
RELAY_PID=""
WEB_PID=""

require_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "missing required command: $1"
    exit 1
  fi
}

cleanup() {
  if [[ -n "$WEB_PID" ]]; then
    kill "$WEB_PID" >/dev/null 2>&1 || true
  fi
  if [[ -n "$RELAY_PID" ]]; then
    kill "$RELAY_PID" >/dev/null 2>&1 || true
  fi
  if [[ -n "$MOCK_PID" ]]; then
    kill "$MOCK_PID" >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT INT TERM

ensure_port_free() {
  local port="$1"
  if lsof -nP -iTCP:"$port" -sTCP:LISTEN >/dev/null 2>&1; then
    echo "port $port already in use"
    exit 1
  fi
}

require_cmd go
require_cmd python3
require_cmd curl
require_cmd lsof

ensure_port_free 3210
ensure_port_free 9100

echo "starting mock control backend"
python3 "$ROOT_DIR/scripts/mock-control-backend.py" &
MOCK_PID="$!"

echo "starting relay"
mkdir -p "$ROOT_DIR/.tmp"
go build -o "$ROOT_DIR/.tmp/relay-dev" "$ROOT_DIR/apps/relay"
"$ROOT_DIR/.tmp/relay-dev" &
RELAY_PID="$!"

if [[ "${1:-}" == "--check" ]]; then
  sleep 2
  kill -0 "$MOCK_PID" >/dev/null 2>&1
  kill -0 "$RELAY_PID" >/dev/null 2>&1
  curl -fsS "http://127.0.0.1:3210/healthz" >/dev/null
  curl -fsS "http://127.0.0.1:9100/healthz" >/dev/null
  echo "dev-up check passed"
  exit 0
fi

ensure_port_free 3000

echo "starting web dev server"
(cd "$ROOT_DIR" && bash "$ROOT_DIR/scripts/pnpmw.sh" dev:web -- --hostname 127.0.0.1 --port 3000) &
WEB_PID="$!"

echo "local stack running: web=3000 relay=9100 mock=3210"
wait
