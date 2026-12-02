#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd -- "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

if [[ ! -f "${PROJECT_ROOT}/go.mod" ]]; then
    echo "ERROR: Project root not found at ${PROJECT_ROOT} (missing go.mod)." >&2
    exit 1
fi

WRITE_GH_OUTPUT=0
if [[ "${1:-}" == "--github-output" ]]; then
    WRITE_GH_OUTPUT=1
fi

ARCHES="${ARCHES:-${TARGET_ARCHES:-amd64 arm64}}"
read -r -a ARCH_ARRAY <<< "$ARCHES"
if [[ "${#ARCH_ARRAY[@]}" -eq 0 ]]; then
    echo "ERROR: ARCHES cannot be empty." >&2
    exit 1
fi
for arch in "${ARCH_ARRAY[@]}"; do
    case "$arch" in
        amd64|arm64) ;;
        *)
            echo "ERROR: Unsupported architecture '$arch' (supported: amd64, arm64)." >&2
            exit 1
            ;;
    esac
done
ARCHES="${ARCH_ARRAY[*]}"

HAS_GIT=0
if command -v git >/dev/null 2>&1; then
    git config --global --add safe.directory "$PROJECT_ROOT" >/dev/null 2>&1 || true
    if git -C "$PROJECT_ROOT" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
        HAS_GIT=1
    fi
fi

if [[ "$HAS_GIT" -eq 1 ]]; then
    HASH="$(git -C "$PROJECT_ROOT" rev-parse --short=8 HEAD)"
    COMMIT_COUNT="$(git -C "$PROJECT_ROOT" rev-list --count HEAD)"
    LATEST_STABLE_TAG="$(git -C "$PROJECT_ROOT" tag -l 'v[0-9]*.[0-9]*.[0-9]*' --sort=-v:refname | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | head -n1 || true)"
else
    CI_SHA="${CONFIGURA_COMMIT:-${GITHUB_SHA:-}}"
    if [[ -z "$CI_SHA" ]]; then
        echo "ERROR: Not a git repository and no explicit CI commit metadata (CONFIGURA_COMMIT or GITHUB_SHA) was supplied." >&2
        exit 1
    fi
    HASH="${CI_SHA:0:8}"
    COMMIT_COUNT="${CONFIGURA_COMMIT_COUNT:-0}"
    LATEST_STABLE_TAG=""
fi

BUILD_DATE="$(date -u +%Y-%m-%d)"
UTC_COMPACT="$(date -u +%Y%m%d)"

CHANNEL="${CONFIGURA_CHANNEL:-}"
if [[ -z "$CHANNEL" ]]; then
    if [[ "${GITHUB_REF_TYPE:-}" == "tag" && "${GITHUB_REF_NAME:-}" == v* && "${GITHUB_REF_NAME:-}" != *nightly* ]]; then
        CHANNEL="stable"
    else
        CHANNEL="nightly"
    fi
fi

BASE_VER="${LATEST_STABLE_TAG#v}"
if [[ -z "$BASE_VER" ]]; then
    BASE_VER="0.1.0"
fi

if [[ -n "${CONFIGURA_VERSION:-}" ]]; then
    VERSION="${CONFIGURA_VERSION#v}"
    DEB_VERSION="${VERSION//-/\~}"
    TAG="v${VERSION}"
elif [[ "$CHANNEL" == "stable" && "${GITHUB_REF_NAME:-}" == v* ]]; then
    TAG="${GITHUB_REF_NAME}"
    VERSION="${TAG#v}"
    DEB_VERSION="${VERSION//-/\~}"
else
    CHANNEL="nightly"
    VERSION="${BASE_VER}-nightly.${UTC_COMPACT}.g${HASH}"
    DEB_VERSION="${BASE_VER}~nightly.${UTC_COMPACT}.g${HASH}"
    TAG="v${VERSION}"
fi

cat <<EOF
PROJECT_ROOT="${PROJECT_ROOT}"
HAS_GIT="${HAS_GIT}"
CHANNEL="${CHANNEL}"
VERSION="${VERSION}"
DEB_VERSION="${DEB_VERSION}"
TAG="${TAG}"
COMMIT_HASH="${HASH}"
COMMIT_COUNT="${COMMIT_COUNT}"
BUILD_DATE="${BUILD_DATE}"
UTC_COMPACT="${UTC_COMPACT}"
ARCHES="${ARCHES}"
EOF

if [[ "$WRITE_GH_OUTPUT" -eq 1 && -n "${GITHUB_OUTPUT:-}" ]]; then
    {
        echo "channel=${CHANNEL}"
        echo "version=${VERSION}"
        echo "deb_version=${DEB_VERSION}"
        echo "tag=${TAG}"
        echo "commit_hash=${HASH}"
        echo "commit_count=${COMMIT_COUNT}"
        echo "build_date=${BUILD_DATE}"
        echo "arches=${ARCHES}"
    } >> "$GITHUB_OUTPUT"
fi
