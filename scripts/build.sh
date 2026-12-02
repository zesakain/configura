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

if ! command -v go >/dev/null 2>&1; then
    echo "ERROR: 'go' compiler not found in PATH." >&2
    exit 1
fi

OUT_DIR="${PROJECT_ROOT}/dist"
STAGE_ROOT="$(mktemp -d)"
trap 'rm -rf "$STAGE_ROOT"' EXIT

mkdir -p "$OUT_DIR"

LDFLAGS="-s -w -X github.com/micro-editor/micro/v2/internal/util.Version=${VERSION} -X github.com/micro-editor/micro/v2/internal/util.CommitHash=${COMMIT_HASH} -X 'github.com/micro-editor/micro/v2/internal/util.CompileDate=${BUILD_DATE}'"

for ARCH in "${ARCH_ARRAY[@]}"; do
    case "$ARCH" in
        amd64|arm64) ;;
        *)
            echo "ERROR: Unsupported architecture '$ARCH' (supported: amd64, arm64)." >&2
            exit 1
            ;;
    esac

    BIN_DIR="${OUT_DIR}/bin/${ARCH}"
    TAR_STAGE="${STAGE_ROOT}/tar_${ARCH}"
    TAR_FILE="${OUT_DIR}/configura_${VERSION}_linux_${ARCH}.tar.gz"

    mkdir -p "$BIN_DIR" "$TAR_STAGE"

    echo "==> Building configura for linux/${ARCH} (${VERSION}, ${COMMIT_HASH})..."
    CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" go build -trimpath -ldflags "$LDFLAGS" -o "${BIN_DIR}/configura" ./cmd/micro
    chmod 0755 "${BIN_DIR}/configura"

    cp "${BIN_DIR}/configura" "${TAR_STAGE}/configura"
    cp "${PROJECT_ROOT}/packaging/debian/copyright" "${TAR_STAGE}/LICENSE"
    cp "${PROJECT_ROOT}/packaging/debian/configura.1" "${TAR_STAGE}/configura.1"
    if [[ -f "${PROJECT_ROOT}/README.md" ]]; then
        cp "${PROJECT_ROOT}/README.md" "${TAR_STAGE}/README.md"
    fi

    tar --numeric-owner --owner=0 --group=0 -C "$TAR_STAGE" -czf "$TAR_FILE" .
    echo "==> Created ${TAR_FILE}"
done

(cd "$OUT_DIR" && sha256sum configura_*.tar.gz > SHA256SUMS)
