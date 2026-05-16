#!/usr/bin/env sh
# Install latest context-switch from GitHub Releases (Linux/macOS tarballs).
# Dependencies: curl, jq, tar. Optional: sudo for INSTALL_PREFIX outside $HOME.
set -eu

REPO="${INSTALL_REPO:-domeepc/context-switch}"
PREFIX="${INSTALL_PREFIX:-$HOME/.local/bin}"
TMP="${TMPDIR:-/tmp}/context-switch-install.$$"

cleanup() {
	rm -rf "$TMP"
}
trap cleanup EXIT INT TERM

mkdir -p "$TMP" "$PREFIX"

uname_s=$(uname -s | tr '[:upper:]' '[:lower:]')
uname_m=$(uname -m)
case "$uname_m" in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*)
	echo "Unsupported CPU: $uname_m (need amd64 or arm64)" >&2
	exit 1
	;;
esac

case "$uname_s" in
linux) os=linux ;;
darwin) os=darwin ;;
*)
	echo "This script supports Linux and macOS only. For Windows, download the .zip from GitHub Releases." >&2
	exit 1
	;;
esac

json=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest")
tag=$(printf '%s' "$json" | jq -r .tag_name)
[ "$tag" != "null" ] && [ -n "$tag" ] || {
	echo "Could not resolve latest release for ${REPO}" >&2
	exit 1
}

asset="context-switch_${tag}_${os}_${arch}.tar.gz"
url="https://github.com/${REPO}/releases/download/${tag}/${asset}"

echo "Installing ${REPO}@${tag} for ${os}_${arch} -> ${PREFIX}" >&2
curl -fsSL "$url" | tar -xz -C "$TMP"

bin="$TMP/context-switch"
[ -f "$bin" ] || {
	echo "Expected binary at ${bin} after extracting ${asset}" >&2
	exit 1
}

cp "$bin" "${PREFIX}/context-switch"
chmod 0755 "${PREFIX}/context-switch"
echo "Installed: ${PREFIX}/context-switch" >&2
echo "Ensure ${PREFIX} is on your PATH." >&2
