#!/bin/sh
# Noctalia Suite bootstrap: downloads the installer binary, verifies its checksum and runs it.
set -eu
REPO="lmaule/noctalia-suite"
case "$(uname -m)" in
  x86_64) ARCH=amd64 ;;
  aarch64) ARCH=arm64 ;;
  *) echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac
[ "$(id -u)" -eq 0 ] || { echo "Please run as root: curl -fsSL <url> | sudo sh" >&2; exit 1; }
TMP=$(mktemp -d); trap 'rm -rf "$TMP"' EXIT
BASE="https://github.com/$REPO/releases/latest/download"
BIN="noctalia-install-linux-$ARCH"
curl -fsSL "$BASE/$BIN" -o "$TMP/$BIN"
curl -fsSL "$BASE/checksums.txt" -o "$TMP/checksums.txt"
(cd "$TMP" && grep " $BIN\$" checksums.txt | sha256sum -c -)
chmod +x "$TMP/$BIN"
exec "$TMP/$BIN" "$@" </dev/tty
