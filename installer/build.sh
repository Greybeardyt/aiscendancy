#!/usr/bin/env bash
# Rebuild AIscendancy-Setup.exe from this repository.
# Never packs original Ascendancy archives (the .COB files, music, video).
# HD portraits, the intro voice-over, and the remake itself are included.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
inst="$root/installer"
payload="$inst/payload"

if ! command -v makensis >/dev/null 2>&1; then
	echo "makensis not found. Install NSIS (Debian/Ubuntu: sudo apt install nsis nsis-common)." >&2
	exit 1
fi
if ! command -v go >/dev/null 2>&1; then
	echo "go not found. Install Go 1.24 or later." >&2
	exit 1
fi

rm -rf "$payload"
mkdir -p "$payload/voiceover" "$payload/hd"

echo "Building aiscendancy.exe (windows/amd64)..."
( cd "$root" && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o "$payload/aiscendancy.exe" ./cmd/aiscendancy )

echo "Building extract-cobs.exe..."
( cd "$inst/extract-cobs" && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o "$inst/extract-cobs.exe" . )

cp -a "$root/LICENSE" "$payload/LICENSE.txt"
cp -a "$inst/README-player.txt" "$payload/README.txt"
cp -a "$root/README.md" "$payload/README-upstream.md"
cp -a "$root/voiceover/intro_vo.ogg" "$payload/voiceover/intro_vo.ogg"
cp -a "$root/hd/portraits" "$payload/hd/portraits"

# Safety: the original game must never go into the installer.
if find "$payload" "$inst" -iname 'ascend*.cob' -o -iname 'ascend*.COB' | grep -q .; then
	echo "refusing to build: original .COB files found under installer/" >&2
	exit 1
fi
if find "$payload" -iname '*.wav' | grep -q .; then
	echo "refusing to build: raw wav takes must stay out of the installer" >&2
	exit 1
fi

echo "Compiling AIscendancy-Setup.exe..."
# Run from installer/ so the .nsi paths (payload\, extract-cobs.exe) resolve.
(
	cd "$inst"
	makensis -V2 setup.nsi
)

sha256sum "$inst/AIscendancy-Setup.exe"
echo "Built $inst/AIscendancy-Setup.exe"
echo "This file is gitignored; attach it to a GitHub Release rather than committing it."
