# SnapBento

Compare Android Compose previews or PNG directories in one offline HTML report.
Go 1.25+ and the standard library. Git is needed for ref baselines. No dedicated screenshot tests or running emulator for the Android example.

## Install

macOS / Linux (no GitHub account required for public releases):

```bash
curl -fsSL https://github.com/k4zy/snapbento/releases/download/v0.1.3/install.sh | bash -s -- --version v0.1.3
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
Cloud storage and Maestro capture are outside this MVP.

## Reading the report

Both HTML files work offline. By default a Japanese browser opens the report
in Japanese and other browsers use English. Choose 日本語 or English to switch
without resetting the query or status filter. Use `compare -lang ja` or
`-lang en` to set the initial language explicitly. Without JavaScript, the
static comparison uses that language (English for `auto`). Add `-title-ja`
alongside `-title` for a Japanese version of your heading. IDs, scope,
raw diagnostics, CLI output and results.json stay unchanged.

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
  (320 × 700 bounding box, white matte). Above a conservative 512 KiB budget
  it explicitly falls back to text. Oversized summaries fail after full output.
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

## License

[MIT](LICENSE). The [Now in Android example](examples/nia/NOTICE) retains its upstream Apache-2.0 license.
