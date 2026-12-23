package theme

import "github.com/govex-go/govex/pkg/styles"

// ScrollRevealKeyframes fades and lifts sections into view as the user scrolls.
var ScrollRevealKeyframes = styles.DefineKeyframes("vx-scroll-reveal", map[string]styles.Style{
	"from": {Opacity: "0", Transform: "translateY(34px) scale(0.97)"},
	"to":   {Opacity: "1", Transform: "translateY(0) scale(1)"},
})

// ScrollScaleKeyframes gently reveals artwork frames with subtle zoom/tilt settle.
var ScrollScaleKeyframes = styles.DefineKeyframes("vx-scroll-artwork", map[string]styles.Style{
	"from": {Opacity: "0.2", Transform: "translateY(28px) scale(0.94)"},
	"to":   {Opacity: "1", Transform: "translateY(0) scale(1)"},
})

// ScrollProgressKeyframes grows the top scroll progress bar from 0 to 100%.
var ScrollProgressKeyframes = styles.DefineKeyframes("vx-scroll-progress", map[string]styles.Style{
	"from": {Transform: "scaleX(0)"},
	"to":   {Transform: "scaleX(1)"},
})

// HeroFloatKeyframes gently floats the hero visual showcase card.
var HeroFloatKeyframes = styles.DefineKeyframes("vx-hero-float", map[string]styles.Style{
	"0%":   {Transform: "translateY(0px) rotate(-1.2deg)"},
	"50%":  {Transform: "translateY(-8px) rotate(-0.4deg)"},
	"100%": {Transform: "translateY(0px) rotate(-1.2deg)"},
})

// HeroRiseKeyframes smoothly enters hero content on first paint.
var HeroRiseKeyframes = styles.DefineKeyframes("vx-hero-rise", map[string]styles.Style{
	"from": {Opacity: "0", Transform: "translateY(18px)"},
	"to":   {Opacity: "1", Transform: "translateY(0)"},
})

// HomeAngleProperty rotates the conic gradient border on the bottom CTA banner.
var HomeAngleProperty = styles.DefineProperty("--vx-home-angle", "<angle>", "0deg", false)

// HomeAngleSpinKeyframes spins --vx-home-angle continuously.
var HomeAngleSpinKeyframes = styles.DefineKeyframes("vx-home-angle-spin", map[string]styles.Style{
	"from": {Extra: map[string]string{"--vx-home-angle": "0deg"}},
	"to":   {Extra: map[string]string{"--vx-home-angle": "360deg"}},
})

// HomeStyles holds all styles for the modern VexUI landing showcase page.
type HomeStyles struct {
	ScrollProgress styles.Style
	HeroBackdrop   styles.Style
	HeroGrid       styles.Style
	HeroDots       styles.Style
	HeroLeft       styles.Style
	InstallPill    styles.Style
	HeroTitle      styles.Style
	HeroTitleGrad  styles.Style
	HeroTitleMuted styles.Style
	HeroSub        styles.Style
	HeroCTAs       styles.Style
	CTAPrimary     styles.Style
	CTASecondary   styles.Style
	HeroMeta       styles.Style
	StatsRow       styles.Style
	StatItem       styles.Style
	StatValue      styles.Style
	StatLabel      styles.Style
	ShowcaseWrap   styles.Style
	ShowcaseBoard  styles.Style
	SwatchGrid     styles.Style
	SwatchTile     styles.Style
	SwatchBox      styles.Style
	SwatchLabel    styles.Style

	// Scroll-animated editorial bands & artworks
	Band           styles.Style
	BandAlt        styles.Style
	BandEyebrow    styles.Style
	BandTitle      styles.Style
	BandSub        styles.Style
	SplitBand      styles.Style
	SplitBandRev   styles.Style
	SplitText      styles.Style
	ArtworkFrame   styles.Style
	ArtworkImg     styles.Style
	HeroArtBanner  styles.Style
	HeroArtImg     styles.Style
	PlaygroundBox  styles.Style
	PlaygroundGrid styles.Style
	FeatureBento   styles.Style
	ThemePillRow   styles.Style
	ThemeDot       styles.Style
	CTABanner      styles.Style
	CTABannerInner styles.Style
	CTABannerTitle styles.Style
	CTABannerSub   styles.Style
}

