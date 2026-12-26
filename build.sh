#!/bin/sh
# Build transgui-fyne: desktop binary, and Android APK if the fyne
# CLI + Android SDK/NDK are available (skipped gracefully otherwise).
#
# Usage:
#   ./build.sh            # desktop only (tests + build)
#   ./build.sh --android  # also build the APK (requires fyne CLI, SDK, NDK)
#   ./build.sh --all      # same as --android
#
# Version: internal/ui/version.go (Version = "0.1.0"). Bump it and tag
# the repo v0.1.0 before releasing. See README "Releases".
set -eu

cd "$(dirname "$0")"

echo "==> go test ./..."
go test ./...

echo "==> go vet ./..."
go vet ./...

echo "==> go build -o transgui-fyne ."
go build -o transgui-fyne .

if [ "${1:-}" = "--android" ] || [ "${1:-}" = "--all" ]; then
	if ! command -v fyne >/dev/null 2>&1; then
		echo "fyne CLI not found (go install fyne.io/tools/cmd/fyne@latest) -- skipping APK"
		exit 0
	fi
	if [ -z "${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}" ] || [ -z "${ANDROID_NDK_HOME:-}" ]; then
		echo "ANDROID_HOME/ANDROID_NDK_HOME not set -- skipping APK"
		exit 0
	fi
	echo "==> fyne package -os android -app-id net.rioky.transgui.fyne -icon icon.png"
	# fyne package produces transgui-fyne.apk in the repo root.
	# Use -os android/arm64 for a single-architecture APK.
	fyne package -os android -app-id net.rioky.transgui.fyne -icon icon.png
fi

echo "Done. Desktop binary: transgui-fyne (or transgui-fyne.exe on Windows)."
