#!/usr/bin/env bash
set -euo pipefail
export DUB_VERSION=${TAG#v} DUB_COMMIT=$GITHUB_SHA
DUB_BUILD_DATE=$(git show -s --format=%cI HEAD)
export DUB_BUILD_DATE
test "$(git rev-parse HEAD)" = "$GITHUB_SHA"
mkdir dist
task package GOOS="$PLATFORM" ARCH="$ARCH"
git diff --exit-code -- go.mod go.sum web
name="Dub-$PLATFORM-$ARCH"
tmp=$(mktemp -d)
if [[ $PLATFORM == darwin ]]; then
  mv bin/Dub.dmg "dist/$name.dmg"
  hdiutil attach -readonly -nobrowse -mountpoint "$tmp/mnt" "dist/$name.dmg"
  trap 'hdiutil detach "$tmp/mnt"' EXIT
  bundle="$tmp/mnt/Dub.app"
  codesign --verify --strict --deep "$bundle"
  for key in CFBundleShortVersionString CFBundleVersion; do
    test "$(plutil -extract "$key" raw "$bundle/Contents/Info.plist")" = "$DUB_VERSION"
  done
  binary="$bundle/Contents/MacOS/dub"
  lipo -verify_arch "$([[ $ARCH == amd64 ]] && echo x86_64 || echo arm64)" "$binary"
  if [[ $ARCH == arm64 ]]; then
    (cd build/darwin/integration && zip -qr ../../../dist/Dub-Finder.zip .)
  fi
else
  mv "$name.tar.gz" dist/
  tar -xzf "dist/$name.tar.gz" -C "$tmp"
  binary="$tmp/dub"
  desktop-file-validate "$tmp/dub.desktop"
  export XDG_DATA_HOME="$tmp/home"
  sh "$tmp/install.sh"
  cmp "$binary" "$XDG_DATA_HOME/dub/dub"
  sh "$tmp/uninstall.sh"
  test ! -e "$XDG_DATA_HOME/dub/dub"
  root="$tmp/pkg"
  install -Dm755 "$binary" "$root/usr/bin/dub"
  install -Dm644 "$tmp/dub.desktop" "$root/usr/share/applications/dub.desktop"
  install -Dm644 "$tmp/dub.png" "$root/usr/share/pixmaps/dub.png"
  mkdir "$root/DEBIAN"
  installed_size=$(du -sk "$root" | awk '{print $1}')
  cat > "$root/DEBIAN/control" <<CONTROL
Package: dub
Version: $DUB_VERSION
Section: utils
Priority: optional
Architecture: $ARCH
Installed-Size: $installed_size
Maintainer: Dub maintainers <omegaatt36@users.noreply.github.com>
Homepage: https://github.com/omegaatt36/dub
Depends: libgtk-4-1, libwebkitgtk-6.0-4
Description: Batch file renamer for the desktop
CONTROL
  for script in postinst postrm; do
    cat > "$root/DEBIAN/$script" <<'SCRIPT'
#!/bin/sh
set -e
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database /usr/share/applications >/dev/null 2>&1 || true
fi
SCRIPT
    chmod 755 "$root/DEBIAN/$script"
  done
  dpkg-deb --root-owner-group --build "$root" "dist/$name.deb"
  dpkg-deb -x "dist/$name.deb" "$tmp/deb"
  cmp "$binary" "$tmp/deb/usr/bin/dub"
  cmp "$binary" bin/dub
fi
mkdir -p bin/packaged
cp "$binary" bin/packaged/dub
go version -m "$binary" > "$tmp/metadata"
grep -F "GOARCH=$ARCH" "$tmp/metadata"
grep -F "GOOS=$PLATFORM" "$tmp/metadata"
for field in "$DUB_VERSION" "$DUB_COMMIT" "$DUB_BUILD_DATE"; do
  LC_ALL=C grep -aFq "$field" "$binary"
done
