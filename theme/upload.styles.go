package theme

import "govex/styles"

// UploadStyles defines typed Go styles for the <FileUpload /> component.
type UploadStyles struct {
	Root         styles.Style
	Dropzone     styles.Style
	DropzoneIcon styles.Style
	DropTitle    styles.Style
	DropHint     styles.Style
	FileInput    styles.Style
	ErrorBanner  styles.Style
	PreviewGrid  styles.Style
	Card         styles.Style
	ThumbWrap    styles.Style
	ThumbImg     styles.Style
	ThumbIcon    styles.Style
	CroppedBadge styles.Style
	CardBody     styles.Style
	FileName     styles.Style
	FileMeta     styles.Style
	CardActions  styles.Style
	ActionBtn    styles.Style
	ActionDanger styles.Style
	FooterBar    styles.Style
	FooterCount  styles.Style
	FooterBtns   styles.Style
	BtnPrimary   styles.Style
	BtnGhost     styles.Style
	ProgressWrap styles.Style
	ProgressMeta styles.Style
	ProgressTrack styles.Style
	ProgressFill styles.Style

	// Rounded preview overlay
	PreviewOverlay styles.Style
	PreviewModal   styles.Style
	PreviewHeader  styles.Style
	PreviewTitle   styles.Style
	PreviewBody    styles.Style
	PreviewFooter  styles.Style

	// Crop modal
	CropOverlay  styles.Style
	CropModal    styles.Style
	CropHeader   styles.Style
	CropTitle    styles.Style
	CropViewport styles.Style
	CropImage    styles.Style
	CropFrame    styles.Style
	CropHandle   styles.Style
	CropControls styles.Style
	CropRow      styles.Style
	CropLabel    styles.Style
	CropRatioBtn styles.Style
	CropRatioOn  styles.Style
	CropFooter   styles.Style
}

