#!/usr/bin/env bash
set -euo pipefail

die() { printf 'snapbento: %s\n' "$*" >&2; exit 1; }
usage='bash install.sh --version vMAJOR.MINOR.PATCH [--bin-dir PATH]'
version=
bin_dir=${HOME:-}/.local/bin
while (($#)); do
  case "$1" in
    --help|-h) echo "$usage"; exit 0 ;;
    --version) version=${2:?missing version} ;;
    --bin-dir) bin_dir=${2:?missing directory} ;;
    *) die "$usage" ;;
  esac
  shift 2
done
[[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "$usage"
case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) die 'supported systems are macOS and Linux' ;;
esac
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) die 'supported architectures are amd64 and arm64' ;;
esac
if command -v sha256sum >/dev/null; then
  hash=(sha256sum)
elif command -v shasum >/dev/null; then
  hash=(shasum -a 256)
else
  die 'need sha256sum or shasum'
fi

[[ $bin_dir = /* ]] || bin_dir="$PWD/$bin_dir"
mkdir -p "$bin_dir"
dest="$bin_dir/bnt"
legacy="$bin_dir/snapbento"
receipt="$bin_dir/.snapbento-bnt.sha256"
member=bnt
if [[ $version = v0.1.0 ]]; then member=snapbento; fi
# Stage on the destination filesystem so the last rename is atomic.
tmp=$(mktemp -d "$bin_dir/.snapbento.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
asset="snapbento_${os}_${arch}.tar.gz"
# Public releases work without a GitHub account or token. Keep authenticated
# gh as a fallback for private releases; never send a token to curl.
base="https://github.com/k4zy/snapbento/releases/download/$version"
download_public() {
  command -v curl >/dev/null || return 1
  curl -q --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL \
    -o "$tmp/$asset" "$base/$asset" &&
  curl -q --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL \
    -o "$tmp/SHA256SUMS" "$base/SHA256SUMS"
}
if ! download_public; then
  rm -f "$tmp/$asset" "$tmp/SHA256SUMS"
  command -v gh >/dev/null ||
    die 'public download failed; check version and network, or authenticate gh for private access'
  gh release download "$version" --repo github.com/k4zy/snapbento --dir "$tmp" \
    --pattern "$asset" --pattern SHA256SUMS ||
    die 'download failed, check version and access'
fi
expected=$(awk -v file="$asset" '$2 == file {print $1}' "$tmp/SHA256SUMS")
[[ $expected =~ ^[a-f0-9]{64}$ ]] || die 'missing, duplicate or invalid checksum'
actual=$("${hash[@]}" < "$tmp/$asset")
[[ ${actual%% *} = "$expected" ]] || die 'SHA256 mismatch'
[[ $(tar -tzf "$tmp/$asset") = "$member" ]] || die 'unexpected archive contents'
tar -xOzf "$tmp/$asset" "$member" > "$tmp/bnt"
[[ -s $tmp/bnt ]] || die 'empty binary'
chmod 755 "$tmp/bnt"

# Only replace an unchanged binary installed by this script. Never run it.
digest() {
  local sum
  sum=$("${hash[@]}" < "$1") || return 1
  echo "${sum%% *}"
}
digest "$tmp/bnt" > "$tmp/receipt"
if [[ -e $dest || -L $dest || -e $receipt || -L $receipt ]]; then
  [[ -f $dest && ! -L $dest && -f $receipt && ! -L $receipt ]] &&
    digest "$dest" | cmp -s - "$receipt" ||
    die "refusing unmanaged or modified $dest or $receipt, use a fresh --bin-dir"
  mv -f "$tmp/bnt" "$dest"
  mv -f "$tmp/receipt" "$receipt"
else
  ln "$tmp/bnt" "$dest"
  ln "$tmp/receipt" "$receipt"
fi
if [[ ! -e $legacy && ! -L $legacy ]]; then
  ln -s bnt "$legacy"
elif [[ ! -L $legacy || $(readlink "$legacy") != bnt ]]; then
  printf 'Leaving existing %s untouched. Use %s for this version.\n' "$legacy" "$dest" >&2
fi
printf 'Installed SnapBento %s at %s\n' "$version" "$dest"
