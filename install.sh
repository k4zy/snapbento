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
command -v gh >/dev/null || die 'install GitHub CLI and authenticate for k4zy/snapbento'
if command -v sha256sum >/dev/null; then
  hash=(sha256sum)
elif command -v shasum >/dev/null; then
  hash=(shasum -a 256)
else
  die 'need sha256sum or shasum'
fi

[[ $bin_dir = /* ]] || bin_dir="$PWD/$bin_dir"
mkdir -p "$bin_dir"
dest="$bin_dir/snapbento"
[[ ! -d $dest && ! -L $dest ]] || die "refusing directory or symlink at $dest"
# Stage on the destination filesystem so the last rename is atomic.
tmp=$(mktemp -d "$bin_dir/.snapbento.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
asset="snapbento_${os}_${arch}.tar.gz"
gh release download "$version" --repo github.com/k4zy/snapbento --dir "$tmp" \
  --pattern "$asset" --pattern SHA256SUMS || die 'download failed, check version and private repository access'
expected=$(awk -v file="$asset" '$2 == file {print $1}' "$tmp/SHA256SUMS")
[[ $expected =~ ^[a-f0-9]{64}$ ]] || die 'missing, duplicate or invalid checksum'
actual=$("${hash[@]}" < "$tmp/$asset")
[[ ${actual%% *} = "$expected" ]] || die 'SHA256 mismatch'
[[ $(tar -tzf "$tmp/$asset") = snapbento ]] || die 'unexpected archive contents'
tar -xOzf "$tmp/$asset" snapbento > "$tmp/snapbento"
[[ -s $tmp/snapbento ]] || die 'empty binary'
chmod 755 "$tmp/snapbento"
mv -f "$tmp/snapbento" "$dest"
printf 'Installed SnapBento %s at %s\n' "$version" "$dest"
