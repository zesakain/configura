#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

HASH="$(git rev-parse --short HEAD)"
DATE="$(date -u +%Y-%m-%d)"
COMMIT_DATE="$(date -u +%Y%m%d)"
COMMIT_COUNT="$(git rev-list --count HEAD)"
RAW_VER="$(go run tools/build-version.go 2>/dev/null || true)"

if [[ -n "${CONFIGURA_VERSION:-}" ]]; then
    VERSION="${CONFIGURA_VERSION#v}"
elif [[ -n "${GITHUB_REF_NAME:-}" && "${GITHUB_REF_NAME}" == v* ]]; then
    VERSION="${GITHUB_REF_NAME#v}"
elif [[ -n "$RAW_VER" && "$RAW_VER" != "0.0.0-unknown" ]]; then
    VERSION="$RAW_VER"
else
    VERSION="0.0.${COMMIT_COUNT}+git${COMMIT_DATE}.${HASH}"
fi

if [[ -n "${TARGET_ARCHES:-}" ]]; then
    read -r -a ARCHES <<< "$TARGET_ARCHES"
else
    ARCHES=("amd64" "arm64")
fi

OUT_DIR="${ROOT_DIR}/dist"
STAGE_ROOT="$(mktemp -d)"
trap 'rm -rf "$STAGE_ROOT"' EXIT

mkdir -p "$OUT_DIR"

LDFLAGS="-s -w -X github.com/micro-editor/micro/v2/internal/util.Version=${VERSION} -X github.com/micro-editor/micro/v2/internal/util.CommitHash=${HASH} -X 'github.com/micro-editor/micro/v2/internal/util.CompileDate=${DATE}'"

# Generate dynamic Debian changelog from recent git history
DEB_DATE="$(date -u -R)"
{
    echo "configura (${VERSION}) unstable; urgency=medium"
    echo ""
    git log -n 10 --pretty=format:"  * %s (%h)"
    echo ""
    echo ""
    echo " -- zesakain <zesakain@gmail.com>  ${DEB_DATE}"
} > "${STAGE_ROOT}/changelog.Debian"

ARTIFACT_LIST=()

for ARCH in "${ARCHES[@]}"; do
    PKG_DIR="${STAGE_ROOT}/configura_${VERSION}_${ARCH}"
    DATA_DIR="${PKG_DIR}/data"
    CTRL_DIR="${PKG_DIR}/control"
    TAR_STAGE="${PKG_DIR}/tarball"
    DEB_FILE="${OUT_DIR}/configura_${VERSION}_${ARCH}.deb"
    TAR_FILE="${OUT_DIR}/configura_${VERSION}_linux_${ARCH}.tar.gz"

    mkdir -p \
        "${DATA_DIR}/usr/bin" \
        "${DATA_DIR}/usr/share/doc/configura" \
        "${DATA_DIR}/usr/share/man/man1" \
        "${DATA_DIR}/usr/share/applications" \
        "${DATA_DIR}/usr/share/bash-completion/completions" \
        "${CTRL_DIR}" \
        "${TAR_STAGE}"

    echo "==> Building configura for linux/${ARCH} (${VERSION})..."
    CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" go build -trimpath -ldflags "$LDFLAGS" -o "${DATA_DIR}/usr/bin/configura" ./cmd/micro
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

    # Build portable Linux tarball
    cp "${DATA_DIR}/usr/bin/configura" "${TAR_STAGE}/configura"
    cp packaging/debian/copyright "${TAR_STAGE}/LICENSE"
    cp packaging/debian/configura.1 "${TAR_STAGE}/configura.1"
    if [[ -f README.md ]]; then
        cp README.md "${TAR_STAGE}/README.md"
    fi
    tar --numeric-owner --owner=0 --group=0 -C "$TAR_STAGE" -czf "$TAR_FILE" .
    echo "==> Created ${TAR_FILE}"

    INSTALLED_SIZE="$(du -sk "$DATA_DIR" | awk '{print $1}')"

    sed -e "s/@VERSION@/${VERSION}/g" \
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

    ARTIFACT_LIST+=("$(basename "$DEB_FILE")" "$(basename "$TAR_FILE")")
done

(cd "$OUT_DIR" && sha256sum "${ARTIFACT_LIST[@]}" > SHA256SUMS)
echo "==> Wrote ${OUT_DIR}/SHA256SUMS"
