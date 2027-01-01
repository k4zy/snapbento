# SnapBento color exploration (not production)

Six previews compare the current water-blue design with five original palette studies inspired by Notion, GitHub, Google, Apple and Cloudflare. They all use the accepted minimal-header + continuous-scroll sidebar layout and the same real Now in Android result (5 changed, 46 unchanged). Only color tokens, shadow hue and the SnapBento icon fills change; no external logos, assets, libraries or UI layout changes. The pink pixel-diff image data remains unchanged. These are independent design explorations, not brands' official palettes or endorsements.

## Reference / direction
- Notion: [official page customization guide](https://www.notion.com/help/customize-and-style-your-content), [brand context](https://www.notion.com/de/blog/the-thinking-behind-our-latest-brand-campaign) — warm grayscale, restrained emphasis.
- GitHub: [Primer functional color tokens](https://primer.style/product/primitives/color/) — cool gray, white, accessible blue.
- Google: [Material 3 color roles](https://m3.material.io/styles/color/the-color-system/) — light tonal surfaces and blue container.
- Apple: [HIG Color](https://developer.apple.com/design/human-interface-guidelines/color/) — neutral silver, system-like blue.
- Cloudflare: [Thinking about color](https://blog.cloudflare.com/thinking-about-color/) — warm amber with accessible darker orange.

## Reproduce
Run `bnt compare -out review BASELINE CURRENT`, then `python3 docs/palette-exploration/render-palettes.py review/pr.html previews` (or use index.html for the full report). The generator changes only the CSS before the closing style tag and ensures each PR preview is below 512KiB. No production template or CLI changes in this experiment. All five palettes passed text/selection/difference contrast checks at 4.5:1 or better on relevant solid background pairings, focus/icon >=3:1; the actual NIA HTML for all six rendered at 1280 and 390 px and supported selection, scroll and zoom without page errors or overflow. Select a palette before changing the production tokens.
