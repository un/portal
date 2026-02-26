#!/usr/bin/env bash
set -euo pipefail

if [[ ! -d "apps/ios-client" ]]; then
  echo "missing apps/ios-client directory"
  exit 1
fi

if [[ ! -f "apps/ios-client/README.md" ]]; then
  echo "missing apps/ios-client/README.md"
  exit 1
fi

if command -v xcodebuild >/dev/null 2>&1; then
  xcodebuild -version >/dev/null
fi

echo "ios-touch check passed"
