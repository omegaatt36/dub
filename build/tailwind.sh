#!/bin/sh
set -eu
case "$(uname -s)/$(uname -m)" in
  Darwin/arm64) asset=macos-arm64; sha=e510af7928750c9ee8d5ff2e5e98088bd5b99a8a8e2c554668621c7e151fa91f ;;
  Darwin/x86_64) asset=macos-x64; sha=019e5cfa441992ede2772c6faaeb8d7fb1726aab50b1138c0aa38e88f4b7bd44 ;;
  Linux/aarch64|Linux/arm64) asset=linux-arm64; sha=d87e6486bb3f70b04ef1dcaacc4ee6548a5a15fbf521b31bc24d2c774f68a951 ;;
  Linux/x86_64) asset=linux-x64; sha=39e8d4e24b3c83b0a6e69e100a972fbc75d5fef8dce47b3ddac3cf92dea81fe3 ;;
  *) echo "Unsupported Tailwind platform" >&2; exit 1 ;;
esac
verify() { printf '%s  %s\n' "$sha" "$1" | shasum -a 256 -c - >/dev/null; }
if test -x tailwindcss && verify tailwindcss; then exit 0; fi
tmp=$(mktemp ./tailwindcss.XXXXXXXX)
trap 'rm -f "$tmp"' EXIT
curl -fsSL --retry 3 "https://github.com/tailwindlabs/tailwindcss/releases/download/v4.2.1/tailwindcss-$asset" -o "$tmp"
verify "$tmp"
chmod 755 "$tmp"
mv "$tmp" tailwindcss
