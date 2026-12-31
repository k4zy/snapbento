# Install SnapBento from private releases

The examples target the planned v0.1.1 release. These download commands require the
[release](https://github.com/k4zy/snapbento/releases) to be published and
your account to have read access. No Go toolchain or Homebrew tap is needed.

## macOS and Linux

Install GitHub CLI (`gh`) and authenticate with `gh auth login`. Use Bash,
tar and either shasum or sha256sum. In a fresh directory, download and
review the script before running it.

```bash
gh release download v0.1.1 --repo k4zy/snapbento --pattern install.sh
bash install.sh --version v0.1.1 --bin-dir "$HOME/.local/bin"
export PATH="$HOME/.local/bin:$PATH"
bnt compare -help
```

Add the PATH line to your shell profile for future sessions. The version
is required. The default directory is `$HOME/.local/bin`. Re-run with a
different release to upgrade or roll back. Use a directory you control.
The installer verifies the archive against SHA256SUMS from the same release
and checks the existing installation before upgrading. This detects corruption and assumes
you trust the private release, including the script and checksum file.

## Upgrades and compatibility

Starting with v0.1.1, the installer writes `bnt` and creates a relative
`snapbento -> bnt` symlink if that name is free. An existing `snapbento`
(including a v0.1.0 installation) stays untouched and may run an older
version. Use `type -a bnt snapbento` to check for aliases and PATH conflicts.
The installer only checks the chosen directory. Use the absolute path
or a fresh `--bin-dir` if another command uses either name.

Keep `.snapbento-bnt.sha256` beside `bnt`. The installer refuses to replace
unmanaged or modified binaries, symlinks and directories at `bnt`.
For a rollback, the new installer accepts `--version v0.1.0` and installs
the original binary under the new names. Its help still says `snapbento`.
The original v0.1.0 script and archives only provide `snapbento`
(`snapbento.exe` on Windows). Existing pins can continue using that name.
Use a matching installer for new releases, since the old script expects
the old archive member.

## CI

Provide GitHub CLI and set `GH_TOKEN` only for the install step using a
secret with **Contents read** on `k4zy/snapbento` (for example a fine-grained
token or GitHub App installation token). Another repository's default
`GITHUB_TOKEN` generally cannot read this private release. Keep secrets out
of untrusted PR jobs. On GitHub Actions use a Bash step with
`env: { GH_TOKEN: "${{ secrets.SNAPBENTO_READ_TOKEN }}" }`. On Bitrise use
a Bash Script step with the token supplied from Secrets.

```bash
set -euo pipefail
tools=$(mktemp -d)
gh release download v0.1.1 --repo k4zy/snapbento --pattern install.sh --dir "$tools"
bash "$tools/install.sh" --version v0.1.1 --bin-dir "$tools/bin"
unset GH_TOKEN
export PATH="$tools/bin:$PATH"
if [[ -n ${GITHUB_PATH:-} ]]; then echo "$tools/bin" >> "$GITHUB_PATH"; fi
bnt compare -help
```

On Bitrise run SnapBento in the same step or persist the PATH with
`envman add --key PATH --value "$PATH"` for subsequent steps.

## Windows

In a fresh PowerShell directory with authenticated GitHub CLI, select
`amd64` for x64 or `arm64` for ARM64.

```powershell
$ErrorActionPreference = 'Stop'
$arch = 'amd64'
$zip = "snapbento_windows_$arch.zip"
gh release download v0.1.1 --repo k4zy/snapbento --pattern $zip --pattern SHA256SUMS
if ($LASTEXITCODE -ne 0) { throw 'Download failed' }
$hash = (Get-FileHash $zip -Algorithm SHA256).Hash
if ((Get-Content SHA256SUMS) -notcontains "$hash  $zip") { throw 'SHA256 mismatch' }
Expand-Archive $zip -DestinationPath .\bin
.\bin\bnt.exe compare -help
```

To support old scripts on a Windows volume with hard links, optionally run
`New-Item -ItemType HardLink -Path .\bin\snapbento.exe -Target .\bin\bnt.exe`
in that fresh directory. Leave any existing command intact. Recreate the
link in each new installation directory.

## Platform coverage

* `compare` targets darwin, linux and windows on amd64 and arm64. Unix
  archives are `snapbento_<os>_<arch>.tar.gz` containing `bnt`. Windows
  ZIPs contain `bnt.exe`. Git baselines also require Git.
* Release smoke tests exercise comparison on Linux amd64. Local testing
  covers macOS arm64. Other builds are cross-compiled without runtime
  validation, including both Windows targets.
* Android capture requires a separate Android-ready environment including
  Android CLI and preview packs. Use a supported macOS or Linux host and a
  trusted Android project. Release tests use a fake Android CLI for capture.
  Windows capture is outside this support scope.
