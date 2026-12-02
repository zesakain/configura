#!/usr/bin/env bash
set -euo pipefail

REPO="${CONFIGURA_REPO:-zesakain/configura}"
CHANNEL="auto"   # auto | stable | nightly
VERSION=""
METHOD="auto"    # auto | deb | tarball
USER_ONLY=0
SYSTEM_WIDE=0
DRY_RUN=0

usage() {
    cat <<'EOF'
Install Configura from GitHub Releases.

Usage:
  install.sh [options]

Options:
  --channel <name>  Release channel: auto | stable | nightly (default: auto).
  --nightly         Shorthand for --channel nightly.
  --version <tag>   Install a specific release tag (e.g. v1.0.0).
  --user            Install to ~/.local/bin/configura without root/sudo.
  --system          Install system-wide (/usr/bin/configura via .deb or /usr/local/bin/configura).
  --method <mode>   Package method: auto | deb | tarball (default: auto).
  --dry-run         Print resolved release, asset URL, and actions without installing.
  -h, --help        Show this help message.
EOF
}

while [[ $# -gt 0 ]]; do
    case "$1" in
        --channel)
            CHANNEL="${2:-auto}"
            shift 2
            ;;
        --nightly)
            CHANNEL="nightly"
            shift
            ;;
        --version)
            VERSION="${2:-}"
            shift 2
            ;;
        --user)
            USER_ONLY=1
            METHOD="tarball"
            shift
            ;;
        --system)
            SYSTEM_WIDE=1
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

if [[ "$USER_ONLY" -eq 1 && "$SYSTEM_WIDE" -eq 1 ]]; then
    echo "Cannot combine --user and --system." >&2
    exit 1
fi

if [[ "$CHANNEL" != "auto" && "$CHANNEL" != "stable" && "$CHANNEL" != "nightly" ]]; then
    echo "Invalid channel: $CHANNEL (must be auto, stable, or nightly)." >&2
    exit 1
fi

# User-friendly default scope: root -> system-wide, non-root -> ~/.local/bin
if [[ "$USER_ONLY" -eq 0 && "$SYSTEM_WIDE" -eq 0 ]]; then
    if [[ "$(id -u)" -eq 0 ]]; then
        SYSTEM_WIDE=1
    else
        USER_ONLY=1
        METHOD="tarball"
    fi
fi

OS="$(uname -s)"
if [[ "$OS" != "Linux" ]]; then
    echo "Unsupported OS: $OS (Configura targets Linux)." >&2
    exit 1
fi

case "$(uname -m)" in
    x86_64|amd64) ARCH="amd64" ;;
    aarch64|arm64) ARCH="arm64" ;;
    *)
        echo "Unsupported architecture: $(uname -m) (supported: amd64, arm64)." >&2
        exit 1
        ;;
esac

for cmd in curl sha256sum tar; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
        echo "Required command not found: $cmd" >&2
        exit 1
    fi
done

if [[ -n "$VERSION" ]]; then
    RELEASE_TAG="$VERSION"
elif [[ "$CHANNEL" == "nightly" ]]; then
    RELEASE_TAG="nightly"
elif [[ "$CHANNEL" == "stable" ]]; then
    API_URL="https://api.github.com/repos/${REPO}/releases/latest"
    RELEASE_TAG="$(curl -fsSL "$API_URL" 2>/dev/null | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n1 || true)"
    if [[ -z "$RELEASE_TAG" ]]; then
        echo "No stable release found for ${REPO}. Use --nightly to install the nightly build." >&2
        exit 1
    fi
else
    # auto: prefer latest stable release, fall back to latest available release (e.g. nightly)
    RELEASE_TAG="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" 2>/dev/null | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n1 || true)"
    if [[ -z "$RELEASE_TAG" ]]; then
        RELEASE_TAG="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases?per_page=5" 2>/dev/null | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n1 || true)"
    fi
    if [[ -z "$RELEASE_TAG" ]]; then
        RELEASE_TAG="nightly"
    fi
