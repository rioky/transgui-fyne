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

`build.bat` / `build.sh` compile test binaries once to fixed `bin/*.test.exe`
(Unix: `bin/*.test`) paths and run them directly, rather than `go test ./...`,
so PortMaster / firewall prompts happen once per package instead of every
run (`go test` otherwise writes each binary to a random `go-build<random>`
temp path).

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

## Localization (M6)

English and Russian (`internal/i18n`, a simple `map[lang]map[key]string`
table with a `T(key)` helper falling back to English). Toolbar buttons,
filter/status names, dialog titles, details tabs (General/Peers/Files/
Trackers), sort/filter/location/search labels, column and peer/file/
tracker headers, and the Connected/Disconnected status messages are
translated. Language is selectable in Connection settings
(`ui.language` preference, default `en`); the change is applied to new
dialogs immediately and takes full effect on next start (already-built
toolbar labels are not rebuilt). Some detail/status strings (e.g.
"Loading details…", "Add failed…") remain English.

## Tray and notifications (M6, desktop only)

The desktop app installs a system-tray icon (embedded `icon.png`, via
`driver/desktop.App.SetSystemTrayMenu/Icon/Window`) with Show window,
Refresh now and Quit. Closing the window hides it to the tray instead
of quitting; left-tapping the tray icon or the menu restores it.
On download completion (a poll sees a torrent go from downloading to
seeding/seeding-wait, or reach 100%) a desktop notification
("Download complete") is sent via `App.SendNotification`. The first
poll does not notify (newly-seen torrents are ignored). Mobile has
no tray and no completion notifications.

## Releases

Version is `Version = "0.1.0"` in `internal/ui/version.go`, shown in
the About dialog. To release:

```sh
# bump Version in internal/ui/version.go, then:
./build.sh          # tests + go build -o transgui-fyne .
./build.sh --android  # also fyne package APK (needs fyne CLI + SDK/NDK, skipped gracefully if absent)
git tag v0.1.0
git push --tags
```

On Windows use `build.bat` / `build.bat android` (produces
`transgui-fyne.exe`). The Android step is skipped gracefully when the
`fyne` CLI or `ANDROID_HOME`/`ANDROID_NDK_HOME` are not set.
