#!/bin/sh
# Build transgui-fyne packages in Docker, without a native toolchain
# or passwordless sudo on the host. The images used are:
#   archlinux:latest, debian:trixie, fedora:41
# (debian:bookworm's Go 1.19 is too old even with a toolchain switch;
# the recipes need Go >= 1.24, which downloads go1.25.5 at build time.)
#
# Usage:
#   ./packaging/linux/build-docker.sh [arch|deb|rpm|all] [version]
#
# Version defaults to pkgver in arch/PKGBUILD. Each build starts from
# the v<version> tag tarball (like a downstream would), but overlays
# the current recipes from this checkout, so recipe fixes made after
# the tag was cut still apply.
#
# Output goes to $OUT_DIR (default ~/temp/pkg-out). $WORK_DIR
# (default ~/temp) holds the extracted tarballs.
set -eu

TARGET=${1:-all}
REPO_ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
OUT_DIR=${OUT_DIR:-"$HOME/temp/pkg-out"}
WORK_DIR=${WORK_DIR:-"$HOME/temp"}

if [ -n "${2:-}" ]; then
  VERSION=$2
else
  VERSION=$(sed -n 's/^pkgver=//p' "$REPO_ROOT/packaging/linux/arch/PKGBUILD" | head -n 1)
fi
[ -n "$VERSION" ] || { echo "cannot determine version; pass it as 2nd argument" >&2; exit 1; }
mkdir -p "$OUT_DIR" "$WORK_DIR"
echo "Building transgui-fyne $VERSION ($TARGET) -> $OUT_DIR"

build_arch() {
  # PKGBUILD downloads the tag tarball itself (sha256sums), so only
  # the recipe directory is mounted.
  docker run --rm \
    -v "$REPO_ROOT/packaging/linux/arch:/recipes:ro" \
    -v "$OUT_DIR:/out" \
    archlinux sh -c '
      set -eu
      pacman -Sy --noconfirm base-devel go gcc pkgconf mesa wayland \
        libx11 libxcursor libxrandr libxinerama libxi libxkbcommon \
        libxxf86vm dbus hicolor-icon-theme
      useradd -m builder
      mkdir -p /home/builder/arch /out
      cp -r /recipes/. /home/builder/arch/
      chown -R builder:builder /home/builder/arch /out
      su builder -c "cd ~/arch && makepkg --noconfirm --syncdeps"
      cp /home/builder/arch/*.pkg.tar.zst /out/
      ls -l /out/
    '
}

build_deb() {
  local src="$WORK_DIR/deb-src-$VERSION"
  rm -rf "$src"
  mkdir -p "$src"
  curl -sL "https://github.com/rioky/transgui-fyne/archive/refs/tags/v$VERSION.tar.gz" \
    -o "$WORK_DIR/deb-src-$VERSION.tar.gz"
  tar -xzf "$WORK_DIR/deb-src-$VERSION.tar.gz" -C "$src" --strip-components=1
  cp -r "$REPO_ROOT/packaging/linux/debian" "$src/debian"
  chmod +x "$src/debian/rules"
  docker run --rm \
    -v "$src:/src" \
    -v "$OUT_DIR:/out" \
    debian:trixie sh -c '
      set -eu
      apt-get update -qq
      apt-get install -y --no-install-recommends \
        build-essential ca-certificates debhelper golang gcc pkg-config \
        libgl1-mesa-dev libx11-dev libxcursor-dev libxrandr-dev \
        libxinerama-dev libxi-dev libxkbcommon-dev libdbus-1-dev \
        libwayland-dev libxxf86vm-dev
      cd /src
      dpkg-buildpackage -b -us -uc
      cp -v /transgui-fyne_*.deb /transgui-fyne_*.buildinfo /transgui-fyne_*.changes /out/ 2>/dev/null || true
      ls -l /out/
    '
}

build_rpm() {
  local src="$WORK_DIR/rpm-src-$VERSION"
  rm -rf "$src"
  mkdir -p "$src"
  curl -sL "https://github.com/rioky/transgui-fyne/archive/refs/tags/v$VERSION.tar.gz" \
    -o "$WORK_DIR/rpm-src-$VERSION.tar.gz"
  tar -xzf "$WORK_DIR/rpm-src-$VERSION.tar.gz" -C "$src" --strip-components=1
  cp -v "$REPO_ROOT/packaging/linux/transgui-fyne.spec" \
    "$src/packaging/linux/transgui-fyne.spec"
  docker run --rm \
    -v "$src:/src" \
    -v "$OUT_DIR:/out" \
    fedora:41 sh -c '
      set -eu
      dnf install -y --setopt=install_weak_deps=False \
        ca-certificates gcc pkgconf rpm-build golang \
        mesa-libGL-devel libX11-devel libXcursor-devel libXrandr-devel \
        libXinerama-devel libXi-devel libxkbcommon-devel dbus-devel \
        wayland-devel libXxf86vm-devel
      cd /src
      export HOME=/tmp
      mkdir -p /rpmbuild/SOURCES
      curl -sL https://github.com/rioky/transgui-fyne/archive/refs/tags/v'"$VERSION"'.tar.gz \
        -o /rpmbuild/SOURCES/v'"$VERSION"'.tar.gz
      rpmbuild -bb --define "_topdir /rpmbuild" packaging/linux/transgui-fyne.spec
      cp -v /rpmbuild/RPMS/x86_64/*.rpm /out/
      ls -l /out/
    '
}

case $TARGET in
  arch) build_arch ;;
  deb)  build_deb ;;
  rpm)  build_rpm ;;
  all)  build_arch; build_deb; build_rpm ;;
  *) echo "usage: $0 [arch|deb|rpm|all] [version]" >&2; exit 2 ;;
esac
echo "Done: $(ls -1 "$OUT_DIR")"
