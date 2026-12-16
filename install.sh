#!/bin/sh
# Installs upkeep on macOS or Linux, or updates it to the latest release.
#
#   curl -fsSL https://raw.githubusercontent.com/benfo/upkeep/main/install.sh | sh
#
# Set these to change what it does:
#   UPKEEP_VERSION      a release to install, such as v0.5.0, instead of the latest
#   UPKEEP_INSTALL_DIR  the folder to install into, instead of /usr/local/bin, or ~/.local/bin when that can't be written
set -eu

fail() {
  echo "install.sh: $*" >&2
  exit 1
}

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) fail "upkeep has no build for $(uname -s) here. On Windows, use install.ps1." ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) fail "upkeep has no build for $(uname -m) machines." ;;
esac

if [ -n "${UPKEEP_VERSION:-}" ]; then
  release="download/v${UPKEEP_VERSION#v}"
else
  release="latest/download"
fi
base="https://github.com/benfo/upkeep/releases/$release"
archive="upkeep_${os}_${arch}.tar.gz"

dir="${UPKEEP_INSTALL_DIR:-}"
if [ -z "$dir" ]; then
  dir=/usr/local/bin
  [ -d "$dir" ] && [ -w "$dir" ] || dir="$HOME/.local/bin"
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

echo "Downloading $archive"
curl -fsSL "$base/$archive" -o "$work/$archive" || fail "couldn't download $base/$archive"
curl -fsSL "$base/checksums.txt" -o "$work/checksums.txt" || fail "couldn't download $base/checksums.txt"

want="$(awk -v name="$archive" '{ file = $2; sub(/^\*/, "", file) } file == name { print $1 }' "$work/checksums.txt")"
[ -n "$want" ] || fail "checksums.txt of the release doesn't list $archive."
if command -v sha256sum >/dev/null 2>&1; then
  got="$(sha256sum "$work/$archive" | awk '{ print $1 }')"
elif command -v shasum >/dev/null 2>&1; then
  got="$(shasum -a 256 "$work/$archive" | awk '{ print $1 }')"
else
  fail "need sha256sum or shasum to check the download."
fi
[ "$got" = "$want" ] || fail "$archive doesn't match its checksum, so it wasn't installed. Expected $want, got $got."

tar -xzf "$work/$archive" -C "$work" up
chmod +x "$work/up"
mkdir -p "$dir"
# Moving within the folder replaces the file in one step, so a running upkeep keeps its old copy until it exits.
cp "$work/up" "$dir/.up.new"
mv -f "$dir/.up.new" "$dir/up"

echo "Installed $("$dir/up" --version) to $dir/up"
case ":$PATH:" in
  *":$dir:"*) ;;
  *) echo "$dir isn't on your PATH. Add it, for example with: export PATH=\"$dir:\$PATH\"" ;;
esac
