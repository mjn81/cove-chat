# @cove/icons

The Cove icon pack: two styles, one source of truth, four outputs.

- **standard** (the default): Lucide's stroke icons (ISC, see `NOTICE`) for the same 187 names. Strokes are kept: `stroke=currentColor`, width 2, round caps/joins; `strokeWidth` and `absoluteStrokeWidth` work like lucide-react.
- **doodle**: the hand-drawn filled outlines (everything below describes how they are made).

Every output exists for both styles. Standard files are `svg/standard/<id>.svg`, `ic_cove_std_<id_snake>.xml`, `CoveStandardIcons.<Pascal>`.

| Output | Where | Use |
| --- | --- | --- |
| SVG | `svg/<id>.svg` | 24x24, `fill="currentColor"`, one filled path each |
| React | `src/` (`IconSend`, ...) | tree-shakeable ESM, typed, `sideEffects: false` |
| Android drawables | `client-android/app/src/main/res/drawable/ic_cove_<id_snake>.xml` | VectorDrawable, tinted by `?attr/colorControlNormal` |
| Compose | `client-android/app/src/main/java/com/cove/chat/ui/icons/CoveIcons.kt` | `CoveIcons.Send` (`ImageVector`, built once, cached) |

Review everything at `branding/icons/preview.html` (every icon at 16/20/24/32 px, light/dark, RTL toggle).

## Build

```
pnpm install
pnpm build      # regenerate every output (node scripts/build.mjs)
pnpm test       # outputs are up to date + tsc + render checks
node scripts/coverage.mjs   # every lucide-react / Material icon the apps use is mapped
```

Set `npm_config_manage_package_manager_versions=false` if pnpm complains about the packageManager field.

The build is deterministic: `pnpm check` fails when anything generated is stale, so CI can guard it.

## How the art is made

- `branding/icons/source/sheet-*.svg` are the Recraft vector sheets (4x4 grids, see `NOTES.md` there). `scripts/extract.mjs`
  splits them into cells; each cell is composed (ink united, white holes subtracted), scaled to a 20 px box
  (2 px padding), and thickened/thinned to a consistent ~1.75 px visual stroke (a few busy icons use 1.2-1.6, see `TW`
  in `scripts/icons.mjs`). Rotated/mirrored variants (arrows, chevrons, forward, login, end-call, more-vertical...) come from the same cells.
- `scripts/hand.mjs` holds the icons authored by hand (centre-lines at 1.75 px with round caps, the same low-frequency wobble)
  where a sheet was wrong or missing. The output is flattened to one filled path, optimised with svgo (multipass, 2 decimals).
- `scripts/icons.mjs` is the registry (id, source cell, options, direction flag); `scripts/mapping.mjs` maps lucide/Material names.

## React

```tsx
import { IconSend, IconBell } from '@cove/icons'
<IconSend size={18} className="text-muted" />            // decorative: aria-hidden
<IconBell aria-label="Notifications" />                   // exposed to screen readers
<IconBell title="Notifications" />                        // renders <title>
```

Props match how lucide-react is used in client-web: `size` (default 24), `className`, `color` (fill, default `currentColor`), any SVG prop, `ref`.
`strokeWidth` / `absoluteStrokeWidth` are accepted and ignored. Per-icon modules are also importable: `@cove/icons/icons/send`.

Directional icons (arrows, chevrons, send, reply, list, login...) mirror in RTL via one CSS variable. Add once to the app CSS:

```css
[dir='rtl'] { --cove-dir: -1; }
```

## Switching style

React: every `IconX` renders the active style; both paths live in each icon's module, so tree-shaking still drops unused icons.

```ts
import { setCoveIconStyle } from '@cove/icons'
setCoveIconStyle('doodle') // or 'standard' (default); mounted icons update
```

Android (generated; the pack touches no app UI): `CoveStyledIcons.Send` returns the standard or hand-drawn ImageVector from `LocalCoveIconStyle`.

```kotlin
CompositionLocalProvider(LocalCoveIconStyle provides if (handDrawn) CoveIconStyle.Doodle else CoveIconStyle.Standard) {
    Icon(CoveStyledIcons.Send, contentDescription = null)
}
```

XML users pick `ic_cove_std_send` or `ic_cove_send` themselves. `CoveIcons` (doodle) and `CoveStandardIcons` stay usable directly.

## Android

```kotlin
Icon(CoveIcons.Send, contentDescription = null)              // preferred: no XML inflation
Icon(painterResource(R.drawable.ic_cove_send), contentDescription = null)
```

Directional icons are `autoMirrored` in both forms. XML icons tint via `?attr/colorControlNormal`.

## Name mapping

`mapping.json` is the table for the later swap, applied mechanically:

- `lucide`: lucide-react export -> Cove id (`"Trash2": "trash"`)
- `material`: Material icon name without style prefix -> Cove id (`"Schedule": "clock"`). `"Filled.PlayArrow"`, `"Filled.Bookmark"`, `"Filled.Circle"` map to the filled glyphs (`play-filled`, `bookmark-filled`, `dot`).
- `icons`: Cove id -> `react` component, `svg` path, `drawable` name, `kotlin` property, `directional` flag

Component name = `Icon` + PascalCase(id); drawable = `ic_cove_` + snake_case(id); Kotlin = PascalCase(id).
A few lucide/Material names share one Cove icon (for example `Send` and `SendHorizontal`, `Globe` and `Public`).
