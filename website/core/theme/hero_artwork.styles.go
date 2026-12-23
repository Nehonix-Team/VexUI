package theme

import "github.com/govex-go/govex/pkg/styles"

// HeroArtworkStyles holds styles for the hand-crafted, Light/Dark & theme-reactive
// Hero blueprint artwork and the Calendars section vector schematic.
type HeroArtworkStyles struct {
	HeroArtStage         styles.Style
	HeroArtGridOverlay   styles.Style
	HeroArtSvgOverlay    styles.Style
	HeroArtStack         styles.Style
	HeroCodeCard         styles.Style
	HeroCodeHeader       styles.Style
	HeroWindowDots       styles.Style
	HeroCompileBadge     styles.Style
	HeroCodePre          styles.Style
	HeroCalCard          styles.Style
	HeroCalHeader        styles.Style
	HeroCalTitle         styles.Style
	HeroCalModeRow       styles.Style
	HeroCalWeekRow       styles.Style
	HeroCalWeekLbl       styles.Style
	HeroCalMatrix        styles.Style
	HeroAgendaRow        styles.Style
	HeroTokenBar         styles.Style
	HeroTokenSwatches    styles.Style
	HeroCalLinkPill      styles.Style
	CalArtCard           styles.Style
	CalArtGridOverlay    styles.Style
	CalArtSvgOverlay     styles.Style
	CalArtInner          styles.Style
	CalArtTopRow         styles.Style
	CalArtMiniMonth      styles.Style
	CalArtMiniHeader     styles.Style
	CalArtMiniMatrix     styles.Style
	CalArtSlotCol        styles.Style
	CalArtSlotTitle      styles.Style
	CalArtHeatStrip      styles.Style
	CalArtHeatRow        styles.Style
	CalArtHeatCaption    styles.Style
	CalendarShowcaseGrid styles.Style
	CalendarLeftCol      styles.Style
	CalendarRightCol     styles.Style
}

