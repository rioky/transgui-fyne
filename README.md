# transgui-fyne

Go + Fyne rewrite of Transmission Remote GUI (see `../transgui`, Lazarus
version 5.18.0). Desktop (Windows/Linux/macOS) and Android from one
codebase.

Design and requirements: [SPEC.md](SPEC.md).

## Build

Requires Go 1.25+ and a C compiler (Fyne uses cgo).

```sh
go run .
go build -o transgui-fyne .
```

On mobile the app shows a full-screen card list (`internal/ui/mobile.go`)
instead of the desktop table: tap a card for General/Peers/Files/Trackers
details with Start/Stop/Verify/Remove actions. Polling pauses while the
app is in the background and resumes on return to the foreground; the
first-run poll interval is 20s on mobile (5s on desktop, both changeable
in Connection settings). There is no tray on mobile.

## Android

Requires the `fyne` CLI, an Android SDK and an NDK:

```sh
go install fyne.io/tools/cmd/fyne@latest
```

Set `ANDROID_HOME` (or `ANDROID_SDK_ROOT`) to the SDK root and
`ANDROID_NDK_HOME` to one NDK installation. The NDK must provide the
per-API triple-clang wrappers (`armv7a-linux-androideabi*-clang`,
`aarch64-linux-android*-clang`, …) that `fyne package` looks for; an
NDK **r26** (e.g. `ndk;26.1.10909125`) or **r28** works. Install with:

```sh
sdkmanager "ndk;26.1.10909125" "platforms;android-34" "build-tools;34.0.0"
```

Then package (the app id cannot contain `-`, so the requested
`net.rioky.transgui-fyne` becomes `net.rioky.transgui.fyne`):

```sh
fyne package -os android -app-id net.rioky.transgui.fyne -icon icon.png
```

This produces an unsigned `transgui-fyne.apk` in the repo root. The
icon is the old `transgui.png` upscaled to 512×512. For a single
architecture use `-os android/arm64` instead of `-os android`.
