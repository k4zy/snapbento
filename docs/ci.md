# Capture Compose previews in CI

Use the same OS, fonts, locale, SDK and JDK for baseline and PR builds.
The [Now in Android example](../examples/nia/run.sh) uses Android CLI
1.1.17205650 with the Gradle and preview packs, Corretto 21, Android SDK
37.0 and build-tools 36.0.0 on macOS arm64. Provision and pin those in the
runner image, adapting SDK packages to the project. Check
`android --no-metrics --version`, `java -version`, SDK licenses and the
project Gradle wrapper before starting. No emulator or Python required.

## Install and capture

The examples use the public v0.1.5 assets on macOS or Linux without a token.
To build from source, use Go 1.25+ in the SnapBento checkout and put the
build directory on PATH.
For [v0.1.0](install.md), the reusable workflow also accepts an explicit
`version: v0.1.0` and links the original executable as `bnt` in its fresh
directory. For Bitrise with the original v0.1.0 installer, set both version
references to v0.1.0 and use `"$work/bin/snapbento"` for both commands.

```bash
set -euo pipefail
work=$(mktemp -d)
curl -fsSL -o "$work/install.sh" https://github.com/k4zy/snapbento/releases/download/v0.1.5/install.sh
# Review the installer from the trusted release first.
bash "$work/install.sh" --version v0.1.5 --bin-dir "$HOME/.local/bin"
export PATH="$HOME/.local/bin:$PATH"
bnt --version
```

No token is needed for public downloads, including use from private consumer
repositories. The optional `SNAPBENTO_TOKEN` is only for authenticated
fallback or legacy installers; use a scoped Contents read token and never
expose it to untrusted jobs. The installer checks SHA256SUMS. Trust in the
release and installer remains necessary.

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
For a missing baseline, either seed the base first and bring it into the
branch or explicitly pass `--allow-missing-baseline` with `-git`.
Only a successfully resolved Git tree with an absent baseline directory is
treated as empty: invalid refs, missing objects and unsafe paths still fail.
The full and compact reports and results.json identify initial captures.
Avoid shallow history and synthetic merge checkouts.

## GitHub Actions

1. Copy [reusable-capture.yml](../.github/workflows/reusable-capture.yml)
   and [pull-request.yml](../examples/ci/pull-request.yml) into
   `.github/workflows/` in the consumer. Edit target and baseline.
