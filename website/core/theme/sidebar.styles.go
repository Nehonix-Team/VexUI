package theme

import "govex/styles"

// SidebarStyles holds styles for the responsive documentation sidebar layout.
type SidebarStyles struct {
	AppBody           styles.Style
	SidebarDesktop    styles.Style
	SidebarMobileBar  styles.Style
	SidebarToggleBtn  styles.Style
	SidebarMobileMenu styles.Style
	SidebarNav        styles.Style
	SidebarSection    styles.Style
	SidebarSectionTitle styles.Style
	SidebarDivider    styles.Style
	SidebarGroup      styles.Style
	SidebarHeading    styles.Style
	SidebarLink       styles.Style
	SidebarLinkActive styles.Style
	ContentMain       styles.Style
}

var defaultSidebarStyles = SidebarStyles{
	AppBody: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Flex:          "1",
		Lg: &styles.Style{
			FlexDirection: "row",
			AlignItems:    "flex-start",
		},
	},
	SidebarDesktop: styles.Style{
		Display: "none",
		Lg: &styles.Style{
			Display:     "block",
			Width:       "236px",
			FlexShrink:  "0",
			AlignSelf:   "flex-start",
			BorderRight: "1px solid #e2e8f0",
			Bg:          "#f8fafc",
			Padding:     "20px 14px",
			BoxSizing:   "border-box",
			Position:    "sticky",
			Top:         "58px",
			Height:      "calc(100vh - 58px)",
			OverflowY:   "auto",
		},
		Dark: &styles.Style{
			Lg: &styles.Style{
				Bg:          "#0f172a",
				BorderRight: "1px solid #1e293b",
			},
		},
	},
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
		Lg: &styles.Style{
			Display: "none",
		},
		Dark: &styles.Style{
			Bg:           "#0f172a",
			BorderBottom: "1px solid #1e293b",
		},
	},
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
		Margin:        "6px 0 4px 10px",
		Display:       "inline-flex",
		AlignItems:    "center",
		Gap:           "6px",
		FontSize:      "0.76rem",
		FontWeight:    "600",
		Color:         "#64748b",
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
		Bg:             "linear-gradient(135deg, #2563eb, #4f46e5)",
		Color:          "#ffffff",
		FontWeight:     "600",
		TextDecoration: "none",
		Shadow:         "0 4px 12px rgba(37, 99, 235, 0.28)",
		Hover: &styles.Style{
			Bg:    "linear-gradient(135deg, #1d4ed8, #4338ca)",
			Color: "#ffffff",
		},
		Dark: &styles.Style{
			Bg:     "linear-gradient(135deg, #3b82f6, #6366f1)",
			Color:  "#ffffff",
			Shadow: "0 4px 14px rgba(59, 130, 246, 0.35)",
			Hover: &styles.Style{
				Bg:    "linear-gradient(135deg, #60a5fa, #818cf8)",
				Color: "#0f172a",
			},
		},
	},
	ContentMain: styles.Style{
		Flex:     "1",
		MinWidth: "0",
	},
}
