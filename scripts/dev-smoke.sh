#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

echo "go build smoke"
go build "$ROOT_DIR/apps/relay" "$ROOT_DIR/apps/agent-cli"

echo "web lint/typecheck/test/build smoke"
(
  cd "$ROOT_DIR"
  bash "$ROOT_DIR/scripts/pnpmw.sh" lint
  bash "$ROOT_DIR/scripts/pnpmw.sh" typecheck
  bash "$ROOT_DIR/scripts/pnpmw.sh" test
  bash "$ROOT_DIR/scripts/pnpmw.sh" build
)

echo "protocol contract smoke"
(
  cd "$ROOT_DIR"
  bash "$ROOT_DIR/scripts/pnpmw.sh" test:protocol
)

echo "startup smoke"
bash "$ROOT_DIR/scripts/dev-up.sh" --check

echo "ios-touch smoke"
bash "$ROOT_DIR/scripts/check-ios-touch.sh"

echo "smoke workflow passed"