var defaultHeroArtworkStyles = HeroArtworkStyles{
	HeroArtStage: styles.Style{
		Position:  "relative",
		Overflow:  "hidden",
		Isolation: "isolate",
		Padding:   "20px",
		Radius:    "24px",
		Bg:        "linear-gradient(160deg, #ffffff 0%, #f4f8fc 58%, #e8f3fb 100%)",
		Border:    "1px solid #dbe4ef",
		Shadow:    "0 26px 60px -14px rgba(15, 23, 42, 0.12), 0 4px 16px rgba(15, 23, 42, 0.04)",
		BoxSizing: "border-box",
		Md:        &styles.Style{Padding: "24px"},
		Dark: &styles.Style{
			Bg:     "linear-gradient(160deg, #0f172a 0%, #0b1324 58%, #091a2c 100%)",
			Border: "1px solid rgba(148, 163, 184, 0.16)",
			Shadow: "0 28px 64px -12px rgba(0, 0, 0, 0.55)",
		},
	},
	HeroArtGridOverlay: styles.Style{
		Position:           "absolute",
		Inset:              "0",
		ZIndex:             "0",
		PointerEvents:      "none",
		Bg:                 "radial-gradient(circle, rgba(2, 132, 199, 0.22) 1.1px, transparent 1.1px)",
		BackgroundSize:     "18px 18px",
		BackgroundPosition: "center center",
		MaskImage:          "radial-gradient(ellipse 80% 76% at 50% 48%, #000 36%, transparent 100%)",
		WebkitMaskImage:    "radial-gradient(ellipse 80% 76% at 50% 48%, #000 36%, transparent 100%)",
		Dark: &styles.Style{
			Bg: "radial-gradient(circle, rgba(56, 189, 248, 0.20) 1.1px, transparent 1.1px)",
		},
	},
	HeroArtSvgOverlay: styles.Style{
		Position:      "absolute",
		Inset:         "0",
		Width:         "100%",
		Height:        "100%",
		ZIndex:        "1",
		PointerEvents: "none",
	},
	HeroArtStack: styles.Style{
		Position:      "relative",
		ZIndex:        "2",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "14px",
	},
	HeroCodeCard: styles.Style{
		Padding:        "12px 14px",
		Radius:         "14px",
		Bg:             "rgba(255, 255, 255, 0.90)",
		BackdropFilter: "blur(10px)",
		Border:         "1px solid #dbe4ef",
		Shadow:         "0 8px 22px -8px rgba(15, 23, 42, 0.10)",
		Dark: &styles.Style{
			Bg:     "rgba(15, 23, 42, 0.86)",
			Border: "1px solid rgba(148, 163, 184, 0.18)",
			Shadow: "0 10px 26px -8px rgba(0, 0, 0, 0.45)",
		},
	},
	HeroCodeHeader: styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "8px",
		MarginBottom:   "8px",
	},
	HeroWindowDots: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "5px",
	},
	HeroCompileBadge: styles.Style{
		Display:       "inline-flex",
		AlignItems:    "center",
		Gap:           "5px",
		Padding:       "2px 8px",
		Radius:        "9999px",
		Bg:            "rgba(13, 148, 136, 0.12)",
		Color:         "#0f766e",
		FontSize:      "0.68rem",
		FontWeight:    "650",
		LetterSpacing: "0.01em",
		Dark: &styles.Style{
			Bg:    "rgba(20, 184, 166, 0.16)",
			Color: "#5eead4",
		},
	},
	HeroCodePre: styles.Style{
		Margin:     "0",
		FontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
		FontSize:   "0.75rem",
		LineHeight: "1.55",
		Color:      "#1e293b",
		OverflowX:  "auto",
		Dark: &styles.Style{
			Color: "#cbd5e1",
		},
	},
	HeroCalCard: styles.Style{
		Padding:        "14px 16px",
		Radius:         "16px",
		Bg:             "rgba(255, 255, 255, 0.94)",
		BackdropFilter: "blur(10px)",
		Border:         "1px solid #dbe4ef",
		Shadow:         "0 14px 32px -10px rgba(15, 23, 42, 0.12)",
		Display:        "flex",
		FlexDirection:  "column",
		Gap:            "10px",
		Dark: &styles.Style{
			Bg:     "rgba(17, 24, 39, 0.92)",
			Border: "1px solid #1e293b",
			Shadow: "0 16px 36px -10px rgba(0, 0, 0, 0.50)",
		},
	},
	HeroCalHeader: styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		FlexWrap:       "wrap",
		Gap:            "8px",
	},
	HeroCalTitle: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "7px",
		FontSize:   "0.86rem",
		FontWeight: "700",
		Color:      "#0f172a",
		Dark:       &styles.Style{Color: "#f8fafc"},
	},
	HeroCalModeRow: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "4px",
		Padding:    "3px",
		Radius:     "9px",
		Bg:         "#f1f5f9",
		Dark:       &styles.Style{Bg: "#0f172a"},
	},
	HeroCalWeekRow: styles.Style{
		Display:  "grid",
		GridCols: "repeat(7, minmax(0, 1fr))",
		Gap:      "2px",
	},
	HeroCalWeekLbl: styles.Style{
		TextAlign:  "center",
		FontSize:   "0.66rem",
		FontWeight: "650",
		Color:      "#64748b",
		Dark:       &styles.Style{Color: "#94a3b8"},
	},
	HeroCalMatrix: styles.Style{
		Display:  "grid",
		GridCols: "repeat(7, minmax(0, 1fr))",
		Gap:      "3px 0",
	},
	HeroAgendaRow: styles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "8px",
		PaddingTop: "8px",
		BorderTop:  "1px solid #e2e8f0",
		Dark:       &styles.Style{BorderTop: "1px solid #1e293b"},
	},
	HeroTokenBar: styles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "10px",
		Padding:        "10px 14px",
		Radius:         "14px",
		Bg:             "rgba(255, 255, 255, 0.88)",
		Border:         "1px solid #dbe4ef",
		Dark: &styles.Style{
			Bg:     "rgba(15, 23, 42, 0.82)",
			Border: "1px solid rgba(148, 163, 184, 0.16)",
		},
	},
	HeroTokenSwatches: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "6px",
	},
	HeroCalLinkPill: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "5px",
		Padding:        "5px 11px",
		Radius:         "9999px",
		Bg:             "#0f172a",
		Color:          "#ffffff",
		FontSize:       "0.75rem",
		FontWeight:     "600",
		TextDecoration: "none",
		Hover:          &styles.Style{Opacity: "0.9"},
		FocusVisible:   &styles.Style{Outline: "2px solid " + styles.Var("vx-primary", "#2563eb"), OutlineOffset: "2px"},
		Dark: &styles.Style{
			Bg:    "#f8fafc",
			Color: "#0f172a",
		},
	},

	// CalendarsBand hand-crafted vector schematic
	CalArtCard: styles.Style{
		Position:  "relative",
		Overflow:  "hidden",
		Isolation: "isolate",
		Padding:   "22px",
		Radius:    "22px",
		Bg:        "linear-gradient(155deg, #f8fbff 0%, #eff6fc 60%, #e7f6f4 100%)",
		Border:    "1px solid #dbe4ef",
		Shadow:    "0 20px 48px -12px rgba(15, 23, 42, 0.10)",
		BoxSizing: "border-box",
		Dark: &styles.Style{
			Bg:     "linear-gradient(155deg, #0f172a 0%, #0c192b 60%, #0b2226 100%)",
			Border: "1px solid rgba(148, 163, 184, 0.16)",
			Shadow: "0 24px 54px -12px rgba(0, 0, 0, 0.50)",
		},
	},
	CalArtGridOverlay: styles.Style{
		Position:        "absolute",
		Inset:           "0",
		ZIndex:          "0",
		PointerEvents:   "none",
		Bg:              "radial-gradient(circle, rgba(13, 148, 136, 0.22) 1px, transparent 1px)",
		BackgroundSize:  "16px 16px",
		MaskImage:       "radial-gradient(ellipse 78% 76% at 50% 50%, #000 30%, transparent 100%)",
		WebkitMaskImage: "radial-gradient(ellipse 78% 76% at 50% 50%, #000 30%, transparent 100%)",
	},
	CalArtSvgOverlay: styles.Style{
		Position:      "absolute",
		Inset:         "0",
		Width:         "100%",
		Height:        "100%",
		ZIndex:        "1",
		PointerEvents: "none",
	},
	CalArtInner: styles.Style{
		Position:      "relative",
		ZIndex:        "2",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "14px",
	},
	CalArtTopRow: styles.Style{
		Display:  "grid",
		GridCols: "1fr",
		Gap:      "14px",
		Sm:       &styles.Style{GridCols: "1.25fr 0.75fr"},
	},
	CalArtMiniMonth: styles.Style{
		Padding:       "14px",
		Radius:        "14px",
		Bg:            "#ffffff",
		Border:        "1px solid #dbe4ef",
		Shadow:        "0 8px 20px -8px rgba(15, 23, 42, 0.08)",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "8px",
		Dark: &styles.Style{
			Bg:     "#111827",
			Border: "1px solid #1e293b",
		},
	},
	CalArtMiniHeader: styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		FontSize:       "0.78rem",
		FontWeight:     "700",
		Color:          "#0f172a",
		Dark:           &styles.Style{Color: "#f8fafc"},
	},
	CalArtMiniMatrix: styles.Style{
		Display:  "grid",
		GridCols: "repeat(7, minmax(0, 1fr))",
		Gap:      "3px 0",
	},
	CalArtSlotCol: styles.Style{
		Padding:       "14px",
		Radius:        "14px",
		Bg:            "#ffffff",
		Border:        "1px solid #dbe4ef",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "8px",
		Dark: &styles.Style{
			Bg:     "#111827",
			Border: "1px solid #1e293b",
		},
	},
	CalArtSlotTitle: styles.Style{
		FontSize:      "0.72rem",
		FontWeight:    "650",
		TextTransform: "uppercase",
		LetterSpacing: "0.03em",
		Color:         "#64748b",
		Dark:          &styles.Style{Color: "#94a3b8"},
	},
	CalArtHeatStrip: styles.Style{
		Padding:        "12px 14px",
		Radius:         "14px",
		Bg:             "#ffffff",
		Border:         "1px solid #dbe4ef",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		FlexWrap:       "wrap",
		Gap:            "10px",
		Dark: &styles.Style{
			Bg:     "#111827",
			Border: "1px solid #1e293b",
		},
	},
	CalArtHeatRow: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "4px",
		FlexWrap:   "wrap",
	},
	CalArtHeatCaption: styles.Style{
		FontSize:           "0.74rem",
		FontWeight:         "600",
		FontVariantNumeric: "tabular-nums",
		Color:              "#475569",
		Dark:               &styles.Style{Color: "#cbd5e1"},
	},
	CalendarShowcaseGrid: styles.Style{
		Display:    "grid",
		GridCols:   "1fr",
		Gap:        "24px",
		AlignItems: "start",
		Lg:         &styles.Style{GridCols: "auto 1fr", Gap: "28px"},
	},
	CalendarLeftCol: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "16px",
		AlignItems:    "flex-start",
	},
	CalendarRightCol: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "16px",
		MinWidth:      "0",
	},
}

