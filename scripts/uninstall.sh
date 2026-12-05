#!/usr/bin/env bash
set -e

# EnvLock uninstaller for Linux and macOS
# Usage: curl -fsSL https://envlock.itskdhere.com/uninstall | bash
# Options: ENVLOCK_INSTALL_DIR=<dir> if envlock is not on your PATH.

# Runs inside main so a download cut off mid-stream executes nothing.
main() {
INSTALL_DIR="${ENVLOCK_INSTALL_DIR:-}"
if [ -z "$INSTALL_DIR" ]; then
  for f in "$(command -v envlock || true)" /usr/local/bin/envlock "${HOME}/.local/bin/envlock"; do
    if [ -n "$f" ] && [ -e "$f" ]; then
      INSTALL_DIR="$(dirname "$f")"
      break
    fi
  done
fi

if [ -z "$INSTALL_DIR" ] || [ ! -e "${INSTALL_DIR}/envlock" ]; then
  echo "Error: EnvLock not found. Set ENVLOCK_INSTALL_DIR to the folder it is installed in." >&2
  exit 1
fi

case "$(readlink "${INSTALL_DIR}/envlock" 2>/dev/null)" in
  *Cellar/*)
    echo "Error: EnvLock at ${INSTALL_DIR}/envlock was installed with Homebrew. Remove it with: brew uninstall envlock" >&2
    exit 1
    ;;
esac

USE_SUDO=""
if [ ! -w "$INSTALL_DIR" ]; then
  if ! command -v sudo >/dev/null 2>&1; then
    echo "Error: No write access to ${INSTALL_DIR} and sudo is not available." >&2
    exit 1
  fi
  USE_SUDO="sudo"
fi

echo "Uninstalling EnvLock from ${INSTALL_DIR}..."
# Only remove el if it is EnvLock's alias, not another tool with the same name.
if cmp -s "${INSTALL_DIR}/el" "${INSTALL_DIR}/envlock"; then
  $USE_SUDO rm -f "${INSTALL_DIR}/el"
fi
$USE_SUDO rm -f "${INSTALL_DIR}/envlock"

echo "EnvLock uninstalled. Your keys were kept."

hash -r
if command -v envlock >/dev/null 2>&1; then
  echo "Notice: Another envlock is still on your PATH at $(command -v envlock). Run this again to remove it."
fi
}

main "$@"
