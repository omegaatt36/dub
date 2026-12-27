#!/bin/sh
set -eu
dest="$HOME/Library/Services/Open in Dub.workflow"
rm -f "$dest/Contents/Info.plist" "$dest/Contents/document.wflow"
rmdir "$dest/Contents" "$dest" 2>/dev/null || true
