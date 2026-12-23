package theme

import "govex/styles"

// SidebarStyles holds styles for the responsive documentation sidebar layout.
type SidebarStyles struct {
	AppBody             styles.Style
	SidebarDesktop      styles.Style
	SidebarMobileBar    styles.Style
	SidebarToggleBtn    styles.Style
	SidebarMobileMenu   styles.Style
	SidebarNav          styles.Style
	SidebarSection      styles.Style
	SidebarSectionTitle styles.Style
	SidebarDivider      styles.Style
	SidebarGroup        styles.Style
	SidebarHeading      styles.Style
	SidebarLink         styles.Style
	SidebarLinkActive   styles.Style
	ContentMain         styles.Style
	ContentInner        styles.Style
}

// customScrollbarStyle applies modern standard scrollbar-width/scrollbar-color styling
// (with >= 3:1 thumb contrast), isolated overscroll chaining, and a WebKit fallback
// gated inside @supports not (scrollbar-color: auto).
func customScrollbarStyle(lightTrack, darkTrack string) styles.Style {
	return styles.Style{
		Extra: map[string]string{
			"--vx-sb-thumb":       "#708096",
			"--vx-sb-thumb-hover": "#475569",
			"--vx-sb-track":       lightTrack,
			"scrollbar-width":     "thin",
			"scrollbar-color":     "var(--vx-sb-thumb) var(--vx-sb-track)",
			"scrollbar-gutter":    "stable",
			"overscroll-behavior": "contain",
		},
		Dark: &styles.Style{
			Extra: map[string]string{
				"--vx-sb-thumb":       "#64748b",
				"--vx-sb-thumb-hover": "#94a3b8",
				"--vx-sb-track":       darkTrack,
			},
		},
		Supports: map[string]*styles.Style{
			"not (scrollbar-color: auto)": {
				Extra: map[string]string{
					"scrollbar-width": "auto",
				},
				Rules: map[string]*styles.Style{
					"::-webkit-scrollbar": {
						Width:  "8px",
						Height: "8px",
					},
					"::-webkit-scrollbar-track": {
						Bg: "var(--vx-sb-track)",
					},
					"::-webkit-scrollbar-thumb": {
						Bg:     "var(--vx-sb-thumb)",
						Radius: "9999px",
						Border: "2px solid var(--vx-sb-track)",
					},
					"::-webkit-scrollbar-thumb:hover": {
						Bg: "var(--vx-sb-thumb-hover)",
					},
				},
			},
		},
	}
}

