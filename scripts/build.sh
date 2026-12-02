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

LDFLAGS="-s -w -X github.com/micro-editor/micro/v2/internal/util.Version=${VERSION} -X github.com/micro-editor/micro/v2/internal/util.CommitHash=${COMMIT_HASH} -X 'github.com/micro-editor/micro/v2/internal/util.CompileDate=${BUILD_DATE}'"

for ARCH in "${ARCH_ARRAY[@]}"; do
    BIN_DIR="${OUT_DIR}/bin/${ARCH}"
    TAR_STAGE="${STAGE_ROOT}/tar_${ARCH}"
    TAR_FILE="${OUT_DIR}/configura_${VERSION}_linux_${ARCH}.tar.gz"

    mkdir -p "$BIN_DIR" "$TAR_STAGE"

    echo "==> Building configura for linux/${ARCH} (${VERSION}, ${COMMIT_HASH})..."
    CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" go build -trimpath -ldflags "$LDFLAGS" -o "${BIN_DIR}/configura" ./cmd/micro
    chmod 0755 "${BIN_DIR}/configura"

    cp "${BIN_DIR}/configura" "${TAR_STAGE}/configura"
    cp packaging/debian/copyright "${TAR_STAGE}/LICENSE"
    cp packaging/debian/configura.1 "${TAR_STAGE}/configura.1"
    if [[ -f README.md ]]; then
        cp README.md "${TAR_STAGE}/README.md"
    fi

    tar --numeric-owner --owner=0 --group=0 -C "$TAR_STAGE" -czf "$TAR_FILE" .
    echo "==> Created ${TAR_FILE}"
done

(cd "$OUT_DIR" && sha256sum configura_*.tar.gz > SHA256SUMS)
