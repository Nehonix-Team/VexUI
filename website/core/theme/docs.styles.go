package theme

import "govex/styles"

// DocsStyles holds styles for documentation pages, component grids, prop tables, and demo stages.
type DocsStyles struct {
	Section       styles.Style
	SectionTitle  styles.Style
	SectionSub    styles.Style
	FeatureGrid   styles.Style
	ComponentGrid styles.Style
	PreviewBox    styles.Style
	CardLink      styles.Style
	CardLinkTitle styles.Style
	CardLinkDesc  styles.Style
	DocLayout     styles.Style
	DocHeader     styles.Style
	DocTitle      styles.Style
	DocLead       styles.Style
	CodeBlock     styles.Style
	TableWrap     styles.Style
	Table         styles.Style
	Th            styles.Style
	Td            styles.Style
	PropCode      styles.Style
	DemoStage     styles.Style
	DemoCol       styles.Style
	Row           styles.Style
	Col           styles.Style
	Breadcrumb    styles.Style
	CrumbLink     styles.Style

	// CodeBlock & ComponentExample (Preview / Code tabs)
	CodeBox         styles.Style
	CodeBoxHeader   styles.Style
	CodeBoxLang     styles.Style
	CodeBoxCopyBtn  styles.Style
	CodeBoxPre      styles.Style
	ExampleSection  styles.Style
	ExampleHead     styles.Style
	ExampleHash     styles.Style
	ExampleTitle    styles.Style
	ExampleDesc     styles.Style
	TabBar          styles.Style
	TabBtn          styles.Style
	TabBtnActive    styles.Style
	PreviewPanel    styles.Style
	PreviewPanelCol styles.Style
}

var defaultDocsStyles = DocsStyles{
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
	FeatureGrid:   styles.AutoGrid("240px", "16px"),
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
		MaxWidth:  "100%",
		MinWidth:  "0",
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

	// CodeBlock & ComponentExample
	CodeBox: styles.Style{
		Radius:   "12px",
		Overflow: "hidden",
		Bg:       "#0f172a",
		Border:   "1px solid #1e293b",
	},
	CodeBoxHeader: styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Padding:        "8px 14px",
		Bg:             "#1e293b",
		BorderBottom:   "1px solid #334155",
	},
	CodeBoxLang: styles.Style{
		FontFamily:    "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
		FontSize:      "0.72rem",
		FontWeight:    "600",
		TextTransform: "uppercase",
		LetterSpacing: "0.05em",
		Color:         "#94a3b8",
	},
	CodeBoxCopyBtn: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "5px",
		Padding:    "4px 9px",
		Radius:     "6px",
		Border:     "1px solid #334155",
		Bg:         "#0f172a",
		Color:      "#e2e8f0",
		FontSize:   "0.74rem",
		FontWeight: "500",
		Cursor:     "pointer",
		Hover: &styles.Style{
			Bg: "#334155",
		},
	},
	CodeBoxPre: styles.Style{
		Margin:     "0",
		Padding:    "16px 18px",
		Bg:         "#0f172a",
		Color:      "#e2e8f0",
		FontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
		FontSize:   "0.84rem",
		LineHeight: "1.6",
		OverflowX:  "auto",
	},
	ExampleSection: styles.Style{
		Display:         "flex",
		FlexDirection:   "column",
		Gap:             "12px",
		ScrollMarginTop: "80px",
	},
	ExampleHead: styles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "8px",
	},
	ExampleHash: styles.Style{
		Width:          "24px",
		Height:         "24px",
		Radius:         "6px",
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Bg:             "#f1f5f9",
		Color:          "#64748b",
		TextDecoration: "none",
		Transition:     "background 0.15s ease, color 0.15s ease",
		Hover: &styles.Style{
			Bg:    "#eff6ff",
			Color: "#2563eb",
		},
		Dark: &styles.Style{
			Bg:    "#1e293b",
			Color: "#94a3b8",
			Hover: &styles.Style{
				Bg:    "#334155",
				Color: "#60a5fa",
			},
		},
	},
	ExampleTitle: styles.Style{
		Margin:        "0",
		FontSize:      "1.15rem",
		FontWeight:    "700",
		LetterSpacing: "-0.01em",
	},
	ExampleDesc: styles.Style{
		Margin:   "0",
		FontSize: "0.9rem",
		Color:    "#475569",
		Dark: &styles.Style{
			Color: "#94a3b8",
		},
	},
	TabBar: styles.Style{
		Display:      "inline-flex",
		AlignItems:   "center",
		Gap:          "4px",
		BorderBottom: "1px solid #e2e8f0",
		Dark: &styles.Style{
			BorderBottom: "1px solid #1e293b",
		},
	},
	TabBtn: styles.Style{
		Display:      "inline-flex",
		AlignItems:   "center",
		Gap:          "6px",
		Padding:      "8px 14px",
		Bg:           "transparent",
		Border:       "none",
		BorderBottom: "2px solid transparent",
		Color:        "#64748b",
		FontSize:     "0.86rem",
		FontWeight:   "500",
		Cursor:       "pointer",
		MarginBottom: "-1px",
		Hover: &styles.Style{
			Color: "#0f172a",
		},
		Dark: &styles.Style{
			Color: "#94a3b8",
			Hover: &styles.Style{
				Color: "#f8fafc",
			},
		},
	},
	TabBtnActive: styles.Style{
		Color:        "#0f172a",
		FontWeight:   "600",
		BorderBottom: "2px solid #0f172a",
		Dark: &styles.Style{
			Color:        "#f8fafc",
			BorderBottom: "2px solid #f8fafc",
		},
	},
	PreviewPanel: styles.Style{
		Padding:        "16px",
		Radius:         "12px",
		Bg:             "#f8fafc",
		Border:         "1px solid #e2e8f0",
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "12px",
		BoxSizing:      "border-box",
		MaxWidth:       "100%",
		Sm:             &styles.Style{Padding: "28px"},
		Dark: &styles.Style{
			Bg:     "#0f172a",
			Border: "1px solid #1e293b",
		},
	},
	PreviewPanelCol: styles.Style{
		Padding:       "16px",
		Radius:        "12px",
		Bg:            "#f8fafc",
		Border:        "1px solid #e2e8f0",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "14px",
		BoxSizing:     "border-box",
		MaxWidth:      "100%",
		Sm:            &styles.Style{Padding: "28px"},
		Dark: &styles.Style{
			Bg:     "#0f172a",
			Border: "1px solid #1e293b",
		},
	},
}
