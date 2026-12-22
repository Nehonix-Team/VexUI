# VexUI Roadmap

## Vision

**VexUI** aims to be the go-to native UI component library for **GoVex** — inspired by the simplicity and semantic clarity of **daisyUI**, while staying **100% faithful to GoVex's Go-first philosophy**:

- Zero Node.js, zero npm, zero bundler, zero external CSS files.
- **100% `govex/styles`** (typed Go structs, deterministic hashed classes, automatic deduplication).
- Accessible, responsive, dark-mode-ready components shipped as a tree-shakable GoVex extension (`govex add`).

Just as importantly, VexUI serves as a **real-world stress test for `govex/styles`**. Every workaround, missing typed field, selector limitation, bundle/stylesheet size issue, or ergonomic friction discovered while building VexUI will be documented and turned into actionable improvements for GoVex itself.

---

## Core Constraint: 100% `govex/styles`

| Rule | Meaning |
| --- | --- |
| No external `.css` files | All component styling lives in Go using `govex/styles`. |
| No `@style(...)` blocks | Forces every styling need to go through the typed engine so gaps stay visible. |
| Document every `Extra` usage | Whenever `Extra map[string]string` is required, record the missing typed CSS field as a candidate improvement for `govex/styles`. |
| Document every selector workaround | Note anything that cannot be cleanly expressed with `Hover`/`Focus`/`Active`/`Disabled`/`Dark`/`Rules`/`Container`. |

---

## Phases & Milestones

### Phase 0 — Foundations & Specification *(Current)*
- [x] Define vision, constraints, and contribution workflow (`README.md`, `ROADMAP.md`, `CONTRIBUTING.md`, `LICENSE`).
- [ ] Agree on extension naming, alias (`vexui`), and Go module path.
- [ ] Design the `theme` token schema (colors, spacing, radii, typography, shadows, dark mode).
- [ ] Define the component API conventions (prop naming, `variant`, `size`, `children`, `disabled`, accessibility defaults).
- [ ] Scaffold `_mod.gox`, `entry.gox`, and minimal demo/playground app.

### Phase 1 — Core MVP (`v0.1.0`)
The smallest cohesive set of components needed to build real GoVex apps and validate `govex/styles` end-to-end:

- **Theme engine**
  - Default `Light` and `Dark` (`body.dark`) token sets.
  - Typed `Theme` struct & helpers to override colors, radii, and spacing cleanly.
  - Shared focus-ring, reduced-motion, and keyframe definitions.
- **Actions**
  - `Button` (`primary`, `secondary`, `ghost`, `outline`, `danger`; sizes `sm`/`md`/`lg`; `disabled`, `loading`)
- **Data Display**
  - `Badge` (semantic variants & sizes)
  - `Alert` (`info`, `success`, `warning`, `error`)
  - `Card` (title, body, optional actions/children)
- **Forms**
  - `Input` (label, error/help text, `bind` / `bind:live` compatibility)
  - `Checkbox` (accessible label, checked state)
  - `Select` (typed options, accessible label)
- **Layout**
  - `Container`, `Stack`, `Divider`
  - `Navbar` (brand, links, actions slot)
- **Verification**
  - Zero errors and zero warnings from `govex check` across all components.
  - Works in SSR, live WebSocket updates, and `govex build`.
  - First report of `govex/styles` limits discovered during MVP.

### Phase 2 — Essential App Components (`v0.2.0`)
Expand coverage for dashboards, CRUD apps, and landing pages:

- **Actions**: `IconButton`, `ButtonGroup`, `Dropdown`, `Modal`
- **Data Display**: `Avatar`, `Stat`, `Table`, `Tag`
- **Feedback**: `Spinner`, `Progress`, `Skeleton`, `EmptyState`, `Toast`
- **Forms**: `Textarea`, `Toggle`, `Radio`, `Field` (shared label/hint/error wrapper)
- **Navigation & Layout**: `Tabs`, `Breadcrumbs`, `Drawer` / `Sidebar`, `OfflineBanner` (driven by `#gox-root[data-gox-state="reconnecting"]` if expressible via `govex/styles`)

