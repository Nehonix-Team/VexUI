package theme

import "govex/styles"

// Site holds all shared styles for the VexUI public documentation website (100% govex/styles).
var Site = struct {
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
	IconBtn       styles.Style
	Main          styles.Style
	Container     styles.Style
	Footer        styles.Style
	FooterInner   styles.Style

	// Hero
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

	// Right floating showcase cards (daisyUI-inspired)
	ShowcaseWrap  styles.Style
	ShowcaseBoard styles.Style
	SwatchGrid    styles.Style
	SwatchTile    styles.Style
	SwatchBox     styles.Style
	SwatchLabel   styles.Style

	// Features & Sections
	Section       styles.Style
	SectionTitle  styles.Style
	SectionSub    styles.Style
	FeatureGrid   styles.Style
	ComponentGrid styles.Style
	PreviewBox    styles.Style
	CardLink      styles.Style
	CardLinkTitle styles.Style
	CardLinkDesc  styles.Style

	// Docs
	DocLayout  styles.Style
	DocHeader  styles.Style
	DocTitle   styles.Style
	DocLead    styles.Style
	CodeBlock  styles.Style
	TableWrap  styles.Style
	Table      styles.Style
	Th         styles.Style
	Td         styles.Style
	PropCode   styles.Style
	DemoStage  styles.Style
	Row        styles.Style
	Col        styles.Style
	Breadcrumb styles.Style
	CrumbLink  styles.Style

	// Responsive Sidebar
	AppBody           styles.Style
	SidebarDesktop    styles.Style
	SidebarMobileBar  styles.Style
	SidebarToggleBtn  styles.Style
	SidebarMobileMenu styles.Style
	SidebarNav        styles.Style
	SidebarGroup      styles.Style
	SidebarHeading    styles.Style
	SidebarLink       styles.Style
	SidebarLinkActive styles.Style
	ContentMain       styles.Style
	DemoCol           styles.Style
}{
	Shell: styles.Style{
		MinHeight:     "100vh",
		Display:       "flex",
		FlexDirection: "column",
		Bg:            "#ffffff",
		Color:         "#0f172a",
		FontFamily:    "system-ui, -apple-system, BlinkMacSystemFont, \"Segoe UI\", Roboto, sans-serif",
		Dark: &styles.Style{
			Bg:    "#0b1120",
			Color: "#f8fafc",
		},
	},
	NavOuter: styles.Style{
		Position:       "sticky",
		Top:            "0",
		ZIndex:         "30",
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
		Margin:         "0 auto",
		Padding:        "12px 24px",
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
		Bg:    "#eff6ff",
		Color: "#1d4ed8",
		Dark: &styles.Style{
			Bg:    "rgba(59, 130, 246, 0.18)",
			Color: "#93c5fd",
		},
	},
	NavActions: styles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "8px",
	},
	IconBtn: styles.Style{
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
		Flex: "1",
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

	// Hero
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
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "8px",
		Padding:        "7px 14px",
		Radius:         "9999px",
		Border:         "1px solid #e2e8f0",
		Bg:             "#f8fafc",
		Color:          "#334155",
		FontFamily:     "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
		FontSize:       "0.8rem",
		MaxWidth:       "100%",
		OverflowX:      "auto",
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

	// Right showcase board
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

	// Sections
	Section: styles.Style{
		PaddingTop:    "40px",
		PaddingBottom: "40px",
	},
	SectionTitle: styles.Style{
		Margin:        "0 0 8px 0",
		FontSize:      "1.75rem",
		FontWeight:    "800",
		LetterSpacing: "-0.025em",
	},
	SectionSub: styles.Style{
		Margin:   "0 0 24px 0",
		FontSize: "1rem",
		Color:    "#475569",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},
	FeatureGrid: styles.AutoGrid("240px", "16px"),
	ComponentGrid: styles.AutoGrid("280px", "20px"),
	PreviewBox: styles.Style{
		MinHeight:      "128px",
		Padding:        "20px",
		Radius:         "10px",
		Bg:             "#f1f5f9",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
		FlexWrap:       "wrap",
		Gap:            "8px",
		BoxSizing:      "border-box",
		Dark: &styles.Style{
			Bg: "#0f172a",
		},
	},
	CardLink: styles.Style{
		Display:        "flex",
		FlexDirection:  "column",
		Gap:            "12px",
		Padding:        "16px",
		Radius:         "14px",
		Border:         "1px solid #e2e8f0",
		Bg:             "#ffffff",
		Color:          "#0f172a",
		TextDecoration: "none",
		Transition:     "border-color 0.15s ease, box-shadow 0.15s ease, transform 0.15s ease",
		Hover: &styles.Style{
			BorderColor: "#2563eb",
			Shadow:      "0 10px 24px rgba(15, 23, 42, 0.08)",
			Transform:   "translateY(-2px)",
		},
		Dark: &styles.Style{
			Bg:     "#111827",
			Border: "1px solid #1e293b",
			Color:  "#f8fafc",
			Hover: &styles.Style{
				BorderColor: "#3b82f6",
			},
		},
	},
	CardLinkTitle: styles.Style{
		Margin:     "0",
		FontSize:   "1.05rem",
		FontWeight: "700",
	},
	CardLinkDesc: styles.Style{
		Margin:     "0",
		FontSize:   "0.875rem",
		LineHeight: "1.45",
		Color:      "#475569",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},

	// Docs
	DocLayout: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "28px",
		PaddingTop:    "40px",
		PaddingBottom: "48px",
		MaxWidth:      "920px",
	},
	DocHeader: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "8px",
	},
	DocTitle: styles.Style{
		Margin:        "0",
		FontSize:      "2.2rem",
		FontWeight:    "800",
		LetterSpacing: "-0.03em",
	},
	DocLead: styles.Style{
		Margin:     "0",
		FontSize:   "1.05rem",
		LineHeight: "1.6",
		Color:      "#475569",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},
	CodeBlock: styles.Style{
		Margin:     "0",
		Padding:    "16px 18px",
		Radius:     "12px",
		Bg:         "#0f172a",
		Color:      "#e2e8f0",
		FontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
		FontSize:   "0.84rem",
		LineHeight: "1.6",
		OverflowX:  "auto",
		Border:     "1px solid #1e293b",
	},
	TableWrap: styles.Style{
		OverflowX: "auto",
		Radius:    "12px",
		Border:    "1px solid #e2e8f0",
		Dark: &styles.Style{
			Border: "1px solid #1e293b",
		},
	},
	Table: styles.Style{
		Width:          "100%",
		BorderCollapse: "collapse",
		FontSize:       "0.875rem",
	},
	Th: styles.Style{
		TextAlign:    "left",
		Padding:      "10px 14px",
		Bg:           "#f8fafc",
		BorderBottom: "1px solid #e2e8f0",
		FontWeight:   "600",
		Dark: &styles.Style{
			Bg:           "#1e293b",
			BorderBottom: "1px solid #334155",
		},
	},
	Td: styles.Style{
		Padding:       "10px 14px",
		BorderBottom:  "1px solid #e2e8f0",
		VerticalAlign: "top",
		Dark: &styles.Style{
			BorderBottom: "1px solid #1e293b",
		},
	},
	PropCode: styles.Style{
		FontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
		FontSize:   "0.82rem",
		Padding:    "2px 6px",
		Radius:     "5px",
		Bg:         "#f1f5f9",
		Color:      "#1d4ed8",
		Dark: &styles.Style{
			Bg:    "#1e293b",
			Color: "#93c5fd",
		},
	},
	DemoStage: styles.Style{
		Padding:    "28px",
		Radius:     "12px",
		Bg:         "#f8fafc",
		Border:     "1px solid #e2e8f0",
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "12px",
		Dark: &styles.Style{
			Bg:     "#0f172a",
			Border: "1px solid #1e293b",
		},
	},
	Row: styles.Row("12px").Merge(styles.Style{
		AlignItems: "center",
	}),
	Col: styles.Col("12px"),
	Breadcrumb: styles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "8px",
		FontSize:   "0.85rem",
		Color:      "#64748b",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},
	CrumbLink: styles.Style{
		Color:          "#2563eb",
		TextDecoration: "none",
		Dark: &styles.Style{
			Color: "#60a5fa",
		},
	},

	// Responsive Sidebar
	AppBody: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Flex:          "1",
		Lg: &styles.Style{
			FlexDirection: "row",
			AlignItems:    "stretch",
		},
	},
	SidebarDesktop: styles.Style{
		Display: "none",
		Lg: &styles.Style{
			Display:      "block",
			Width:        "236px",
			FlexShrink:   "0",
			BorderRight:  "1px solid #e2e8f0",
			Bg:           "#f8fafc",
			Padding:      "20px 14px",
			BoxSizing:    "border-box",
			Position:     "sticky",
			Top:          "58px",
			Height:       "calc(100vh - 58px)",
			OverflowY:    "auto",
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
		Gap:           "20px",
	},
	SidebarGroup: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "2px",
	},
	SidebarHeading: styles.Style{
		Margin:        "0 0 6px 10px",
		FontSize:      "0.72rem",
		FontWeight:    "700",
		TextTransform: "uppercase",
		LetterSpacing: "0.06em",
		Color:         "#64748b",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},
	SidebarLink: styles.Style{
		Display:        "block",
		Padding:        "7px 10px",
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
		Bg:             "#eff6ff",
		Color:          "#1d4ed8",
		FontWeight:     "600",
		TextDecoration: "none",
		Dark: &styles.Style{
			Bg:    "rgba(59, 130, 246, 0.20)",
			Color: "#93c5fd",
		},
	},
	ContentMain: styles.Style{
		Flex:     "1",
		MinWidth: "0",
	},
	DemoCol: styles.Style{
		Padding:       "28px",
		Radius:        "12px",
		Bg:            "#f8fafc",
		Border:        "1px solid #e2e8f0",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "16px",
		MaxWidth:      "480px",
		Dark: &styles.Style{
			Bg:     "#0f172a",
			Border: "1px solid #1e293b",
		},
	},
}

// Swatch returns a styled color box for the hero semantic palette card.
func Swatch(bg string) styles.Style {
	return Site.SwatchBox.Merge(styles.Style{Bg: bg})
}
