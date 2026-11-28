#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_SOURCE="${ROOT_DIR}/cliai"
if [[ ! -f "${BIN_SOURCE}" ]]; then
  if command -v cliai >/dev/null 2>&1; then
    BIN_SOURCE="$(command -v cliai)"
  elif [[ -x "/usr/bin/cliai" ]]; then
    BIN_SOURCE="/usr/bin/cliai"
  fi
fi
BIN_DIR="${CLIAI_INSTALL_BIN_DIR:-${HOME}/.local/bin}"
BIN_TARGET="${BIN_DIR}/cliai"
ENABLE_ZSH="${CLIAI_ENABLE_ZSH:-0}"
ENABLE_BASH="${CLIAI_ENABLE_BASH:-0}"
ENABLE_FISH="${CLIAI_ENABLE_FISH:-0}"
ENABLE_POWERSHELL="${CLIAI_ENABLE_POWERSHELL:-0}"
ENABLE_POWERSHELL_HELPERS="${CLIAI_ENABLE_POWERSHELL_HELPERS:-0}"
SKIP_HISTORY_IMPORT="${CLIAI_SKIP_HISTORY_IMPORT:-0}"
AUTO_ENABLE_SHELL="${CLIAI_AUTO_ENABLE_SHELL:-0}"

is_true() {
  case "${1:-}" in
    1|true|TRUE|yes|YES|on|ON) return 0 ;;
    *) return 1 ;;
  esac
}

if [[ ! -f "${BIN_SOURCE}" ]]; then
  echo "Error: cliai binary not found at ${ROOT_DIR}/cliai or in PATH." >&2
  exit 1
fi

if [[ "${BIN_SOURCE}" != "${BIN_TARGET}" ]]; then
  mkdir -p "${BIN_DIR}"
  install -m 755 "${BIN_SOURCE}" "${BIN_TARGET}"
  echo "Installed cliai to ${BIN_TARGET}"
  echo "Make sure ${BIN_DIR} is in your PATH."
else
  echo "Using existing cliai binary at ${BIN_TARGET}"
fi

apply_semantic_setting() {
  local key="$1"
  local value="$2"
  if [[ -n "${value}" ]]; then
    "${BIN_TARGET}" config set "${key}" "${value}" >/dev/null
    echo "Configured ${key}=${value}"
  fi
}

apply_semantic_setting "semantic.enabled" "${CLIAI_SEMANTIC_ENABLED:-}"
apply_semantic_setting "semantic.realtime_enabled" "${CLIAI_SEMANTIC_REALTIME:-}"
apply_semantic_setting "semantic.threshold" "${CLIAI_SEMANTIC_THRESHOLD:-}"
apply_semantic_setting "semantic.model_path" "${CLIAI_SEMANTIC_MODEL_PATH:-}"
apply_semantic_setting "semantic.model_sha256" "${CLIAI_SEMANTIC_MODEL_SHA256:-}"

if ! is_true "${SKIP_HISTORY_IMPORT}"; then
  if "${BIN_TARGET}" history import >/dev/null 2>&1; then
    echo "Imported local shell history and warmed semantic vector cache."
  fi
fi

if is_true "${AUTO_ENABLE_SHELL}"; then
  detected_shell="$(basename "${SHELL:-}")"
  case "${detected_shell}" in
    zsh) ENABLE_ZSH=1 ;;
    bash) ENABLE_BASH=1 ;;
    fish) ENABLE_FISH=1 ;;
  esac
fi

if is_true "${ENABLE_ZSH}"; then
  "${BIN_TARGET}" shell install zsh
  echo "Installed zsh shell integration."
fi

if is_true "${ENABLE_BASH}"; then
  "${BIN_TARGET}" shell install bash
  echo "Installed bash shell integration."
fi

if is_true "${ENABLE_FISH}"; then
  "${BIN_TARGET}" shell install fish
  echo "Installed fish shell integration."
fi

if is_true "${ENABLE_POWERSHELL}"; then
  "${BIN_TARGET}" shell install powershell
  echo "Installed PowerShell predictor integration."
fi

if is_true "${ENABLE_POWERSHELL_HELPERS}"; then
  "${BIN_TARGET}" shell install powershell-helpers
  echo "Installed PowerShell helper aliases."
fi

current_shell="$(basename "${SHELL:-}")"
if [[ ":${PATH}:" != *":${BIN_DIR}:"* ]]; then
  echo "Note: ${BIN_DIR} is not currently in PATH. Add this to your shell profile:"
  if [[ "${current_shell}" == "fish" ]]; then
    echo "  fish_add_path ${BIN_DIR}"
  else
    echo "  export PATH=\"${BIN_DIR}:\$PATH\""
  fi
fi

if [[ "${current_shell}" == "bash" || "${current_shell}" == "zsh" || "${current_shell}" == "fish" ]]; then
  echo "To enable cliai suggestions in your current shell, run:"
  echo "  cliai shell install ${current_shell}"
fi

if command -v zsh >/dev/null 2>&1 && [[ "${current_shell}" != "zsh" ]]; then
  echo "For native grey inline suggestions on Linux/macOS or WSL2, zsh is recommended:"
  echo "  cliai shell install zsh"
fi

if [[ "$(uname -s)" == "Darwin" ]]; then
  echo "macOS tip: press Ctrl+G on any natural-language prompt in zsh/bash/fish to expand it via local semantics."
fi

if command -v pwsh >/dev/null 2>&1; then
  echo "PowerShell 7 detected. To enable predictive integration, run:"
  echo "  cliai shell install powershell"
  echo "Or helper aliases only:"
  echo "  cliai shell install powershell-helpers"
fi

if is_true "${ENABLE_ZSH}"; then
  echo "Run 'exec zsh' to switch into zsh now."
fi
