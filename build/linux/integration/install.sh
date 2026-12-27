#!/bin/sh
set -eu
src=$(CDPATH='' cd "$(dirname "$0")" && pwd)
data=${XDG_DATA_HOME:-"$HOME/.local/share"}
case "$data" in
    /*) ;;
    *) echo "Use an absolute XDG_DATA_HOME." >&2; exit 1 ;;
esac
case "$data" in
    *'%'*|*'"'*|*'$'*|*'`'*|*\\*|*'|'*|*'&'*|*[[:cntrl:]]*) echo "Unsupported character in data directory." >&2; exit 1 ;;
esac
install -d "$data/dub" "$data/applications"
install -m 755 "${1:-$src/dub}" "$data/dub/dub"
install -m 644 "${2:-$src/dub.png}" "$data/dub/dub.png"
sed -e "s|^Icon=dub$|Icon=$data/dub/dub.png|" -e "s|^Exec=dub |Exec=\"$data/dub/dub\" |" "$src/dub.desktop" > "$data/applications/dub.desktop"
if command -v update-desktop-database >/dev/null; then
    update-desktop-database "$data/applications"
fi
