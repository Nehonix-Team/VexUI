# Contributing to VexUI

Thank you for your interest in contributing to **VexUI**!

VexUI is an experimental, native UI component library for [GoVex](https://github.com/govex-go/govex) built **100% with `govex/styles`**. Contributions are welcome across components, theme tokens, documentation, tests, accessibility audits, and reports on `govex/styles` limits.

---

## Core Rules

1. **100% `govex/styles`**
   - Do **not** add external `.css` files or `@style(...)` blocks.
   - Express all visual styling with typed Go `styles.Style` values from `govex/styles`.
   - If a CSS property is missing as a typed field, use `Extra map[string]string` **and** add a brief note in your PR (and/or in `ROADMAP.md`'s tracker) so we can evaluate adding it to GoVex itself.
2. **Zero external runtime dependencies & minimal, scoped JS**
   - Stay strictly within Go's standard library and GoVex SDK packages (`govex/styles`, `govex/runtime`, `govex/router`). No Node.js or third-party build tools.
   - Prefer pure HTML/CSS and server-side GoVex state first. When native HTML cannot solve an interaction (e.g. `Escape` / focus management, outside-click dismissal, clipboard, timers, or `<canvas>` rendering), a minimal, scoped, self-cleaning `ctx.ClientEffect` snippet is allowed — **always** return a cleanup function and add a short comment explaining why it is needed.
3. **Accessible and warning-free by default**
   - Every component must pass `govex check` with **zero errors and zero warnings**:
     - Always set `type="button"` / `"submit"` / `"reset"` on `<button>` (`W035`).
     - Always provide `alt` on `<img>` (`W034`).
     - Always label form controls (`<label>`, `for`/`id`, `aria-label`, or `title`; `W037`).
     - Never use clickable `<div>` elements instead of `<button>` (`W038`).
   - Support keyboard focus (`FocusVisible`), `Dark` mode (`body.dark`), and `ReducedMotion` on animated components.
4. **Tree-shaking friendly**
   - Re-export new public components from `entry.gox` using explicit `from ... export { ... }` entries.
   - Avoid unnecessary global side effects or heavy package init work.
5. **Document exports for LSP hover**
   - Add a `/** ... */` doc comment above every exported `.gox` component explaining its purpose and key props.
   - Provide sensible default values for optional props and accept `children runtime.Children = nil` whenever callers should be able to nest markup.

---

## Component Design Conventions

When adding or updating a component:

- Place Go theme/style definitions in `theme/` (or a component-local Go package) rather than duplicating inline style literals inside `.gox` files.
- Name style definition files `*.styles.go` (e.g. `actions.styles.go`, `data.styles.go`, `forms.styles.go`) to distinguish them clearly from tokens/config/logic files (`tokens.go`, `theme.go`, `highlight.go`, `slug.go`).
- Keep prop names consistent across components (`variant`, `size`, `disabled`, `class`, `children`).
- Prefer composition with `styles.Style.Merge(...)` over copy-pasting style structs.
- Avoid top-level name collisions inside the same `mod` package (remember that `func`/`type`/`var` names must be unique across all `.gox` files sharing a `mod`).

---

## Development Workflow

For background on how GoVex extensions are structured and tested, see the official guide: [Creating Community Extensions](https://govex-website.onrender.com/docs/creating-extensions).

1. Fork and clone the repository.
2. Create a feature branch (e.g. `feat/button-component`, `docs/theme-tokens`).
3. **Preview your changes directly with GoVex** (from the `VexUI` root, no publishing required):
   ```bash
   govex dev --preview examples/playground/core/App.gox -p 8912
   ```
   Then open `http://localhost:8912` to test light/dark mode, interactions, and styling live.
4. **Or test as a consumer app** by pointing an alias in a GoVex app's `_mod.gox` to your local checkout:
   ```text
   map {
       vexui -> local "../VexUI/"
   }
   ```
   Then run with `--allow-local-ext`:
   ```bash
   govex check examples/playground --allow-local-ext
   govex dev examples/playground --allow-local-ext
   govex build examples/playground --allow-local-ext -o dist/playground
   ```
5. Verify before opening a pull request:
   ```bash
   govex fmt --check .
   govex check examples/playground --allow-local-ext
   go vet ./theme/...
   go test ./...
   ```

---

## Reporting `govex/styles` Limits & Friction

Because VexUI doubles as a real-world testbed for `govex/styles`, **limit reports are just as valuable as component PRs**.

When you hit a limitation, open an issue (or include a section in your PR) with:
1. **What you were trying to build** (component + visual/interaction goal).
2. **What blocked or slowed you down** (missing typed field, selector constraint, `Merge` ergonomics, performance, etc.).
3. **Current workaround** (e.g., `Extra`, `Rules`, `derived` state).
4. **Suggested improvement** for `GoVex/pkg/styles` or `GoVex/pkg/runtime`.

---

## Pull Request Checklist

- [ ] Uses `govex/styles` exclusively (no `.css` files or `@style(...)`).
- [ ] Exported component has a `/** ... */` doc comment and sensible default props.
- [ ] Re-exported in `entry.gox` (if public).
- [ ] Zero errors and zero warnings from `govex check`.
- [ ] Works in both light mode and `body.dark` dark mode.
- [ ] Any `Extra` usage or `govex/styles` limitation is noted in the PR description.
