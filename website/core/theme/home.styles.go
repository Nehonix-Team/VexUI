package theme

import "github.com/newoxanamerym/GoVex/pkg/styles"

// HeroFloatKeyframes gives the hero artwork a gentle levitation motion.
var HeroFloatKeyframes = styles.DefineKeyframes("vexui-hero-float", map[string]styles.Style{
	"0%":   {Transform: "translateY(0px) rotate(-1.2deg)"},
	"50%":  {Transform: "translateY(-10px) rotate(-0.4deg)"},
	"100%": {Transform: "translateY(0px) rotate(-1.2deg)"},
})

// ScrollRevealKeyframes fades and lifts sections smoothly as they scroll into view.
var ScrollRevealKeyframes = styles.DefineKeyframes("vexui-scroll-reveal", map[string]styles.Style{
	"0%":   {Opacity: "0.08", Transform: "translateY(28px) scale(0.985)"},
	"100%": {Opacity: "1", Transform: "translateY(0px) scale(1)"},
})

// HeroBgFlowKeyframes gently shifts the hero ambient glow.
var HeroBgFlowKeyframes = styles.DefineKeyframes("vexui-hero-glow", map[string]styles.Style{
	"0%":   {BackgroundPosition: "0% 50%"},
	"50%":  {BackgroundPosition: "100% 50%"},
	"100%": {BackgroundPosition: "0% 50%"},
})

func scrollRevealStyle() styles.Style {
	return styles.Style{
		Keyframe:      &ScrollRevealKeyframes,
		ReducedMotion: styles.ReducedMotionNone(),
		Supports: map[string]*styles.Style{
			"animation-timeline: view()": {
				Extra: map[string]string{
					"animation":       "vexui-scroll-reveal linear both",
					"animation-timeline": "view()",
					"animation-range": "entry 0% cover 28%",
				},
			},
		},
	}
}

// HomeStyles holds hero, CTA, showcase board, bento, and landing page section styles.
type HomeStyles struct {
	HeroSection     styles.Style
	HeroGrid        styles.Style
	HeroLeft        styles.Style
	HeroBadgeRow    styles.Style
	InstallPill     styles.Style
	HeroTitle       styles.Style
	HeroTitleAccent styles.Style
	HeroTitleMuted  styles.Style
	HeroSub         styles.Style
	HeroCTAs        styles.Style
	CTAPrimary      styles.Style
	CTASecondary    styles.Style
	HeroMeta        styles.Style
	StatsStrip      styles.Style
	StatItem        styles.Style
	StatValue       styles.Style
	StatLabel       styles.Style

	// Right hero artwork card
	ArtworkFrame  styles.Style
	ArtworkImg    styles.Style
	ArtworkGlow   styles.Style
	ShowcaseWrap  styles.Style
	ShowcaseBoard styles.Style
	SwatchGrid    styles.Style
	SwatchTile    styles.Style
	SwatchBox     styles.Style
	SwatchLabel   styles.Style

	// Scroll-animated sections & Bento grid
	RevealSection  styles.Style
	SectionHead    styles.Style
	SectionEyebrow styles.Style
	BentoGrid      styles.Style
	BentoWide      styles.Style
	SplitShowcase  styles.Style
	BulletList     styles.Style
	BulletItem     styles.Style
	BulletIcon     styles.Style
	CtaBanner      styles.Style
	CtaBannerTitle styles.Style
	CtaBannerSub   styles.Style
	CtaBannerRow   styles.Style
	CtaLightBtn    styles.Style
	CtaGhostBtn    styles.Style
}

