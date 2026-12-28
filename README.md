# transgui-fyne

Go + Fyne rewrite of Transmission Remote GUI (see `../transgui`, Lazarus
version 5.18.0). Desktop (Windows/Linux/macOS) and Android from one
codebase.

Design and requirements: [SPEC.md](SPEC.md).

## Build

Requires Go 1.25+ and a C compiler (Fyne uses cgo).

Prefer `build.bat` (Windows) / `build.sh` (Unix) — they run the tests,
`go vet` and the build. On Windows they use `fyne package -os windows`,
which embeds the icon as a PE resource (file icon and pinned taskbar
entry, even while the app is closed) and the GUI subsystem (no empty
console window). A plain `go build` has neither: the icon only appears
while the app is running (runtime `app.SetIcon`), and a console window
stays open.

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
icon is `icon.png` (512×512, the old `transgui.png` upscaled); a copy
at `internal/ui/icon.png` is embedded for the runtime window/tray
icon. For a single architecture use `-os android/arm64` instead of
`-os android`.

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

## Default server from the environment

On first run (no saved profile in preferences) the default server
profile is seeded from the environment instead of a hardcoded address:

| Variable | Meaning | Fallback |
|---|---|---|
| `TRANSMISSION_URL` | Full URL, e.g. `http://user:pass@host:9091/transmission/rpc` (overrides the vars below) | — |
| `TRANSMISSION_HOST` | Default host | `localhost` |
| `TRANSMISSION_PORT` | Default port | `9091` |
| `TRANSMISSION_SCHEME` | `http` or `https` | `http` |
| `TRANSMISSION_USER` / `TRANSMISSION_PASSWORD` | Default credentials | — |
| `TRANSMISSION_RPC_PATH` | Default RPC path | `/transmission/rpc` |

Saved profiles always win; env only seeds the first-run default and
fills a missing port. Change the server afterwards in Settings →
Connection.

## Windows installer

The app is a single self-contained exe, so the installer is thin:
Inno Setup 6 script in `setup/windows/setup.iss` (per-user install
to `%LOCALAPPDATA%\Programs\transgui-fyne`, Start menu/desktop
shortcuts, optional `.torrent` and `magnet:` associations, Russian +
English wizard). Requires Inno Setup 6 (`winget install
JRSoftware.InnoSetup`):

```sh
build.bat installer              # tests + exe + installer
# or, if the exe is already built:
setup\windows\make_installer.bat
```

Output: `dist\transgui-fyne-<version>-setup_64bit.exe` (gitignored).
The version is read from `internal/ui/version.go` automatically.

## Current state (v0.2.1)

Desktop: virtualized torrent table (thousands of torrents, delta
sync, sortable/draggable columns, configurable row height), resizable
filter sidebar (status + location + search), details pane
(General/Peers/Files/Trackers; file wanted/priority edited in the
grid), server profiles (host:port, proxy, RPC path) and server→local
path mappings for opening files/folders, drag & drop of `.torrent`
files and magnets with a recent download-location history, single
instance (second launch raises the first), tray + completion
notifications. Android: card list with detail actions, sort in the
filters block, label-above-field settings. English/Russian UI.

## Releases

Version is `Version = "0.2.1"` in `internal/ui/version.go`, shown in
the About dialog. To release:

```sh
# bump Version in internal/ui/version.go, then:
./build.sh          # tests + desktop build (fyne package on Windows)
./build.sh --android  # also fyne package APK (needs fyne CLI + SDK/NDK, skipped gracefully if absent)
git tag v0.2.1
git push --tags
git push github --tags   # secondary GitHub mirror (see below)
```

On Windows use `build.bat` / `build.bat android` / `build.bat
installer` (produces `transgui-fyne.exe`, the APK and the Inno Setup
installer). The Android step is skipped gracefully when the `fyne`
CLI or `ANDROID_HOME`/`ANDROID_NDK_HOME` are not set. The `fyne
package` app-version is taken from `version.go` automatically.

## Remotes

`origin` is the primary Forgejo repo
(`https://git.rioky.net/Reki/transgui-fyne.git`); `github` is a
secondary mirror (`https://github.com/.../transgui-fyne.git`) for
publishing. Main work happens in Forgejo; push both after a release.
