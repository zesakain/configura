#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd -- "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

TEST_INSTALL=0
if [[ "${1:-}" == "--test-install" ]]; then
    TEST_INSTALL=1
fi

META_ENV="$("${SCRIPT_DIR}/generate-metadata.sh")"
eval "$META_ENV"
OUT_DIR="${PROJECT_ROOT}/dist"

if [[ ! -f "${OUT_DIR}/SHA256SUMS" ]]; then
    echo "ERROR: Missing ${OUT_DIR}/SHA256SUMS" >&2
    exit 1
fi

echo "==> Verifying SHA256SUMS..."
(cd "$OUT_DIR" && sha256sum -c SHA256SUMS)

for deb in "${OUT_DIR}"/*.deb; do
    [[ -f "$deb" ]] || continue
    echo "==> Inspecting ${deb}..."
    if command -v dpkg-deb >/dev/null 2>&1; then
        dpkg-deb --info "$deb"
        dpkg-deb --contents "$deb" | grep -E "usr/bin/configura|usr/share/man/man1/configura.1.gz|usr/share/doc/configura/copyright"
    else
        ar t "$deb" | grep -qx "debian-binary"
        ar p "$deb" control.tar.gz | tar -xzO ./control
        ar p "$deb" data.tar.gz | tar -tzf - | grep -q "usr/bin/configura"
    fi
    if command -v lintian >/dev/null 2>&1; then
        lintian --no-tag-display-limit "$deb" || true
    fi
done

HOST_ARCH="$(uname -m)"
case "$HOST_ARCH" in
    x86_64|amd64) NATIVE_ARCH="amd64" ;;
    aarch64|arm64) NATIVE_ARCH="arm64" ;;
    *) NATIVE_ARCH="" ;;
esac

if [[ -n "$NATIVE_ARCH" && -x "${OUT_DIR}/bin/${NATIVE_ARCH}/configura" ]]; then
    echo "==> Verifying native binary --version (${NATIVE_ARCH})..."
    VER_OUT="$("${OUT_DIR}/bin/${NATIVE_ARCH}/configura" --version)"
    echo "$VER_OUT"
    echo "$VER_OUT" | grep -q "$COMMIT_HASH"
fi

if [[ "$TEST_INSTALL" -eq 1 ]]; then
    if [[ "$(id -u)" -ne 0 ]] || ! command -v dpkg >/dev/null 2>&1; then
        echo "ERROR: --test-install requires root inside a Debian environment" >&2
        exit 1
    fi
    NATIVE_DEB="${OUT_DIR}/configura_${DEB_VERSION}_${NATIVE_ARCH}.deb"
    echo "==> Testing .deb install/verify/remove lifecycle for ${NATIVE_DEB}..."
    dpkg -i "$NATIVE_DEB"
    /usr/bin/configura --version | grep -q "$COMMIT_HASH"
    dpkg -r configura
    dpkg -P configura
fi

echo "==> Release validation passed."
