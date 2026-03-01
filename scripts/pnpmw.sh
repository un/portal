#!/usr/bin/env bash
set -euo pipefail

if [[ "$#" -eq 0 ]]; then
  echo "usage: bash scripts/pnpmw.sh <pnpm args...>"
  exit 2
fi

if ! command -v node >/dev/null 2>&1 || ! command -v pnpm >/dev/null 2>&1; then
  if [[ -n "${NVM_BIN:-}" && -x "${NVM_BIN}/node" && -x "${NVM_BIN}/pnpm" ]]; then
    PATH="${NVM_BIN}:$PATH"
    export PATH
  fi
fi

if ! command -v node >/dev/null 2>&1 || ! command -v pnpm >/dev/null 2>&1; then
  nvm_candidate=""
  for bin_dir in "$HOME"/.nvm/versions/node/*/bin; do
    if [[ -x "$bin_dir/node" && -x "$bin_dir/pnpm" ]]; then
      nvm_candidate="$bin_dir"
    fi
  done
  if [[ -n "$nvm_candidate" ]]; then
    PATH="$nvm_candidate:$PATH"
    export PATH
  fi
fi

if ! command -v node >/dev/null 2>&1 || ! command -v pnpm >/dev/null 2>&1; then
  echo "error: node and pnpm are required but were not found on PATH"
  echo "hint: install Node 22 + pnpm, or expose your nvm bin directory"
  exit 1
fi

exec pnpm "$@"
