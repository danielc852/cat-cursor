#!/bin/sh
set -eu
cd "$(dirname "$0")"
dest="${XDG_DATA_HOME:-$HOME/.local/share}/icons"
mkdir -p "$dest"
for cat in Black Orange; do
    name="CatCursor-$cat"
    if [ -e "$dest/$name" ] || [ -L "$dest/$name" ]; then
        printf 'Kept existing theme at %s\n' "$dest/$name"
        continue
    fi
    cp -R "themes/$name" "$dest/$name"
    printf 'Copied %s to %s\n' "$name" "$dest"
done
printf 'Your cursor is unchanged. Select a Cat Cursor theme in your desktop settings.\n'
