#!/usr/bin/env bash
set -euo pipefail

PREFIX="${PREFIX:-/usr/local}"
BIN_DEST="${PREFIX}/bin/remcode-agent"
SYSTEMD_DIR="${SYSTEMD_DIR:-/etc/systemd/system}"

rm -f "${BIN_DEST}"
rm -f "${SYSTEMD_DIR}/remcode-agent-client.service"
rm -f "${SYSTEMD_DIR}/remcode-agent-server.service"

echo "Removed remcode-agent and systemd unit files"
echo "If services were enabled, disable manually with systemctl."
