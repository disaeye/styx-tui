#!/usr/bin/env bash
set -euo pipefail

# Styx TUI - One-line installer and runner
# Repository: https://github.com/styx-tui/styx

REPO="styx-tui/styx"
BIN_NAME="styx"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"
USE_SUDO=""

# Colors
BOLD="\033[1m"
GREEN="\033[32m"
BLUE="\033[34m"
YELLOW="\033[33m"
RED="\033[31m"
RESET="\033[0m"

log_info() {
    printf "${BLUE}${BOLD}[info]${RESET} %s\n" "$*"
}

log_success() {
    printf "${GREEN}${BOLD}[success]${RESET} %s\n" "$*"
}

log_warn() {
    printf "${YELLOW}${BOLD}[warn]${RESET} %s\n" "$*"
}

log_error() {
    printf "${RED}${BOLD}[error]${RESET} %s\n" "$*" >&2
}

# 1. Detect OS
detect_os() {
    local os
    os="$(uname -s | tr '[:upper:]' '[:lower:]')"
    case "${os}" in
        linux*)  echo "linux" ;;
        darwin*) echo "darwin" ;;
        msys*|mingw*|cygwin*) echo "windows" ;;
        *)
            log_error "Unsupported Operating System: ${os}"
            exit 1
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
            log_error "Unsupported CPU Architecture: ${arch}"
            exit 1
            ;;
    esac
}

# 3. Get latest release tag
get_latest_version() {
    local latest
    latest="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" 2>/dev/null | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/' || true)"
    if [ -z "${latest}" ]; then
        latest="v0.1.0"
    fi
    echo "${latest}"
}

main() {
    printf "${BOLD}Installing Styx TUI (Developer-first Mihomo Dashboard)...${RESET}\n\n"

    local os arch version
    os="$(detect_os)"
    arch="$(detect_arch)"
    version="$(get_latest_version)"
    local clean_version="${version#v}"

    log_info "Detected OS: ${os}, Architecture: ${arch}, Target Version: ${version}"

    local archive_name="styx_${clean_version}_${os}_${arch}.tar.gz"
    if [ "${os}" = "windows" ]; then
        archive_name="styx_${clean_version}_${os}_${arch}.zip"
    fi

    local download_url="https://github.com/${REPO}/releases/download/${version}/${archive_name}"

    local tmp_dir
    tmp_dir="$(mktemp -d)"
    cleanup() {
        if [ -n "${tmp_dir:-}" ] && [ -d "${tmp_dir}" ]; then
            rm -rf "${tmp_dir}"
        fi
    }
    trap cleanup EXIT

    log_info "Downloading ${download_url}..."
    if ! curl -fsSL "${download_url}" -o "${tmp_dir}/${archive_name}" 2>/dev/null; then
        log_warn "Release asset not found yet (repository might not have a published release tag)."
        if command -v go >/dev/null 2>&1; then
            log_info "Attempting to build from local or module source..."
            if [ -f "go.mod" ] && grep -q "github.com/styx-tui/styx" go.mod 2>/dev/null; then
                go build -trimpath -ldflags="-s -w" -o "${tmp_dir}/${BIN_NAME}" ./cmd/styx
            else
                GOBIN="${tmp_dir}" go install "github.com/${REPO}/cmd/styx@latest" || true
            fi
        fi
    else
        log_info "Extracting ${archive_name}..."
        tar -xzf "${tmp_dir}/${archive_name}" -C "${tmp_dir}"
    fi

    if [ ! -f "${tmp_dir}/${BIN_NAME}" ]; then
        log_error "Could not obtain styx binary. Once release ${version} is tagged on GitHub, direct binary download will be available."
        exit 1
    fi

    mkdir -p "${INSTALL_DIR}" 2>/dev/null || true
    local target_bin="${INSTALL_DIR}/${BIN_NAME}"

    if [ ! -w "${INSTALL_DIR}" ]; then
        if command -v sudo >/dev/null 2>&1 && [ "$(id -u)" -ne 0 ]; then
            USE_SUDO="sudo"
        else
            INSTALL_DIR="${HOME}/.local/bin"
            mkdir -p "${INSTALL_DIR}"
            target_bin="${INSTALL_DIR}/${BIN_NAME}"
            USE_SUDO=""
        fi
    fi

    log_info "Installing binary to ${target_bin}..."
    ${USE_SUDO} mv "${tmp_dir}/${BIN_NAME}" "${target_bin}"
    ${USE_SUDO} chmod +x "${target_bin}"

    log_success "Styx TUI successfully installed to ${target_bin}!"

    if ! echo "${PATH}" | grep -q "${INSTALL_DIR}"; then
        log_warn "${INSTALL_DIR} is not in your PATH. Add it to your shell configuration:"
        printf "  export PATH=\"%s:\$PATH\"\n\n" "${INSTALL_DIR}"
    fi

    printf "\n${BOLD}Launch now? Run: ${GREEN}styx${RESET}\n"
}

main "$@"
