#!/bin/sh
# Install dmap: fetch the latest prebuilt binary for this OS and architecture.
set -eu

repo=larswolterssoftware/dmap

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in
  darwin | linux) ;;
  *)
    echo "dmap: unsupported OS: $os" >&2
    exit 1
    ;;
esac

arch=$(uname -m)
case "$arch" in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *)
    echo "dmap: unsupported architecture: $arch" >&2
    exit 1
    ;;
esac

dir=${DMAP_INSTALL_DIR:-$HOME/.local/bin}
url="https://github.com/$repo/releases/latest/download/dmap-$os-$arch"

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

echo "Downloading $url"
curl -fsSL "$url" -o "$tmp"
mkdir -p "$dir"
install -m 755 "$tmp" "$dir/dmap"
echo "Installed $dir/dmap"

case ":$PATH:" in
  *":$dir:"*) ;;
  *) echo "Note: add $dir to your PATH:  export PATH=\"$dir:\$PATH\"" ;;
esac