### Phase 3 — Theming & GoVex Optimization Feedback Loop (`v0.3.0`)
- Multiple built-in themes (beyond default light/dark) and guide for custom app themes.
- Explore dynamic runtime theme switching within the limits of `govex/styles` (vs CSS custom properties).
- Benchmark stylesheet generation, class hashing overhead, and `<style id="gox-dynamic-styles">` payload size on a kitchen-sink page.
- Propose and upstream targeted improvements to `GoVex/pkg/styles` and `GoVex/pkg/runtime` based on real findings.
- Migrate VexUI away from any `Extra` or selector workarounds as soon as GoVex adds native support.

### Phase 4 — Polish, Docs & Ecosystem (`v1.0.0`)
- Interactive component showcase / kitchen-sink app built with GoVex itself.
- Component tests using GoVex's `MountTestComponent` / `MountTestRouter`.
- Accessibility audit across all components (keyboard navigation, focus-visible, contrast, reduced motion).
- Complete API reference documentation and migration guide.
- Submit VexUI to GoVex Discussions / official community extensions list.

---

## `govex/styles` Limits & Optimization Tracker

Areas we explicitly want to test and measure while building VexUI:

| Area | Question to answer |
| --- | --- |
| **Dynamic / multi-theme switching** | How cleanly can `govex/styles` handle N themes (daisyUI-style `data-theme`) when `Dark` currently targets `body.dark`? Are CSS custom properties needed in `govex/styles`? |
| **Parent/ancestor state selectors** | Can components cleanly style `[data-gox-pending]` and `#gox-root[data-gox-state="reconnecting"]` without external CSS? |
| **Pseudo-elements & complex selectors** | How ergonomic is `Rules map[string]*Style` for `::before`, `::after`, `::placeholder`, `:checked`, `:has()`, sibling/child selectors, and `aria-*` attributes? |
| **Missing typed CSS fields** | Which properties repeatedly force `Extra map[string]string`? (e.g. CSS variables, `box-shadow` layering, `caret-color`, `tab-size`, etc.) |
| **Style composition & ergonomics** | Is `Style.Merge(...)` sufficient for variant × size × state matrices, or do we hit boilerplate / allocation overhead? |
| **Performance & payload size** | How fast is `CompileClass()` (SHA-256 hashing) and how large is the deduplicated `<style id="gox-dynamic-styles">` output on a page using 20+ components? |
| **Keyframe & reduced-motion reuse** | How cleanly are shared `@keyframes` (`spin`, `pulse`, `fade-in`) deduplicated across many components? |
| **Component state vs style caching** | How well does `derived` styling behave when props/state toggle variants rapidly over WebSocket? |

As we build each phase, concrete findings will be logged here (with minimal repros) and linked to GoVex issues or PRs.

### Early Findings (Phase 1 Cornerstone)

1. **`_mod.gox` cannot reference parent directories (`E021`)**: Testing a local extension from a nested `examples/playground/_mod.gox` with `vexui -> "../../"` fails with `E021 path escapes project root`.
2. **`@js(...)` as a custom component prop**: Passing `onClick={@js(...)}` to `<Button>` generates an empty argument in the emitted Go code. A custom component prop typed as `func()` should always expect a Go function — `vex` should reject `@js(...)` here with a clear diagnostic error (`E0xx`) rather than silently emitting invalid Go.
3. **Arrow shorthand `() => ...` as a custom component prop**: Passing `onClick={() => clicks += 1}` to `<Button>` emits `() => clicks += 1` verbatim into Go instead of rewriting it to a Go closure. Workaround: pass a named closure variable (`inc := func() { ... }`).
4. **Nested `Dark.Hover` is supported**: Confirmed in `GoX/pkg/styles/compile.go` (`emitStyle` recurses up to `depth <= 4`), so `Dark: &styles.Style{Hover: &styles.Style{...}}` compiles cleanly to `body.dark .gx-xxxx:hover`.
