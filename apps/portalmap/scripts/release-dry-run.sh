#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/../../.." && pwd)"

echo "[portalmap] running Go validation"
go test ./...
go test -race ./...
go run ./cmd/portalmap --help >/dev/null

echo "[portalmap] building local binary"
mkdir -p "/tmp/portalmap-build"
CGO_ENABLED=0 go build -trimpath -o "/tmp/portalmap-build/portalmap" ./cmd/portalmap

if [[ -d "${repo_root}/packages/portalmap-npm" ]]; then
  echo "[portalmap] running npm pack dry run"
  npm --prefix "${repo_root}/packages/portalmap-npm" pack >/dev/null
fi

echo "[portalmap] release dry run complete"
