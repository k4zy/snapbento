# SnapBento visual review — design exploration

Five comparable concepts using the same actual Now in Android capture: 51 previews, 5 changed and 46 unchanged. This is an experiment, separate from the shipped renderer. Do not merge before selecting a direction.

| ID | Concept | Workflow |
|---|---|---|
| A | Edition | Editorial numbered comparisons |
| B | Workbench | Master/detail review rail |
| C | Contact Sheet | Scan images first, open detail |
| D | Focus | One change at a time with keyboard navigation |
| E | Notebook | Expand/collapse review entries |

Baseline: the existing v0.1.1 review uses light blue tokens, rounded cards, side-by-side comparison, search and filters. All five retain accurate metadata and real screenshots, while rethinking rhythm and hierarchy. Each variant has its own DESIGN.md. The compact HTML embeds downsampled images (all 51, including all 15 changed before/after/diff images); full HTML preserves original image dimensions.

## Applied guidance

- [Gemini frontend design](https://github.com/google-gemini/demolab/blob/main/skills/gemini-frontend-design/SKILL.md): layout and density fit a functional review tool; actual screen content immediately visible, deliberate palette, typography and restrained chrome.
- [DESIGN.md specification](https://github.com/google-labs-code/design.md/blob/main/docs/spec.md) and [extract-design-md](https://github.com/google-labs-code/stitch-skills/blob/main/plugins/stitch-design/skills/extract-design-md/SKILL.md): extract current visual language and record each new direction as tokens plus rationale.
- [Enhance prompt](https://github.com/google-labs-code/stitch-skills/blob/main/plugins/stitch-utilities/skills/enhance-prompt/SKILL.md): distinguish structure and functional intent instead of vague visual adjectives.
- [Modern Web Guidance](https://github.com/GoogleChrome/modern-web-guidance/blob/main/skills/modern-web-guidance/SKILL.md) and [a11y debugging](https://github.com/ChromeDevTools/chrome-devtools-mcp/blob/main/skills/a11y-debugging/SKILL.md): native dialog/details, keyboard controls, focus indicators, labels, flexible grids, contrast and responsive checks. Guidance consulted as source text; no external skill installer, Stitch, or DevTools MCP used.

## Build

Use Node.js with Playwright installed in an isolated test environment and set CHROME to the local Chromium executable:

`node prototypes/build.cjs PATH_TO_FULL_NIA_REVIEW PATH_TO_OUTPUT`

This expects the actual 51-item reference report (results.json and index.html). No generated embedded assets are committed. Compact and full reports are standalone/offline; no network calls.

## Validation

Chromium offline, at widths 1280, 700, 390: all 15 renders successful, no page error, no viewport overflow; verified image decoding, 51/5/46 counts, Japanese/English, status filter, empty search, zoom dialog and Escape. Verified each variant's principal interaction. Primary, muted, accent text on surface meet 4.5:1 contrast. Native Windows/Safari accessibility audit and actual PR viewer rendering not yet verified. Selection is pending; no production renderer changes.
