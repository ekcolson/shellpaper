#!/bin/sh
# Builds shellpaper release archives.
#
#   scripts/dist.sh VERSION OUTDIR
#
# For each target it writes shellpaper_VERSION_OS_ARCH.tar.gz (.zip for
# Windows) holding the binary, LICENSE, NOTICE and LICENSE.vt, plus a copy
# without the version (shellpaper_OS_ARCH.tar.gz) for the installers'
# releases/latest/download links, and checksums.txt (sha256) over all of them.
# SHELLPAPER_TARGETS="os/arch ..." limits the targets (the tests build one).
set -eu

[ $# -eq 2 ] || { echo "usage: $0 VERSION OUTDIR" >&2; exit 2; }
version=$1
targets=${SHELLPAPER_TARGETS:-"linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64"}
root=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$2"
out=$(cd "$2" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

for t in $targets; do
	os=${t%/*}
	arch=${t#*/}
	name=shellpaper_${version}_${os}_${arch}
	dir=$work/$name
	mkdir -p "$dir"
	exe=shellpaper
	[ "$os" = windows ] && exe=shellpaper.exe
	(cd "$root" && CGO_ENABLED=0 GOOS=$os GOARCH=$arch \
		go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$dir/$exe" ./cmd/shellpaper)
	cp "$root/LICENSE" "$root/NOTICE" "$dir/"
	cp "$root/internal/vt/LICENSE" "$dir/LICENSE.vt"
	if [ "$os" = windows ]; then
		(cd "$work" && zip -qr "$out/$name.zip" "$name")
		cp "$out/$name.zip" "$out/shellpaper_${os}_${arch}.zip"
	else
		tar -C "$work" -czf "$out/$name.tar.gz" "$name"
		cp "$out/$name.tar.gz" "$out/shellpaper_${os}_${arch}.tar.gz"
	fi
	echo "built $name"
done

cd "$out"
: >checksums.txt
for f in *.tar.gz *.zip; do
	[ -e "$f" ] || continue
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$f" >>checksums.txt
	else
		shasum -a 256 "$f" >>checksums.txt
	fi
done