var defaultSidebarStyles = SidebarStyles{
	AppBody: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Flex:          "1",
		MinHeight:     "0",
		Lg: &styles.Style{
			FlexDirection: "row",
			AlignItems:    "stretch",
			Height:        "100%",
			Overflow:      "hidden",
		},
	},
	SidebarDesktop: styles.Style{
		Display: "none",
		Lg: &styles.Style{
			Display:     "block",
			Width:       "248px",
			FlexShrink:  "0",
			Height:      "100%",
			BorderRight: "1px solid #e2e8f0",
			Bg:          "#f8fafc",
			Padding:     "20px 14px 32px 14px",
			BoxSizing:   "border-box",
			OverflowY:   "auto",
			OverflowX:   "hidden",
		},
		Dark: &styles.Style{
			Lg: &styles.Style{
				Bg:          "#0f172a",
				BorderRight: "1px solid #1e293b",
			},
		},
	}.Merge(customScrollbarStyle("#f1f5f9", "#0b1120")),
	SidebarMobileBar: styles.Style{
		Display:      "flex",
		AlignItems:   "center",
		Padding:      "10px 20px",
		Bg:           "#f8fafc",
		BorderBottom: "1px solid #e2e8f0",
		Lg: &styles.Style{
			Display: "none",
		},
		Dark: &styles.Style{
			Bg:           "#0f172a",
			BorderBottom: "1px solid #1e293b",
		},
	},
	SidebarToggleBtn: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "6px",
		Padding:    "6px 10px",
		Radius:     "8px",
		Border:     "1px solid #e2e8f0",
		Bg:         "#ffffff",
		Color:      "#0f172a",
		FontSize:   "0.85rem",
		FontWeight: "600",
		Cursor:     "pointer",
		Lg: &styles.Style{
			Display: "none",
		},
		Dark: &styles.Style{
			Bg:     "#1e293b",
			Border: "1px solid #334155",
			Color:  "#f8fafc",
		},
	},
	SidebarMobileMenu: styles.Style{
		Display:      "block",
		Padding:      "16px 20px",
		Bg:           "#f8fafc",
		BorderBottom: "1px solid #e2e8f0",
		MaxHeight:    "calc(100dvh - 110px)",
		OverflowY:    "auto",
		Lg: &styles.Style{
			Display: "none",
		},
		Dark: &styles.Style{
			Bg:           "#0f172a",
			BorderBottom: "1px solid #1e293b",
		},
	}.Merge(customScrollbarStyle("#f1f5f9", "#0b1120")),
	SidebarNav: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "16px",
	},
	SidebarSection: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "6px",
	},
	SidebarSectionTitle: styles.Style{
		Margin:        "0",
		Padding:       "0 10px 8px 10px",
		FontSize:      "0.8rem",
		FontWeight:    "700",
		LetterSpacing: "0.01em",
		Color:         "#0f172a",
		BorderBottom:  "1px solid #e2e8f0",
		Dark: &styles.Style{
			Color:        "#f8fafc",
			BorderBottom: "1px solid #1e293b",
		},
	},
	SidebarDivider: styles.Style{
		Height: "1px",
		Bg:     "#e2e8f0",
		Margin: "4px 10px",
		Dark: &styles.Style{
			Bg: "#1e293b",
		},
	},
	SidebarGroup: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "2px",
	},
	SidebarHeading: styles.Style{
		Margin:     "6px 0 4px 10px",
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "6px",
		FontSize:   "0.76rem",
		FontWeight: "600",
		Color:      "#64748b",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},
	SidebarLink: styles.Style{
		Display:        "block",
		Padding:        "7px 12px 7px 18px",
		Radius:         "8px",
		FontSize:       "0.88rem",
		FontWeight:     "500",
		TextDecoration: "none",
		Color:          "#334155",
		Transition:     "background 0.15s ease, color 0.15s ease",
		Hover: &styles.Style{
			Bg:    "#e2e8f0",
			Color: "#0f172a",
		},
		Dark: &styles.Style{
			Color: "#cbd5e1",
			Hover: &styles.Style{
				Bg:    "#1e293b",
				Color: "#f8fafc",
			},
		},
	},
	SidebarLinkActive: styles.Style{
		Display:        "block",
		Padding:        "7px 12px 7px 16px",
		Radius:         "8px",
		FontSize:       "0.88rem",
		Bg:             "linear-gradient(135deg, #2563eb, #0284c7)",
		Color:          "#ffffff",
		FontWeight:     "600",
		TextDecoration: "none",
		Shadow:         "0 4px 12px rgba(2, 132, 199, 0.28)",
		Hover: &styles.Style{
			Bg:    "linear-gradient(135deg, #1d4ed8, #0369a1)",
			Color: "#ffffff",
		},
		Dark: &styles.Style{
			Bg:     "linear-gradient(135deg, #2563eb, #0ea5e9)",
			Color:  "#ffffff",
			Shadow: "0 4px 14px rgba(14, 165, 233, 0.30)",
			Hover: &styles.Style{
				Bg:    "linear-gradient(135deg, #3b82f6, #38bdf8)",
				Color: "#0f172a",
			},
		},
	},
	ContentMain: styles.Style{
		Flex:          "1",
		MinWidth:      "0",
		Display:       "flex",
		FlexDirection: "column",
		Extra: map[string]string{
			"scroll-behavior": "smooth",
		},
		ReducedMotion: &styles.Style{
			Extra: map[string]string{
				"scroll-behavior": "auto",
			},
		},
		Lg: &styles.Style{
			Height:    "100%",
			OverflowY: "auto",
			OverflowX: "hidden",
		},
	}.Merge(customScrollbarStyle("#f8fafc", "#0b1120")),
	ContentInner: styles.Style{
		Flex: "1",
	},
}
