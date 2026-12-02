#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if command -v git >/dev/null 2>&1; then
    git config --global --add safe.directory "$ROOT_DIR" >/dev/null 2>&1 || true
fi

WRITE_GH_OUTPUT=0
if [[ "${1:-}" == "--github-output" ]]; then
    WRITE_GH_OUTPUT=1
fi

HASH="$(git rev-parse --short=8 HEAD)"
COMMIT_COUNT="$(git rev-list --count HEAD)"
BUILD_DATE="$(date -u +%Y-%m-%d)"
UTC_COMPACT="$(date -u +%Y%m%d)"
ARCHES="${TARGET_ARCHES:-amd64 arm64}"

CHANNEL="${CONFIGURA_CHANNEL:-}"
if [[ -z "$CHANNEL" ]]; then
    if [[ "${GITHUB_REF_TYPE:-}" == "tag" && "${GITHUB_REF_NAME:-}" == v* && "${GITHUB_REF_NAME:-}" != *nightly* ]]; then
        CHANNEL="stable"
    else
        CHANNEL="nightly"
    fi
fi

# Find latest stable vX.Y.Z tag if present, otherwise default base to 0.1.0
LATEST_STABLE_TAG="$(git tag -l 'v[0-9]*.[0-9]*.[0-9]*' --sort=-v:refname | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | head -n1 || true)"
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
    TAG="nightly"
fi

cat <<EOF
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
