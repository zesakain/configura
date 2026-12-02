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

for cmd in curl sha256sum tar awk; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
        echo "Required command not found: $cmd" >&2
        exit 1
    fi
done

if [[ "$METHOD" == "auto" ]]; then
    if [[ "$USER_ONLY" -eq 0 ]] && command -v dpkg >/dev/null 2>&1 && [[ -f /etc/debian_version ]]; then
        METHOD="deb"
    else
        METHOD="tarball"
    fi
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

if [[ -n "$VERSION" ]]; then
    API_URL="https://api.github.com/repos/${REPO}/releases/tags/${VERSION}"
    RELEASE_JSON="$(curl -fsSL "$API_URL")"
else
    API_URL="https://api.github.com/repos/${REPO}/releases?per_page=10"
    RELEASE_JSON="$(curl -fsSL "$API_URL")"
fi

# Dynamically select the appropriate release and extract tag + asset URLs from GitHub API JSON.
select_release_info() {
    local want_channel="$1"
    awk -v chan="$want_channel" -v arch="$ARCH" -v method="$METHOD" '
    function unquote(s) {
        gsub(/^[[:space:]]*"|"[[:space:]]*,?[[:space:]]*$/, "", s)
        return s
    }
    /"tag_name"[[:space:]]*:/ {
        if (in_rel && !draft) {
            save_rel()
        }
        in_rel = 1
        tag = $0; sub(/.*"tag_name"[[:space:]]*:[[:space:]]*"/, "", tag); sub(/".*/, "", tag)
        prerelease = 0; draft = 0; sums_url = ""; deb_url = ""; tar_url = ""
        next
    }
    /"draft"[[:space:]]*:[[:space:]]*true/ { draft = 1; next }
    /"prerelease"[[:space:]]*:[[:space:]]*true/ { prerelease = 1; next }
    /"browser_download_url"[[:space:]]*:/ {
        u = $0; sub(/.*"browser_download_url"[[:space:]]*:[[:space:]]*"/, "", u); sub(/".*/, "", u)
        if (u ~ /\/SHA256SUMS$/) sums_url = u
        if (u ~ ("_" arch "\\.deb$") && deb_url == "") deb_url = u
        if (u ~ ("_linux_" arch "\\.tar\\.gz$") && tar_url == "") tar_url = u
        next
    }
    function save_rel(   asset) {
        asset = (method == "deb") ? deb_url : tar_url
        if (asset == "") return
        if (chan == "stable" && prerelease == 1) return
        if (chan == "nightly" && prerelease == 0) return
        if (prerelease == 0 && best_stable_tag == "") {
            best_stable_tag = tag; best_stable_asset = asset; best_stable_sums = sums_url
        }
        if (best_any_tag == "") {
            best_any_tag = tag; best_any_asset = asset; best_any_sums = sums_url
        }
    }
    END {
        if (in_rel && !draft) save_rel()
        if (best_stable_tag != "") {
            print best_stable_tag "\t" best_stable_asset "\t" best_stable_sums
        } else if (best_any_tag != "") {
            print best_any_tag "\t" best_any_asset "\t" best_any_sums
        }
    }'
}

RESOLVED="$(printf '%s\n' "$RELEASE_JSON" | select_release_info "$CHANNEL")"
if [[ -z "$RESOLVED" ]]; then
    echo "No matching ${CHANNEL} release with ${ARCH} (${METHOD}) package found for ${REPO}." >&2
    exit 1
fi

IFS=$'\t' read -r RELEASE_TAG ASSET_URL SUMS_URL <<< "$RESOLVED"
ASSET_NAME="$(basename "$ASSET_URL")"

echo "==> Channel: ${CHANNEL} | Tag: ${RELEASE_TAG} | Arch: ${ARCH} | Method: ${METHOD}"
echo "==> Asset:   ${ASSET_URL}"

if [[ "$DRY_RUN" -eq 1 ]]; then
    echo "==> Checksums: ${SUMS_URL:-none}"
    echo "[dry-run] Would download ${ASSET_NAME}, verify SHA256, and install (user_only=${USER_ONLY})."
    exit 0
fi

echo "==> Downloading ${ASSET_NAME}..."
curl -fL --progress-bar "$ASSET_URL" -o "${TMP_DIR}/${ASSET_NAME}"

if [[ -n "$SUMS_URL" ]]; then
    echo "==> Verifying SHA256 checksum..."
    curl -fsSL "$SUMS_URL" -o "${TMP_DIR}/SHA256SUMS"
    ACTUAL_SHA="$(sha256sum "${TMP_DIR}/${ASSET_NAME}" | awk '{print $1}')"
    EXPECTED_SHA="$(awk -v target="$ASSET_NAME" '{
        f = $2
        gsub(/~/, ".", f)
        if ($2 == target || f == target) { print $1; exit }
    }' "${TMP_DIR}/SHA256SUMS")"
    if [[ -z "$EXPECTED_SHA" || "$ACTUAL_SHA" != "$EXPECTED_SHA" ]]; then
        echo "SHA256 verification failed for ${ASSET_NAME} (expected ${EXPECTED_SHA:-missing}, got ${ACTUAL_SHA})." >&2
        exit 1
    fi
    echo "${ASSET_NAME}: OK"
fi

if [[ "$USER_ONLY" -eq 1 ]]; then
    tar -xzf "${TMP_DIR}/${ASSET_NAME}" -C "$TMP_DIR" ./configura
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
        apt-get install -y "${TMP_DIR}/${ASSET_NAME}"
    else
        dpkg -i "${TMP_DIR}/${ASSET_NAME}"
    fi
else
    tar -xzf "${TMP_DIR}/${ASSET_NAME}" -C "$TMP_DIR" ./configura
    install -m 0755 "${TMP_DIR}/configura" /usr/local/bin/configura
    echo "==> Installed to /usr/local/bin/configura"
fi

echo "==> Done! Verify with: configura --version"
