package theme

import "github.com/newoxanamerym/GoVex/pkg/styles"

// AngleProperty registers a typed CSS Houdini @property --vx-angle for smooth
// conic-gradient border rotations on glow buttons and cards.
var AngleProperty = styles.DefineProperty("--vx-angle", "<angle>", "0deg", false)

// AngleSpinKeyframes rotates --vx-angle continuously from 0deg to 360deg.
var AngleSpinKeyframes = styles.DefineKeyframes("vexui-angle-spin", map[string]styles.Style{
	"from": {Extra: map[string]string{"--vx-angle": "0deg"}},
	"to":   {Extra: map[string]string{"--vx-angle": "360deg"}},
})

// ShimmerKeyframes sweeps a diagonal specular highlight across a surface.
var ShimmerKeyframes = styles.DefineKeyframes("vexui-shimmer", map[string]styles.Style{
	"0%":   {Transform: "translateX(-120%) skewX(-20deg)"},
	"100%": {Transform: "translateX(260%) skewX(-20deg)"},
})

// GradientFlowKeyframes smoothly flows a 200% gradient background horizontally.
var GradientFlowKeyframes = styles.DefineKeyframes("vexui-gradient-flow", map[string]styles.Style{
	"0%":   {Extra: map[string]string{"background-position": "0% 50%"}},
	"50%":  {Extra: map[string]string{"background-position": "100% 50%"}},
	"100%": {Extra: map[string]string{"background-position": "0% 50%"}},
})

// AllThemeDefs provides the built-in :root and [data-theme="..."] CSS custom-property palettes
// (default, ocean, sunset, emerald, cyberpunk) compiled natively via govex/styles.
var AllThemeDefs = []styles.Theme{
	styles.DefineRootVars(map[string]string{
		"--vx-primary":         LightPalette.Primary,
		"--vx-primary-hover":   LightPalette.PrimaryHover,
		"--vx-secondary":       LightPalette.Secondary,
		"--vx-secondary-hover": LightPalette.SecondaryHover,
		"--vx-accent":          LightPalette.Accent,
		"--vx-accent-hover":    LightPalette.AccentHover,
		"--vx-focus-ring":      LightPalette.FocusRing,
	}),
	styles.DefineTheme("ocean", map[string]string{
		"--vx-primary":         "#0284c7",
		"--vx-primary-hover":   "#0369a1",
		"--vx-secondary":       "#4f46e5",
		"--vx-secondary-hover": "#4338ca",
		"--vx-accent":          "#06b6d4",
		"--vx-accent-hover":    "#0891b2",
		"--vx-focus-ring":      "rgba(2, 132, 199, 0.35)",
	}),
	styles.DefineTheme("sunset", map[string]string{
		"--vx-primary":         "#ea580c",
		"--vx-primary-hover":   "#c2410c",
		"--vx-secondary":       "#e11d48",
		"--vx-secondary-hover": "#be123c",
		"--vx-accent":          "#d97706",
		"--vx-accent-hover":    "#b45309",
		"--vx-focus-ring":      "rgba(234, 88, 12, 0.35)",
	}),
	styles.DefineTheme("emerald", map[string]string{
		"--vx-primary":         "#059669",
		"--vx-primary-hover":   "#047857",
		"--vx-secondary":       "#0d9488",
		"--vx-secondary-hover": "#0f766e",
		"--vx-accent":          "#0284c7",
		"--vx-accent-hover":    "#0369a1",
		"--vx-focus-ring":      "rgba(5, 150, 105, 0.35)",
	}),
	styles.DefineTheme("cyberpunk", map[string]string{
		"--vx-primary":         "#db2777",
		"--vx-primary-hover":   "#be185d",
		"--vx-secondary":       "#7c3aed",
		"--vx-secondary-hover": "#6d28d9",
		"--vx-accent":          "#06b6d4",
		"--vx-accent-hover":    "#0891b2",
		"--vx-focus-ring":      "rgba(219, 39, 119, 0.38)",
	}),
}
