---
version: alpha
name: SnapBento Visual Review (Sidebar Split-Pane)
description: >-
  Light, friendly, high-clarity visual regression review system for SnapBento,
  adapting the polished SnapBento token system into a left-sidebar
  anchor-navigation workspace where all included previews remain continuously visible.
---

# SnapBento Visual Review Design System

SnapBento's review report is an offline, self-contained visual inspection tool used in pull requests and local engineering workflows. Its aesthetic is **air-light, approachable, and precision-focused**: rooted in nani.now's friendly rounded geometry, now paired with the user-selected GitHub Primer-inspired neutral palette so the user's screenshots (Before / After / Diff) remain the undisputed focal point.

## Baseline Token Extraction (v0.1.1)

Extracted from `review.html` on `main` prior to refinement:

- **Canvas**: `#edf7ff` (`--sky`)
- **Surface**: `#ffffff` (cards, active buttons, search input)
- **Soft Surface**: `#f2f6f9` (`--soft`, figcaption headers, button hover)
- **Control Track**: `#dfeefa` (`.langs` segmented switcher background)
- **Border**: `#e1eaf0` (`--line`, figure frame border)
- **Primary Ink**: `#101c26` (`--ink`)
- **Muted Ink**: `#536572` (`--muted`)
- **Accent**: `#00649e` (`--blue`), soft tint `#e6f5ff`, focus ring `#0773bd`, brand mark `#169ce5` / `#a9eaff`
- **Diff Indicator**: `#f0215c` (changed pixel highlight dot)
- **Danger / Error**: `#982041` on `#fff1f4`
- **Shadow**: `0 2px 9px -1px #00142814` (`--lift`)
- **Typography**: `16px/1.6 system-ui, "Hiragino Sans", "Yu Gothic UI", sans-serif`; `h1` `clamp(22px, 3vw, 30px)`, `h2` `18px`, metadata `14px`, counts/badges `13px`.

## 1. Color Tokens