var defaultHomeStyles = HomeStyles{
	ScrollProgress: styles.Style{
		Position:        "fixed",
		Top:             "58px",
		Left:            "0",
		Right:           "0",
		Height:          "3px",
		ZIndex:          "40",
		Bg:              "linear-gradient(90deg, " + styles.Var("vx-primary", "#2563eb") + ", #0284c7, " + styles.Var("vx-accent", "#0d9488") + ")",
		TransformOrigin: "0% 50%",
		Transform:       "scaleX(0)",
		PointerEvents:   "none",
		Keyframe:        &ScrollProgressKeyframes,
		Supports: map[string]*styles.Style{
			"animation-timeline: scroll()": {
				Animation:         "vx-scroll-progress linear both",
				AnimationTimeline: "scroll(root)",
			},
		},
		ReducedMotion: styles.ReducedMotionNone(),
	},
	HeroBackdrop: styles.Style{
		Position: "relative",
		Overflow: "hidden",
		Bg:       "radial-gradient(ellipse 80% 55% at 75% 20%, rgba(2, 132, 199, 0.11), transparent 65%), radial-gradient(ellipse 60% 45% at 15% 10%, rgba(13, 148, 136, 0.08), transparent 60%)",
		Dark: &styles.Style{
			Bg: "radial-gradient(ellipse 80% 55% at 75% 20%, rgba(14, 165, 233, 0.16), transparent 65%), radial-gradient(ellipse 60% 45% at 15% 10%, rgba(20, 184, 166, 0.10), transparent 60%)",
		},
	},
	HeroDots: styles.Style{
		Position:           "absolute",
		Inset:              "0",
		ZIndex:             "0",
		PointerEvents:      "none",
		Bg:                 "radial-gradient(circle, rgba(2, 132, 199, 0.20) 1.1px, transparent 1.1px)",
		BackgroundSize:     "18px 18px",
		BackgroundPosition: "center center",
		MaskImage:          "radial-gradient(ellipse 90% 80% at 60% 40%, #000 30%, transparent 100%)",
		WebkitMaskImage:    "radial-gradient(ellipse 90% 80% at 60% 40%, #000 30%, transparent 100%)",
		Dark: &styles.Style{
			Bg: "radial-gradient(circle, rgba(56, 189, 248, 0.16) 1.1px, transparent 1.1px)",
		},
		ForcedColors: &styles.Style{
			Display: "none",
		},
	},
	HeroGrid: styles.Style{
		Position:      "relative",
		ZIndex:        "1",
		Display:       "grid",
		GridCols:      "1fr",
		Gap:           "48px",
		AlignItems:    "center",
		PaddingTop:    "56px",
		PaddingBottom: "56px",
		Lg: &styles.Style{
			GridCols:      "1.05fr 0.95fr",
			PaddingTop:    "84px",
			PaddingBottom: "76px",
		},
	},
	HeroLeft: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "flex-start",
		Gap:           "22px",
		Animation:     "vx-hero-rise 0.65s cubic-bezier(0.22, 1, 0.36, 1) both",
		Keyframe:      &HeroRiseKeyframes,
		ReducedMotion: styles.ReducedMotionNone(),
	},
	InstallPill: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "8px",
		Padding:    "8px 14px",
		Radius:     "9999px",
		Border:     "1px solid #e2e8f0",
		Bg:         "rgba(255, 255, 255, 0.86)",
		Color:      "#334155",
		FontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
		FontSize:   "0.8rem",
		MaxWidth:   "100%",
		OverflowX:  "auto",
		Shadow:     "0 2px 10px rgba(15, 23, 42, 0.04)",
		Dark: &styles.Style{
			Border: "1px solid #334155",
			Bg:     "rgba(30, 41, 59, 0.85)",
			Color:  "#cbd5e1",
		},
	},
	HeroTitle: styles.Style{
		Margin:        "0",
		FontSize:      styles.Fluid("2.5rem", "5.2vw", "4.2rem"),
		LineHeight:    "1.04",
		LetterSpacing: "-0.04em",
		FontWeight:    "800",
		Color:         "#0f172a",
		Dark: &styles.Style{
			Color: "#f8fafc",
		},
	},
	HeroTitleGrad: styles.Style{
		Bg: "linear-gradient(115deg, " + styles.Var("vx-primary", "#2563eb") + " 0%, #0284c7 52%, " + styles.Var("vx-accent", "#0d9488") + " 100%)",
		Extra: map[string]string{
			"-webkit-background-clip": "text",
			"background-clip":         "text",
			"-webkit-text-fill-color": "transparent",
		},
	},
	HeroTitleMuted: styles.Style{
		FontWeight: "500",
		Color:      "#334155",
		Dark: &styles.Style{
			Color: "#cbd5e1",
		},
	},
	HeroSub: styles.Style{
		Margin:     "0",
		MaxWidth:   "530px",
		FontSize:   "1.125rem",
		LineHeight: "1.62",
		Color:      "#475569",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},
	HeroCTAs: styles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "12px",
	},
	CTAPrimary: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "8px",
		Padding:        "13px 24px",
		Radius:         "9999px",
		Bg:             "#0f172a",
		Color:          "#ffffff",
		FontWeight:     "600",
		FontSize:       "0.95rem",
		TextDecoration: "none",
		Shadow:         "0 10px 24px rgba(15, 23, 42, 0.18)",
		Transition:     "transform 0.16s ease, box-shadow 0.16s ease, opacity 0.16s ease",
		Hover: &styles.Style{
			Opacity:   "0.94",
			Transform: "translateY(-2px)",
			Shadow:    "0 14px 30px rgba(15, 23, 42, 0.24)",
		},
		Dark: &styles.Style{
			Bg:    "#f8fafc",
			Color: "#0f172a",
		},
	},
	CTASecondary: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "8px",
		Padding:        "13px 22px",
		Radius:         "9999px",
		Bg:             "#ffffff",
		Border:         "1px solid #e2e8f0",
		Color:          "#0f172a",
		FontWeight:     "600",
		FontSize:       "0.95rem",
		TextDecoration: "none",
		Transition:     "background 0.15s ease, transform 0.15s ease",
		Hover: &styles.Style{
			Bg:        "#f8fafc",
			Transform: "translateY(-1px)",
		},
		Dark: &styles.Style{
			Bg:     "#1e293b",
			Border: "1px solid #334155",
			Color:  "#f8fafc",
			Hover: &styles.Style{
				Bg: "#334155",
			},
		},
	},
	HeroMeta: styles.Style{
		FontSize: "0.85rem",
		Color:    "#64748b",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},
	StatsRow: styles.Style{
		Display:    "grid",
		GridCols:   "repeat(2, minmax(0, 1fr))",
		Gap:        "16px",
		Width:      "100%",
		MaxWidth:   "460px",
		PaddingTop: "10px",
		BorderTop:  "1px solid #e2e8f0",
		Sm: &styles.Style{
			GridCols: "repeat(4, minmax(0, 1fr))",
		},
		Dark: &styles.Style{
			BorderTop: "1px solid #1e293b",
		},
	},
	StatItem: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "2px",
	},
	StatValue: styles.Style{
		FontSize:           "1.35rem",
		FontWeight:         "800",
		LetterSpacing:      "-0.03em",
		FontVariantNumeric: "tabular-nums",
		Color:              "#0f172a",
		Dark: &styles.Style{
			Color: "#f8fafc",
		},
	},
	StatLabel: styles.Style{
		FontSize: "0.74rem",
		Color:    "#64748b",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},
	ShowcaseWrap: styles.Style{
		Display:        "flex",
		FlexDirection:  "column",
		Gap:            "16px",
		Padding:        "24px",
		Radius:         "22px",
		Bg:             "rgba(248, 250, 252, 0.9)",
		BackdropFilter: "blur(12px)",
		Border:         "1px solid #e2e8f0",
		Shadow:         "0 24px 60px rgba(15, 23, 42, 0.10)",
		Keyframe:       &HeroFloatKeyframes,
		Lg: &styles.Style{
			Animation: "vx-hero-float 6.5s ease-in-out infinite",
		},
		Dark: &styles.Style{
			Bg:     "rgba(17, 24, 39, 0.88)",
			Border: "1px solid #1e293b",
			Shadow: "0 24px 60px rgba(0, 0, 0, 0.45)",
		},
		ReducedMotion: styles.ReducedMotionNone(),
	},
	ShowcaseBoard: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "14px",
	},
	SwatchGrid: styles.Style{
		Display:  "grid",
		GridCols: "repeat(3, minmax(0, 1fr))",
		Gap:      "10px",
	},
	SwatchTile: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "center",
		Gap:           "6px",
		Padding:       "10px",
		Radius:        "10px",
		Bg:            "#ffffff",
		Border:        "1px solid #e2e8f0",
		Dark: &styles.Style{
			Bg:     "#1e293b",
			Border: "1px solid #334155",
		},
	},
	SwatchBox: styles.Style{
		Width:  "36px",
		Height: "36px",
		Radius: "9px",
	},
	SwatchLabel: styles.Style{
		FontSize:   "0.72rem",
		FontWeight: "500",
		Color:      "#475569",
		Dark: &styles.Style{
			Color: "#cbd5e1",
		},
	},

	// Scroll-animated editorial bands
	Band: styles.Style{
		PaddingTop:    "72px",
		PaddingBottom: "72px",
		Keyframe:      &ScrollRevealKeyframes,
		Supports: map[string]*styles.Style{
			"animation-timeline: view()": {
				Animation:         "vx-scroll-reveal linear both",
				AnimationTimeline: "view()",
				AnimationRange:    "entry 0% cover 24%",
			},
		},
		ReducedMotion: styles.ReducedMotionNone(),
	},
	BandAlt: styles.Style{
		PaddingTop:    "72px",
		PaddingBottom: "72px",
		Bg:            "#f8fafc",
		BorderTop:     "1px solid #e2e8f0",
		BorderBottom:  "1px solid #e2e8f0",
		Dark: &styles.Style{
			Bg:           "#0f172a",
			BorderTop:    "1px solid #1e293b",
			BorderBottom: "1px solid #1e293b",
		},
	},
	BandEyebrow: styles.Style{
		Display:       "inline-flex",
		AlignItems:    "center",
		Gap:           "6px",
		Padding:       "5px 12px",
		Radius:        "9999px",
		Bg:            "rgba(37, 99, 235, 0.09)",
		Color:         styles.Var("vx-primary", "#2563eb"),
		FontSize:      "0.76rem",
		FontWeight:    "700",
		LetterSpacing: "0.04em",
		TextTransform: "uppercase",
		Width:         "fit-content",
		Dark: &styles.Style{
			Bg:    "rgba(59, 130, 246, 0.16)",
			Color: "#93c5fd",
		},
	},
	BandTitle: styles.Style{
		Margin:        "0",
		FontSize:      styles.Fluid("1.85rem", "3.4vw", "2.65rem"),
		FontWeight:    "800",
		LetterSpacing: "-0.03em",
		LineHeight:    "1.12",
		Color:         "#0f172a",
		Dark: &styles.Style{
			Color: "#f8fafc",
		},
	},
	BandSub: styles.Style{
		Margin:     "0",
		FontSize:   "1.05rem",
		LineHeight: "1.62",
		MaxWidth:   "600px",
		Color:      "#475569",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},
	SplitBand: styles.Style{
		Display:    "grid",
		GridCols:   "1fr",
		Gap:        "40px",
		AlignItems: "center",
		Lg: &styles.Style{
			GridCols: "1fr 1.1fr",
			Gap:      "56px",
		},
	},
	SplitBandRev: styles.Style{
		Display:    "grid",
		GridCols:   "1fr",
		Gap:        "40px",
		AlignItems: "center",
		Lg: &styles.Style{
			GridCols: "1.1fr 1fr",
			Gap:      "56px",
		},
	},
	SplitText: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "16px",
	},
	ArtworkFrame: styles.Style{
		Radius:     "20px",
		Overflow:   "hidden",
		Border:     "1px solid #e2e8f0",
		Bg:         "#ffffff",
		Shadow:     "0 22px 52px rgba(15, 23, 42, 0.10)",
		Transition: "transform 0.35s cubic-bezier(0.22, 1, 0.36, 1), box-shadow 0.35s ease",
		Keyframe:   &ScrollScaleKeyframes,
		Hover: &styles.Style{
			Transform: "translateY(-4px) scale(1.01)",
			Shadow:    "0 30px 64px rgba(37, 99, 235, 0.16)",
		},
		Supports: map[string]*styles.Style{
			"animation-timeline: view()": {
				Animation:         "vx-scroll-artwork linear both",
				AnimationTimeline: "view()",
				AnimationRange:    "entry 0% cover 30%",
			},
		},
		Dark: &styles.Style{
			Border: "1px solid #1e293b",
			Shadow: "0 22px 52px rgba(0, 0, 0, 0.45)",
		},
		ReducedMotion: styles.ReducedMotionNone(),
	},
	ArtworkImg: styles.Style{
		Width:     "100%",
		Height:    "auto",
		Display:   "block",
		ObjectFit: "cover",
	},
	HeroArtBanner: styles.Style{
		MarginTop: "32px",
		Radius:    "22px",
		Overflow:  "hidden",
		Border:    "1px solid #e2e8f0",
		Bg:        "#ffffff",
		Shadow:    "0 24px 60px rgba(15, 23, 42, 0.09)",
		Keyframe:  &ScrollScaleKeyframes,
		Supports: map[string]*styles.Style{
			"animation-timeline: view()": {
				Animation:         "vx-scroll-artwork linear both",
				AnimationTimeline: "view()",
				AnimationRange:    "entry 0% cover 28%",
			},
		},
		Dark: &styles.Style{
			Border: "1px solid #1e293b",
			Shadow: "0 24px 60px rgba(0, 0, 0, 0.42)",
		},
		ReducedMotion: styles.ReducedMotionNone(),
	},
	HeroArtImg: styles.Style{
		Width:   "100%",
		Height:  "auto",
		Display: "block",
	},
	PlaygroundBox: styles.Style{
		MarginTop: "32px",
		Padding:   "28px",
		Radius:    "20px",
		Bg:        "#ffffff",
		Border:    "1px solid #e2e8f0",
		Shadow:    "0 12px 34px rgba(15, 23, 42, 0.06)",
		Dark: &styles.Style{
			Bg:     "#111827",
			Border: "1px solid #1e293b",
		},
	},
	PlaygroundGrid: styles.Style{
		Display:    "grid",
		GridCols:   "1fr",
		Gap:        "24px",
		AlignItems: "start",
		Md: &styles.Style{
			GridCols: "repeat(2, minmax(0, 1fr))",
		},
	},
	FeatureBento: styles.AutoGrid("240px", "18px"),
	ThemePillRow: styles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		Gap:        "8px",
		AlignItems: "center",
	},
	ThemeDot: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "7px",
		Padding:    "6px 12px",
		Radius:     "9999px",
		Border:     "1px solid #e2e8f0",
		Bg:         "#ffffff",
		FontSize:   "0.82rem",
		FontWeight: "600",
		Color:      "#334155",
		Dark: &styles.Style{
			Bg:     "#1e293b",
			Border: "1px solid #334155",
			Color:  "#e2e8f0",
		},
	},
	CTABanner: styles.Style{
		Radius:        "24px",
		Bg:            "linear-gradient(#ffffff, #ffffff) padding-box, conic-gradient(from var(--vx-home-angle), #2563eb, #0284c7, #0d9488, #f59e0b, #2563eb) border-box",
		Border:        "2px solid transparent",
		Shadow:        "0 20px 56px rgba(2, 132, 199, 0.12)",
		Animation:     "vx-home-angle-spin 6s linear infinite",
		Property:      &HomeAngleProperty,
		Keyframe:      &HomeAngleSpinKeyframes,
		ReducedMotion: styles.ReducedMotionNone(),
		Dark: &styles.Style{
			Bg:     "linear-gradient(#0f172a, #0f172a) padding-box, conic-gradient(from var(--vx-home-angle), #3b82f6, #0ea5e9, #14b8a6, #f59e0b, #3b82f6) border-box",
			Shadow: "0 20px 56px rgba(0, 0, 0, 0.45)",
		},
	},
	CTABannerInner: styles.Style{
		Padding:       "48px 32px",
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "center",
		TextAlign:     "center",
		Gap:           "18px",
		Lg: &styles.Style{
			Padding: "64px 48px",
		},
	},
	CTABannerTitle: styles.Style{
		Margin:        "0",
		FontSize:      styles.Fluid("1.9rem", "3.6vw", "2.8rem"),
		FontWeight:    "800",
		LetterSpacing: "-0.03em",
	},
	CTABannerSub: styles.Style{
		Margin:     "0",
		MaxWidth:   "560px",
		FontSize:   "1.05rem",
		LineHeight: "1.6",
		Color:      "#475569",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},
}

// Swatch returns a styled color box for the hero semantic palette card.
func Swatch(bg string) styles.Style {
	return Site.SwatchBox.Merge(styles.Style{Bg: bg})
}

// Dot returns a small colored circle swatch for theme preset pills.
func Dot(bg string) styles.Style {
	return styles.Style{
		Width:  "10px",
		Height: "10px",
		Radius: "9999px",
		Bg:     bg,
	}
}
