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
  [[ $(wc -l < SHA256SUMS) -eq 7 ]]
  for arch in amd64 arm64; do
    zip=snapbento_windows_$arch.zip
    [[ $(unzip -Z1 "$zip") = snapbento.exe ]]
    unzip -p "$zip" > "$tmp/snapbento.exe"
    file "$tmp/snapbento.exe" | grep PE32
  done
)
mkdir "$tmp/mock"
cat > "$tmp/mock/gh" <<'MOCK'
#!/usr/bin/env bash
set -eu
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
  [[ -x $bin/snapbento ]]
  tar -xOzf "$assets/$want" snapbento | cmp - "$bin/snapbento"
  file "$bin/snapbento"
done <<'TARGETS'
Darwin x86_64 darwin_amd64
Darwin arm64 darwin_arm64
Linux x86_64 linux_amd64
Linux aarch64 linux_arm64
TARGETS

system=Linux machine=aarch64
echo old > "$bin/snapbento"
for fault in download corrupt missing duplicate; do
  export fault
  reject install_cli
done
unset fault
system=FreeBSD reject install_cli
machine=i386 reject install_cli
reject bash "$assets/install.sh" --version '../bad' --bin-dir "$bin"
[[ $(cat "$bin/snapbento") = old ]]
[[ -z $(find "$bin" -name '.snapbento.*') ]]
mkdir "$tmp/blocked"
ln -s "$bin/snapbento" "$tmp/blocked/snapbento"
bin="$tmp/blocked" reject install_cli

system=$(uname -s)
machine=$(uname -m)
case "$machine" in
  x86_64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
esac
want="snapbento_$(echo "$system" | tr A-Z a-z)_$arch.tar.gz"
install_cli
"$bin/snapbento" compare -help
"$bin/snapbento" compare -out "$tmp/review" testdata/before testdata/after
test -s "$tmp/review/index.html"