The selected palette uses a cool neutral canvas, white surfaces and blue accents inspired by [Primer functional colors](https://primer.style/product/primitives/color/). Semantic diff pink and error red remain distinct. Relevant text/background pairs meet at least 4.5:1 contrast; muted ink remains highly legible. The actual pixel diff data and all layout, motion and interaction mechanics remain unchanged.

```yaml
colors:
  canvas: "#f6f8fa"
  surface: "#ffffff"
  surfaceSoft: "#f6f8fa"
  surfaceFrame: "#fbfcfd"
  controlTrack: "#eaeef2"
  border: "#d0d7de"
  borderSubtle: "#d8dee4"
  borderStrong: "#afb8c1"
  ink: "#1f2328"
  muted: "#59636e"
  accent: "#0969da"
  accentSoft: "#ddf4ff"
  accentBorder: "#a6d7f8"
  focus: "#0969da"
  diff: "#ba174d"
  diffSoft: "#ffeff3"
  diffBorder: "#efc6d0"
  danger: "#a40e26"
  dangerSoft: "#ffebe9"
  dangerBorder: "#ffc1c0"
  brandPrimary: "#0969da"
  brandHighlight: "#b6e3ff"
```

## 2. Typography

Zero external web fonts are loaded so PR reports remain 100% offline and self-contained. The system stack prioritizes crisp Japanese/Latin harmony (`Hiragino Sans`, `Hiragino Kaku Gothic ProN`, `Yu Gothic UI`, `BIZ UDPGothic`, `Noto Sans JP`), uses `font-feature-settings: "palt" 1` on headings for balanced Japanese kerning, and enforces `tabular-nums` for pixel counts, percentages, and image dimensions.

Body copy adheres to a disciplined 3-size scale (`heading`, `body`, `sm`) below the page `h1` and brand wordmark, with no text smaller than `13px`.

```yaml
typography:
  brand:
    fontFamily: system-ui, -apple-system, "Hiragino Sans", "Hiragino Kaku Gothic ProN", "Yu Gothic UI", sans-serif
    fontSize: 21px
    fontWeight: 750
    lineHeight: 1.2
    letterSpacing: -0.04em
  h1:
    fontFamily: system-ui, -apple-system, "Hiragino Sans", "Hiragino Kaku Gothic ProN", "Yu Gothic UI", sans-serif
    fontSize: clamp(22px, 2.8vw, 30px)
    fontWeight: 700
    lineHeight: 1.32
    letterSpacing: -0.025em
  heading:
    fontFamily: system-ui, -apple-system, "Hiragino Sans", "Hiragino Kaku Gothic ProN", "Yu Gothic UI", sans-serif
    fontSize: 17px
    fontWeight: 650
    lineHeight: 1.4
    letterSpacing: -0.015em
  body:
    fontFamily: system-ui, -apple-system, "Hiragino Sans", "Hiragino Kaku Gothic ProN", "Yu Gothic UI", sans-serif
    fontSize: 15px
    fontWeight: 400
    lineHeight: 1.55
    letterSpacing: 0em
  sm:
    fontFamily: system-ui, -apple-system, "Hiragino Sans", "Hiragino Kaku Gothic ProN", "Yu Gothic UI", sans-serif
    fontSize: 13.5px
    fontWeight: 500
    lineHeight: 1.45
    letterSpacing: 0em
```

## 3. Spacing & Radii

Consistent outer geometry (`24px` cards, `14px` screenshot frames, `14px` controls, `99px` filter pills) creates a nested, friendly bento-box rhythm without heavy card-in-card clutter.

```yaml
spacing:
  xs: 4px
  sm: 8px
  md: 14px
  lg: 20px
  xl: 28px
  pageInline: clamp(14px, 4vw, 44px)
  cardPad: clamp(16px, 2.2vw, 24px)

rounded:
  sm: 8px
  md: 12px
  lg: 14px
  xl: 22px
  pill: 99px
```

## 4. Motion

Transitions are brisk, tactile, and explicit (never `transition: all`), honoring `@media (prefers-reduced-motion: reduce)`.

```yaml
motion:
  fast: 150ms cubic-bezier(0.22, 1, 0.36, 1)
  normal: 200ms cubic-bezier(0.22, 1, 0.36, 1)
```

## 5. Component Principles

- **Header & Language Switcher**: Single-line desktop header with the SnapBento bento-mark wordmark and the segmented `日本語 / English` control on the right. An explicitly supplied custom report title is retained; default title, scope and explanatory banner are omitted.
- **Left Sidebar (`aside.sidebar`)**: Sticky, independently scrolling navigation rail (`clamp(272px, 26vw, 340px)`) housing the search input, status filter pills with `tabular-nums` counts, and anchor-linked preview rows with status dots, preview names, and percentage deltas. Search and status filters narrow only the sidebar list; tapping an item scrolls the main pane smoothly (respecting `prefers-reduced-motion`) to that preview and updates `aria-current`. In compact PR reports (`pr.html`), unchanged items without embedded images are omitted from the clickable list and replaced with a truthful omitted-count notice.
- **Content Stream (`main.stage`)**: Always renders all included previews in deterministic order (never hidden by sidebar filters), without top Previous/Next pager controls. Each article includes `scroll-margin-top`, status badge, pixel delta, collapsible `Preview ID`, and Before/After/Diff frames.
- **Screenshot Frames (`figure`)**: Friendly rounded outer frame (`14px`) with a dedicated `figcaption` header bar (`border-bottom: 1px solid var(--border-subtle)`), inner padding (`8px` side/bottom) around square-cornered images so **every original screenshot and diff pixel remains 100% visible and unclipped**, subtle checkerboard backing for transparent PNGs, and a soft rose-tinted frame accent on `Diff` panels so changed-pixel maps stand out naturally.
- **Zoom Lightbox (`dialog`)**: High-clarity modal with subtle backdrop blur, sticky Close button, square-cornered full-resolution image (no `border-radius` clipping), and keyboard (`Enter`/`Space`/`Escape`) support.
- **Responsive Breakpoints**: Desktop (`1280px`) two-column layout; Foldable/Tablet (`700px`) and Mobile (`390px`) single-column layout with a sticky `Previews` toggle bar that opens the sidebar list, closes it upon selection while scrolling to the target preview without jumping focus back to the top, and horizontal scroll-snap screenshot comparison on narrow viewports (`<= 680px`).
