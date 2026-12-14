#!/bin/bash
set -e

# exe2app installer script
# Usage: curl -fsSL https://raw.githubusercontent.com/TheSeifDev/exe2app/main/install.sh | bash

REPO="TheSeifDev/exe2app"
INSTALL_DIR="/usr/local/bin"
BINARY_NAME="exe2app"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

info() {
    echo -e "${GREEN}✓${NC} $1"
}

warn() {
    echo -e "${YELLOW}⚠${NC} $1"
}

error() {
    echo -e "${RED}✗${NC} $1"
}

# Detect architecture
detect_arch() {
    local arch=$(uname -m)
    case "$arch" in
        x86_64|amd64)
            echo "amd64"
            ;;
        aarch64|arm64)
            echo "arm64"
            ;;
        *)
            error "Unsupported architecture: $arch"
            exit 1
            ;;
    esac
}

# Check if running as root
check_root() {
    if [ "$EUID" -ne 0 ]; then
        warn "This script needs to install packages and write to /usr/local/bin"
        echo "Please run with sudo or as root:"
        echo "  curl -fsSL https://raw.githubusercontent.com/$REPO/main/install.sh | sudo bash"
        exit 1
    fi
}

# Detect package manager
detect_package_manager() {
    if command -v apt-get &> /dev/null; then
        echo "apt"
    elif command -v dnf &> /dev/null; then
        echo "dnf"
    elif command -v pacman &> /dev/null; then
        echo "pacman"
    else
        echo "unknown"
    fi
}

# Install system dependencies
install_dependencies() {
    local pkg_manager=$(detect_package_manager)
    local deps=()

    info "Checking system dependencies..."

    # Check for Wine
    if ! command -v wine &> /dev/null; then
        deps+=("wine")
    else
        info "Wine already installed"
    fi

    # Check for winetricks
    if ! command -v winetricks &> /dev/null; then
        deps+=("winetricks")
    else
        info "winetricks already installed"
    fi

    # Check for icoutils
    if ! command -v wrestool &> /dev/null; then
        case "$pkg_manager" in
            apt)
                deps+=("icoutils")
                ;;
            dnf)
                deps+=("icoutils")
                ;;
            pacman)
                deps+=("icoutils")
                ;;
        esac
    else
        info "icoutils already installed"
    fi

    # Install missing dependencies
    if [ ${#deps[@]} -gt 0 ]; then
        info "Installing: ${deps[*]}"
        case "$pkg_manager" in
            apt)
                apt-get update -qq
                apt-get install -y -qq "${deps[@]}"
                ;;
            dnf)
                dnf install -y "${deps[@]}"
                ;;
            pacman)
                pacman -S --noconfirm "${deps[@]}"
                ;;
            *)
                warn "Could not detect package manager. Please install manually: ${deps[*]}"
                ;;
        esac
    fi
}

# Build and install exe2app from source when prebuilt release is unavailable
build_from_source() {
    if ! command -v go &> /dev/null; then
        error "Cannot fall back to building from source: 'go' is not installed."
        echo "Please install Go 1.22+ (https://go.dev/dl/) and Git, or download a release binary from:"
        echo "  https://github.com/$REPO/releases"
        exit 1
    fi

    if ! command -v git &> /dev/null; then
        error "Cannot fall back to building from source: 'git' is not installed."
        echo "Please install git and re-run this script, or build manually:"
        echo "  git clone https://github.com/$REPO.git && cd exe2app && go build -o exe2app ./cmd/exe2app && sudo mv exe2app $INSTALL_DIR/$BINARY_NAME"
        exit 1
    fi

    local tmp_dir
    tmp_dir=$(mktemp -d)
    trap 'rm -rf "$tmp_dir"' EXIT

    info "Cloning https://github.com/$REPO.git..."
    if ! git clone --depth 1 "https://github.com/$REPO.git" "$tmp_dir/exe2app"; then
        error "Failed to clone repository from https://github.com/$REPO.git"
        exit 1
    fi

    info "Building exe2app from source..."
    if ! (cd "$tmp_dir/exe2app" && CGO_ENABLED=0 go build -trimpath -o "$tmp_dir/$BINARY_NAME" ./cmd/exe2app); then
        error "Failed to build exe2app from source."
        exit 1
    fi

    chmod 0755 "$tmp_dir/$BINARY_NAME"
    mv "$tmp_dir/$BINARY_NAME" "$INSTALL_DIR/$BINARY_NAME"
    trap - EXIT
    rm -rf "$tmp_dir"

    info "Built from source and installed to $INSTALL_DIR/$BINARY_NAME"
}

# Download and install exe2app
install_exe2app() {
    local arch=$(detect_arch)
    local asset_name="exe2app-linux-${arch}"
    local latest_url="https://github.com/$REPO/releases/latest/download/${asset_name}"
    local tmp_bin
    tmp_bin=$(mktemp)

    info "Downloading $asset_name..."

    # Download binary; fall back gracefully to building from source on failure (e.g. HTTP 404)
    if curl -fsSL "$latest_url" -o "$tmp_bin"; then
        chmod 0755 "$tmp_bin"
        mv "$tmp_bin" "$INSTALL_DIR/$BINARY_NAME"
        info "Installed to $INSTALL_DIR/$BINARY_NAME"
    else
        rm -f "$tmp_bin"
        warn "Prebuilt release binary could not be downloaded ($latest_url)."
        warn "No matching release asset was found (HTTP 404 or network error). Falling back to building from source..."
        build_from_source
    fi
}

# Verify installation
verify_installation() {
    if command -v "$BINARY_NAME" &> /dev/null; then
        local version=$($BINARY_NAME version 2>&1 | head -n1)
        info "Installation successful!"
        info "$version"
        echo ""
        echo "Get started:"
        echo "  $BINARY_NAME inspect MyApp.exe"
        echo "  $BINARY_NAME install Setup.exe"
        echo "  $BINARY_NAME run MyApp"
    else
        error "Installation verification failed"
        exit 1
    fi
}

# Main installation flow
main() {
    echo ""
    echo "╔═══════════════════════════════════════╗"
    echo "║     exe2app - Windows apps on Linux   ║"
    echo "╚═══════════════════════════════════════╝"
    echo ""

    check_root
    install_dependencies
    install_exe2app
    verify_installation

    echo ""
    info "Installation complete!"
    echo ""
    echo "Next steps:"
    echo "  1. Try it out: exe2app inspect /path/to/app.exe"
    echo "  2. Install an app: exe2app install /path/to/setup.exe"
    echo "  3. Read the docs: https://github.com/$REPO#readme"
    echo ""
}

main "$@"
