package theme

import "govex/styles"

// HomeStyles holds hero, CTA, showcase board, and semantic swatch styles for the landing page.
type HomeStyles struct {
	HeroGrid       styles.Style
	HeroLeft       styles.Style
	InstallPill    styles.Style
	HeroTitle      styles.Style
	HeroTitleMuted styles.Style
	HeroSub        styles.Style
	HeroCTAs       styles.Style
	CTAPrimary     styles.Style
	CTASecondary   styles.Style
	HeroMeta       styles.Style
	ShowcaseWrap   styles.Style
	ShowcaseBoard  styles.Style
	SwatchGrid     styles.Style
	SwatchTile     styles.Style
	SwatchBox      styles.Style
	SwatchLabel    styles.Style
}

var defaultHomeStyles = HomeStyles{
	HeroGrid: styles.Style{
		Display:       "grid",
		GridCols:      "1fr",
		Gap:           "48px",
		AlignItems:    "center",
		PaddingTop:    "56px",
		PaddingBottom: "56px",
		Lg: &styles.Style{
			GridCols:      "1.05fr 0.95fr",
			PaddingTop:    "80px",
			PaddingBottom: "72px",
		},
	},
	HeroLeft: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "flex-start",
		Gap:           "22px",
	},
	InstallPill: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "8px",
		Padding:    "7px 14px",
		Radius:     "9999px",
		Border:     "1px solid #e2e8f0",
		Bg:         "#f8fafc",
		Color:      "#334155",
		FontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
		FontSize:   "0.8rem",
		MaxWidth:   "100%",
		OverflowX:  "auto",
		Dark: &styles.Style{
			Border: "1px solid #334155",
			Bg:     "#1e293b",
			Color:  "#cbd5e1",
		},
	},
	HeroTitle: styles.Style{
		Margin:        "0",
		FontSize:      styles.Fluid("2.4rem", "5vw", "3.9rem"),
		LineHeight:    "1.06",
		LetterSpacing: "-0.035em",
		FontWeight:    "800",
		Color:         "#0f172a",
		Dark: &styles.Style{
			Color: "#f8fafc",
		},
	},
	HeroTitleMuted: styles.Style{
		FontWeight: "400",
		Color:      "#334155",
		Dark: &styles.Style{
			Color: "#cbd5e1",
		},
	},
	HeroSub: styles.Style{
		Margin:     "0",
		MaxWidth:   "520px",
		FontSize:   "1.125rem",
		LineHeight: "1.6",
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
		Shadow:         "0 8px 20px rgba(15, 23, 42, 0.16)",
		Transition:     "transform 0.15s ease, opacity 0.15s ease",
		Hover: &styles.Style{
			Opacity:   "0.92",
			Transform: "translateY(-1px)",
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
		Bg:             "#f1f5f9",
		Color:          "#0f172a",
		FontWeight:     "600",
		FontSize:       "0.95rem",
		TextDecoration: "none",
		Transition:     "background 0.15s ease",
		Hover: &styles.Style{
			Bg: "#e2e8f0",
		},
		Dark: &styles.Style{
			Bg:    "#1e293b",
			Color: "#f8fafc",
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
	ShowcaseWrap: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "16px",
		Padding:       "24px",
		Radius:        "20px",
		Bg:            "#f8fafc",
		Border:        "1px solid #e2e8f0",
		Shadow:        "0 20px 50px rgba(15, 23, 42, 0.08)",
		Lg: &styles.Style{
			Transform: "rotate(-1.5deg)",
		},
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
}

// Swatch returns a styled color box for the hero semantic palette card.
func Swatch(bg string) styles.Style {
	return Site.SwatchBox.Merge(styles.Style{Bg: bg})
}
