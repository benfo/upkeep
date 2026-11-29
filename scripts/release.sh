#!/usr/bin/env bash
# Builds up for every platform into a folder, one archive each plus checksums. Archive names carry no
# version, so releases/latest/download/<name> always points at the newest.
# Usage: scripts/release.sh <version> [folder]
set -euo pipefail

version="${1:?version, such as v0.3.0}"
out="${2:-release}"
mkdir -p "$out"
out="$(cd "$out" && pwd)"

for target in windows/amd64 windows/arm64 linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  os="${target%/*}" arch="${target#*/}"
  name="upkeep_${os}_${arch}"
  stage="$(mktemp -d)"
  binary="up"
  [ "$os" = windows ] && binary="up.exe"

  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath \
    -ldflags "-s -w -X upkeep/internal/cli.version=${version#v}" -o "$stage/$binary" ./cmd/up
  cp README.md "$stage/"

  if [ "$os" = windows ]; then
    (cd "$stage" && zip -q "$out/$name.zip" ./*)
  else
    tar -czf "$out/$name.tar.gz" -C "$stage" "$binary" README.md
  fi
  rm -rf "$stage"
done

(cd "$out" && sha256sum upkeep_* > checksums.txt)