2. The sample targets a **private consumer repository** with an isolated,
   ephemeral Android-ready Linux or macOS runner labeled `snapbento-android`
   with Bash, curl, Git, tar and sha256sum or shasum. Do not attach a
   self-hosted runner to a public repository; for public consumers adapt
   the workflow to a GitHub-hosted runner and provision Android CLI/Packs.
   GitHub CLI is only needed for legacy/private installation. The v0.1.5
   publisher uses bnt and an explicit token, without gh or jq.
   Use a current runner supporting checkout v7. The workflow installs
   before checkout, fetches full history at the event head SHA, disables
   persisted credentials and compares against the event base SHA.
   Optional workflow inputs: `allow_missing_baseline: true` (initial only),
   `pr_max_bytes: 1048576`, `pr_max_images: 0` (unlimited by image count,
   subject to bytes), and `pr_priority` (one preview ID regexp).
   With a CLI pin supporting `--pr-max-width`, set `pr_max_width` (320),
   `pr_max_height` (700), and `pr_jpeg_quality` (72) for JPEG previews or
   `pr_original_images: true` for native PNGs. Older pins including v0.1.5
   keep their previous behavior at defaults and reject custom image settings.
   Only intact preview image groups that fit are embedded; results.json
   reports eligible/included/omitted counts. Use index.html for all originals.
   The current API limit was verified at exactly 1 MiB; larger bodies are rejected.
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
changes and avoid shared persistent runners. See [GitHub's runner security guidance](https://docs.github.com/en/actions/reference/security/secure-use). Never use pull_request_target
to run a PR build with secrets. The publisher must never check out or
execute PR code. See [workflow reuse](https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows).

## Bitrise

Paste the two [example steps](../examples/ci/bitrise.yml) into an existing
Android workflow after checkout. Use trusted internal PR triggers only.
Disable shallow cloning and PR merging, fetch the destination into
`refs/remotes/origin/<branch>` with the existing Git credentials, and check
that HEAD is the PR head. Require the same tools as above; no read token
is needed for public downloads. Keep secrets unavailable to fork builds.
Keep publishing credentials out of this workflow entirely.

The [Script Step](https://github.com/bitrise-steplib/steps-script)
uses [Bitrise environment variables](https://docs.bitrise.io/en/bitrise-ci/references/available-environment-variables)
and copies the offline full report as snapbento.html plus compact HTML
and JSON to BITRISE_DEPLOY_DIR. The [deploy step](https://github.com/bitrise-steplib/steps-deploy-to-bitrise-io)
uploads that directory to build artifacts with the public page disabled.
Use a dedicated deploy directory or check its other contents first.

Optionally run the following in a **separate trusted publisher** on a
clean machine with a trusted v0.1.5 bnt install. Download only snapbento-pr.html from the
successful build as data. Supply REPO (owner/name), PR number and HEAD_SHA
from verified build and PR metadata, and GH_TOKEN with Pull requests write
only on that consumer repository. Verify the build belongs to this PR head
before handing it to the publisher. Never source build output.

```bash
set -euo pipefail
bnt publish --repo "$REPO" --pr "$PR" --head "$HEAD_SHA" --html snapbento-pr.html --same-repo-only
```

The Android shell commands were exercised locally on macOS. Hosted Bitrise,
the consumer runner still needs a live trial
with a published version. The repository's own PR smoke test uses synthetic
images on GitHub Actions.

## Publish with bnt

Use the trusted v0.1.5 release and pin and verify its binary in
a separate publishing job. Keep the build job read-only. Verify the build's
repository, PR number and full 40-digit head SHA from trusted metadata.
Download only the matching preview as data into a clean directory. Never
run a PR-controlled binary, workflow or script with the write token.

Give just the publish step an explicit `GH_TOKEN` (preferred) or
`GITHUB_TOKEN` environment variable with **Pull requests: write** on
the target repository. No gh, jq or saved login is needed.

```sh
bnt publish --repo "$GITHUB_REPOSITORY" --pr "$PR" --head "$HEAD_SHA" \
  --html review/pr.html --name snapbento
```

For same-repository PRs only, append `--same-repo-only` once your pinned
publisher lists it in `bnt publish --help` (v0.1.5 or later). Leave it off with v0.1.4 and older.
Keep the workflow’s fork guard and the separate trusted publisher.

The flag reuses both PR responses. Before upload and after read-back,
`head.repo` and `base.repo` must have the same positive ID and both
`full_name` values must match the target (case-insensitive). Missing data,
a rename to a different name or an ID change fails the check. No extra
token or API call is needed. Without the flag, fork PRs remain eligible.

このオプションはアップロード前と読み戻し後にリポジトリを確認します。
確認できない場合はエラーになります。公開後のエラーでは成果物が残ることがあります。

Both `--repo` and `--name` above show their defaults. Names start with an
ASCII letter or digit, allow letters, digits, dots, underscores and hyphens,
and must fit in 231 characters. All-digit names identify artifact numbers
and are rejected. Use a regular UTF-8 .html file up to 1 MiB (1048576 bytes). Review
what it contains before sharing. The CLI sends the file unchanged as
embedded HTML without executing it. Keep the full offline report separately.

The CLI checks the open PR head before writing, pins the artifact to that
commit, then reads it back by number and checks its name, type, HTML and
commit before checking the open PR head again. A failure after upload can
leave an artifact associated with the original commit. Inspect the PR and
build provenance before retrying. Regenerate the preview if the head moved.
