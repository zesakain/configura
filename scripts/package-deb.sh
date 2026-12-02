#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd -- "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

META_ENV="$("${SCRIPT_DIR}/generate-metadata.sh")"
eval "$META_ENV"

ARCHES="${ARCHES:-amd64 arm64}"
read -r -a ARCH_ARRAY <<< "$ARCHES"
if [[ "${#ARCH_ARRAY[@]}" -eq 0 ]]; then
    echo "ERROR: ARCHES cannot be empty." >&2
    exit 1
fi

OUT_DIR="${PROJECT_ROOT}/dist"
STAGE_ROOT="$(mktemp -d)"
trap 'rm -rf "$STAGE_ROOT"' EXIT

mkdir -p "$OUT_DIR"

DEB_DATE="$(date -u -R)"
{
    echo "configura (${DEB_VERSION}) unstable; urgency=medium"
    echo ""
    if [[ "${HAS_GIT:-0}" -eq 1 ]]; then
        git -C "$PROJECT_ROOT" log -n 10 --pretty=format:"  * %s (%h)"
        echo ""
    else
        echo "  * Automated release build (${VERSION}, commit ${COMMIT_HASH})"
    fi
    echo ""
    echo " -- zesakain <zesakain@gmail.com>  ${DEB_DATE}"
} > "${STAGE_ROOT}/changelog.Debian"

for ARCH in "${ARCH_ARRAY[@]}"; do
    case "$ARCH" in
        amd64|arm64) ;;
        *)
            echo "ERROR: Unsupported architecture '$ARCH' (supported: amd64, arm64)." >&2
            exit 1
            ;;
    esac

    BIN_PATH="${OUT_DIR}/bin/${ARCH}/configura"
    if [[ ! -x "$BIN_PATH" ]]; then
        ARCHES="$ARCH" "${SCRIPT_DIR}/build.sh"
    fi

    PKG_DIR="${STAGE_ROOT}/pkg_${ARCH}"
    DATA_DIR="${PKG_DIR}/data"
    CTRL_DIR="${PKG_DIR}/control"
    DEB_FILE="${OUT_DIR}/configura_${DEB_VERSION}_${ARCH}.deb"

    mkdir -p \
        "${DATA_DIR}/usr/bin" \
        "${DATA_DIR}/usr/share/doc/configura" \
        "${DATA_DIR}/usr/share/man/man1" \
        "${DATA_DIR}/usr/share/applications" \
        "${DATA_DIR}/usr/share/bash-completion/completions" \
        "${CTRL_DIR}"

    cp "$BIN_PATH" "${DATA_DIR}/usr/bin/configura"
    chmod 0755 "${DATA_DIR}/usr/bin/configura"

    cp "${PROJECT_ROOT}/packaging/debian/copyright" "${DATA_DIR}/usr/share/doc/configura/copyright"
    gzip -n -9 -c "${STAGE_ROOT}/changelog.Debian" > "${DATA_DIR}/usr/share/doc/configura/changelog.Debian.gz"
    if [[ -f "${PROJECT_ROOT}/README.md" ]]; then
        cp "${PROJECT_ROOT}/README.md" "${DATA_DIR}/usr/share/doc/configura/README.md"
    fi
    gzip -n -9 -c "${PROJECT_ROOT}/packaging/debian/configura.1" > "${DATA_DIR}/usr/share/man/man1/configura.1.gz"
    cp "${PROJECT_ROOT}/packaging/debian/configura.desktop" "${DATA_DIR}/usr/share/applications/configura.desktop"
    cp "${PROJECT_ROOT}/packaging/debian/configura.bash-completion" "${DATA_DIR}/usr/share/bash-completion/completions/configura"

    chmod 0644 \
        "${DATA_DIR}/usr/share/doc/configura/copyright" \
        "${DATA_DIR}/usr/share/doc/configura/changelog.Debian.gz" \
        "${DATA_DIR}/usr/share/man/man1/configura.1.gz" \
        "${DATA_DIR}/usr/share/applications/configura.desktop" \
        "${DATA_DIR}/usr/share/bash-completion/completions/configura"

    INSTALLED_SIZE="$(du -sk "$DATA_DIR" | awk '{print $1}')"

    sed -e "s/@VERSION@/${DEB_VERSION}/g" \
        -e "s/@ARCH@/${ARCH}/g" \
        -e "s/@INSTALLED_SIZE@/${INSTALLED_SIZE}/g" \
        "${PROJECT_ROOT}/packaging/debian/control.in" > "${CTRL_DIR}/control"
    cp "${PROJECT_ROOT}/packaging/debian/postinst" "${CTRL_DIR}/postinst"
    cp "${PROJECT_ROOT}/packaging/debian/prerm" "${CTRL_DIR}/prerm"
    chmod 0755 "${CTRL_DIR}/postinst" "${CTRL_DIR}/prerm"
    chmod 0644 "${CTRL_DIR}/control"

    (cd "$DATA_DIR" && find usr -type f -print0 | sort -z | xargs -0 md5sum > "${CTRL_DIR}/md5sums")
    chmod 0644 "${CTRL_DIR}/md5sums"

    rm -f "$DEB_FILE"
    if command -v dpkg-deb >/dev/null 2>&1; then
        mkdir -p "${PKG_DIR}/dpkg/DEBIAN"
        cp -a "${DATA_DIR}/usr" "${PKG_DIR}/dpkg/"
        cp -a "${CTRL_DIR}/." "${PKG_DIR}/dpkg/DEBIAN/"
        dpkg-deb --build --root-owner-group "${PKG_DIR}/dpkg" "$DEB_FILE"
    else
        printf '2.0\n' > "${PKG_DIR}/debian-binary"
        tar --numeric-owner --owner=0 --group=0 -C "$CTRL_DIR" -czf "${PKG_DIR}/control.tar.gz" .
        tar --numeric-owner --owner=0 --group=0 -C "$DATA_DIR" -czf "${PKG_DIR}/data.tar.gz" .
        (cd "$PKG_DIR" && ar rcs "$DEB_FILE" debian-binary control.tar.gz data.tar.gz)
    fi
    echo "==> Created ${DEB_FILE}"
done

(cd "$OUT_DIR" && sha256sum configura_*.deb configura_*.tar.gz > SHA256SUMS)
echo "==> Updated ${OUT_DIR}/SHA256SUMS"
