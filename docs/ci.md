# Capture Compose previews in CI

Use the same OS, fonts, locale, SDK and JDK for baseline and PR builds.
The [Now in Android example](../examples/nia/run.sh) uses Android CLI
1.1.17205650 with the Gradle and preview packs, Corretto 21, Android SDK
37.0 and build-tools 36.0.0 on macOS arm64. Provision and pin those in the
runner image, adapting SDK packages to the project. Check
`android --no-metrics --version`, `java -version`, SDK licenses and the
project Gradle wrapper before starting. No emulator or Python required.

## Install and capture

The examples require the private v0.1.1 assets and authenticated GitHub
CLI on macOS or Linux. Until release, build with Go 1.25+ in the SnapBento
checkout using `go build -o bnt .` and put the build directory on PATH.
For [v0.1.0](install.md), the reusable workflow also accepts an explicit
`version: v0.1.0` and links the original executable as `bnt` in its fresh
directory. For Bitrise with the original v0.1.0 installer, set both version
references to v0.1.0 and use `"$work/bin/snapbento"` for both commands.

```bash
set -euo pipefail
work=$(mktemp -d)
gh release download v0.1.1 -R k4zy/snapbento -p install.sh -D "$work"
# Review the installer from the trusted release first.
bash "$work/install.sh" --version v0.1.1 --bin-dir "$HOME/.local/bin"
export PATH="$HOME/.local/bin:$PATH"
bnt --version
```

For other private consumers create a secret named `SNAPBENTO_TOKEN` with
Contents read on k4zy/snapbento only, e.g. a short-lived GitHub App
installation token. The consumer's GITHUB_TOKEN cannot generally read
another private repo. The installer checks the archive against SHA256SUMS.
Trust in the release and installer remains necessary.

From the Android repository root, choose the module and variant once.

```bash
set -euo pipefail
work=$(mktemp -d)
bnt capture -target :app@debug -out "$work/current"
mkdir snapshots
cp -R "$work/current/manifest.json" "$work/current/images" snapshots/
git add snapshots/manifest.json snapshots/images
git diff --cached --stat
```

Review the images and commit this initial baseline on the base branch
before enabling CI. Use ordinary Git blobs, without LFS pointers. Check
that ignore rules did not exclude PNGs. Capture requires a **new** directory
under an existing parent. It runs `android --no-metrics preview list` with
`--all --format=json`, then one JSON render with each distinct method FQN.
Keep list.json, render.json and both .log files local. They can include
paths and build secrets. SnapBento keeps Android global error and issue
messages in the raw files and reports fixed reasons with local file references.
Regenerate any failed snapshots from older builds before sharing reports.
Only manifest.json and images/ travel together.

A nonzero process exit, malformed output, empty enumeration or failed image
validation fails capture. When possible it writes `Complete: false` for
diagnosis. Never promote a failed or interrupted directory. Inspect the logs,
fix the build and retry with a new path. Compare can diagnose partial data
and suppress uncertain removals. CI stops at capture failure.

## Review and update

On a feature branch with full history and a current origin/main, run:

```bash
set -euo pipefail
work=$(mktemp -d)
bnt capture -target :app@debug -out "$work/current"
bnt compare -git origin/main -merge-base -out "$work/review" snapshots "$work/current"
echo "$work/review/index.html"
```

Inspect the full HTML. Visual differences exit 0. Invalid/incomplete
comparisons exit 1. For an intentional update, from the same shell with
a clean, dedicated snapshots tree, replace the entire tracked set so
obsolete images disappear. Review staged changes before committing.

```bash
git rm -r snapshots/images snapshots/manifest.json
mkdir -p snapshots
cp -R "$work/current/manifest.json" "$work/current/images" snapshots/
git add snapshots/manifest.json snapshots/images
git diff --cached --stat
```

The PR still compares to the common ancestor even when it updates snapshots.
For a missing baseline, seed the base first and bring it into the branch.
Avoid shallow history and synthetic merge checkouts.

## GitHub Actions

1. Copy [reusable-capture.yml](../.github/workflows/reusable-capture.yml)
   and [pull-request.yml](../examples/ci/pull-request.yml) into
   `.github/workflows/` in the consumer. Local reuse avoids granting access
   to private workflow source. Set the token above and edit target and baseline.
2. Label an isolated, ephemeral Android-ready Linux or macOS runner
   `snapbento-android` with Bash, gh, Git, tar and sha256sum or shasum.
   Use a current runner supporting checkout v7. The workflow installs
   before checkout, fetches full history at the event head SHA, disables
   persisted credentials and compares against the event base SHA.
3. Download **snapbento-review** from the run for index.html, pr.html
   and results.json (seven days). A separate hosted job with Actions read
   and Pull requests write downloads that artifact, reads pr.html as data
   and verifies the [PR artifact](https://docs.github.com/en/rest/pulls/artifacts)
   at the PR head using the consumer GITHUB_TOKEN. Remove the publish job
   if the API or write permission is unavailable. The full download survives
   publish failure.

Only use these examples for trusted same-repo contributors. Fork and
Dependabot PRs are skipped. A writer can change workflow code or upload
arbitrary HTML. Restrict runner access and secret use, review workflow
changes and avoid shared persistent runners. Never use pull_request_target
to run a PR build with secrets. The publisher must never check out or
execute PR code. See [workflow reuse](https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows).

## Bitrise

Paste the two [example steps](../examples/ci/bitrise.yml) into an existing
Android workflow after checkout. Use trusted internal PR triggers only.
Disable shallow cloning and PR merging, fetch the destination into
`refs/remotes/origin/<branch>` with the existing Git credentials, and check
that HEAD is the PR head. Require the same tools and release read secret as
above. Keep secrets unavailable to fork builds. Bitrise app secrets can
reach other steps even though the script unsets the download token before
Gradle. Keep publishing credentials out of this workflow entirely.

The [Script Step](https://github.com/bitrise-steplib/steps-script)
uses [Bitrise environment variables](https://docs.bitrise.io/en/bitrise-ci/references/available-environment-variables)
and copies the offline full report as snapbento.html plus compact HTML
and JSON to BITRISE_DEPLOY_DIR. The [deploy step](https://github.com/bitrise-steplib/steps-deploy-to-bitrise-io)
uploads that directory to build artifacts with the public page disabled.
Use a dedicated deploy directory or check its other contents first.

Optionally run the following in a **separate trusted publisher** on a
clean machine with gh and jq. Download only snapbento-pr.html from the
successful build as data. Supply REPO (owner/name), PR number and HEAD_SHA
from verified build and PR metadata, and GH_TOKEN with Pull requests write
only on that consumer repository. Verify the build belongs to this PR head
before handing it to the publisher. Never source build output.

```bash
set -euo pipefail
jq -n --rawfile body snapbento-pr.html --arg sha "$HEAD_SHA" \
  '{type:"embedded_html",body:$body,commit_oid:$sha}' |
  gh api -X PUT "repos/$REPO/pulls/$PR/artifacts/snapbento" --input - --jq .number
```

The Android shell commands were exercised locally on macOS. Hosted Bitrise,
the consumer runner and live private release downloads still need a trial
with a published version. The repository's own PR smoke test uses synthetic
images on GitHub Actions.
