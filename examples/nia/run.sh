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
  local dir="$root/$1" args=() fqn
  mkdir "$dir"
  time android --no-metrics preview list "$target" --all --format=json > "$dir/list.json"
  python3 - "$dir/list.json" <<'PY' > "$dir/functions"
import json, sys
with open(sys.argv[1]) as file:
    data = json.load(file)
if not data["success"] or not data["previews"]:
    sys.exit("preview enumeration failed")
for name in sorted({p["methodFqn"] for p in data["previews"]}):
    print(name)
PY
  while IFS= read -r fqn; do args+=("--fqn=$fqn"); done < "$dir/functions"
  local status=0
  time android --no-metrics preview render "$target" "${args[@]}" --output="$dir/images" --format=json > "$dir/render.json" || status=$?
  "$root/snapbento" android "$target" "$dir"
  return "$status"
}
capture baseline
git apply "$here/ui.patch"
capture after
time "$root/snapbento" compare -out "$root/review" \
  -title "Now in Android · android/nowinandroid @ 2982e63 · Apache-2.0 · Card padding +12dp, outline +2dp" \
  "$root/baseline" "$root/after"
