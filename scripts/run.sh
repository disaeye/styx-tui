#!/usr/bin/env bash
set -euo pipefail

# Styx TUI - One-line temporary launcher (Zero installation footprint)
# Usage: curl -fsSL https://raw.githubusercontent.com/styx-tui/styx/main/scripts/run.sh | bash

REPO="styx-tui/styx"
BIN_NAME="styx"

# 1. Detect OS
detect_os() {
    local os
    os="$(uname -s | tr '[:upper:]' '[:lower:]')"
    case "${os}" in
        linux*)  echo "linux" ;;
        darwin*) echo "darwin" ;;
        msys*|mingw*|cygwin*) echo "windows" ;;
        *)
            echo "unsupported"
            ;;
    esac
}

# 2. Detect Architecture
detect_arch() {
    local arch
    arch="$(uname -m)"
    case "${arch}" in
        x86_64|amd64) echo "amd64" ;;
        arm64|aarch64) echo "arm64" ;;
        *)
            echo "unsupported"
            ;;
    esac
}

get_latest_version() {
    local latest
    latest="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" 2>/dev/null | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/' || true)"
    if [ -z "${latest}" ]; then
        latest="v0.1.0"
    fi
    echo "${latest}"
}

main() {
    local os arch version
    os="$(detect_os)"
    arch="$(detect_arch)"
    version="$(get_latest_version)"
    local clean_version="${version#v}"

    local tmp_dir
    tmp_dir="$(mktemp -d)"
    trap 'rm -rf "${tmp_dir}"' EXIT

    local archive_name="styx_${clean_version}_${os}_${arch}.tar.gz"
    local download_url="https://github.com/${REPO}/releases/download/${version}/${archive_name}"

    if curl -fsSL "${download_url}" -o "${tmp_dir}/${archive_name}" 2>/dev/null; then
        tar -xzf "${tmp_dir}/${archive_name}" -C "${tmp_dir}"
        chmod +x "${tmp_dir}/${BIN_NAME}"
        exec "${tmp_dir}/${BIN_NAME}" "$@"
    elif command -v go >/dev/null 2>&1; then
        GOBIN="${tmp_dir}" go install "github.com/${REPO}/cmd/styx@latest" >/dev/null 2>&1
        exec "${tmp_dir}/${BIN_NAME}" "$@"
    else
        echo "Error: Could not download or run Styx. Please install via scripts/install.sh" >&2
        exit 1
    fi
}

main "$@"
