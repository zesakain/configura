#!/usr/bin/env bash
set -euo pipefail

USER_ONLY=0
DRY_RUN=0

while [[ $# -gt 0 ]]; do
    case "$1" in
        --user)
            USER_ONLY=1
            shift
            ;;
        --dry-run)
            DRY_RUN=1
            shift
            ;;
        -h|--help)
            echo "Usage: uninstall.sh [--user] [--dry-run]"
            echo "Removes the Configura binary/package while preserving ~/.config/configura/ and user data."
            exit 0
            ;;
        *)
            echo "Unknown option: $1" >&2
            exit 1
            ;;
    esac
done

remove_file() {
    local target="$1"
    if [[ -e "$target" ]]; then
        if [[ "$DRY_RUN" -eq 1 ]]; then
            echo "[dry-run] Would remove $target"
        else
            rm -f "$target"
            echo "==> Removed $target"
        fi
    fi
}

if [[ "$USER_ONLY" -eq 1 || "$(id -u)" -ne 0 ]]; then
    remove_file "${HOME}/.local/bin/configura"
    echo "==> Preserved user configuration under ~/.config/configura/ and ~/.local/share/configura/."
    exit 0
fi

if command -v dpkg >/dev/null 2>&1 && dpkg -s configura >/dev/null 2>&1; then
    if [[ "$DRY_RUN" -eq 1 ]]; then
        echo "[dry-run] Would run: dpkg -r configura"
    else
        dpkg -r configura
    fi
fi

remove_file "/usr/local/bin/configura"
echo "==> Preserved user configuration under ~/.config/configura/ and ~/.local/share/configura/."