var defaultHomeStyles = HomeStyles{
	HeroSection: styles.Style{
		Position:       "relative",
		Overflow:       "hidden",
		BorderBottom:   "1px solid #e2e8f0",
		Bg:             "radial-gradient(circle at 18% 20%, rgba(37,99,235,0.10), transparent 42%), radial-gradient(circle at 82% 30%, rgba(124,58,237,0.12), transparent 44%), radial-gradient(#cbd5e1 1px, transparent 1px), #f8fafc",
		BackgroundSize: "100% 100%, 100% 100%, 24px 24px, 100% 100%",
		Dark: &styles.Style{
			BorderBottom:   "1px solid #1e293b",
			Bg:             "radial-gradient(circle at 18% 20%, rgba(59,130,246,0.18), transparent 42%), radial-gradient(circle at 82% 30%, rgba(139,92,246,0.20), transparent 44%), radial-gradient(#1e293b 1px, transparent 1px), #0b1120",
			BackgroundSize: "100% 100%, 100% 100%, 24px 24px, 100% 100%",
		},
	},
	HeroGrid: styles.Style{
		Display:       "grid",
		GridCols:      "1fr",
		Gap:           "44px",
		AlignItems:    "center",
		PaddingTop:    "52px",
		PaddingBottom: "56px",
		Lg: &styles.Style{
			GridCols:      "1.02fr 0.98fr",
			PaddingTop:    "76px",
			PaddingBottom: "76px",
		},
	},
	HeroLeft: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "flex-start",
		Gap:           "20px",
	},
	HeroBadgeRow: styles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "8px",
	},
	InstallPill: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "8px",
		Padding:        "7px 14px",
		Radius:         "9999px",
		Border:         "1px solid #e2e8f0",
		Bg:             "rgba(255,255,255,0.86)",
		BackdropFilter: "blur(8px)",
		Color:          "#334155",
		FontFamily:     "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
		FontSize:       "0.8rem",
		MaxWidth:       "100%",
		OverflowX:      "auto",
		Shadow:         "0 2px 10px rgba(15,23,42,0.04)",
		Dark: &styles.Style{
			Border: "1px solid #334155",
			Bg:     "rgba(30,41,59,0.80)",
			Color:  "#cbd5e1",
		},
	},
	HeroTitle: styles.Style{
		Margin:        "0",
		FontSize:      styles.Fluid("2.4rem", "5vw", "4rem"),
		LineHeight:    "1.05",
		LetterSpacing: "-0.04em",
		FontWeight:    "800",
		Color:         "#0f172a",
		Dark: &styles.Style{
			Color: "#f8fafc",
		},
	},
	HeroTitleAccent: styles.Style{
		Bg: "linear-gradient(120deg, " + styles.Var("vx-primary", "#2563eb") + ", " + styles.Var("vx-secondary", "#7c3aed") + ", " + styles.Var("vx-accent", "#0d9488") + ")",
		Extra: map[string]string{
			"-webkit-background-clip": "text",
			"background-clip":         "text",
			"color":                   "transparent",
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
		MaxWidth:   "540px",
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
		Bg:             "linear-gradient(135deg, " + styles.Var("vx-primary", "#2563eb") + ", " + styles.Var("vx-secondary", "#7c3aed") + ")",
		Color:          "#ffffff",
		FontWeight:     "600",
		FontSize:       "0.95rem",
		TextDecoration: "none",
		Shadow:         "0 10px 26px rgba(37, 99, 235, 0.28)",
		Transition:     "transform 0.16s ease, box-shadow 0.16s ease",
		Hover: &styles.Style{
			Transform: "translateY(-2px)",
			Shadow:    "0 14px 32px rgba(37, 99, 235, 0.36)",
		},
	},
	CTASecondary: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "8px",
		Padding:        "13px 22px",
		Radius:         "9999px",
		Bg:             "rgba(255,255,255,0.85)",
		Border:         "1px solid #cbd5e1",
		Color:          "#0f172a",
		FontWeight:     "600",
		FontSize:       "0.95rem",
		TextDecoration: "none",
		Transition:     "background 0.15s ease, transform 0.15s ease",
		Hover: &styles.Style{
			Bg:        "#ffffff",
			Transform: "translateY(-1px)",
		},
		Dark: &styles.Style{
			Bg:     "rgba(30,41,59,0.85)",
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
	StatsStrip: styles.Style{
		Display:       "grid",
		GridCols:      "repeat(2, minmax(0, 1fr))",
		Gap:           "12px",
		Width:         "100%",
		MaxWidth:      "500px",
		PaddingTop:    "8px",
		Sm: &styles.Style{
			GridCols: "repeat(4, minmax(0, 1fr))",
		},
	},
	StatItem: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "2px",
		Padding:       "10px 12px",
		Radius:        "12px",
		Bg:            "rgba(255,255,255,0.72)",
		Border:        "1px solid rgba(226,232,240,0.9)",
		Dark: &styles.Style{
			Bg:     "rgba(15,23,42,0.65)",
			Border: "1px solid #1e293b",
		},
	},
	StatValue: styles.Style{
		FontSize:           "1.15rem",
		FontWeight:         "800",
		FontVariantNumeric: "tabular-nums",
		Color:              "#0f172a",
		Dark: &styles.Style{
			Color: "#f8fafc",
		},
	},
	StatLabel: styles.Style{
		FontSize: "0.72rem",
		Color:    "#64748b",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},

	// Right hero artwork
	ArtworkGlow: styles.Style{
		Position:  "relative",
		Animation: "vexui-hero-float 6.5s ease-in-out infinite",
		Keyframe:  &HeroFloatKeyframes,
		ReducedMotion: styles.ReducedMotionNone(),
	},
	ArtworkFrame: styles.Style{
		Padding:        "10px",
		Radius:         "24px",
		Bg:             "rgba(255, 255, 255, 0.78)",
		BackdropFilter: "blur(12px)",
		Border:         "1px solid rgba(226, 232, 240, 0.9)",
		Shadow:         "0 28px 70px rgba(37, 99, 235, 0.16), 0 8px 24px rgba(15, 23, 42, 0.08)",
		Dark: &styles.Style{
			Bg:     "rgba(15, 23, 42, 0.72)",
			Border: "1px solid rgba(148, 163, 184, 0.20)",
			Shadow: "0 28px 70px rgba(0, 0, 0, 0.55), 0 0 40px rgba(99, 102, 241, 0.18)",
		},
	},
	ArtworkImg: styles.Style{
		Display:   "block",
		Width:     "100%",
		Height:    "auto",
		Radius:    "16px",
		ObjectFit: "cover",
	},

	ShowcaseWrap: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "16px",
		Padding:       "24px",
		Radius:        "20px",
		Bg:            "#f8fafc",
		Border:        "1px solid #e2e8f0",
		Shadow:        "0 20px 50px rgba(15, 23, 42, 0.08)",
		Dark: &styles.Style{
			Bg:     "#111827",
			Border: "1px solid #1e293b",
			Shadow: "0 20px 50px rgba(0, 0, 0, 0.40)",
		},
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
		Transition:    "transform 0.16s ease",
		Hover:         &styles.Style{Transform: "translateY(-2px)"},
		Dark: &styles.Style{
			Bg:     "#1e293b",
			Border: "1px solid #334155",
		},
	},
	SwatchBox: styles.Style{
		Width:  "38px",
		Height: "38px",
		Radius: "10px",
	},
	SwatchLabel: styles.Style{
		FontSize:   "0.72rem",
		FontWeight: "600",
		Color:      "#475569",
		Dark: &styles.Style{
			Color: "#cbd5e1",
		},
	},

	// Scroll-animated sections
	RevealSection: scrollRevealStyle().Merge(styles.Style{
		PaddingTop:    "56px",
		PaddingBottom: "24px",
	}),
	SectionHead: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "flex-start",
		Gap:           "8px",
		MarginBottom:  "28px",
	},
	SectionEyebrow: styles.Style{
		Display:       "inline-flex",
		AlignItems:    "center",
		Gap:           "6px",
		FontSize:      "0.76rem",
		FontWeight:    "700",
		TextTransform: "uppercase",
		LetterSpacing: "0.08em",
		Color:         styles.Var("vx-primary", "#2563eb"),
	},
	BentoGrid: styles.Style{
		Display:  "grid",
		GridCols: "1fr",
		Gap:      "20px",
		Md: &styles.Style{
			GridCols: "repeat(2, minmax(0, 1fr))",
		},
	},
	BentoWide: styles.Style{
		Md: &styles.Style{
			GridColumn: "span 2",
		},
	},
	SplitShowcase: styles.Style{
		Display:    "grid",
		GridCols:   "1fr",
		Gap:        "32px",
		AlignItems: "center",
		Lg: &styles.Style{
			GridCols: "0.95fr 1.05fr",
		},
	},
	BulletList: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "14px",
		Margin:        "0",
		Padding:       "0",
		ListStyle:     "none",
	},
	BulletItem: styles.Style{
		Display:    "flex",
		AlignItems: "flex-start",
		Gap:        "12px",
		FontSize:   "0.95rem",
		LineHeight: "1.5",
		Color:      "#334155",
		Dark: &styles.Style{
			Color: "#cbd5e1",
		},
	},
	BulletIcon: styles.Style{
		Width:          "28px",
		Height:         "28px",
		Radius:         "8px",
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		FlexShrink:     "0",
		Bg:             "rgba(37, 99, 235, 0.10)",
		Color:          styles.Var("vx-primary", "#2563eb"),
		Dark: &styles.Style{
			Bg: "rgba(59, 130, 246, 0.18)",
		},
	},
	CtaBanner: styles.Style{
		MarginTop:      "56px",
		Padding:        "44px 32px",
		Radius:         "24px",
		Bg:             "linear-gradient(125deg, #0f172a, #1e1b4b, #0f172a)",
		BackgroundSize: "200% 200%",
		Color:          "#ffffff",
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		TextAlign:      "center",
		Gap:            "16px",
		Shadow:         "0 24px 60px rgba(15, 23, 42, 0.22)",
		Animation:      "vexui-hero-glow 8s ease infinite",
		Keyframe:       &HeroBgFlowKeyframes,
		ReducedMotion:  styles.ReducedMotionNone(),
		Dark: &styles.Style{
			Border: "1px solid rgba(148, 163, 184, 0.18)",
		},
	},
	CtaBannerTitle: styles.Style{
		Margin:        "0",
		FontSize:      styles.Fluid("1.65rem", "3vw", "2.4rem"),
		FontWeight:    "800",
		LetterSpacing: "-0.03em",
	},
	CtaBannerSub: styles.Style{
		Margin:     "0",
		MaxWidth:   "540px",
		FontSize:   "1rem",
		LineHeight: "1.6",
		Color:      "#cbd5e1",
	},
	CtaBannerRow: styles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		JustifyContent: "center",
		Gap:            "12px",
		MarginTop:      "6px",
	},
	CtaLightBtn: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "8px",
		Padding:        "12px 24px",
		Radius:         "9999px",
		Bg:             "#ffffff",
		Color:          "#0f172a",
		FontWeight:     "700",
		FontSize:       "0.92rem",
		TextDecoration: "none",
		Transition:     "transform 0.15s ease",
		Hover:          &styles.Style{Transform: "translateY(-2px)"},
	},
	CtaGhostBtn: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "8px",
		Padding:        "12px 22px",
		Radius:         "9999px",
		Bg:             "rgba(255,255,255,0.10)",
		Border:         "1px solid rgba(255,255,255,0.25)",
		Color:          "#ffffff",
		FontWeight:     "600",
		FontSize:       "0.92rem",
		TextDecoration: "none",
		Transition:     "background 0.15s ease",
		Hover:          &styles.Style{Bg: "rgba(255,255,255,0.18)"},
	},
}

// Swatch returns a styled color box for the semantic palette card.
func Swatch(bg string) styles.Style {
	return Site.SwatchBox.Merge(styles.Style{Bg: bg})
}
