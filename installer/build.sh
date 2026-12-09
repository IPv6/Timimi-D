#!/bin/sh
# Builds the timimi host program and packages it with its installers, into dist/:
#   timimi-macos.tar.gz          host + installer, one universal build for Apple silicon and Intel
#   timimi-linux-amd64.tar.gz    host + installer
#   timimi-linux-arm64.tar.gz    host + installer
#   Timimi-Setup-<version>.exe   Windows setup, if makensis (NSIS) is installed; otherwise
#                                dist/windows/ holds everything to run makensis on later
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
    build host "$goos" "$arch" "$dist/tmp/timimi-$goos-$arch"
    build installer/unix "$goos" "$arch" "$dist/tmp/installer-$goos-$arch"
  done
  if [ $# -gt 1 ]; then
    lipo -create -output "$dir/timimi" $(for a in "$@"; do echo "$dist/tmp/timimi-$goos-$a"; done)
    lipo -create -output "$dir/timimi-installer" $(for a in "$@"; do echo "$dist/tmp/installer-$goos-$a"; done)
    # Go signs only its arm64 programs; macOS on Apple silicon runs only signed ones
    codesign --force --sign - "$dir/timimi" "$dir/timimi-installer"
  else
    mv "$dist/tmp/timimi-$goos-$1" "$dir/timimi"
    mv "$dist/tmp/installer-$goos-$1" "$dir/timimi-installer"
  fi
  cp "$root/installer/unix/readme.txt" "$root/License.txt" "$dir/"
  tar -czf "$dist/$name.tar.gz" -C "$dist" "$name"
  echo "built dist/$name.tar.gz"
}

if command -v lipo >/dev/null 2>&1; then
  unix_package timimi-macos darwin arm64 amd64
else
  unix_package timimi-macos-arm64 darwin arm64
  unix_package timimi-macos-amd64 darwin amd64
fi
unix_package timimi-linux-amd64 linux amd64
unix_package timimi-linux-arm64 linux arm64

win=$dist/windows
mkdir -p "$win"
build host windows amd64 "$win/timimi.exe"
(cd "$root/installer/windows" && cp timimi.nsi timimi-chrome.json timimi-firefox.json license.txt readme.txt logo.ico "$win/")
if command -v makensis >/dev/null 2>&1; then
  (cd "$win" && makensis -V2 -DVERSION="$version" timimi.nsi)
  mv "$win/Timimi-Setup-$version.exe" "$dist/"
  echo "built dist/Timimi-Setup-$version.exe"
else
  echo "makensis not found: run 'makensis -DVERSION=$version timimi.nsi' in dist/windows to make the Windows setup"
fi
rm -rf "$dist/tmp"
