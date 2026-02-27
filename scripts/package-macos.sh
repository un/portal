#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
OUT_DIR="${ROOT_DIR}/dist/macos"
VERSION="dev"
SMOKE=0

usage() {
  cat <<'EOF'
Usage: scripts/package-macos.sh [--version <value>] [--output <dir>] [--smoke]

Builds macOS packaging artifacts for portal-agent and includes launchd startup templates.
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
  local bundle_dir="${OUT_DIR}/portal-agent-${VERSION}-darwin-${arch}"
  local binary_path="${bundle_dir}/bin/portal-agent"
  local archive_path="${OUT_DIR}/portal-agent-${VERSION}-darwin-${arch}.tar.gz"

  rm -rf "${bundle_dir}"
  mkdir -p "${bundle_dir}/bin" "${bundle_dir}/launchd"

  GOOS=darwin GOARCH="${arch}" go build -o "${binary_path}" "${ROOT_DIR}/apps/agent-cli"

  cp "${ROOT_DIR}/infra/packaging/macos/launchd/com.portal.agent-client.plist" "${bundle_dir}/launchd/"
  cp "${ROOT_DIR}/infra/packaging/macos/launchd/com.portal.agent-server.plist" "${bundle_dir}/launchd/"
  cp "${ROOT_DIR}/infra/packaging/macos/install.sh" "${bundle_dir}/install.sh"
  cp "${ROOT_DIR}/infra/packaging/macos/uninstall.sh" "${bundle_dir}/uninstall.sh"
  chmod +x "${bundle_dir}/install.sh" "${bundle_dir}/uninstall.sh"

  tar -C "${OUT_DIR}" -czf "${archive_path}" "$(basename "${bundle_dir}")"
  echo "built ${archive_path}"

  if [[ "${SMOKE}" -eq 1 ]]; then
    local test_prefix
    local test_launchd
    local test_logs
    test_prefix="$(mktemp -d)/prefix"
    test_launchd="$(mktemp -d)/launchd"
    test_logs="$(mktemp -d)/logs"

    PREFIX="${test_prefix}" LAUNCHD_DIR="${test_launchd}" LOG_DIR="${test_logs}" "${bundle_dir}/install.sh"

    [[ -x "${test_prefix}/bin/portal-agent" ]]
    [[ -f "${test_launchd}/com.portal.agent-client.plist" ]]
    [[ -f "${test_launchd}/com.portal.agent-server.plist" ]]

    PREFIX="${test_prefix}" LAUNCHD_DIR="${test_launchd}" "${bundle_dir}/uninstall.sh"
    [[ ! -f "${test_prefix}/bin/portal-agent" ]]
  fi
}

build_one arm64
build_one amd64

echo "macOS packaging complete"
