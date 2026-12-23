package theme

import "govex/styles"

// LayoutStyles holds shell, navbar, brand, container, and footer styles.
type LayoutStyles struct {
	Shell         styles.Style
	NavOuter      styles.Style
	NavInner      styles.Style
	Brand         styles.Style
	BrandLogo     styles.Style
	BrandMark     styles.Style
	BrandName     styles.Style
	VersionPill   styles.Style
	NavLinks      styles.Style
	NavLink       styles.Style
	NavLinkActive styles.Style
	NavActions    styles.Style
	ThemeSelect   styles.Style
	IconBtn       styles.Style
	Main          styles.Style
	Container     styles.Style
	Footer        styles.Style
	FooterInner   styles.Style
}

var defaultLayoutStyles = LayoutStyles{
	Shell: styles.Style{
		MinHeight:     "100vh",
		Display:       "flex",
		FlexDirection: "column",
		Bg:            "#ffffff",
		Color:         "#0f172a",
		FontFamily:    "system-ui, -apple-system, BlinkMacSystemFont, \"Segoe UI\", Roboto, sans-serif",
		Rules: map[string]*styles.Style{
			":has([data-docs-layout])": {
				Lg: &styles.Style{
					Height:   "100dvh",
					Overflow: "hidden",
				},
			},
			":has([data-docs-layout]) > [data-site-footer]": {
				Display: "none",
			},
		},
		Dark: &styles.Style{
			Bg:    "#0b1120",
			Color: "#f8fafc",
		},
	},
	NavOuter: styles.Style{
		Position:       "sticky",
		Top:            "0",
		ZIndex:         "30",
		Height:         "60px",
		BoxSizing:      "border-box",
		FlexShrink:     "0",
		Bg:             "rgba(255, 255, 255, 0.88)",
		BackdropFilter: "blur(12px)",
		BorderBottom:   "1px solid #e2e8f0",
		Dark: &styles.Style{
			Bg:           "rgba(11, 17, 32, 0.88)",
			BorderBottom: "1px solid #1e293b",
		},
	},
	NavInner: styles.Style{
		MaxWidth:       "1200px",
		Height:         "100%",
		Margin:         "0 auto",
		Padding:        "0 24px",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "16px",
		BoxSizing:      "border-box",
	},
	Brand: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "10px",
		TextDecoration: "none",
		Color:          "#0f172a",
		Dark: &styles.Style{
			Color: "#f8fafc",
		},
	},
	BrandLogo: styles.Style{
		Height:  "34px",
		Width:   "auto",
		Display: "block",
		Radius:  "6px",
		Dark: &styles.Style{
			Bg:      "#ffffff",
			Padding: "2px 8px",
		},
	},
	BrandMark: styles.Style{
		Width:          "30px",
		Height:         "30px",
		Radius:         "9px",
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Bg:             "linear-gradient(135deg, #2563eb, #7c3aed)",
		Color:          "#ffffff",
		FontWeight:     "800",
		FontSize:       "0.95rem",
		Shadow:         "0 4px 12px rgba(37, 99, 235, 0.30)",
	},
	BrandName: styles.Style{
		FontWeight:    "800",
		FontSize:      "1.15rem",
		LetterSpacing: "-0.02em",
	},
	VersionPill: styles.Style{
		FontSize:   "0.72rem",
		FontWeight: "600",
		Padding:    "2px 8px",
		Radius:     "9999px",
		Bg:         "#f1f5f9",
		Color:      "#475569",
		Dark: &styles.Style{
			Bg:    "#1e293b",
			Color: "#94a3b8",
		},
	},
	NavLinks: styles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "4px",
	},
	NavLink: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "6px",
		Padding:        "7px 12px",
		Radius:         "8px",
		FontSize:       "0.9rem",
		FontWeight:     "500",
		TextDecoration: "none",
		Color:          "#475569",
		Transition:     "background 0.15s ease, color 0.15s ease",
		Hover: &styles.Style{
			Bg:    "#f1f5f9",
			Color: "#0f172a",
		},
		Dark: &styles.Style{
			Color: "#94a3b8",
			Hover: &styles.Style{
				Bg:    "#1e293b",
				Color: "#f8fafc",
			},
		},
	},
	NavLinkActive: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "6px",
		Padding:        "7px 12px",
		Radius:         "8px",
		FontSize:       "0.9rem",
		FontWeight:     "600",
		TextDecoration: "none",
		Bg:             "#eff6ff",
		Color:          "#1d4ed8",
		Dark: &styles.Style{
			Bg:    "rgba(59, 130, 246, 0.20)",
			Color: "#93c5fd",
		},
	},
	NavActions: styles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "8px",
	},
	ThemeSelect: styles.Style{
		Padding:    "6px 10px",
		Radius:     "8px",
		Border:     "1px solid #e2e8f0",
		Bg:         "#ffffff",
		Color:      "#0f172a",
		FontSize:   "0.82rem",
		FontWeight: "500",
		Cursor:     "pointer",
		Outline:    "none",
		Dark: &styles.Style{
			Bg:     "#1e293b",
			Border: "1px solid #334155",
			Color:  "#f8fafc",
		},
	},
	IconBtn: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "6px",
		Padding:        "7px 12px",
		Radius:         "8px",
		Border:         "1px solid #e2e8f0",
		Bg:             "#ffffff",
		Color:          "#0f172a",
		FontSize:       "0.85rem",
		FontWeight:     "500",
		Cursor:         "pointer",
		TextDecoration: "none",
		Hover: &styles.Style{
			Bg: "#f8fafc",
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
	Main: styles.Style{
		Flex:          "1",
		MinHeight:     "0",
		Display:       "flex",
		FlexDirection: "column",
		Rules: map[string]*styles.Style{
			":has([data-docs-layout])": {
				Lg: &styles.Style{
					Overflow: "hidden",
				},
			},
		},
	},
	Container: styles.Style{
		MaxWidth:  "1200px",
		Margin:    "0 auto",
		Padding:   "0 24px",
		BoxSizing: "border-box",
	},
	Footer: styles.Style{
		BorderTop: "1px solid #e2e8f0",
		MarginTop: "64px",
		Padding:   "28px 0",
		FontSize:  "0.875rem",
		Color:     "#64748b",
		Dark: &styles.Style{
			BorderTop: "1px solid #1e293b",
			Color:     "#94a3b8",
		},
	},
	FooterInner: styles.Style{
		MaxWidth:       "1200px",
		Margin:         "0 auto",
		Padding:        "0 24px",
		Display:        "flex",
		FlexWrap:       "wrap",
		JustifyContent: "space-between",
		AlignItems:     "center",
		Gap:            "12px",
		BoxSizing:      "border-box",
	},
}
