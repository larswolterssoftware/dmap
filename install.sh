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

# Pick a directory that is already on PATH: /usr/local/bin when running as
# root (the usual case on a server), otherwise ~/.local/bin if it is on PATH,
# else a writable /usr/local/bin, else ~/.local/bin.
on_path() {
  case ":$PATH:" in
    *":$1:"*) return 0 ;;
    *) return 1 ;;
  esac
}

if [ -n "${DMAP_INSTALL_DIR:-}" ]; then
  dir=$DMAP_INSTALL_DIR
elif [ "$(id -u)" = 0 ]; then
  dir=/usr/local/bin
elif on_path "$HOME/.local/bin"; then
  dir=$HOME/.local/bin
elif [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then
  dir=/usr/local/bin
else
  dir=$HOME/.local/bin
fi

url="https://github.com/$repo/releases/latest/download/dmap-$os-$arch"

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

echo "Downloading $url"
curl -fsSL "$url" -o "$tmp"
mkdir -p "$dir"
install -m 755 "$tmp" "$dir/dmap"
echo "Installed $dir/dmap"

if ! on_path "$dir"; then
  echo "Note: $dir is not on your PATH. Add it with:"
  echo "  export PATH=\"$dir:\$PATH\""
fi
