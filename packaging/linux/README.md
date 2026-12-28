# Linux packaging

Recipes build `transgui-fyne` from the GitHub tag tarball
(`v<version>`) — no prebuilt binary needed. All three install the
same three files:

- `usr/bin/transgui-fyne`
- `usr/share/applications/transgui-fyne.desktop`
- `usr/share/icons/hicolor/512x512/apps/transgui-fyne.png`

Build dependencies are Go >= 1.24 (the toolchain switch downloads
go1.25.5 from proxy.golang.org at build time), gcc and the
Fyne/GLFW X11/Wayland/GL libraries (see each recipe).
`CGO_ENABLED=1` is required.

## Docker builds (all three, one host)

```sh
./packaging/linux/build-docker.sh          # arch + deb + rpm
./packaging/linux/build-docker.sh deb 0.2.1
```

Uses `archlinux:latest`, `debian:trixie` and `fedora:41` images.
Each build starts from the `v<version>` tag tarball but overlays the
current recipes from this checkout, so recipe fixes made after the
tag was cut still apply. Output goes to `$OUT_DIR`
(default `~/temp/pkg-out`).

## RPM (Fedora / RHEL)

```sh
rpmbuild -bb packaging/linux/transgui-fyne.spec
# output: ~/rpmbuild/RPMS/<arch>/transgui-fyne-<version>-<release>.<arch>.rpm
```

## Debian / Ubuntu

```sh
# from a checkout of the v<version> tag (or the tag tarball):
cp -r packaging/linux/debian .
debian/rules clean
dpkg-buildpackage -b -us -uc
# output: ../transgui-fyne_<version>-1_amd64.deb
```

`debian/rules` must be executable (`chmod +x debian/rules`).

## Arch

```sh
cd packaging/linux/arch
makepkg -si
```

`sha256sums` in `PKGBUILD` is for the tag tarball; update it after
each release (e.g. `updpkgsums`).

## Bumping the version

`./packaging/linux/bump-version.sh 0.3.0` updates `Version` in the
`.spec`, `pkgver` in `PKGBUILD` and the first `debian/changelog`
entry (date is set to today). It does not touch
`internal/ui/version.go` — bump that first, tag, then bump the
packaging files. `pkgrel`/`-1` reset is manual if needed.
