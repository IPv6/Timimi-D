#!/bin/sh
# Builds the timimi-d host program and packages it with its installers, plus the extensions,
# into dist/ (the release workflow in .github/workflows publishes these files):
#   timimi-d-<version>-macos.tar.gz          host + installer, universal (Apple silicon and Intel),
#                                            when Apple's lipo is there (on a Mac); otherwise
#   timimi-d-<version>-macos-silicon.tar.gz  for Apple silicon (Go signs these programs itself) and
#   timimi-d-<version>-macos-intel.tar.gz    for Intel Macs, which run unsigned programs
#   timimi-d-<version>-linux-amd64.tar.gz    host + installer
#   timimi-d-<version>-linux-arm64.tar.gz    host + installer
#   Timimi-D-Setup-<version>.exe             Windows setup, if makensis (NSIS) is installed;
#                                            otherwise dist/windows/ holds what makensis needs
#   timimi-d-<version>-chrome-extension.zip  for "Load unpacked" after unzipping
#   timimi-d-<version>-firefox-extension.xpi unsigned Firefox add-on
# The version is written into the packaged extensions' manifests.
# Needs Go 1.21+. Usage: installer/build.sh [version]   (default: the extension's version)
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
version=${1:-$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$root/addon-chrome/manifest.json")}
dist=$root/dist
rm -rf "$dist"
mkdir -p "$dist/tmp"
export CGO_ENABLED=0

# build <module folder> <goos> <goarch> <output file>
build() {
  (cd "$root/$1" && GOOS=$2 GOARCH=$3 go build -trimpath -ldflags="-s -w" -o "$4" .)
}

# unix_package <package name> <goos> <goarch>...  (several architectures are merged with lipo)
unix_package() {
  name=$1 goos=$2
  shift 2
  dir=$dist/$name
  mkdir -p "$dir"
  for arch in "$@"; do
    build host "$goos" "$arch" "$dist/tmp/host-$goos-$arch"
    build installer/unix "$goos" "$arch" "$dist/tmp/installer-$goos-$arch"
  done
  if [ $# -gt 1 ]; then
    lipo -create -output "$dir/timimi-d" $(for a in "$@"; do echo "$dist/tmp/host-$goos-$a"; done)
    lipo -create -output "$dir/timimi-d-installer" $(for a in "$@"; do echo "$dist/tmp/installer-$goos-$a"; done)
    # Go signs only its arm64 programs; macOS on Apple silicon runs only signed ones
    codesign --force --sign - "$dir/timimi-d" "$dir/timimi-d-installer" 2>/dev/null
  else
    mv "$dist/tmp/host-$goos-$1" "$dir/timimi-d"
    mv "$dist/tmp/installer-$goos-$1" "$dir/timimi-d-installer"
  fi
  cp "$root/installer/unix/readme.txt" "$root/License.txt" "$dir/"
  tar -czf "$dist/$name.tar.gz" -C "$dist" "$name"
  echo "built dist/$name.tar.gz"
}

if command -v lipo >/dev/null 2>&1; then
  unix_package "timimi-d-$version-macos" darwin arm64 amd64
else
  unix_package "timimi-d-$version-macos-silicon" darwin arm64
  unix_package "timimi-d-$version-macos-intel" darwin amd64
fi
unix_package "timimi-d-$version-linux-amd64" linux amd64
unix_package "timimi-d-$version-linux-arm64" linux arm64

win=$dist/windows
mkdir -p "$win"
build host windows amd64 "$win/timimi-d.exe"
(cd "$root/installer/windows" && cp timimi-d.nsi timimi-d-chrome.json timimi-d-firefox.json license.txt readme.txt logo.ico "$win/")
if command -v makensis >/dev/null 2>&1; then
  (cd "$win" && makensis -V2 -DVERSION="$version" timimi-d.nsi)
  mv "$win/Timimi-D-Setup-$version.exe" "$dist/"
  echo "built dist/Timimi-D-Setup-$version.exe"
else
  echo "makensis not found: run 'makensis -DVERSION=$version timimi-d.nsi' in dist/windows to make the Windows setup"
fi

# The extensions: the folder contents with this version in the manifest, zipped
# package_extension <folder> <output file>
package_extension() {
  cp -R "$root/$1" "$dist/tmp/$1"
  sed -i.bak "s/\"version\": *\"[^\"]*\"/\"version\": \"$version\"/" "$dist/tmp/$1/manifest.json"
  rm "$dist/tmp/$1/manifest.json.bak"
  (cd "$dist/tmp/$1" && zip -qr -X "$2" . -x '.*')
  echo "built ${2#$root/}"
}
package_extension addon-chrome "$dist/timimi-d-$version-chrome-extension.zip"
package_extension addon-firefox "$dist/timimi-d-$version-firefox-extension.xpi"
rm -rf "$dist/tmp"
