<p align="center">
  <img alt="VexUI" src="docs/media/logo-light.png" width="300" />
</p>

<p align="center">
  <strong>Native, pure-Go UI components for <a href="https://github.com/govex-go/govex">GoVex</a> — inspired by <a href="https://daisyui.com">daisyUI</a>, built 100% with <code>govex/styles</code>.</strong>
</p>

<p align="center">
  <a href="#quick-start">Quick Start</a> ·
  <a href="#components">Components</a> ·
  <a href="website">Website</a> ·
  <a href="ROADMAP.md">Roadmap</a> ·
  <a href="CONTRIBUTING.md">Contributing</a>
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-2563eb" /></a>
  <img alt="GoVex" src="https://img.shields.io/badge/GoVex-v0.3.x-7c3aed" />
  <img alt="Styling: 100% govex/styles" src="https://img.shields.io/badge/styling-100%25%20govex%2Fstyles-0d9488" />
  <img alt="Zero Node.js" src="https://img.shields.io/badge/Node.js-zero-16a34a" />
  <a href="https://github.com/Nehonix-Team/VexUI/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/Nehonix-Team/VexUI?style=social" /></a>
</p>

<p align="center">
  <img alt="VexUI — Floating UI cards showcasing buttons, badges, semantic color tokens, and alerts built 100% with govex/styles" src="docs/media/hero.jpg" width="100%" />
</p>

> [!NOTE]
> VexUI is in active early development (MVP `v0.1`). Looking for a fun Go + UI open-source project to contribute to? Check the [open component list](#components) and [CONTRIBUTING.md](CONTRIBUTING.md)!

---

## Why VexUI?

| Principle | What it means for you |
| --- | --- |
| **100% `govex/styles`** | Every component, state, animation, and theme token is typed Go — no CSS files, no Tailwind, no `@style(...)` shortcuts. |
| **Minimal, scoped JS** | Pure server-rendered GoVex components by default; small, self-cleaning `ctx.ClientEffect` snippets are allowed only when HTML/CSS cannot handle an interaction natively (e.g. Escape/focus traps, outside clicks, timers, or Canvas), always with a comment explaining why. |
| **Tree-shakable** | Import only what you use via `entry.gox` — unused components are never compiled into your binary. |
| **Accessible by default** | Built to pass `govex check` with zero warnings (`type`, `alt`, labels, ARIA roles, `FocusVisible`, `ReducedMotion`). |
| **Dogfooding GoVex** | Real-world stress test for `govex/styles` — every gap or friction we hit feeds directly back into GoVex optimizations. |

---

## Quick Start

### Install via `govex add` *(once `v0.1.0` is tagged)*

```bash
govex add github.com/Nehonix-Team/VexUI
```

### Use in a `.gox` page

```go
mod pages

from "vexui" use { Button, Badge, Alert, Card }

export component Home() {
    toggleTheme := func() { ctx.ToggleDark(true) }

    return (
        <Card title="Welcome to VexUI" subtitle="100% govex/styles">
            <Badge variant="primary" size="sm">v0.1</Badge>
            <Alert kind="info" title="Zero CSS files">
                Built purely with typed Go styles and GoVex context theming.
            </Alert>
            <Button variant="primary" onClick={toggleTheme}>
                Toggle Dark Mode
            </Button>
        </Card>
    )
}
```

### Run the local website & docs

```bash
git clone https://github.com/Nehonix-Team/VexUI.git
cd VexUI
govex dev website --allow-local-ext -p 8912
```

Then open `http://localhost:8912` to explore the live showcase, light/dark toggle, and component documentation.

---

## Components

| Category | Component | Status | Notes |
| --- | --- | --- | --- |
| **Actions** | [`Button`](components/actions/Button.gox) | ✅ Ready | 6 variants, 3 sizes, `disabled`, `loading` spinner, `fullWidth` |
| **Data** | [`Badge`](components/data/Badge.gox) | ✅ Ready | 9 semantic variants, 3 sizes |
| **Data** | [`Alert`](components/data/Alert.gox) | ✅ Ready | `info`, `success`, `warning`, `error`, optional title, ARIA roles |
| **Data** | [`Card`](components/data/Card.gox) | ✅ Ready | `title`, `subtitle`, `bordered`, `compact`, `shadow` levels |
| **Forms** | `Input`, `Checkbox`, `Select`, `Textarea`, `Toggle` | 🟡 Next up | Great first PRs! |
| **Actions** | `IconButton`, `Dropdown`, `Modal` | ⚪ Planned | See [ROADMAP.md](ROADMAP.md) |
| **Feedback** | `Spinner`, `Progress`, `Skeleton`, `Toast` | ⚪ Planned | See [ROADMAP.md](ROADMAP.md) |
| **Layout** | `Navbar`, `Tabs`, `Breadcrumbs`, `Drawer`, `Divider` | ⚪ Planned | See [ROADMAP.md](ROADMAP.md) |

---

## Package Layout

```text
VexUI/
├── _mod.gox              # Extension metadata (pkg { name, entry }) & internal aliases
├── entry.gox             # Public re-exports (import-level tree-shaking)
├── theme/                # Typed Go tokens (Light/Dark palettes, spacing, radius, shadows)
│   ├── tokens.go
│   ├── theme.go
│   ├── palettes.styles.go # Multi-theme [data-theme] defs & shared Houdini @property keyframes
│   ├── actions.styles.go  # Shared keyframes, spinner & Button styles
│   ├── data.styles.go     # Badge, Alert & Card styles
│   └── forms/             # Modular form styles (shared, input, checkbox, fx)
├── components/
│   ├── actions/           # Button, ...
│   ├── data/              # Badge, Alert, Card, ...
│   └── forms/
│       ├── input/         # Input, PasswordInput, OTPInput, AuroraInput, ClearableSearch, StepperInput, TagInput, CounterTextarea, GlowSlider
│       └── checkbox/      # Checkbox (9 animated styles)
├── examples/playground/  # Minimal local extension test app
├── website/              # Public docs & live showcase (built with VexUI itself)
└── docs/media/           # Branding assets (logo & hero banner)
```

---

## Contribute in 3 Steps

We'd love your help building the native UI kit for GoVex — whether it's a new component, a theme preset, docs, accessibility review, or reporting a `govex/styles` limitation!

1. **Fork & clone** the repo, then pick an open component from [ROADMAP.md](ROADMAP.md).
2. **Build it 100% with `govex/styles`** following [CONTRIBUTING.md](CONTRIBUTING.md) (JSDoc comment, Light + Dark support, re-export in `entry.gox`).
3. **Preview & verify** locally before opening a PR:
   ```bash
   govex dev website --allow-local-ext -p 8912
   govex check examples/playground --allow-local-ext
   govex check website --allow-local-ext
   go vet ./theme/...
   ```

> **Tip:** To test VexUI inside another local GoVex app, add `vexui -> local "../VexUI/"` in that app's `_mod.gox` and run with `--allow-local-ext`. See GoVex's [Creating Extensions](https://govex-website.onrender.com/docs/creating-extensions) guide.

---

## License

MIT — see [LICENSE](LICENSE). Built by **Nehonix-Team** & contributors.