fi

BASE_URL="https://github.com/${REPO}/releases/download/${RELEASE_TAG}"
SUMS_URL="${BASE_URL}/SHA256SUMS"

if [[ "$METHOD" == "auto" ]]; then
    if [[ "$USER_ONLY" -eq 0 ]] && command -v dpkg >/dev/null 2>&1 && [[ -f /etc/debian_version ]]; then
        METHOD="deb"
    else
        METHOD="tarball"
    fi
fi

if [[ "$DRY_RUN" -eq 1 ]]; then
    echo "==> Channel: ${CHANNEL} | Tag: ${RELEASE_TAG} | Arch: ${ARCH} | Method: ${METHOD}"
    echo "==> Checksums: ${SUMS_URL}"
    echo "[dry-run] Would resolve ${ARCH} ${METHOD} asset from SHA256SUMS, verify SHA256, and install (user_only=${USER_ONLY})."
    exit 0
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "==> Fetching checksums from ${SUMS_URL}..."
if ! curl -fsSL "$SUMS_URL" -o "${TMP_DIR}/SHA256SUMS"; then
    echo "Failed to download ${SUMS_URL}. Verify release '${RELEASE_TAG}' exists." >&2
    exit 1
fi

if [[ "$METHOD" == "deb" ]]; then
    ASSET="$(awk '{print $2}' "${TMP_DIR}/SHA256SUMS" | grep -E "^configura_.*_${ARCH}\.deb$" | head -n1 || true)"
else
    ASSET="$(awk '{print $2}' "${TMP_DIR}/SHA256SUMS" | grep -E "^configura_.*_linux_${ARCH}\.tar\.gz$" | head -n1 || true)"
fi

if [[ -z "$ASSET" ]]; then
    echo "Could not find ${ARCH} ${METHOD} asset in ${SUMS_URL}" >&2
    exit 1
fi

ASSET_URL="${BASE_URL}/${ASSET}"
echo "==> Channel: ${CHANNEL} | Tag: ${RELEASE_TAG} | Arch: ${ARCH} | Method: ${METHOD}"
echo "==> Asset:   ${ASSET_URL}"

echo "==> Downloading ${ASSET}..."
curl -fL --progress-bar "$ASSET_URL" -o "${TMP_DIR}/${ASSET}"

echo "==> Verifying SHA256 checksum..."
(cd "$TMP_DIR" && grep -F "  ${ASSET}" SHA256SUMS | sha256sum -c -)

if [[ "$USER_ONLY" -eq 1 ]]; then
    tar -xzf "${TMP_DIR}/${ASSET}" -C "$TMP_DIR" ./configura
    DEST_DIR="${HOME}/.local/bin"
    mkdir -p "$DEST_DIR"
    install -m 0755 "${TMP_DIR}/configura" "${DEST_DIR}/configura"
    echo "==> Installed to ${DEST_DIR}/configura (user configurations untouched)."
    if [[ ":${PATH}:" != *":${DEST_DIR}:"* ]]; then
        echo "==> Note: add ${DEST_DIR} to PATH: export PATH=\"\$HOME/.local/bin:\$PATH\""
    fi
    exit 0
fi

if [[ "$(id -u)" -ne 0 ]]; then
    echo "System-wide installation requires root privileges. Re-run with sudo or use --user." >&2
    exit 1
fi

if [[ "$METHOD" == "deb" ]]; then
    if command -v apt-get >/dev/null 2>&1; then
        apt-get install -y "${TMP_DIR}/${ASSET}"
    else
        dpkg -i "${TMP_DIR}/${ASSET}"
    fi
else
    tar -xzf "${TMP_DIR}/${ASSET}" -C "$TMP_DIR" ./configura
    install -m 0755 "${TMP_DIR}/configura" /usr/local/bin/configura
    echo "==> Installed to /usr/local/bin/configura"
fi

echo "==> Done! Verify with: configura --version"
