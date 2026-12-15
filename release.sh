#!/bin/sh
# Cut a release: build the four static binaries, tag, publish a GitHub release.
# Usage: ./release.sh v0.2.0
set -eu

if [ $# -ne 1 ]; then
  echo "usage: $0 vX.Y.Z" >&2
  exit 2
fi
tag=$1
case "$tag" in
  v*) ;;
  *)
    echo "tag must start with v, e.g. v0.2.0" >&2
    exit 2
    ;;
esac

command -v gh >/dev/null || { echo "gh CLI required" >&2; exit 1; }
[ -z "$(git status --porcelain)" ] || { echo "working tree is dirty; commit first" >&2; exit 1; }
git remote get-url origin >/dev/null 2>&1 || { echo "no origin remote" >&2; exit 1; }

rm -rf dist
mkdir -p dist
for os in linux darwin; do
  for arch in amd64 arm64; do
    GOOS=$os GOARCH=$arch go build -trimpath -ldflags="-s -w -X main.version=$tag" -o "dist/dmap-$os-$arch" .
  done
done

git tag -a "$tag" -m "$tag"
git push origin "$tag"
gh release create "$tag" dist/dmap-* --title "$tag" --generate-notes
