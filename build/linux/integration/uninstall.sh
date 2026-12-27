#!/bin/sh
set -eu
data=${XDG_DATA_HOME:-"$HOME/.local/share"}
case "$data" in
    /*) ;;
    *) echo "Use an absolute XDG_DATA_HOME." >&2; exit 1 ;;
esac
rm -f "$data/applications/dub.desktop" "$data/dub/dub.png" "$data/dub/dub"
rmdir "$data/dub" 2>/dev/null || true
if command -v update-desktop-database >/dev/null; then
    update-desktop-database "$data/applications"
fi
