    # VexUI Charts (`import "vexui/charts"`)

Pure-Go, zero-JS SVG chart primitives and geometry helpers for **GoVex** and **VexUI**.

## Why SVG in Pure Go?

- **0 KB JS runtime**: SVG paths, bars, arcs, and labels are computed directly on the server in Go.
- **Theme-aware**: Uses `govex/styles` variables so Light and Dark modes work out of the box.
- **Tree-shakable**: Unused chart components are never compiled into your binary.
- **Modular by design**: Strictly isolated under `charts/` (Go helpers in `charts/`, components in `charts/ui/`) so it can stay lean or be extracted into a standalone repository later.

## Included Components

- `<LineChart />` — Single- or multi-series SVG line chart with gridlines, X labels, and legend.
- `<BarChart />` — Vertical rounded bar chart with labels and clean scaling.
- `<DonutChart />` — SVG donut chart using `stroke-dasharray` segments with center summary and legend.
- `<Sparkline />` — Compact inline trendline with optional soft area fill.

## Quick Example

```gox
from "vexui" use { LineChart, BarChart, DonutChart, Sparkline }
import "vexui/charts"

series := []charts.Series{
    {Name: "Users", Values: []float64{120, 190, 260, 310, 420}},
}
<LineChart series={series} labels={[]string{"Mon", "Tue", "Wed", "Thu", "Fri"}} />
```

## Roadmap

- Interactive hover tooltips (minimal scoped `ClientEffect`)
- Stacked & horizontal bar charts
- Radar & scatter plots
- Smooth cubic Bézier curves (`smooth={true}`)
