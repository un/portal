#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
OUT_DIR="${ROOT_DIR}/dist/linux"
VERSION="dev"
SMOKE=0

usage() {
  cat <<'EOF'
Usage: scripts/package-linux.sh [--version <value>] [--output <dir>] [--smoke]

Builds Linux packaging artifacts for remcode-agent and includes systemd startup templates.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version)
      VERSION="$2"
      shift 2
      ;;
    --output)
      OUT_DIR="$2"
      shift 2
      ;;
    --smoke)
      SMOKE=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "unknown argument: $1"
      usage
      exit 1
      ;;
  esac
done

mkdir -p "${OUT_DIR}"

build_one() {
  local arch="$1"
  local bundle_dir="${OUT_DIR}/remcode-agent-${VERSION}-linux-${arch}"
  local binary_path="${bundle_dir}/bin/remcode-agent"
  local archive_path="${OUT_DIR}/remcode-agent-${VERSION}-linux-${arch}.tar.gz"

  rm -rf "${bundle_dir}"
  mkdir -p "${bundle_dir}/bin" "${bundle_dir}/systemd"

  GOOS=linux GOARCH="${arch}" go build -o "${binary_path}" "${ROOT_DIR}/apps/agent-cli"

  cp "${ROOT_DIR}/infra/packaging/linux/systemd/remcode-agent-client.service" "${bundle_dir}/systemd/"
  cp "${ROOT_DIR}/infra/packaging/linux/systemd/remcode-agent-server.service" "${bundle_dir}/systemd/"
  cp "${ROOT_DIR}/infra/packaging/linux/install.sh" "${bundle_dir}/install.sh"
  cp "${ROOT_DIR}/infra/packaging/linux/uninstall.sh" "${bundle_dir}/uninstall.sh"
  chmod +x "${bundle_dir}/install.sh" "${bundle_dir}/uninstall.sh"

  tar -C "${OUT_DIR}" -czf "${archive_path}" "$(basename "${bundle_dir}")"
  echo "built ${archive_path}"

  if [[ "${SMOKE}" -eq 1 ]]; then
    local test_prefix
    local test_systemd
    test_prefix="$(mktemp -d)/prefix"
    test_systemd="$(mktemp -d)/systemd"

    PREFIX="${test_prefix}" SYSTEMD_DIR="${test_systemd}" SERVICE_USER="root" "${bundle_dir}/install.sh"

    [[ -x "${test_prefix}/bin/remcode-agent" ]]
    [[ -f "${test_systemd}/remcode-agent-client.service" ]]
    [[ -f "${test_systemd}/remcode-agent-server.service" ]]

    PREFIX="${test_prefix}" SYSTEMD_DIR="${test_systemd}" "${bundle_dir}/uninstall.sh"
    [[ ! -f "${test_prefix}/bin/remcode-agent" ]]
  fi
}

build_one amd64
build_one arm64

echo "Linux packaging complete"
