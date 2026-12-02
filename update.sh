#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="${CONFIGURA_REPO:-zesakain/configura}"

MODE_FLAG=""
if [[ -x "${HOME}/.local/bin/configura" && "$(id -u)" -ne 0 ]]; then
    MODE_FLAG="--user"
elif [[ "$(id -u)" -eq 0 ]]; then
    MODE_FLAG="--system"
else
    MODE_FLAG="--user"
fi

if [[ -x "${SCRIPT_DIR}/install.sh" ]]; then
    exec "${SCRIPT_DIR}/install.sh" "$MODE_FLAG" "$@"
fi

TMP_INST="$(mktemp)"
trap 'rm -f "$TMP_INST"' EXIT
curl -fsSL "https://raw.githubusercontent.com/${REPO}/master/install.sh" -o "$TMP_INST"
chmod +x "$TMP_INST"
exec "$TMP_INST" "$MODE_FLAG" "$@"