// HeroWindowDot renders a small traffic-light/status dot in the Hero code card header.
func HeroWindowDot(bg string) styles.Style {
	return styles.Style{
		Width:  "8px",
		Height: "8px",
		Radius: "9999px",
		Bg:     bg,
	}
}

// HeroModeBtn returns the compact mode pill style inside the Hero interactive calendar artwork.
func HeroModeBtn(active bool) styles.Style {
	bg, darkBg := "transparent", "transparent"
	color, darkColor := "#475569", "#94a3b8"
	shadow := "none"
	if active {
		bg, darkBg = "#ffffff", "#1e293b"
		color, darkColor = "#0f172a", "#f8fafc"
		shadow = "0 1px 3px rgba(15, 23, 42, 0.12)"
	}
	return styles.Style{
		Padding:      "3px 9px",
		Radius:       "7px",
		Border:       "none",
		Bg:           bg,
		Color:        color,
		Shadow:       shadow,
		FontSize:     "0.7rem",
		FontWeight:   "650",
		Cursor:       "pointer",
		Outline:      "none",
		FocusVisible: &styles.Style{Outline: "2px solid " + styles.Var("vx-primary", "#2563eb")},
		Dark: &styles.Style{
			Bg:    darkBg,
			Color: darkColor,
		},
	}
}

