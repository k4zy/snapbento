# Maestro snapshots

Use a stable suite name per flow and device configuration. Each expected PNG
path becomes a case-sensitive ID, independent of the run directory. Keep the
inventory in version control alongside the flow. Review changes to either
together, since removing an expectation and its image allows a deletion.

## Run a trusted flow

Pin [Maestro CLI 2.0.10](https://github.com/mobile-dev-inc/Maestro/releases/tag/cli-2.0.10)
on PATH. Use an isolated test device with a demo app installed. For example,
save this flow as shop.yaml, adapting the app ID and text to your fixture.

```yaml
appId: dev.example.shop
---
- launchApp
- assertVisible: "Catalog"
- takeScreenshot: catalog
- tapOn: "Basket"
- assertVisible: "Empty basket"
- takeScreenshot: basket
```

```sh
mkdir -p local-runs
bnt maestro -suite shop-pixel-en -flow shop.yaml -device emulator-5554 \
  -expect catalog.png -expect basket.png -out local-runs/candidate
```

Use a new output name each time. SnapBento invokes Maestro directly with
the supplied device and flow, a fresh test output directory and separate
debug output. SnapBento disables Maestro CLI analytics for its subprocess only. Keep the entire local-runs directory private and ignored by
Git. Hidden sibling directories named .maestro-run-* retain raw screenshots,
commands and runner.log, which may contain secrets.

Use unique relative [takeScreenshot](https://docs.maestro.dev/reference/commands-available/takescreenshot)
names without extensions in YAML. Include .png in each -expect. The
[pinned runner](https://github.com/mobile-dev-inc/Maestro/blob/cli-2.0.10/maestro-cli/src/main/java/maestro/cli/runner/MaestroCommandRunner.kt)
places these under screenshots/ in the
[test output directory](https://docs.maestro.dev/maestro-flows/workspace-management/test-reports-and-artifacts).
SnapBento checks the final files. It cannot detect an earlier write overwritten
by the flow or sandbox Maestro commands. Review all scripts, subflows and
expanded paths for writes outside the output directory before running.

## Import an existing run

No Maestro installation, Gradle or device is needed for import. Point -from
directly at one screenshots directory. Use -passed only after verifying that
the run succeeded and started with fresh output. Files alone cannot establish
success or freshness. For example, after a successful run with
`maestro test --test-output-dir=run42 shop.yaml`, use

```sh
bnt maestro -suite shop-pixel-en -from run42/screenshots -passed \
  -expect catalog.png -expect basket.png -out local-runs/imported
```

Nested paths like en/home.png and ja/home.png remain distinct. Use trusted
parent directories and a stationary source tree. Missing, extra, invalid or
aliased PNGs, symlinks in the tree, duplicate expectations, an unconfirmed
import and runner failures produce a nonzero exit and an incomplete manifest.
Keep only successful snapshots. The usual image and comparison budgets apply.

## Review against Git

For the first baseline, inspect a successful candidate and copy its manifest
and images into a new tracked directory. Check screenshots for sensitive data.

```sh
mkdir -p snapshots
cp -R local-runs/candidate snapshots/shop
git add snapshots/shop
```

After committing the baseline and capturing a new candidate as local-runs/next,
run the following from the repository root.

```sh
bnt compare -git HEAD -out local-runs/review snapshots/shop local-runs/next
```

Open local-runs/review/index.html. Keep the same suite name for both inputs.
