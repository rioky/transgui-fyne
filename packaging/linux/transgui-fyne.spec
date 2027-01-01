# RPM spec for transgui-fyne. Build from the GitHub tag tarball:
#   rpmbuild -bb packaging/linux/transgui-fyne.spec
# Requires Go >= 1.25.5 and the Fyne/GLFW C dependencies below.
# Bump Version (and Release) on each release; see packaging/linux/README.md.
# The binary is built with -s -w, so there is no debug info to split.
%global debug_package %{nil}
Name:           transgui-fyne
Version:        0.2.8
Release:        1%{?dist}
Summary:        Go + Fyne rewrite of Transmission Remote GUI

License:         GPL-2.0-or-later
URL:            https://github.com/rioky/transgui-fyne
Source0:        https://github.com/rioky/transgui-fyne/archive/refs/tags/v%{version}.tar.gz

BuildRequires:  gcc
BuildRequires:  pkgconfig
# Go >= 1.24 suffices: go.mod says `go 1.25.5`, so the toolchain
# switch downloads 1.25.5 from proxy.golang.org at build time.
BuildRequires:  go >= 1.24
BuildRequires:  mesa-libGL-devel
BuildRequires:  libX11-devel
BuildRequires:  libXcursor-devel
BuildRequires:  libXrandr-devel
BuildRequires:  libXinerama-devel
BuildRequires:  libXi-devel
BuildRequires:  libxkbcommon-devel
BuildRequires:  dbus-devel
BuildRequires:  wayland-devel
BuildRequires:  libXxf86vm-devel
Requires:       libGL
Requires:       libX11
Requires:       libXcursor
Requires:       libXrandr
Requires:       libXinerama
Requires:       libXi
Requires:       libxkbcommon
Requires:       dbus-libs
Requires:       wayland
Requires:       libXxf86vm

%description
Go + Fyne rewrite of Transmission Remote GUI: a desktop (and Android)
client for the Transmission JSON-RPC daemon. Single binary, delta sync,
thousands of torrents, server profiles and path mappings.

%prep
%autosetup -n %{name}-%{version}

%build
# CGO is required (Fyne/GLFW). Build from the module root.
export CGO_ENABLED=1
export GOTOOLCHAIN=auto
# Fedora's rpm macros set GOSUMDB=off, which makes the toolchain
# switch fail to verify the downloaded go1.25.5 toolchain.
export GOSUMDB=sum.golang.org
go build -trimpath -ldflags "-s -w" -o transgui-fyne .

%install
install -Dm755 transgui-fyne %{buildroot}%{_bindir}/transgui-fyne
install -Dm644 packaging/linux/transgui-fyne.desktop \
    %{buildroot}%{_datadir}/applications/transgui-fyne.desktop
install -Dm644 icon.png \
    %{buildroot}%{_datadir}/icons/hicolor/512x512/apps/transgui-fyne.png

%files
%{_bindir}/transgui-fyne
%{_datadir}/applications/transgui-fyne.desktop
%{_datadir}/icons/hicolor/512x512/apps/transgui-fyne.png
%doc README.md

%changelog
* Fri Jan 02 2027 Reki <reki@nekolayer.net> - 0.2.8-1
- Manual GC (GOGC=-1, runtime.GC() per poll) with arena trim
  every 12 polls; locations tree with common-prefix hiding;
  Shift+arrow range selection; details header line removed.

* Wed Dec 30 2026 Reki <reki@nekolayer.net> - 0.2.7-1
- Right-clicking a member of a multi-selection keeps the group;
  new Hotkeys settings tab with bindable keys (defaults from the
  original app); main-grid sort persists between runs.
- Wait queues are separate filters (check/download/seeding) with
  queue icons, not one Waiting bucket; reconnect backoff ramps
  like the original app and retries dropped connections.
- Status bar shows "Transmission" before lt versions too; About
  tab links to the original and this GitHub repo; torrent
  comment is an ordinary General-tab grid pair.

* Wed Dec 30 2026 Reki <reki@nekolayer.net> - 0.2.6-1
- Desktop Settings is a full-width four-column grid with inline
  headings; bandwidth groups are edited in the Server settings tab.
- Status bar shows status first and the server name once.
- Folder open checks the mapped path exists; completion
  notifications and autostart toggles; scroll no longer jumps on
  click; right-click activates the torrent under the cursor;
  window position and maximized state are restored.

* Tue Dec 29 2026 Reki <reki@nekolayer.net> - 0.2.5-1
- Grid selection is stored by torrent id, so it follows the
  torrent when a poll re-sorts the view (e.g. by progress).
- Desktop Settings tab is width-capped, with value+mode
  pairs side by side.

* Tue Dec 29 2026 Reki <reki@nekolayer.net> - 0.2.4-1
- Details pane height is now draggable (VSplit, persisted); the
  per-torrent editor moved to its own Settings tab; the pane is
  hidden when no torrent is selected.

* Tue Dec 29 2026 Reki <reki@nekolayer.net> - 0.2.3-1
- Android: taps on an already focused text field move the cursor
  instead of scrolling, and APKs now carry a real version number
  and build number so updates keep the server settings.

* Tue Dec 29 2026 Reki <reki@nekolayer.net> - 0.2.2-1
- Fix main-table input lag: fewer full cell sweeps per click and
  arrow, detail fetches applied as they land, and clicks with
  pointer wobble still selecting a row.

* Mon Dec 28 2026 Reki <reki@nekolayer.net> - 0.2.1-1
- Fix desktop entry text selection by the mouse in scrollable
  dialogs, and the startup "current Fyne app when none is started"
  log line.

* Sun Dec 27 2026 Reki <reki@nekolayer.net> - 0.2.0-1
- Initial RPM packaging.