// HeroCalCell returns a day cell style for the Hero mini-calendar artwork.
// Supported kinds: "normal", "muted", "today", "start", "end", "range".
func HeroCalCell(kind string) styles.Style {
	primary := styles.Var("vx-primary", "#2563eb")
	bg, darkBg := "transparent", "transparent"
	color, darkColor := "#1e293b", "#e2e8f0"
	radius := "8px"
	weight := "500"
	border, darkBorder := "1px solid transparent", "1px solid transparent"

	switch kind {
	case "muted":
		color, darkColor = "#94a3b8", "#475569"
	case "today":
		color, darkColor = "#0f766e", "#5eead4"
		border, darkBorder = "1px solid #0d9488", "1px solid #2dd4bf"
		weight = "700"
	case "range":
		bg = "color-mix(in srgb, " + primary + " 14%, transparent)"
		darkBg = "color-mix(in srgb, " + primary + " 26%, transparent)"
		radius = "0"
	case "start":
		bg, darkBg = primary, primary
		color, darkColor = "#ffffff", "#ffffff"
		radius = "8px 0 0 8px"
		weight = "700"
	case "end":
		bg, darkBg = primary, primary
		color, darkColor = "#ffffff", "#ffffff"
		radius = "0 8px 8px 0"
		weight = "700"
	}

	return styles.Style{
		Display:            "flex",
		AlignItems:         "center",
		JustifyContent:     "center",
		Height:             "28px",
		Radius:             radius,
		Bg:                 bg,
		Color:              color,
		Border:             border,
		FontSize:           "0.75rem",
		FontWeight:         weight,
		FontVariantNumeric: "tabular-nums",
		Dark: &styles.Style{
			Bg:     darkBg,
			Color:  darkColor,
			Border: darkBorder,
		},
	}
}

// HeroAgendaPill renders a small semantic agenda indicator pill inside the Hero calendar card.
func HeroAgendaPill(accent string) styles.Style {
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "6px",
		Padding:    "4px 9px",
		Radius:     "8px",
		Bg:         "color-mix(in srgb, " + accent + " 12%, transparent)",
		Color:      "#1e293b",
		FontSize:   "0.72rem",
		FontWeight: "600",
		Dark: &styles.Style{
			Bg:    "color-mix(in srgb, " + accent + " 20%, transparent)",
			Color: "#e2e8f0",
		},
	}
}

// CalArtSlotChip renders one illustrative time-slot bar inside CalendarsBand's vector schematic.
func CalArtSlotChip(active bool) styles.Style {
	primary := styles.Var("vx-primary", "#2563eb")
	bg, darkBg := "#f1f5f9", "#1e293b"
	color, darkColor := "#334155", "#cbd5e1"
	if active {
		bg, darkBg = primary, primary
		color, darkColor = "#ffffff", "#ffffff"
	}
	return styles.Style{
		Display:            "flex",
		AlignItems:         "center",
		JustifyContent:     "space-between",
		Padding:            "6px 9px",
		Radius:             "8px",
		Bg:                 bg,
		Color:              color,
		FontSize:           "0.74rem",
		FontWeight:         "650",
		FontVariantNumeric: "tabular-nums",
		Dark:               &styles.Style{Bg: darkBg, Color: darkColor},
	}
}

// CalArtHeatDot renders a 12px intensity square in the vector heatmap strip.
func CalArtHeatDot(level int) styles.Style {
	bg, darkBg := "#e2e8f0", "#1e293b"
	switch level {
	case 1:
		bg, darkBg = "rgba(13, 148, 136, 0.25)", "rgba(45, 212, 191, 0.24)"
	case 2:
		bg, darkBg = "rgba(13, 148, 136, 0.48)", "rgba(45, 212, 191, 0.45)"
	case 3:
		bg, darkBg = "rgba(13, 148, 136, 0.72)", "rgba(45, 212, 191, 0.70)"
	case 4:
		bg, darkBg = "#0d9488", "#2dd4bf"
	}
	return styles.Style{
		Width:   "12px",
		Height:  "12px",
		Radius:  "3px",
		Bg:      bg,
		Display: "inline-block",
		Dark:    &styles.Style{Bg: darkBg},
	}
}
