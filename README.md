# SnapBento

Compare Android Compose previews or PNG directories in one offline HTML report.
Go 1.25+ and the standard library. Git is needed for ref baselines. No dedicated screenshot tests or running emulator for the Android example.

## Install

macOS / Linux (no GitHub account required for public releases):

```bash
curl -fsSL https://github.com/k4zy/snapbento/releases/download/v0.1.5/install.sh | bash -s -- --version v0.1.5
export PATH="$HOME/.local/bin:$PATH"
bnt --version
```

[Download macOS, Linux or Windows binaries](https://github.com/k4zy/snapbento/releases).
See [installation and verification](docs/install.md).

## Capture your app

From a trusted Android project root with Android CLI 1.1.17205650 and
its preview and Gradle packs, JDK 21 and the project SDK on a prepared
machine, run the installed binary (or put a local Go build on PATH).

```sh
bnt --version
bnt capture -target :app@debug -out candidate
# With snapshots already tracked at the branch point
bnt compare -git origin/main -merge-base snapshots candidate
```

[Set up a baseline, GitHub Actions or Bitrise](docs/ci.md), including
installation from the public release. See
[installation and compatibility](docs/install.md) for the `snapbento` alias
and v0.1.0 pins. Capture calls Android directly for one list and one batch render. It needs neither Python nor an emulator.
Only use a successful capture with `Complete: true` as a baseline.

## Try it

```sh
go test ./... && go vet ./...
go build -o bnt .
./bnt compare testdata/before testdata/after
# Open review/index.html locally
./bnt compare -git HEAD -out direct testdata/before testdata/after
./bnt compare -git origin/main -merge-base -out fork snapshots candidate
```

Each output directory must be new. The last command assumes a tracked
`snapshots/` tree at the common ancestor of origin/main and HEAD and a local
`candidate/` directory. Fetch enough history first. Use a branch, tag or commit
ID and a repository-relative baseline directory. Git reads regular blobs without
checking out files or invoking a shell. Branch storage works through refs.
For Maestro flows or saved screenshots, see [Maestro snapshots](docs/maestro.md).
Cloud storage is outside this MVP.

For the first snapshot commit, check the path carefully and opt in explicitly.

```sh
./bnt compare -git origin/main -merge-base --allow-missing-baseline -out initial snapshots candidate
```

Only a directory absent at the resolved commit counts as an empty baseline.
A typo can also name an absent directory. A complete, valid candidate supplies
the scope and all its previews appear as New. Both reports show a notice and
`results.json` includes `"BaselineMissing": true`. Omit `-merge-base` to check
the named commit directly. The option requires `-git`. Without it, missing
directories fail as usual. Ref or history errors, non-directory components,
invalid snapshots and incomplete captures still fail.

## Reading the report

Both HTML files work offline. By default a Japanese browser opens the report
in Japanese and other browsers use English. Choose 日本語 or English to switch
without resetting the query or status filter. Use `compare -lang ja` or
`-lang en` to set the initial language explicitly. Without JavaScript, the
static comparison uses that language (English for `auto`). Add `-title-ja`
alongside `-title` for a Japanese version of your heading. IDs, scope,
raw diagnostics, CLI output and comparison results stay unchanged. The
PR render statistics reflect the size of the localized HTML.

Search by name or ID. Swipe across tiles on narrow screens. Press Enter or
Space on an image to enlarge it and Escape to return. Pink marks changes.
In pr.html, dimensions refer to the source images. Open the full index.html
for original pixels and unchanged images.

## Android

From an Android-ready shell with Go, Bash, Android CLI preview packs,
SDK 37.0, build tools 36.0.0 and JDK 21, run the command below.
Pin Android CLI 1.1.17205650 to reproduce the measurements. Use only
trusted Android projects because the build executes project code.

```sh
bash examples/nia/run.sh /tmp/new-nia-run
```

Optionally pass a local NIA repository as the second argument. The script creates a fresh
clone, switches to [Now in Android 2982e63](https://github.com/android/nowinandroid/tree/2982e63cb691ad49cd009aab43dc206fee6699c2),
captures the dependency graph of :core:ui@demoDebug, applies [two UI edits](examples/nia/ui.patch)
and repeats the capture. Upstream source, patch context and resulting previews
come from the Android Open Source Project under [Apache 2.0](https://github.com/android/nowinandroid/blob/2982e63cb691ad49cd009aab43dc206fee6699c2/LICENSE).
On macOS arm64 with Android CLI 1.1.17205650 we saw 31 distinct methods, 51
images, five changed and 46 equal. Device, fonts, time and tools may affect results.

For manual import of existing Android CLI data, for each
new snapshot directory, save successful Android CLI list JSON as list.json,
render all listed FQNs in one invocation into images/, save render.json,
then run `bnt android :module@variant DIR` before moving the folder.
Import validates each PNG before declaring a capture complete. Use exact
path spelling and a separate regular file for each preview. Import and
comparison reject missing files and aliases, including hard links across
manifest rows. Distinct files may contain identical pixels.
The resulting manifest.json and images/ are portable. Keep raw JSON and logs
out of Git and shared reports as they may contain local paths.

The scope is the requested module and variant. Use identical enumeration flags
on both sides. For --all, the root target identifies the dependency graph.
Each method uses the sorted annotation/provider set, opaque preview ID and
numeric image suffix. Duplicate conditions, duplicate rows, gaps, missing
results and render errors invalidate the inventory. A changed annotation set
can re-key every row in a method. Provider values are positional. Reordering
can look like changes and missing provider rows require review. A successful
list that silently omits an entire method cannot be distinguished from removal.
Pin the CLI and compare complete captures from the same environment.

## Data contract

A plain PNG tree asserts a complete inventory keyed by relative paths. An empty
tree requires an explicit manifest. Other adapters can write a manifest.json
at the input root instead, using stable unique IDs and relative PNG paths.

```json
{"Scope":"app@debug","Complete":true,"Items":[{"ID":"home/light","Path":"home.png"}]}
```

Set Complete to false on partial capture. Failed items can carry an Error string.
Unpaired rows become errors if either side is incomplete or invalid.
Differences exit 0. Invalid input or generation errors exit 1. Inspect results.json
for per-card counts, percentages and dimensions. The comparison uses exact 8-bit
RGBA values, ignoring RGB at zero alpha. Missing pixels count as changes over
the top-left aligned union. No perceptual tolerance or color profile conversion.

## Review and CI

- index.html embeds full PNGs and diff masks. Equal pairs share one image.
- pr.html omits equal images, keeps original metrics and can use smaller JPEGs
  (320 × 700 bounding box, white matte). Every other card keeps its sidebar link
  and metadata. A notice on each skipped card points to index.html.

  ```sh
  bnt compare --pr-max-images 12 --pr-max-bytes 524288 \
    --pr-priority 'Checkout' --pr-priority 'Cart|Basket' before after
  ```

  For sharper PR images, use a build whose `bnt compare -help` lists
  `--pr-max-width` (these options are unavailable in v0.1.5).

  ```sh
  bnt compare --pr-max-width 640 --pr-max-height 1400 --pr-jpeg-quality 90 before after
  bnt compare --pr-original-images -out native before after
  ```

  JPEGs fit within the requested width and height (1–8192 pixels each,
  defaults 320 and 700) without upscaling. Quality ranges from 1 to 100
  (default 72). A PNG of 10,000 bytes or less, or one no larger than its
  JPEG, stays at native size even outside those bounds. `--pr-original-images`
  skips JPEG conversion entirely and preserves the exact PNGs from index.html,
  including diff masks. JPEG settings are still validated. Higher settings
  can fit fewer cards. The selector skips groups that exceed the budget
  without reducing quality. Captions and metrics always use source dimensions.

  Repeat `--pr-priority` with Go regular expressions matching any part of a
  preview ID. The first matching pattern wins. Unmatched IDs come last.
  Within each group the order is changed, new, deleted, then error, with
  ties by ID. This affects image selection only. If a group of images
  cannot fit, selection continues with the next card. A changed card
  needs three slots for before, after and diff. The default image limit
  is 0 (unlimited within the byte budget).

  `--pr-max-bytes` caps the complete HTML file, including markup and
  inline images. The default and maximum are 1048576 bytes (1 MiB).
  In a live PR Artifact API test (2027-01-01), an exact 1048576-byte
  ASCII HTML body was accepted and 1048577 bytes were rejected with HTTP 422.
  Choose a smaller number for tighter bandwidth or platform constraints.

  In results.json, `PR` records `MaxBytes`, `MaxImages`, `BodyBytes` and
  eligible, included and omitted counts (e.g. `EligibleCards`,
  `IncludedImages`, `OmittedImages`). Only non-unchanged cards with
  pictures are eligible. `OmittedUnchanged` counts unchanged cards separately.
  If metadata alone exceeds the limit, compare returns an error and leaves
  index.html and results.json intact with `PR.BodyBytes` set to 0.
- Each input supports 500 images, 2,000 files and 4 MiB JSON. PNG limits are
  16 MiB, 8192 px per side and 12 MP each. Both sides share 250 MP and 48 MiB
  of compressed input. Diff canvas limit is 16 MP, encoded image budget 96 MiB.
  Use dedicated snapshot directories without symlinks. Review content before sharing.
- [CI](.github/workflows/review.yml) runs tests and compares synthetic phone
  fixtures. The standard Actions artifact full-review contains both reports
  and JSON for download. A separate same-repo job uses pull-requests write
  to publish pr.html as a [PR artifact](https://docs.github.com/en/rest/pulls/artifacts)
  and compares its readback to the request. For Android projects use the
  [consumer examples](docs/ci.md).
  This example trusts same-repo contributors who can change the workflow
  and the uploaded HTML. For untrusted branches, require approval and a
  trusted publishing workflow. Never run PR code with publish credentials.

### Publish a PR preview

With a trusted build that includes `bnt publish`, set `GH_TOKEN` or
`GITHUB_TOKEN` with **Pull requests: write** on the target repository.
Use the full head SHA of the build that produced the report.

```sh
bnt publish --repo owner/name --pr 123 --head "$HEAD_SHA" --html review/pr.html
```

The command checks the open PR head, uploads the preview, verifies its
contents and checks the head again before printing the artifact URL.

Add `--same-repo-only` to reject fork PRs without another API call.
Omit it to allow forks when permissions permit.

同じリポジトリ内の PR にだけ公開するには `--same-repo-only` を指定します。
フォーク判定のために別途 `gh api` を呼び出す必要はありません。

Run `bnt publish --help` for defaults. See the [trusted publisher
example](docs/ci.md#publish-with-bnt) before enabling writes in CI.

## License

[MIT](LICENSE). The [Now in Android example](examples/nia/NOTICE) retains its upstream Apache-2.0 license.