// Upload holds the compiled typed styles for VexUI's <FileUpload />.
var Upload = UploadStyles{
	Root: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "14px",
		Width:         "100%",
	},
	Dropzone: styles.Style{
		Position:       "relative",
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "8px",
		Padding:        "32px 20px",
		Radius:         "16px",
		Border:         "2px dashed " + styles.Var("border", "#cbd5e1"),
		Bg:             styles.Var("surface", "#f8fafc"),
		Color:          styles.Var("text", "#0f172a"),
		TextAlign:      "center",
		Cursor:         "pointer",
		Transition:     "border-color 180ms ease, background 180ms ease, transform 180ms ease",
		Hover: &styles.Style{
			Border: "2px dashed " + styles.Var("primary", "#2563eb"),
			Bg:     "rgba(37, 99, 235, 0.04)",
		},
		Dark: &styles.Style{
			Border: "2px dashed rgba(148, 163, 184, 0.3)",
			Bg:     "rgba(15, 23, 42, 0.55)",
			Color:  "#f8fafc",
		},
	},
	DropzoneIcon: styles.Style{
		Width:          "44px",
		Height:         "44px",
		Radius:         "999px",
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Bg:             "rgba(37, 99, 235, 0.1)",
		Color:          styles.Var("primary", "#2563eb"),
		MarginBottom:   "4px",
	},
	DropTitle: styles.Style{
		FontSize:   "0.96rem",
		FontWeight: "600",
		Margin:     "0",
	},
	DropHint: styles.Style{
		FontSize: "0.8rem",
		Color:    styles.Var("text-muted", "#64748b"),
		Margin:   "0",
	},
	FileInput: styles.Style{
		Position: "absolute",
		Inset:    "0",
		Width:    "100%",
		Height:   "100%",
		Opacity:  "0",
		Cursor:   "pointer",
	},
	ErrorBanner: styles.Style{
		Padding:    "10px 14px",
		Radius:     "10px",
		FontSize:   "0.84rem",
		FontWeight: "500",
		Color:      "#b91c1c",
		Bg:         "rgba(239, 68, 68, 0.08)",
		Border:     "1px solid rgba(239, 68, 68, 0.28)",
		Display:    "flex",
		AlignItems: "center",
		Gap:        "8px",
	},
	PreviewGrid: styles.Style{
		Display:             "grid",
		GridTemplateColumns: "repeat(auto-fill, minmax(180px, 1fr))",
		Gap:                 "12px",
	},
	Card: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Radius:        "12px",
		Overflow:      "hidden",
		Border:        "1px solid " + styles.Var("border", "#e2e8f0"),
		Bg:            styles.Var("surface", "#ffffff"),
		Shadow:        "0 4px 12px rgba(15, 23, 42, 0.04)",
		Dark: &styles.Style{
			Border: "1px solid rgba(148, 163, 184, 0.18)",
			Bg:     "rgba(15, 23, 42, 0.72)",
		},
	},
	ThumbWrap: styles.Style{
		Position:       "relative",
		Width:          "100%",
		Height:         "126px",
		Bg:             "rgba(148, 163, 184, 0.12)",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Overflow:       "hidden",
	},
	ThumbImg: styles.Style{
		Width:     "100%",
		Height:    "100%",
		ObjectFit: "cover",
	},
	ThumbIcon: styles.Style{
		Color: styles.Var("text-muted", "#64748b"),
	},
	CroppedBadge: styles.Style{
		Position:      "absolute",
		Top:           "8px",
		Left:          "8px",
		Padding:       "2px 8px",
		Radius:        "999px",
		FontSize:      "0.68rem",
		FontWeight:    "700",
		LetterSpacing: "0.04em",
		TextTransform: "uppercase",
		Bg:            "rgba(37, 99, 235, 0.92)",
		Color:         "#ffffff",
	},
	CardBody: styles.Style{
		Padding:       "10px",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "4px",
	},
	FileName: styles.Style{
		FontSize:     "0.82rem",
		FontWeight:   "600",
		Color:        styles.Var("text", "#0f172a"),
		Overflow:     "hidden",
		TextOverflow: "ellipsis",
		WhiteSpace:   "nowrap",
		Dark:         &styles.Style{Color: "#f8fafc"},
	},
	FileMeta: styles.Style{
		FontSize: "0.72rem",
		Color:    styles.Var("text-muted", "#64748b"),
	},
	CardActions: styles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "6px",
		MarginTop:  "6px",
	},
	ActionBtn: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "4px",
		Padding:        "4px 8px",
		Radius:         "6px",
		Border:         "1px solid " + styles.Var("border", "#cbd5e1"),
		Bg:             "transparent",
		Color:          styles.Var("text", "#334155"),
		FontSize:       "0.72rem",
		FontWeight:     "600",
		Cursor:         "pointer",
		Transition:     "all 150ms ease",
		Hover:          &styles.Style{Border: "1px solid " + styles.Var("primary", "#2563eb"), Color: styles.Var("primary", "#2563eb")},
		Dark:           &styles.Style{Border: "1px solid rgba(148, 163, 184, 0.28)", Color: "#cbd5e1"},
	},
	ActionDanger: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "4px",
		Padding:    "4px 8px",
		Radius:     "6px",
		Border:     "1px solid rgba(239, 68, 68, 0.28)",
		Bg:         "transparent",
		Color:      "#dc2626",
		FontSize:   "0.72rem",
		FontWeight: "600",
		Cursor:     "pointer",
		MarginLeft: "auto",
		Hover:      &styles.Style{Bg: "rgba(239, 68, 68, 0.08)"},
	},
	FooterBar: styles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		PaddingTop:     "6px",
	},
	FooterCount: styles.Style{
		FontSize: "0.82rem",
		Color:    styles.Var("text-muted", "#64748b"),
	},
	FooterBtns: styles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "8px",
	},
	BtnPrimary: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "6px",
		Padding:    "8px 16px",
		Radius:     "8px",
		Border:     "none",
		Bg:         styles.Var("primary", "#2563eb"),
		Color:      "#ffffff",
		FontSize:   "0.84rem",
		FontWeight: "600",
		Cursor:     "pointer",
		Hover:      &styles.Style{Opacity: "0.92"},
	},
	BtnGhost: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "6px",
		Padding:    "8px 12px",
		Radius:     "8px",
		Border:     "1px solid " + styles.Var("border", "#cbd5e1"),
		Bg:         "transparent",
		Color:      styles.Var("text", "#334155"),
		FontSize:   "0.84rem",
		FontWeight: "500",
		Cursor:     "pointer",
		Dark:       &styles.Style{Border: "1px solid rgba(148, 163, 184, 0.28)", Color: "#e2e8f0"},
	},
	ProgressWrap: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "6px",
		Width:         "100%",
	},
	ProgressMeta: styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		FontSize:       "0.78rem",
		FontWeight:     "600",
		Color:          styles.Var("text-muted", "#64748b"),
	},
	ProgressTrack: styles.Style{
		Width:    "100%",
		Height:   "8px",
		Radius:   "999px",
		Bg:       "rgba(148, 163, 184, 0.22)",
		Overflow: "hidden",
	},
	ProgressFill: styles.Style{
		Height:     "100%",
		Radius:     "999px",
		Bg:         "linear-gradient(90deg, #2563eb 0%, #38bdf8 100%)",
		Transition: "width 180ms ease",
	},

	// Rounded preview overlay
	PreviewOverlay: styles.Style{
		Position:       "fixed",
		Inset:          "0",
		ZIndex:         "85",
		Bg:             "rgba(2, 6, 23, 0.56)",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Padding:        "20px",
		Extra: map[string]string{
			"backdrop-filter": "blur(8px)",
		},
	},
	PreviewModal: styles.Style{
		Width:         "100%",
		MaxWidth:      "620px",
		MaxHeight:     "84vh",
		Radius:        "24px",
		Bg:            styles.Var("surface", "#ffffff"),
		Border:        "1px solid " + styles.Var("border", "#e2e8f0"),
		Shadow:        "0 28px 70px rgba(2, 6, 23, 0.32)",
		Overflow:      "hidden",
		Display:       "flex",
		FlexDirection: "column",
		Dark: &styles.Style{
			Bg:     "#0f172a",
			Border: "1px solid rgba(148, 163, 184, 0.24)",
		},
	},
	PreviewHeader: styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Padding:        "18px 22px",
		BorderBottom:   "1px solid " + styles.Var("border", "#e2e8f0"),
		Dark:           &styles.Style{BorderBottom: "1px solid rgba(148, 163, 184, 0.16)"},
	},
	PreviewTitle: styles.Style{
		FontSize:   "1rem",
		FontWeight: "700",
		Margin:     "0",
		Color:      styles.Var("text", "#0f172a"),
		Dark:       &styles.Style{Color: "#f8fafc"},
	},
	PreviewBody: styles.Style{
		Padding:       "20px 22px",
		OverflowY:     "auto",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "12px",
	},
	PreviewFooter: styles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Padding:        "16px 22px",
		BorderTop:      "1px solid " + styles.Var("border", "#e2e8f0"),
		Bg:             "rgba(148, 163, 184, 0.04)",
		Dark:           &styles.Style{BorderTop: "1px solid rgba(148, 163, 184, 0.16)"},
	},

	// Crop modal
	CropOverlay: styles.Style{
		Position:       "fixed",
		Inset:          "0",
		ZIndex:         "90",
		Bg:             "rgba(2, 6, 23, 0.72)",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Padding:        "16px",
	},
	CropModal: styles.Style{
		Width:         "100%",
		MaxWidth:      "540px",
		Radius:        "16px",
		Bg:            styles.Var("surface", "#ffffff"),
		Border:        "1px solid " + styles.Var("border", "#e2e8f0"),
		Shadow:        "0 24px 60px rgba(0, 0, 0, 0.35)",
		Overflow:      "hidden",
		Display:       "flex",
		FlexDirection: "column",
		Dark: &styles.Style{
			Bg:     "#0f172a",
			Border: "1px solid rgba(148, 163, 184, 0.24)",
		},
	},
	CropHeader: styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Padding:        "14px 18px",
		BorderBottom:   "1px solid " + styles.Var("border", "#e2e8f0"),
		Dark:           &styles.Style{BorderBottom: "1px solid rgba(148, 163, 184, 0.16)"},
	},
	CropTitle: styles.Style{
		FontSize:   "0.95rem",
		FontWeight: "700",
		Margin:     "0",
	},
	CropViewport: styles.Style{
		Position:       "relative",
		Width:          "100%",
		Height:         "280px",
		Bg:             "#020617",
		Overflow:       "hidden",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
	},
	CropImage: styles.Style{
		MaxWidth:      "100%",
		MaxHeight:     "100%",
		UserSelect:    "none",
		PointerEvents: "none",
	},
	CropFrame: styles.Style{
		Position:      "absolute",
		Top:           "24px",
		Left:          "24px",
		Width:         "calc(100% - 48px)",
		Height:        "calc(100% - 48px)",
		Border:        "2px solid rgba(255, 255, 255, 0.92)",
		Radius:        "8px",
		Cursor:        "move",
		Shadow:        "0 0 0 9999px rgba(2, 6, 23, 0.5)",
		Extra: map[string]string{
			"touch-action": "none",
		},
	},
	CropHandle: styles.Style{
		Position: "absolute",
		Width:    "14px",
		Height:   "14px",
		Radius:   "999px",
		Bg:       "#ffffff",
		Border:   "2px solid " + styles.Var("primary", "#2563eb"),
		Shadow:   "0 2px 6px rgba(2, 6, 23, 0.45)",
		Extra: map[string]string{
			"touch-action": "none",
		},
	},
	CropControls: styles.Style{
		Padding:       "14px 18px",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "10px",
	},
	CropRow: styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "10px",
		FlexWrap:       "wrap",
	},
	CropLabel: styles.Style{
		FontSize:   "0.78rem",
		FontWeight: "600",
		Color:      styles.Var("text-muted", "#64748b"),
	},
	CropRatioBtn: styles.Style{
		Padding:    "4px 10px",
		Radius:     "6px",
		Border:     "1px solid " + styles.Var("border", "#cbd5e1"),
		Bg:         "transparent",
		Color:      styles.Var("text", "#334155"),
		FontSize:   "0.75rem",
		FontWeight: "600",
		Cursor:     "pointer",
		Dark:       &styles.Style{Border: "1px solid rgba(148, 163, 184, 0.28)", Color: "#cbd5e1"},
	},
	CropRatioOn: styles.Style{
		Padding:    "4px 10px",
		Radius:     "6px",
		Border:     "1px solid " + styles.Var("primary", "#2563eb"),
		Bg:         styles.Var("primary", "#2563eb"),
		Color:      "#ffffff",
		FontSize:   "0.75rem",
		FontWeight: "600",
		Cursor:     "pointer",
	},
	CropFooter: styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "flex-end",
		Gap:            "8px",
		Padding:        "12px 18px",
		BorderTop:      "1px solid " + styles.Var("border", "#e2e8f0"),
		Dark:           &styles.Style{BorderTop: "1px solid rgba(148, 163, 184, 0.16)"},
	},
}
