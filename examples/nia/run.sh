#!/usr/bin/env bash
# Run from anywhere with an Android-ready environment and a new output path.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
sha=2982e63cb691ad49cd009aab43dc206fee6699c2
mkdir "${1:?usage: run.sh NEW_DIR [NIA_REPO]}"
root=$(cd "$1" && pwd -P)
(cd "$here/../.." && go build -o "$root/snapbento" .)
git clone --no-checkout --no-hardlinks --no-tags "${2:-https://github.com/android/nowinandroid.git}" "$root/nia"
cd "$root/nia"
git checkout --detach "$sha"
target=:core:ui@demoDebug
capture(){
  time "$root/snapbento" capture -target "$target" -out "$root/$1"
}
capture baseline
git apply "$here/ui.patch"
capture after
time "$root/snapbento" compare -out "$root/review" \
  -title "Now in Android · android/nowinandroid @ 2982e63 · Apache-2.0 · Card padding +12dp, outline +2dp" \
  "$root/baseline" "$root/after"
