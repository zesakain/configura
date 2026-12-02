#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

eval "$("${ROOT_DIR}/scripts/generate-metadata.sh")"
read -r -a ARCH_ARRAY <<< "$ARCHES"

OUT_DIR="${ROOT_DIR}/dist"
STAGE_ROOT="$(mktemp -d)"
trap 'rm -rf "$STAGE_ROOT"' EXIT

mkdir -p "$OUT_DIR"

DEB_DATE="$(date -u -R)"
{
    echo "configura (${DEB_VERSION}) unstable; urgency=medium"
    echo ""
    git log -n 10 --pretty=format:"  * %s (%h)"
    echo ""
    echo ""
    echo " -- zesakain <zesakain@gmail.com>  ${DEB_DATE}"
} > "${STAGE_ROOT}/changelog.Debian"

for ARCH in "${ARCH_ARRAY[@]}"; do
    BIN_PATH="${OUT_DIR}/bin/${ARCH}/configura"
    if [[ ! -x "$BIN_PATH" ]]; then
        TARGET_ARCHES="$ARCH" "${ROOT_DIR}/scripts/build.sh"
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

    cp packaging/debian/copyright "${DATA_DIR}/usr/share/doc/configura/copyright"
    gzip -n -9 -c "${STAGE_ROOT}/changelog.Debian" > "${DATA_DIR}/usr/share/doc/configura/changelog.Debian.gz"
    if [[ -f README.md ]]; then
        cp README.md "${DATA_DIR}/usr/share/doc/configura/README.md"
    fi
    gzip -n -9 -c packaging/debian/configura.1 > "${DATA_DIR}/usr/share/man/man1/configura.1.gz"
    cp packaging/debian/configura.desktop "${DATA_DIR}/usr/share/applications/configura.desktop"
    cp packaging/debian/configura.bash-completion "${DATA_DIR}/usr/share/bash-completion/completions/configura"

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
        packaging/debian/control.in > "${CTRL_DIR}/control"
    cp packaging/debian/postinst "${CTRL_DIR}/postinst"
    cp packaging/debian/prerm "${CTRL_DIR}/prerm"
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
