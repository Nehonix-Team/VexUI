# VexUI

> **A native, pure-Go UI component library for [GoVex](https://github.com/newoxanamerym/GoVex) — built 100% with `govex/styles`.**

[![License: MIT](https://img.shields.io/badge/license-MIT-0057FF)](LICENSE)
[![GoVex](https://img.shields.io/badge/GoVex-v0.2.x-00ADD8)](https://github.com/newoxanamerym/GoVex)
[![Styling: 100% govex/styles](https://img.shields.io/badge/styling-100%25%20govex%2Fstyles-blueviolet)](ROADMAP.md)
[![Status: planning](https://img.shields.io/badge/status-planning-orange)](ROADMAP.md)

**VexUI** brings the ergonomics of [daisyUI](https://daisyui.com) to **GoVex** — semantic, accessible, themeable components — **without CSS frameworks, without Tailwind, without Node.js, and without hand-written CSS files**.

Every single component style, state, responsive rule, keyframe animation, and theme token is expressed as typed Go values using **`govex/styles`**.

---

## Why 100% `govex/styles`?

VexUI has two deliberate goals:

1. **Developer experience**: Give GoVex apps ready-to-use, accessible, composable UI components installed in one command (`govex add`) and tree-shaken at import level.
2. **Dogfooding & pushing the engine**: Stress-test `govex/styles` on a real-world, full-featured component library to uncover its practical limits, ergonomics gaps, and performance bottlenecks — and feed those findings directly back into optimizing GoVex itself.

See [ROADMAP.md](ROADMAP.md) for the full vision, phase plan, and the specific `govex/styles` limits we are tracking.

---

## Key Principles

- **100% `govex/styles`** — No external CSS stylesheets, no Tailwind, no `@style(...)` shortcuts. Typed Go `styles.Style` structs only (with `Extra` documented whenever a typed field is missing in `govex/styles`).
- **Zero JavaScript runtime** — Pure GoVex server-rendered components, WebSocket patches, and opt-in `@js(...)` only for instant browser-only interactions (such as toggling dark mode).
- **Accessible by default** — Zero warnings from `govex check` (`W034` alt, `W035` button `type`, `W037` input labels, `W038` no clickable `<div>`), plus proper ARIA roles/attributes.
- **Import-level tree-shaking** — Consumers import only the components they need via `entry.gox`; unused components are not compiled into the app.
- **Themeable** — Structured Go theme tokens with first-class `Dark` (`body.dark`) support, composable via `Merge`.
- **Single-binary friendly** — No build step, no Node, no bundler. Works identically with `govex dev`, `govex build`, and `govex export`.

---

## Planned Installation

Once `v0.1.0` is tagged:

```bash
govex add github.com/Nehonix-Team/VexUI
```

Or pin a specific version:

```bash
govex add github.com/Nehonix-Team/VexUI@v0.1.0
```

For local development before tagging, add a path alias in your app's `_mod.gox`:

```text
map {
    vexui -> "../VexUI/"
}
```

---

## Planned Usage

```go
mod pages

from "vexui" use { Button, Card, Badge, Alert, Input }

export component Home() {
    state name = ""

    return (
        <Card title="Welcome to VexUI">
            <Alert kind="info">Built 100% with govex/styles.</Alert>
            <Input label="Your name" bind:live={name} placeholder="Jane Doe" />
            <Badge variant="primary">v0.1</Badge>
            <Button variant="primary" onClick={() => {}}>
                Save
            </Button>
        </Card>
    )
}
```

---

## Planned Package Layout

```text
VexUI/
├── _mod.gox              # Extension metadata (pkg { name, entry }) & internal aliases
├── entry.gox             # Public re-exports (import-level tree-shaking)
├── theme/                # Typed Go design tokens, color palettes, Light/Dark themes
│   ├── tokens.go         # Spacing, radius, typography, elevation tokens
│   ├── theme.go          # Theme struct, defaults, customization helpers
│   └── styles.go         # Shared base styles & keyframes
├── components/
│   ├── actions/          # Button, IconButton, ButtonGroup, Modal, Dropdown
│   ├── data/             # Card, Badge, Alert, Avatar, Stat, Table, Tag
│   ├── feedback/         # Spinner, Progress, Skeleton, Toast, EmptyState
│   ├── forms/            # Input, Textarea, Select, Checkbox, Toggle, Radio, Field
│   └── layout/           # Navbar, Container, Stack, Grid, Divider, Tabs, Breadcrumbs
├── README.md
├── ROADMAP.md
├── CONTRIBUTING.md
└── LICENSE
```

---

## Relationship with GoVex

VexUI is designed to follow GoVex's extension specification (`docs/creating-extensions.md`) and styling engine (`docs/styling-and-responsive.md`):

- **Typed styles**: `govex/styles` (`Style`, `Merge`, `CompileClass`, `DefineKeyframes`, `ReducedMotionNone`, `Sm`/`Md`/`Lg`/`Xl`, `Hover`/`Focus`/`FocusVisible`/`Active`/`Disabled`, `Dark`, `Rules`, `Container`).
- **Pending state & connection state**: Leverage GoVex's native `data-gox-pending` and `data-gox-state` attributes where possible (tracking any selector gaps in `govex/styles`).
- **Editor support**: `/** ... */` JSDoc comments on every exported component for GoVex LSP hover documentation.

---

## Status

VexUI is currently in the **planning & documentation phase**. No components have been implemented yet.

- Check [ROADMAP.md](ROADMAP.md) for the vision, milestones, and component checklist.
- Check [CONTRIBUTING.md](CONTRIBUTING.md) if you want to help shape the architecture or report `govex/styles` limits.

---

## License

MIT — see [LICENSE](LICENSE).
