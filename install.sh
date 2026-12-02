#!/usr/bin/env bash
set -euo pipefail

REPO="${CONFIGURA_REPO:-zesakain/configura}"
VERSION=""
METHOD="auto"   # auto | deb | tarball
USER_ONLY=0
DRY_RUN=0

usage() {
    cat <<'EOF'
Install Configura from GitHub Releases.

Usage:
  install.sh [options]

Options:
  --version <tag>   Install a specific release tag (e.g. v0.1.0). Default: latest.
  --user            Install binary to ~/.local/bin/configura (no root required).
  --method <mode>   Installation method: auto | deb | tarball (default: auto).
  --dry-run         Print resolved download URL and actions without installing.
  -h, --help        Show this help message.
EOF
}

while [[ $# -gt 0 ]]; do
    case "$1" in
        --version)
            VERSION="${2:-}"
            shift 2
            ;;
        --user)
            USER_ONLY=1
            METHOD="tarball"
            shift
            ;;
        --method)
            METHOD="${2:-auto}"
            shift 2
            ;;
        --dry-run)
            DRY_RUN=1
            shift
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            echo "Unknown option: $1" >&2
            usage >&2
            exit 1
            ;;
    esac
done

OS="$(uname -s)"
if [[ "$OS" != "Linux" ]]; then
    echo "Unsupported OS: $OS (Configura packages target Linux)." >&2
    exit 1
fi

RAW_ARCH="$(uname -m)"
case "$RAW_ARCH" in
    x86_64|amd64)
        ARCH="amd64"
        ;;
    aarch64|arm64)
        ARCH="arm64"
        ;;
    *)
        echo "Unsupported architecture: $RAW_ARCH (supported: amd64, arm64)." >&2
        exit 1
        ;;
esac

need_cmd() {
    if ! command -v "$1" >/dev/null 2>&1; then
        echo "Required tool not found: $1" >&2
        exit 1
    fi
}

need_cmd curl
need_cmd sha256sum
need_cmd tar

if [[ -z "$VERSION" ]]; then
    echo "==> Fetching latest release tag from github.com/${REPO}..."
    API_URL="https://api.github.com/repos/${REPO}/releases/latest"
    VERSION="$(curl -fsSL "$API_URL" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n1)"
    if [[ -z "$VERSION" ]]; then
        echo "Failed to resolve latest release tag from ${API_URL}" >&2
        exit 1
    fi
fi

VER_NO_V="${VERSION#v}"
BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"

if [[ "$METHOD" == "auto" ]]; then
    if [[ "$USER_ONLY" -eq 0 ]] && command -v dpkg >/dev/null 2>&1 && [[ -f /etc/debian_version ]]; then
        METHOD="deb"
    else
        METHOD="tarball"
    fi
fi

if [[ "$METHOD" == "deb" ]]; then
    ASSET="configura_${VER_NO_V}_${ARCH}.deb"
else
    ASSET="configura_${VER_NO_V}_linux_${ARCH}.tar.gz"
fi

ASSET_URL="${BASE_URL}/${ASSET}"
SUMS_URL="${BASE_URL}/SHA256SUMS"

echo "==> Release: ${VERSION} (${ARCH}, method=${METHOD})"
echo "==> Asset:   ${ASSET_URL}"

if [[ "$DRY_RUN" -eq 1 ]]; then
    echo "[dry-run] Would download ${ASSET_URL} and ${SUMS_URL}, verify SHA256, and install."
    exit 0
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "==> Downloading ${ASSET} and SHA256SUMS..."
curl -fL --progress-bar "$ASSET_URL" -o "${TMP_DIR}/${ASSET}"
curl -fsSL "$SUMS_URL" -o "${TMP_DIR}/SHA256SUMS"

echo "==> Verifying SHA256 checksum..."
(cd "$TMP_DIR" && grep -F "  ${ASSET}" SHA256SUMS | sha256sum -c -)

run_priv() {
    if [[ "$(id -u)" -eq 0 ]]; then
        "$@"
    elif command -v sudo >/dev/null 2>&1; then
        sudo "$@"
    else
        echo "Root privileges required for system install. Re-run with sudo or use --user." >&2
        exit 1
    fi
}

if [[ "$METHOD" == "deb" ]]; then
    echo "==> Installing Debian package..."
    if command -v apt-get >/dev/null 2>&1; then
        run_priv apt-get install -y "${TMP_DIR}/${ASSET}"
    else
        run_priv dpkg -i "${TMP_DIR}/${ASSET}"
    fi
else
    tar -xzf "${TMP_DIR}/${ASSET}" -C "$TMP_DIR" ./configura
    if [[ "$USER_ONLY" -eq 1 ]]; then
        DEST_DIR="${HOME}/.local/bin"
        mkdir -p "$DEST_DIR"
        install -m 0755 "${TMP_DIR}/configura" "${DEST_DIR}/configura"
        echo "==> Installed to ${DEST_DIR}/configura"
    else
        run_priv install -m 0755 "${TMP_DIR}/configura" /usr/local/bin/configura
        echo "==> Installed to /usr/local/bin/configura"
    fi
fi

echo "==> Done! Verify with: configura --version"
