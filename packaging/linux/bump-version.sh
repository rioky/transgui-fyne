#!/bin/sh
# Bump the packaging version to $1 (e.g. ./packaging/linux/bump-version.sh 0.3.0).
# Updates transgui-fyne.spec, arch/PKGBUILD and the first
# debian/changelog entry. internal/ui/version.go is NOT touched:
# bump it first, tag v$1, then run this. Recompute PKGBUILD
# sha256sums afterwards (updpkgsums).
set -eu
cd "$(dirname "$0")"

VERSION="${1:-}"
case "$VERSION" in
  ''|*[!0-9.]*)
    echo "usage: $0 <x.y.z>" >&2
    exit 1
    ;;
esac

# RPM spec: Version: line only.
sed -i -E "s/^Version:.*/Version:        $VERSION/" transgui-fyne.spec

# Arch PKGBUILD: pkgver= line only.
sed -i -E "s/^pkgver=.*/pkgver=$VERSION/" arch/PKGBUILD

# Debian changelog: first entry header + date (today, RFC 2822).
DATE=$(LC_ALL=C date -R)
python3 - "$VERSION" "$DATE" <<'PY'
import sys, re
version, date = sys.argv[1], sys.argv[2]
path = "debian/changelog"
text = open(path).read()
text = re.sub(r"^(transgui-fyne) \(\d+\.\d+\.\d+-\d+\)", rf"\g<1> ({version}-1)", text, count=1)
text = re.sub(r"^ -- .+$", f" -- Reki <reki@nekolayer.net>  {date}", text, count=1, flags=re.M)
open(path, "w").write(text)
PY

echo "Packaging version bumped to $VERSION"
echo "Next: updpkgsums in arch/, rebuild, and commit."
