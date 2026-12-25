#!/usr/bin/env bash

# Download the default Xray core used by Rebecca node installs.

DEFAULT_XRAY_CORE_VERSION="${DEFAULT_XRAY_CORE_VERSION:-v26.11.9}"
RELEASE_TAG="${XRAY_CORE_VERSION:-$DEFAULT_XRAY_CORE_VERSION}"
DATA_DIR="${REBECCA_DATA_DIR:-/var/lib/rebecca}"
INSTALL_DIR="${XRAY_INSTALL_DIR:-$DATA_DIR/xray-core}"
ASSETS_DIR="${XRAY_ASSETS_DIR:-$INSTALL_DIR}"

if [[ "$1" ]]; then
    RELEASE_TAG="$1"
fi

if [[ "$RELEASE_TAG" != "latest" && "$RELEASE_TAG" != v* ]]; then
    RELEASE_TAG="v$RELEASE_TAG"
fi

check_if_running_as_root() {
    # If you want to run as another user, please modify $EUID to be owned by this user
    if [[ "$EUID" -ne '0' ]]; then
        echo "error: You must run this script as root!"
        exit 1
    fi
}

identify_the_operating_system_and_architecture() {
    if [[ "$(uname)" == 'Linux' ]]; then
        case "$(uname -m)" in
            'i386' | 'i686')
                ARCH='32'
            ;;
            'amd64' | 'x86_64')
                ARCH='64'
            ;;
            'armv5tel')
                ARCH='arm32-v5'
            ;;
            'armv6l')
                ARCH='arm32-v6'
                grep Features /proc/cpuinfo | grep -qw 'vfp' || ARCH='arm32-v5'
            ;;
            'armv7' | 'armv7l')
                ARCH='arm32-v7a'
                grep Features /proc/cpuinfo | grep -qw 'vfp' || ARCH='arm32-v5'
            ;;
            'armv8' | 'aarch64')
                ARCH='arm64-v8a'
            ;;
            'mips')
                ARCH='mips32'
            ;;
            'mipsle')
                ARCH='mips32le'
            ;;
            'mips64')
                ARCH='mips64'
                lscpu | grep -q "Little Endian" && ARCH='mips64le'
            ;;
            'mips64le')
                ARCH='mips64le'
            ;;
            'ppc64')
                ARCH='ppc64'
            ;;
            'ppc64le')
                ARCH='ppc64le'
            ;;
            'riscv64')
                ARCH='riscv64'
            ;;
            's390x')
                ARCH='s390x'
            ;;
            *)
                echo "error: The architecture is not supported."
                exit 1
            ;;
        esac
    else
        echo "error: This operating system is not supported."
        exit 1
    fi
}

download_xray() {
    if [[ "$RELEASE_TAG" == "latest" ]]; then
        DOWNLOAD_LINK="https://github.com/XTLS/Xray-core/releases/latest/download/Xray-linux-$ARCH.zip"
    else
        DOWNLOAD_LINK="https://github.com/XTLS/Xray-core/releases/download/$RELEASE_TAG/Xray-linux-$ARCH.zip"
    fi
    
    echo "Downloading Xray archive: $DOWNLOAD_LINK"
    if ! curl -q --proto "=https" --proto-redir "=https" -fRL -H 'Cache-Control: no-cache' -o "$ZIP_FILE" "$DOWNLOAD_LINK"; then
        echo 'error: Download failed! Please check your network or try again.'
        return 1
    fi
}

# SHA-256 digests published for the v26.11.9 XTLS/Xray-core release assets.
verify_quick_install_archive() {
    local digest
    [[ "$RELEASE_TAG" == v26.11.9 ]] || { echo "Unsupported quick-install Xray release." >&2; return 1; }
    case "$ARCH" in
        32) digest=225343a01db48e23c1d3091e7fa45971b0d12c20943927846a4a87da374e384d ;;
        64) digest=b651f7e1d9966ee2c1b1ee1bf8b52c72771824d3065dce96bbc8bcc19ed95f82 ;;
        arm32-v5) digest=b6c0ace0208f57a7dfbdd5320566ec92b84d276bdc0d911a239bbc3433e84612 ;;
        arm32-v6) digest=955be2b84854ba566b2afc6c20186967e5a0ce7b2078e0f4e9a99e3aac662f38 ;;
        arm32-v7a) digest=19c51e08a6562705fb1cb032a84fd87df21d7e27b194f035be7e754dbe3a97b3 ;;
        arm64-v8a) digest=64ed6858982a7f5eb85d88b811089063bd4f17561f4c8f44e0f1dc8e6f6430be ;;
        s390x) digest=5657912fbd7429d8a0202dccd8815a297fe49d009216a5359af238ebb6f0db4c ;;
        *) echo "Unsupported quick-install Xray architecture." >&2; return 1 ;;
    esac
    printf '%s  %s\n' "$digest" "$ZIP_FILE" | sha256sum --check --status
}

extract_xray() {
    if ! unzip -q "$ZIP_FILE" -d "$TMP_DIRECTORY"; then
        echo 'error: Xray decompression failed.'
        "rm" -rf "$TMP_DIRECTORY"
        echo "removed: $TMP_DIRECTORY"
        exit 1
    fi
    echo "Extracted Xray archive to $TMP_DIRECTORY"
}

place_xray() {
    install -d "$INSTALL_DIR"
    install -d "$ASSETS_DIR"
    install -m 755 "${TMP_DIRECTORY}/xray" "${INSTALL_DIR}/xray"
    install -m 644 "${TMP_DIRECTORY}/geoip.dat" "${ASSETS_DIR}/geoip.dat"
    install -m 644 "${TMP_DIRECTORY}/geosite.dat" "${ASSETS_DIR}/geosite.dat"

    # Backward-compatible links for tools that still look under /usr/local.
    if [[ "${REBECCA_XRAY_SKIP_GLOBAL_LINKS:-}" == 1 ]]; then return; fi
    install -d "/usr/local/bin" "/usr/local/share"
    ln -sf "${INSTALL_DIR}/xray" "/usr/local/bin/xray" || true
    ln -sfn "${ASSETS_DIR}" "/usr/local/share/xray" || true

    echo "Xray files installed"
}

check_if_running_as_root
identify_the_operating_system_and_architecture

TMP_DIRECTORY="$(mktemp -d)"
ZIP_FILE="${TMP_DIRECTORY}/Xray-linux-$ARCH.zip"

set -e
trap 'rm -rf -- "$TMP_DIRECTORY"' EXIT
download_xray
if [[ "${REBECCA_XRAY_VERIFY_ARCHIVE:-}" == 1 ]]; then verify_quick_install_archive; fi
extract_xray
place_xray

"rm" -rf "$TMP_DIRECTORY"
