# Install SnapBento

The examples target v0.1.5. Public [releases](https://github.com/k4zy/snapbento/releases)
need no GitHub account, Go toolchain or Homebrew tap.

## macOS and Linux

Use curl, Bash, tar and either shasum or sha256sum. In a fresh directory,
download and review the script before running it.

```bash
curl -fsSL -o install.sh https://github.com/k4zy/snapbento/releases/download/v0.1.5/install.sh
bash install.sh --version v0.1.5 --bin-dir "$HOME/.local/bin"
export PATH="$HOME/.local/bin:$PATH"
bnt compare -help
```

Add the PATH line to your shell profile for future sessions. The version
is required. The default directory is `$HOME/.local/bin`. Re-run with a
different release to upgrade or roll back. Use a directory you control.
The installer verifies the archive against SHA256SUMS from the same release
and checks the existing installation before upgrading. This detects corruption and assumes
you trust the release, including the script and checksum file. If public
download fails, the installer optionally falls back to authenticated gh for
private repositories. `bnt --license` displays the embedded MIT license.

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

For public releases use an ordinary Bash step. No secret is needed.
For a private release or an old installer still requiring gh, give the
install step a scoped **Contents read** token only. Do not expose it to
untrusted PR jobs.

```bash
set -euo pipefail
tools=$(mktemp -d)
curl -fsSL -o "$tools/install.sh" https://github.com/k4zy/snapbento/releases/download/v0.1.5/install.sh
bash "$tools/install.sh" --version v0.1.5 --bin-dir "$tools/bin"
export PATH="$tools/bin:$PATH"
if [[ -n ${GITHUB_PATH:-} ]]; then echo "$tools/bin" >> "$GITHUB_PATH"; fi
bnt compare -help
```

On Bitrise run SnapBento in the same step or persist the PATH with
`envman add --key PATH --value "$PATH"` for subsequent steps.

## Windows

In a fresh PowerShell directory, select `amd64` for x64 or `arm64` for ARM64.

```powershell
$ErrorActionPreference = 'Stop'
$arch = 'amd64'
$zip = "snapbento_windows_$arch.zip"
$base = 'https://github.com/k4zy/snapbento/releases/download/v0.1.5'
Invoke-WebRequest "$base/$zip" -OutFile $zip
Invoke-WebRequest "$base/SHA256SUMS" -OutFile SHA256SUMS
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
