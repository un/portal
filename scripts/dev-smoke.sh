#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

echo "go build smoke"
go build "$ROOT_DIR/apps/relay" "$ROOT_DIR/apps/agent-cli"

echo "web lint/typecheck/test/build smoke"
zsh -lic "cd '$ROOT_DIR' && npm run lint && npm run typecheck && npm run test && npm run build"

echo "protocol contract smoke"
zsh -lic "cd '$ROOT_DIR' && npm run test:protocol"

echo "startup smoke"
bash "$ROOT_DIR/scripts/dev-up.sh" --check

echo "ios-touch smoke"
bash "$ROOT_DIR/scripts/check-ios-touch.sh"

echo "smoke workflow passed"
