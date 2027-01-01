#!/usr/bin/env bash
# Run from the repository root with a built release directory.
set -euo pipefail
export assets=$(cd "$1" && pwd)
export version=${2:?version required}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
(
  cd "$assets"
  shasum -a 256 -c SHA256SUMS
  [[ $(wc -l < SHA256SUMS) -eq 8 ]]
  cmp LICENSE "$OLDPWD/LICENSE"
  for arch in amd64 arm64; do
    zip=snapbento_windows_$arch.zip
    [[ $(unzip -Z1 "$zip") = bnt.exe ]]
    unzip -p "$zip" > "$tmp/bnt.exe"
    file "$tmp/bnt.exe" | grep PE32
  done
)
mkdir "$tmp/mock"
cat > "$tmp/mock/gh" <<'MOCK'
#!/usr/bin/env bash
set -eu
[[ ${transport:-public} = private ]]
[[ $1 = release && $2 = download && $3 = "$version" ]]
[[ $4 = --repo && $5 = github.com/k4zy/snapbento && $6 = --dir ]]
[[ $8 = --pattern && $9 = "$want" && ${10} = --pattern && ${11} = SHA256SUMS ]]
cp "$assets/$want" "$assets/SHA256SUMS" "$7/"
case ${fault:-} in
  download) exit 1 ;;
  corrupt) echo bad >> "$7/$want" ;;
  missing) : > "$7/SHA256SUMS" ;;
  duplicate) cat "$assets/SHA256SUMS" >> "$7/SHA256SUMS" ;;
esac
MOCK
cat > "$tmp/mock/curl" <<'MOCK'
#!/usr/bin/env bash
set -eu
[[ ${transport:-public} = public ]] || exit 22
[[ $1 = -q && $2 = --proto && $3 = '=https' && $4 = --proto-redir && $5 = '=https' && $6 = --tlsv1.2 && $7 = -fsSL && $8 = -o ]]
file=${10##*/}
[[ ${10} = "https://github.com/k4zy/snapbento/releases/download/$version/$file" ]]
[[ $file = "$want" || $file = SHA256SUMS ]]
case ${fault:-} in
  download) exit 22 ;;
esac
cp "$assets/$file" "$9"
case ${fault:-}:$file in
  corrupt:"$want") echo bad >> "$9" ;;
  missing:SHA256SUMS) : > "$9" ;;
  duplicate:SHA256SUMS) cat "$assets/SHA256SUMS" >> "$9" ;;
esac
MOCK
cat > "$tmp/mock/uname" <<'MOCK'
#!/bin/sh
case "$1" in
  -s) echo "$system" ;;
  -m) echo "$machine" ;;
esac
MOCK
chmod +x "$tmp/mock/"*
bin="$tmp/bin with spaces"
export want system machine
install_cli() {
  PATH="$tmp/mock:$PATH" bash "$assets/install.sh" --version "$version" --bin-dir "$bin"
}
reject() {
  if "$@"; then echo "unexpected success: $*" >&2; exit 1; fi
}
while read -r system machine target; do
  want="snapbento_$target.tar.gz"
  install_cli
  [[ -x $bin/bnt && $(readlink "$bin/snapbento") = bnt ]]
  tar -xOzf "$assets/$want" bnt | cmp - "$bin/snapbento"
  file "$bin/snapbento"
done <<'TARGETS'
Darwin x86_64 darwin_amd64
Darwin arm64 darwin_arm64
Linux x86_64 linux_amd64
Linux aarch64 linux_arm64
TARGETS

system=Linux machine=aarch64
cp "$bin/bnt" "$tmp/original"
for transport in public private; do
  export transport
  install_cli
  for fault in download corrupt missing duplicate; do
    export fault
    reject install_cli
  done
  unset fault
done
unset transport
system=FreeBSD reject install_cli
machine=i386 reject install_cli
reject bash "$assets/install.sh" --version '../bad' --bin-dir "$bin"
cmp "$bin/bnt" "$tmp/original"
[[ -z $(find "$bin" -name '.snapbento.*') ]]
mkdir "$tmp/blocked" "$tmp/dangling" "$tmp/occupied" "$tmp/directory" "$tmp/directory/bnt"
ln -s "$bin/bnt" "$tmp/blocked/bnt"
ln -s missing "$tmp/dangling/bnt"
printf 'unrelated' > "$tmp/occupied/bnt"
chmod +x "$tmp/occupied/bnt"
for target in blocked dangling occupied directory; do
  bin="$tmp/$target" reject install_cli
done
[[ $(cat "$tmp/occupied/bnt") = unrelated ]]
echo modified > "$bin/bnt"
reject install_cli
[[ $(cat "$bin/bnt") = modified ]]
bin="$tmp/native"
mkdir "$bin"
echo old > "$bin/snapbento"
install_cli
[[ $(cat "$bin/snapbento") = old ]]
bin="$tmp/fresh"

system=$(uname -s)
machine=$(uname -m)
case "$machine" in
  x86_64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
esac
want="snapbento_$(echo "$system" | tr A-Z a-z)_$arch.tar.gz"
install_cli
go test -c -o "$tmp/mock/android" .
for cli in bnt snapbento; do
  [[ $("$bin/$cli" --version) = "$version" ]]
  "$bin/$cli" --license | cmp - LICENSE
  "$bin/$cli" --help | grep -F 'usage: bnt '
  "$bin/$cli" compare -help 2>&1 | grep -F 'Usage of bnt compare'
  "$bin/$cli" capture -help 2>&1 | grep -F 'Usage of bnt capture'
  PATH="$tmp/mock:$PATH" SNAPBENTO_TEST_ANDROID=1 "$bin/$cli" capture -target :app@debug -out "$tmp/$cli"
  "$bin/$cli" compare -out "$tmp/review-$cli" testdata/before testdata/after
  test -s "$tmp/review-$cli/index.html"
done
"$bin/bnt" compare -out "$tmp/captures" "$tmp/bnt" "$tmp/snapbento"

# Simulate the original single-member archive, then upgrade in place.
mkdir "$tmp/legacy"
printf 'legacy' > "$tmp/legacy/snapbento"
tar -czf "$tmp/legacy/$want" -C "$tmp/legacy" snapbento
(cd "$tmp/legacy" && shasum -a 256 "$want" > SHA256SUMS)
cp "$assets/install.sh" "$tmp/legacy/"
version=v0.1.0 reject install_cli
assets="$tmp/legacy" reject install_cli
assets="$tmp/legacy" version=v0.1.0 install_cli
[[ $(cat "$bin/snapbento") = legacy ]]
install_cli
[[ $("$bin/snapbento" --version) = "$version" ]]
