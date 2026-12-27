#!/bin/sh
set -eu
src=$(CDPATH='' cd "$(dirname "$0")" && pwd)
dest="$HOME/Library/Services/Open in Dub.workflow"
mkdir -p "$dest/Contents"
install -m 644 "$src/Open in Dub.workflow/Contents/Info.plist" "$src/Open in Dub.workflow/Contents/document.wflow" "$dest/Contents/"
/System/Library/CoreServices/pbs -flush 2>/dev/null || true
