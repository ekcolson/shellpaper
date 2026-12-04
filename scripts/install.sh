#!/bin/sh
# Installs shellpaper and turns it on for every new terminal.
#
#   curl -fsSL https://github.com/ekcolson/shellpaper/releases/latest/download/install.sh | sh
#   curl -fsSL .../install.sh | sh -s -- -scene tomb -opacity 0.3
#
# It downloads the latest release for this system, checks its sha256, puts
# the binary in ~/.local/bin (or $SHELLPAPER_BIN) and runs
# "shellpaper enable" with the flags given here.
#
# Turn it off:  shellpaper disable      (stays installed; enable brings it back)
# Remove it:    shellpaper uninstall
set -eu

base=${SHELLPAPER_BASE_URL:-https://github.com/ekcolson/shellpaper/releases}
bindir=${SHELLPAPER_BIN:-$HOME/.local/bin}

say() { printf '%s\n' "$*"; }
fail() { printf 'shellpaper: %s\n' "$*" >&2; exit 1; }

case $(uname -s) in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) fail "unsupported system: $(uname -s) (Linux and macOS here; Windows has install.ps1)" ;;
esac
case $(uname -m) in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) fail "unsupported architecture: $(uname -m)" ;;
esac
command -v curl >/dev/null 2>&1 || fail "curl is needed"
command -v tar >/dev/null 2>&1 || fail "tar is needed"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

file=shellpaper_${os}_${arch}.tar.gz
say "Downloading $file"
curl -fsSL -o "$tmp/$file" "$base/latest/download/$file" || fail "could not download $base/latest/download/$file"
curl -fsSL -o "$tmp/checksums.txt" "$base/latest/download/checksums.txt" || fail "could not download checksums.txt"

want=$(awk -v f="$file" '$2 == f { print $1 }' "$tmp/checksums.txt")
[ -n "$want" ] || fail "no checksum for $file; nothing installed"
if command -v sha256sum >/dev/null 2>&1; then
	got=$(sha256sum "$tmp/$file" | awk '{ print $1 }')
else
	got=$(shasum -a 256 "$tmp/$file" | awk '{ print $1 }')
fi
[ "$got" = "$want" ] || fail "checksum mismatch for $file; nothing installed"

mkdir -p "$tmp/x"
tar -xzf "$tmp/$file" -C "$tmp/x"
src=$(find "$tmp/x" -type f -name shellpaper | head -n 1)
[ -n "$src" ] || fail "no shellpaper binary in $file"

mkdir -p "$bindir"
cp "$src" "$bindir/shellpaper.new"
chmod 755 "$bindir/shellpaper.new"
mv -f "$bindir/shellpaper.new" "$bindir/shellpaper"
say "Installed $bindir/shellpaper $("$bindir/shellpaper" version)"

case ":$PATH:" in
*":$bindir:"*) ;;
*)
	say "Note: $bindir is not on your PATH. Terminals shellpaper runs in will" >&2
	say "find it, but to run it anywhere else, add this line to your shell's" >&2
	say "start-up file:" >&2
	say "  export PATH=\"$bindir:\$PATH\"" >&2
	;;
esac

"$bindir/shellpaper" enable "$@"
