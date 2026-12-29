#!/bin/sh
# Build transgui-fyne: desktop binary, and Android APK if the fyne
# CLI + Android SDK/NDK are available (skipped gracefully otherwise).
#
# Usage:
#   ./build.sh            # desktop only (tests + build)
#   ./build.sh --android  # also build the APK (requires fyne CLI, SDK, NDK)
#   ./build.sh --all      # same as --android
#
# Version: internal/ui/version.go (Version = "0.2.4"). Bump it and tag
# the repo v0.2.4 before releasing. See README "Releases".
set -eu

cd "$(dirname "$0")"

# Compile test binaries once to fixed bin/ paths and run them directly,
# so PortMaster (and other firewalls) remember one allow rule per package
# instead of prompting for a new random go-build<random> temp path every run.
mkdir -p bin

echo "==> go test -c -o bin/i18n.test ./internal/i18n"
go test -c -o bin/i18n.test ./internal/i18n
echo "==> go test -c -o bin/model.test ./internal/model"
go test -c -o bin/model.test ./internal/model
echo "==> go test -c -o bin/rpc.test ./internal/rpc"
go test -c -o bin/rpc.test ./internal/rpc
echo "==> go test -c -o bin/ui.test ./internal/ui"
go test -c -o bin/ui.test ./internal/ui

echo "==> ./bin/i18n.test"
./bin/i18n.test
echo "==> ./bin/model.test"
./bin/model.test
echo "==> ./bin/rpc.test"
./bin/rpc.test
echo "==> ./bin/ui.test"
./bin/ui.test

echo "==> go vet ./..."
go vet ./...

# Desktop build. On Windows prefer `fyne package -os windows`: it
# embeds the icon as RT_ICON/RT_GROUP_ICON (file icon + pinned
# taskbar, even while the app is closed) and uses -H windowsgui
# (no separate empty console window). Plain `go build` has no icon
# resource, so the app.SetIcon at runtime only helps while running.
VERSION=$(sed -n 's/.*const Version = "\(.*\)".*/\1/p' internal/ui/version.go)
# Numeric build number (major*10000+minor*100+patch) so fyne package
# sets a real, increasing versionCode/versionName: without it every
# APK is 0.0.1 build 1, and Android may treat an "update" as a
# reinstall (data wiped) instead of an upgrade.
APP_BUILD=""
case "$VERSION" in
  *.*.*)
    APP_BUILD=$(printf '%s' "$VERSION" | awk -F. '{print $1*10000+$2*100+$3}')
    ;;
esac
APP_ARGS=""
if [ -n "$VERSION" ]; then
  APP_ARGS="-app-version $VERSION"
fi
if [ -n "$APP_BUILD" ]; then
  APP_ARGS="$APP_ARGS -app-build $APP_BUILD"
fi
BUILT=""
if [ "$(go env GOOS)" = "windows" ] && command -v fyne >/dev/null 2>&1; then
  if [ -n "$VERSION" ]; then
    echo "==> fyne package -os windows -icon icon.png $APP_ARGS -app-id net.rioky.transgui.fyne"
    # shellcheck disable=SC2086
    fyne package -os windows -icon icon.png $APP_ARGS -app-id net.rioky.transgui.fyne
    BUILT=yes
  fi
fi
# Fall back to plain go build when fyne is absent or the version was
# unreadable. (fyne package exits non-zero on failure via set -e.)
if [ -z "$BUILT" ]; then
  LDFLAGS=""
  if [ "$(go env GOOS)" = "windows" ]; then
    LDFLAGS="-H windowsgui"
  fi
  echo "==> go build -ldflags \"$LDFLAGS\" -o transgui-fyne ."
  go build -ldflags "$LDFLAGS" -o transgui-fyne .
fi

if [ "${1:-}" = "--android" ] || [ "${1:-}" = "--all" ]; then
	if ! command -v fyne >/dev/null 2>&1; then
		echo "fyne CLI not found (go install fyne.io/tools/cmd/fyne@latest) -- skipping APK"
		exit 0
	fi
	if [ -z "${ANDROID_HOME:-}" ] && [ -z "${ANDROID_SDK_ROOT:-}" ]; then
		for candidate in "$HOME/Android/Sdk" "$HOME/Library/Android/sdk"; do
			if [ -d "$candidate" ]; then
				ANDROID_HOME="$candidate"
				echo "Detected Android SDK at $ANDROID_HOME (auto-detected)"
				break
			fi
		done
	fi
	if [ -z "${ANDROID_HOME:-}" ] && [ -n "${ANDROID_SDK_ROOT:-}" ]; then
		ANDROID_HOME="$ANDROID_SDK_ROOT"
	fi
	if [ -z "${ANDROID_HOME:-}" ]; then
		echo "ANDROID_HOME not set -- skipping APK (set ANDROID_HOME to the Android SDK directory)"
		exit 0
	fi
	if [ -z "${ANDROID_NDK_HOME:-}" ] && [ -d "$ANDROID_HOME/ndk" ]; then
		# Pick the highest NDK version directory.
		for candidate in "$ANDROID_HOME"/ndk/*; do
			[ -d "$candidate" ] || continue
			name=$(basename "$candidate")
			if [ -z "${NDK_BEST:-}" ] || [ "$name" \> "${NDK_BEST}" ]; then
				NDK_BEST="$name"
			fi
		done
		if [ -n "${NDK_BEST:-}" ]; then
			ANDROID_NDK_HOME="$ANDROID_HOME/ndk/$NDK_BEST"
		fi
	fi
	if [ -z "${ANDROID_NDK_HOME:-}" ]; then
		echo "ANDROID_NDK_HOME not set -- skipping APK (set ANDROID_NDK_HOME to an NDK directory under \$ANDROID_HOME/ndk)"
		exit 0
	fi
	export ANDROID_HOME ANDROID_NDK_HOME
	echo "Android SDK: $ANDROID_HOME NDK: $ANDROID_NDK_HOME"
	echo "==> fyne package -os android -app-id net.rioky.transgui.fyne -icon icon.png $APP_ARGS"
	# fyne package produces transgui-fyne.apk in the repo root.
	# Use -os android/arm64 for a single-architecture APK.
	# shellcheck disable=SC2086
	fyne package -os android -app-id net.rioky.transgui.fyne -icon icon.png $APP_ARGS
fi

echo "Done. Desktop binary: transgui-fyne (or transgui-fyne.exe on Windows)."
