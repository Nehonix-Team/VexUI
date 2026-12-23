package forms

import (
	"github.com/Nehonix-Team/VexUI/theme"
	"github.com/govex-go/govex/pkg/styles"
)

// CalendarDayVisual captures the visual state flags of a single calendar day button.
type CalendarDayVisual struct {
	Size       string
	InMonth    bool
	IsToday    bool
	Selected   bool
	RangeStart bool
	RangeEnd   bool
	InRange    bool
	Disabled   bool
}

// CalendarSurfaceStyle styles the outer container of Calendar.
// Supported variants: "default", "elevated", "glass", "minimal". Sizes: "sm", "md".
func CalendarSurfaceStyle(variant, size string) styles.Style {
	t := theme.Active
	pad, width := "18px", "324px"
	if size == "sm" {
		pad, width = "14px", "276px"
	}

	base := styles.Style{
		Width:         "100%",
		MaxWidth:      width,
		Padding:       pad,
		Radius:        "18px",
		Bg:            t.Light.Base100,
		Color:         t.Light.BaseContent,
		Border:        "1px solid " + t.Light.Base300,
		Shadow:        "0 2px 10px rgba(15, 23, 42, 0.04)",
		FontFamily:    t.Typography.FontSans,
		BoxSizing:     "border-box",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "12px",
		ThemeDefs:     theme.AllThemeDefs,
		Dark: &styles.Style{
			Bg:     "#111827",
			Color:  t.Dark.BaseContent,
			Border: "1px solid #1e293b",
			Shadow: "0 4px 16px rgba(0, 0, 0, 0.30)",
		},
	}

	switch variant {
	case "elevated":
		return base.Merge(styles.Style{
			Border: "1px solid rgba(15, 23, 42, 0.07)",
			Shadow: "0 20px 44px -12px rgba(15, 23, 42, 0.14), 0 4px 14px -2px rgba(15, 23, 42, 0.05)",
			Dark: &styles.Style{
				Bg:     "#0f172a",
				Border: "1px solid rgba(148, 163, 184, 0.14)",
				Shadow: "0 22px 48px -12px rgba(0, 0, 0, 0.55)",
			},
		})
	case "glass":
		return base.Merge(styles.Style{
			Bg:             "rgba(255, 255, 255, 0.72)",
			BackdropFilter: "blur(16px)",
			Border:         "1px solid rgba(255, 255, 255, 0.65)",
			Shadow:         "0 14px 36px -8px rgba(15, 23, 42, 0.10)",
			Dark: &styles.Style{
				Bg:     "rgba(15, 23, 42, 0.68)",
				Border: "1px solid rgba(148, 163, 184, 0.22)",
				Shadow: "0 18px 40px -10px rgba(0, 0, 0, 0.45)",
			},
		})
	case "minimal":
		return base.Merge(styles.Style{
			Bg:      "transparent",
			Border:  "1px solid transparent",
			Shadow:  "none",
			Padding: "4px",
			Dark: &styles.Style{
				Bg:     "transparent",
				Border: "1px solid transparent",
				Shadow: "none",
			},
		})
	default:
		return base
	}
}

// CalendarHeaderStyle styles the top month title and navigation button row.
func CalendarHeaderStyle() styles.Style {
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "8px",
	}
}

// CalendarTitleStyle styles the displayed month & year heading.
func CalendarTitleStyle(size string) styles.Style {
	fs := "0.95rem"
	if size == "sm" {
		fs = "0.86rem"
	}
	return styles.Style{
		Margin:        "0",
		FontSize:      fs,
		FontWeight:    "650",
		LetterSpacing: "-0.01em",
		Color:         theme.Active.Light.BaseContent,
		Dark:          &styles.Style{Color: theme.Active.Dark.BaseContent},
	}
}

// CalendarNavGroupStyle wraps the previous / next buttons.
func CalendarNavGroupStyle() styles.Style {
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "4px",
	}
}

// CalendarNavBtnStyle styles the circular/rounded prev & next chevron buttons.
func CalendarNavBtnStyle() styles.Style {
	t := theme.Active
	primary := styles.Var("vx-primary", t.Light.Primary)
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "30px",
		Height:         "30px",
		Padding:        "0",
		Radius:         "9px",
		Bg:             "transparent",
		Color:          t.Light.BaseMuted,
		Border:         "1px solid " + t.Light.Base300,
		Cursor:         "pointer",
		Outline:        "none",
		MotionSafe: &styles.Style{
			Transition: "background-color 0.14s ease, color 0.14s ease, border-color 0.14s ease, transform 0.12s ease",
			Active:     &styles.Style{Transform: "scale(0.95)"},
		},
		Hover: &styles.Style{
			Bg:          t.Light.Base200,
			Color:       t.Light.BaseContent,
			BorderColor: t.Light.Border,
		},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + primary,
			OutlineOffset: "2px",
		},
		ForcedColors: &styles.Style{
			FocusVisible: &styles.Style{Outline: "2px solid CanvasText", OutlineOffset: "2px"},
		},
		Dark: &styles.Style{
			Color:  t.Dark.BaseMuted,
			Border: "1px solid " + t.Dark.Base300,
			Hover: &styles.Style{
				Bg:          t.Dark.Base200,
				Color:       t.Dark.BaseContent,
				BorderColor: t.Dark.Border,
			},
		},
	}
}

// CalendarQuickJumpRowStyle aligns the month & year quick-jump selects.
func CalendarQuickJumpRowStyle() styles.Style {
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "6px",
	}
}

// CalendarQuickSelectStyle styles compact month/year dropdowns with modern base-select pickers.
func CalendarQuickSelectStyle() styles.Style {
	t := theme.Active
	primary := styles.Var("vx-primary", t.Light.Primary)
	darkPrimary := styles.Var("vx-primary", t.Dark.Primary)
	return styles.Style{
		Appearance:         "none",
		Padding:            "4px 24px 4px 8px",
		Radius:             "8px",
		Border:             "1px solid " + t.Light.Base300,
		Bg:                 t.Light.Base200,
		Color:              t.Light.BaseContent,
		FontFamily:         t.Typography.FontSans,
		FontSize:           "0.82rem",
		FontWeight:         "600",
		Cursor:             "pointer",
		Outline:            "none",
		BackgroundSize:     "13px 13px",
		BackgroundPosition: "right 6px center",
		Extra: map[string]string{
			"background-image":  selectChevron,
			"background-repeat": "no-repeat",
		},
		Hover: &styles.Style{BorderColor: primary},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + primary,
			OutlineOffset: "2px",
		},
		ForcedColors: &styles.Style{
			FocusVisible: &styles.Style{Outline: "2px solid CanvasText", OutlineOffset: "2px"},
		},
		Dark: &styles.Style{
			Bg:     t.Dark.Base200,
			Color:  t.Dark.BaseContent,
			Border: "1px solid " + t.Dark.Base300,
		},
		Supports: map[string]*styles.Style{
			"appearance: base-select": SelectBasePickerSupports("4px 8px", "6px 8px", "0.82rem", primary, darkPrimary),
		},
	}
}

// CalendarWeekdaysGridStyle lays out the 7 weekday headers.
func CalendarWeekdaysGridStyle() styles.Style {
	return styles.Style{
		Display:  "grid",
		GridCols: "repeat(7, minmax(0, 1fr))",
		Gap:      "2px",
	}
}

// CalendarWeekdayCellStyle styles one weekday column label (Mo..Su).
func CalendarWeekdayCellStyle(size string) styles.Style {
	fs := "0.72rem"
	if size == "sm" {
		fs = "0.68rem"
	}
	return styles.Style{
		TextAlign:     "center",
		FontSize:      fs,
		FontWeight:    "600",
		LetterSpacing: "0.02em",
		Color:         "#64748b",
		PaddingBottom: "4px",
		UserSelect:    "none",
		Dark:          &styles.Style{Color: "#94a3b8"},
	}
}

// CalendarDaysGridStyle lays out the 6x7 day cells; rangeMode removes horizontal gap so bands touch.
func CalendarDaysGridStyle(rangeMode bool) styles.Style {
	gap := "3px"
	if rangeMode {
		gap = "3px 0"
	}
	return styles.Style{
		Display:  "grid",
		GridCols: "repeat(7, minmax(0, 1fr))",
		Gap:      gap,
	}
}

// CalendarDayBtnStyle styles an individual day cell button for every calendar mode.
func CalendarDayBtnStyle(v CalendarDayVisual) styles.Style {
	t := theme.Active
	primary := styles.Var("vx-primary", t.Light.Primary)
	darkPrimary := styles.Var("vx-primary", t.Dark.Primary)

	height, fs := "38px", "0.84rem"
	if v.Size == "sm" {
		height, fs = "32px", "0.78rem"
	}

	bg, darkBg := "transparent", "transparent"
	color, darkColor := t.Light.BaseContent, t.Dark.BaseContent
	weight := "500"
	radius := "10px"
	border, darkBorder := "1px solid transparent", "1px solid transparent"
	shadow, darkShadow := "none", "none"
	opacity := "1"
	cursor := "pointer"

	if !v.InMonth {
		color, darkColor = "#94a3b8", "#475569"
		opacity = "0.52"
	}
	if v.IsToday && !v.Selected && !v.RangeStart && !v.RangeEnd {
		border = "1px solid color-mix(in srgb, " + primary + " 45%, transparent)"
		darkBorder = "1px solid color-mix(in srgb, " + darkPrimary + " 55%, transparent)"
		color, darkColor = primary, "#93c5fd"
		weight = "700"
		opacity = "1"
	}
	if v.InRange {
		bg = "color-mix(in srgb, " + primary + " 13%, transparent)"
		darkBg = "color-mix(in srgb, " + darkPrimary + " 24%, transparent)"
		color, darkColor = t.Light.BaseContent, t.Dark.BaseContent
		radius = "0"
		opacity = "1"
	}
	if v.Selected || v.RangeStart || v.RangeEnd {
		bg, darkBg = primary, darkPrimary
		color, darkColor = "#ffffff", "#ffffff"
		weight = "650"
		border, darkBorder = "1px solid transparent", "1px solid transparent"
		shadow = "0 4px 12px color-mix(in srgb, " + primary + " 34%, transparent)"
		darkShadow = "0 4px 14px color-mix(in srgb, " + darkPrimary + " 40%, transparent)"
		opacity = "1"
		switch {
		case v.RangeStart && !v.RangeEnd:
			radius = "10px 0 0 10px"
		case v.RangeEnd && !v.RangeStart:
			radius = "0 10px 10px 0"
		default:
			radius = "10px"
		}
	}
	if v.Disabled {
		opacity = "0.32"
		cursor = "not-allowed"
	}

	hoverBg, darkHoverBg := t.Light.Base200, t.Dark.Base200
	if v.Selected || v.RangeStart || v.RangeEnd {
		hoverBg = styles.Var("vx-primary-hover", t.Light.PrimaryHover)
		darkHoverBg = styles.Var("vx-primary-hover", t.Dark.PrimaryHover)
	} else if v.InRange {
		hoverBg = "color-mix(in srgb, " + primary + " 22%, transparent)"
		darkHoverBg = "color-mix(in srgb, " + darkPrimary + " 32%, transparent)"
	}

	st := styles.Style{
		Position:           "relative",
		Display:            "flex",
		FlexDirection:      "column",
		AlignItems:         "center",
		JustifyContent:     "center",
		Gap:                "2px",
		Width:              "100%",
		Height:             height,
		Padding:            "0",
		Bg:                 bg,
		Color:              color,
		Border:             border,
		Radius:             radius,
		Shadow:             shadow,
		FontFamily:         t.Typography.FontSans,
		FontSize:           fs,
		FontWeight:         weight,
		FontVariantNumeric: "tabular-nums",
		LineHeight:         "1",
		Opacity:            opacity,
		Cursor:             cursor,
		Outline:            "none",
		BoxSizing:          "border-box",
		MotionSafe: &styles.Style{
			Transition: "background-color 0.12s ease, color 0.12s ease, box-shadow 0.14s ease, transform 0.1s ease",
		},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + primary,
			OutlineOffset: "1px",
			ZIndex:        "2",
		},
		ForcedColors: &styles.Style{
			FocusVisible: &styles.Style{Outline: "2px solid CanvasText", OutlineOffset: "1px"},
		},
		Dark: &styles.Style{
			Bg:     darkBg,
			Color:  darkColor,
			Border: darkBorder,
			Shadow: darkShadow,
		},
	}

	if !v.Disabled {
		st.Hover = &styles.Style{Bg: hoverBg}
		st.Dark.Hover = &styles.Style{Bg: darkHoverBg}
	}
	return st
}

// CalendarDotsRowStyle positions event/marker dots beneath the day number.
func CalendarDotsRowStyle() styles.Style {
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "2px",
		Height:         "4px",
	}
}

// CalendarDotStyle renders one 4px marker dot.
func CalendarDotStyle(color string, inverted bool) styles.Style {
	bg := color
	if inverted {
		bg = "rgba(255, 255, 255, 0.92)"
	}
	return styles.Style{
		Width:      "4px",
		Height:     "4px",
		Radius:     "9999px",
		Bg:         bg,
		FlexShrink: "0",
	}
}

// CalendarFooterStyle renders the subtle footer row below the month grid.
func CalendarFooterStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "8px",
		PaddingTop:     "10px",
		BorderTop:      "1px solid " + t.Light.Base300,
		FontSize:       "0.78rem",
		Color:          t.Light.BaseMuted,
		Dark: &styles.Style{
			BorderTop: "1px solid " + t.Dark.Base300,
			Color:     t.Dark.BaseMuted,
		},
	}
}

// CalendarTodayBtnStyle styles the subtle "Today" / "Clear" action link button inside calendars.
func CalendarTodayBtnStyle() styles.Style {
	t := theme.Active
	primary := styles.Var("vx-primary", t.Light.Primary)
	return styles.Style{
		Padding:    "4px 8px",
		Radius:     "7px",
		Border:     "none",
		Bg:         "transparent",
		Color:      primary,
		FontFamily: t.Typography.FontSans,
		FontSize:   "0.78rem",
		FontWeight: "600",
		Cursor:     "pointer",
		Outline:    "none",
		Hover: &styles.Style{
			Bg: "color-mix(in srgb, " + primary + " 10%, transparent)",
		},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + primary,
			OutlineOffset: "2px",
		},
		Dark: &styles.Style{
			Color: "#93c5fd",
			Hover: &styles.Style{Bg: "rgba(59, 130, 246, 0.16)"},
		},
	}
}

// --- RangeCalendar ---

// RangeCalendarCardStyle wraps the dual-month range picker and presets bar.
func RangeCalendarCardStyle(variant string) styles.Style {
	return CalendarSurfaceStyle(variant, "md").Merge(styles.Style{
		MaxWidth: "660px",
		Gap:      "16px",
	})
}

// RangePresetsRowStyle displays quick range chips above the month grids.
func RangePresetsRowStyle() styles.Style {
	return styles.Style{
		Display:  "flex",
		FlexWrap: "wrap",
		Gap:      "6px",
	}
}

// RangePresetBtnStyle styles one range preset chip.
func RangePresetBtnStyle(active bool) styles.Style {
	t := theme.Active
	primary := styles.Var("vx-primary", t.Light.Primary)
	bg, darkBg := t.Light.Base200, t.Dark.Base200
	color, darkColor := t.Light.BaseContent, t.Dark.BaseContent
	border, darkBorder := "1px solid "+t.Light.Base300, "1px solid "+t.Dark.Base300
	if active {
		bg = "color-mix(in srgb, " + primary + " 12%, transparent)"
		darkBg = "color-mix(in srgb, " + primary + " 24%, transparent)"
		color, darkColor = primary, "#93c5fd"
		border = "1px solid color-mix(in srgb, " + primary + " 40%, transparent)"
		darkBorder = "1px solid color-mix(in srgb, " + primary + " 50%, transparent)"
	}
	return styles.Style{
		Padding:    "5px 11px",
		Radius:     "9999px",
		Bg:         bg,
		Color:      color,
		Border:     border,
		FontFamily: t.Typography.FontSans,
		FontSize:   "0.78rem",
		FontWeight: "600",
		Cursor:     "pointer",
		Outline:    "none",
		Hover: &styles.Style{
			BorderColor: primary,
			Color:       primary,
		},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + primary,
			OutlineOffset: "2px",
		},
		Dark: &styles.Style{
			Bg:     darkBg,
			Color:  darkColor,
			Border: darkBorder,
			Hover:  &styles.Style{BorderColor: "#60a5fa", Color: "#93c5fd"},
		},
	}
}

// RangeMonthsGridStyle arranges 1 or 2 month grids side-by-side on desktop.
func RangeMonthsGridStyle(months int) styles.Style {
	st := styles.Style{
		Display:  "grid",
		GridCols: "1fr",
		Gap:      "20px",
	}
	if months >= 2 {
		st.Md = &styles.Style{
			GridCols: "repeat(2, minmax(0, 1fr))",
			Gap:      "24px",
		}
	}
	return st
}

// RangeSummaryBarStyle displays the selected start/end summary and duration badge.
func RangeSummaryBarStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		FlexWrap:       "wrap",
		Gap:            "10px",
		PaddingTop:     "12px",
		BorderTop:      "1px solid " + t.Light.Base300,
		FontSize:       "0.82rem",
		Dark:           &styles.Style{BorderTop: "1px solid " + t.Dark.Base300},
	}
}

// RangeSummaryBadgeStyle highlights the selected number of days.
func RangeSummaryBadgeStyle() styles.Style {
	t := theme.Active
	primary := styles.Var("vx-primary", t.Light.Primary)
	return styles.Style{
		Display:            "inline-flex",
		AlignItems:         "center",
		Padding:            "3px 9px",
		Radius:             "9999px",
		Bg:                 "color-mix(in srgb, " + primary + " 12%, transparent)",
		Color:              primary,
		FontSize:           "0.75rem",
		FontWeight:         "650",
		FontVariantNumeric: "tabular-nums",
		Dark: &styles.Style{
			Bg:    "color-mix(in srgb, " + primary + " 24%, transparent)",
			Color: "#93c5fd",
		},
	}
}

// --- DatePicker ---

// DatePickerRootStyle anchors the floating calendar popover to the trigger input.
func DatePickerRootStyle() styles.Style {
	return styles.Style{
		Position: "relative",
		Width:    "100%",
		MaxWidth: "340px",
	}
}

// DatePickerTriggerStyle styles the button that opens the DatePicker calendar popover.
func DatePickerTriggerStyle(variant, size, status string, open, disabled bool) styles.Style {
	t := theme.Active
	pad, fs := "9px 12px", t.Typography.TextSM
	switch size {
	case "sm":
		pad, fs = "6px 10px", t.Typography.TextXS
	case "lg":
		pad, fs = "12px 14px", t.Typography.TextLG
	}

	borderL, borderD := t.Light.Border, t.Dark.Border
	focusL, focusD := styles.Var("vx-primary", t.Light.Primary), styles.Var("vx-primary", t.Dark.Primary)
	ringL, ringD := "rgba(37, 99, 235, 0.22)", "rgba(59, 130, 246, 0.30)"
	switch status {
	case "success":
		borderL, borderD, focusL, focusD = t.Light.Success, t.Dark.Success, t.Light.Success, t.Dark.Success
		ringL, ringD = "rgba(22, 163, 74, 0.22)", "rgba(34, 197, 94, 0.30)"
	case "warning":
		borderL, borderD, focusL, focusD = t.Light.Warning, t.Dark.Warning, t.Light.Warning, t.Dark.Warning
		ringL, ringD = "rgba(217, 119, 6, 0.22)", "rgba(245, 158, 11, 0.30)"
	case "error":
		borderL, borderD, focusL, focusD = t.Light.Error, t.Dark.Error, t.Light.Error, t.Dark.Error
		ringL, ringD = "rgba(220, 38, 38, 0.22)", "rgba(239, 68, 68, 0.32)"
	}

	bgL, bgD := t.Light.Base100, t.Dark.Base100
	border, darkBorder := "1px solid "+borderL, "1px solid "+borderD
	shadow, darkShadow := "none", "none"
	if variant == "filled" {
		bgL, bgD = t.Light.Base200, t.Dark.Base200
		if status == "" {
			border, darkBorder = "1px solid transparent", "1px solid transparent"
		}
	}
	if open {
		border, darkBorder = "1px solid "+focusL, "1px solid "+focusD
		shadow, darkShadow = "0 0 0 3px "+ringL, "0 0 0 3px "+ringD
	}

	opacity, cursor := "1", "pointer"
	if disabled {
		opacity, cursor = "0.55", "not-allowed"
	}

	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "10px",
		Width:          "100%",
		BoxSizing:      "border-box",
		Padding:        pad,
		Bg:             bgL,
		Color:          t.Light.BaseContent,
		Border:         border,
		Radius:         t.Radius.Field,
		Shadow:         shadow,
		FontFamily:     t.Typography.FontSans,
		FontSize:       fs,
		LineHeight:     "1.4",
		Opacity:        opacity,
		Cursor:         cursor,
		Outline:        "none",
		TextAlign:      "left",
		MotionSafe: &styles.Style{
			Transition: "border-color 0.15s ease, box-shadow 0.15s ease, background-color 0.15s ease",
		},
		Hover: &styles.Style{BorderColor: focusL},
		FocusVisible: &styles.Style{
			BorderColor: focusL,
			Shadow:      "0 0 0 3px " + ringL,
		},
		ForcedColors: &styles.Style{
			FocusVisible: &styles.Style{Outline: "2px solid CanvasText", OutlineOffset: "2px"},
		},
		Dark: &styles.Style{
			Bg:     bgD,
			Color:  t.Dark.BaseContent,
			Border: darkBorder,
			Shadow: darkShadow,
			Hover:  &styles.Style{BorderColor: focusD},
		},
	}
}

// DatePickerTriggerLeftStyle aligns the calendar icon and formatted date text.
func DatePickerTriggerLeftStyle() styles.Style {
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "8px",
		MinWidth:   "0",
	}
}

// DatePickerTriggerValueStyle styles selected vs placeholder text in the trigger.
func DatePickerTriggerValueStyle(hasValue bool) styles.Style {
	color, darkColor := "#64748b", "#94a3b8"
	weight := "400"
	if hasValue {
		color, darkColor = theme.Active.Light.BaseContent, theme.Active.Dark.BaseContent
		weight = "500"
	}
	return styles.Style{
		Color:        color,
		FontWeight:   weight,
		WhiteSpace:   "nowrap",
		Overflow:     "hidden",
		TextOverflow: "ellipsis",
		Dark:         &styles.Style{Color: darkColor},
	}
}

// DatePickerClearBtnStyle positions the inline clear "X" button inside the trigger row.
func DatePickerClearBtnStyle() styles.Style {
	return styles.Style{
		Position:       "absolute",
		Right:          "32px",
		Top:            "50%",
		Transform:      "translateY(-50%)",
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "22px",
		Height:         "22px",
		Padding:        "0",
		Radius:         "9999px",
		Border:         "none",
		Bg:             "transparent",
		Color:          "#64748b",
		Cursor:         "pointer",
		Outline:        "none",
		Hover:          &styles.Style{Bg: "#e2e8f0", Color: "#0f172a"},
		FocusVisible:   &styles.Style{Outline: "2px solid " + styles.Var("vx-primary", "#2563eb")},
		Dark: &styles.Style{
			Color: "#94a3b8",
			Hover: &styles.Style{Bg: "#334155", Color: "#f8fafc"},
		},
	}
}

// DatePickerBackdropStyle captures outside clicks to dismiss the popover.
func DatePickerBackdropStyle() styles.Style {
	return styles.Style{
		Position: "fixed",
		Inset:    "0",
		ZIndex:   "39",
		Bg:       "transparent",
		Border:   "none",
		Padding:  "0",
		Cursor:   "default",
	}
}

// DatePickerPopoverStyle renders the elevated floating calendar sheet with @starting-style animation.
func DatePickerPopoverStyle() styles.Style {
	return CalendarSurfaceStyle("elevated", "md").Merge(styles.Style{
		Position:  "absolute",
		Top:       "calc(100% + 8px)",
		Left:      "0",
		ZIndex:    "40",
		Width:     "320px",
		MaxWidth:  "calc(100vw - 32px)",
		Opacity:   "1",
		Transform: "translateY(0) scale(1)",
		MotionSafe: &styles.Style{
			Transition: "opacity 0.18s cubic-bezier(0.16, 1, 0.3, 1), transform 0.18s cubic-bezier(0.16, 1, 0.3, 1)",
		},
		Starting: &styles.Style{
			Opacity:   "0",
			Transform: "translateY(-6px) scale(0.98)",
		},
	})
}

// --- WeekCalendar ---

// WeekCalendarCardStyle styles the horizontal 7-day strip + time slot scheduler card.
func WeekCalendarCardStyle(variant string) styles.Style {
	return CalendarSurfaceStyle(variant, "md").Merge(styles.Style{
		MaxWidth: "560px",
		Gap:      "16px",
	})
}

// WeekStripGridStyle lays out the 7 day tiles in one responsive row.
func WeekStripGridStyle() styles.Style {
	return styles.Style{
		Display:  "grid",
		GridCols: "repeat(7, minmax(0, 1fr))",
		Gap:      "6px",
	}
}

// WeekDayBtnStyle styles one day pill inside the weekly strip.
func WeekDayBtnStyle(selected, isToday, disabled bool) styles.Style {
	t := theme.Active
	primary := styles.Var("vx-primary", t.Light.Primary)
	darkPrimary := styles.Var("vx-primary", t.Dark.Primary)

	bg, darkBg := t.Light.Base200, t.Dark.Base200
	border, darkBorder := "1px solid transparent", "1px solid transparent"
	shadow, darkShadow := "none", "none"
	opacity, cursor := "1", "pointer"

	if isToday && !selected {
		border = "1px solid color-mix(in srgb, " + primary + " 45%, transparent)"
		darkBorder = "1px solid color-mix(in srgb, " + darkPrimary + " 55%, transparent)"
	}
	if selected {
		bg, darkBg = primary, darkPrimary
		shadow = "0 8px 20px -4px color-mix(in srgb, " + primary + " 42%, transparent)"
		darkShadow = "0 8px 20px -4px color-mix(in srgb, " + darkPrimary + " 48%, transparent)"
	}
	if disabled {
		opacity, cursor = "0.35", "not-allowed"
	}

	st := styles.Style{
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "4px",
		Padding:        "10px 4px",
		Radius:         "12px",
		Bg:             bg,
		Border:         border,
		Shadow:         shadow,
		FontFamily:     t.Typography.FontSans,
		Opacity:        opacity,
		Cursor:         cursor,
		Outline:        "none",
		MotionSafe: &styles.Style{
			Transition: "background-color 0.14s ease, border-color 0.14s ease, box-shadow 0.14s ease, transform 0.12s ease",
		},
		FocusVisible: &styles.Style{Outline: "2px solid " + primary, OutlineOffset: "2px"},
		ForcedColors: &styles.Style{FocusVisible: &styles.Style{Outline: "2px solid CanvasText", OutlineOffset: "2px"}},
		Dark:         &styles.Style{Bg: darkBg, Border: darkBorder, Shadow: darkShadow},
	}
	if !disabled && !selected {
		st.Hover = &styles.Style{BorderColor: primary}
		st.Dark.Hover = &styles.Style{BorderColor: "#60a5fa"}
	}
	return st
}

// WeekDayLabelStyle styles the 3-letter weekday name inside WeekCalendar.
func WeekDayLabelStyle(selected bool) styles.Style {
	color, darkColor := "#64748b", "#94a3b8"
	if selected {
		color, darkColor = "rgba(255, 255, 255, 0.85)", "rgba(255, 255, 255, 0.88)"
	}
	return styles.Style{
		FontSize:      "0.7rem",
		FontWeight:    "600",
		TextTransform: "uppercase",
		LetterSpacing: "0.03em",
		Color:         color,
		Dark:          &styles.Style{Color: darkColor},
	}
}

// WeekDayNumberStyle styles the numeric day inside WeekCalendar.
func WeekDayNumberStyle(selected bool) styles.Style {
	color, darkColor := theme.Active.Light.BaseContent, theme.Active.Dark.BaseContent
	if selected {
		color, darkColor = "#ffffff", "#ffffff"
	}
	return styles.Style{
		FontSize:           "1rem",
		FontWeight:         "700",
		FontVariantNumeric: "tabular-nums",
		Color:              color,
		Dark:               &styles.Style{Color: darkColor},
	}
}

// WeekSlotsSectionStyle wraps the time slots grid below the 7-day strip.
func WeekSlotsSectionStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "10px",
		PaddingTop:    "12px",
		BorderTop:     "1px solid " + theme.Active.Light.Base300,
		Dark:          &styles.Style{BorderTop: "1px solid " + theme.Active.Dark.Base300},
	}
}

// WeekSlotsHeaderStyle displays the selected day and clock icon.
func WeekSlotsHeaderStyle() styles.Style {
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "8px",
		FontSize:       "0.82rem",
		FontWeight:     "600",
		Color:          theme.Active.Light.BaseMuted,
		Dark:           &styles.Style{Color: theme.Active.Dark.BaseMuted},
	}
}

// WeekSlotsGridStyle lays out time slot pills responsively.
func WeekSlotsGridStyle() styles.Style {
	return styles.Style{
		Display:  "grid",
		GridCols: "repeat(3, minmax(0, 1fr))",
		Gap:      "8px",
		Sm:       &styles.Style{GridCols: "repeat(6, minmax(0, 1fr))"},
	}
}

// WeekSlotBtnStyle styles a selectable time slot button.
func WeekSlotBtnStyle(selected bool) styles.Style {
	t := theme.Active
	primary := styles.Var("vx-primary", t.Light.Primary)
	darkPrimary := styles.Var("vx-primary", t.Dark.Primary)

	bg, darkBg := t.Light.Base100, t.Dark.Base200
	color, darkColor := t.Light.BaseContent, t.Dark.BaseContent
	border, darkBorder := "1px solid "+t.Light.Base300, "1px solid "+t.Dark.Base300
	if selected {
		bg, darkBg = primary, darkPrimary
		color, darkColor = "#ffffff", "#ffffff"
		border, darkBorder = "1px solid transparent", "1px solid transparent"
	}
	return styles.Style{
		Display:            "inline-flex",
		AlignItems:         "center",
		JustifyContent:     "center",
		Gap:                "4px",
		Padding:            "8px 6px",
		Radius:             "9px",
		Bg:                 bg,
		Color:              color,
		Border:             border,
		FontFamily:         t.Typography.FontSans,
		FontSize:           "0.8rem",
		FontWeight:         "600",
		FontVariantNumeric: "tabular-nums",
		Cursor:             "pointer",
		Outline:            "none",
		Hover:              &styles.Style{BorderColor: primary},
		FocusVisible:       &styles.Style{Outline: "2px solid " + primary, OutlineOffset: "2px"},
		ForcedColors:       &styles.Style{FocusVisible: &styles.Style{Outline: "2px solid CanvasText", OutlineOffset: "2px"}},
		Dark: &styles.Style{
			Bg:     darkBg,
			Color:  darkColor,
			Border: darkBorder,
			Hover:  &styles.Style{BorderColor: "#60a5fa"},
		},
	}
}

// --- EventCalendar ---

// EventCalendarCardStyle lays out the month grid alongside the daily agenda pane.
func EventCalendarCardStyle(variant string) styles.Style {
	return CalendarSurfaceStyle(variant, "md").Merge(styles.Style{
		MaxWidth: "700px",
		Display:  "grid",
		GridCols: "1fr",
		Gap:      "20px",
		Md: &styles.Style{
			GridCols: "1.12fr 0.88fr",
			Gap:      "24px",
		},
	})
}

// EventAgendaPaneStyle styles the daily agenda panel beside the EventCalendar grid.
func EventAgendaPaneStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "12px",
		Padding:       "14px",
		Radius:        "14px",
		Bg:            t.Light.Base200,
		Border:        "1px solid " + t.Light.Base300,
		MinWidth:      "0",
		Dark: &styles.Style{
			Bg:     "#0f172a",
			Border: "1px solid #1e293b",
		},
	}
}

// EventAgendaHeaderStyle holds the selected date heading and count badge.
func EventAgendaHeaderStyle() styles.Style {
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "8px",
	}
}

// EventAgendaCountStyle styles the compact event count pill.
func EventAgendaCountStyle() styles.Style {
	return styles.Style{
		Padding:            "2px 8px",
		Radius:             "9999px",
		Bg:                 theme.Active.Light.Base300,
		Color:              theme.Active.Light.BaseContent,
		FontSize:           "0.72rem",
		FontWeight:         "650",
		FontVariantNumeric: "tabular-nums",
		Dark: &styles.Style{
			Bg:    theme.Active.Dark.Base300,
			Color: theme.Active.Dark.BaseContent,
		},
	}
}

// EventAgendaListStyle stacks the selected day's events vertically.
func EventAgendaListStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "8px",
		MaxHeight:     "260px",
		OverflowY:     "auto",
		Extra: map[string]string{
			"scrollbar-width":     "thin",
			"overscroll-behavior": "contain",
		},
	}
}

// EventItemCardStyle renders one agenda card accented with its event color stripe.
func EventItemCardStyle(color string) styles.Style {
	t := theme.Active
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "4px",
		Padding:       "10px 12px",
		Radius:        "10px",
		Bg:            t.Light.Base100,
		Border:        "1px solid " + t.Light.Base300,
		BorderLeft:    "3px solid " + color,
		Shadow:        "0 1px 2px rgba(15, 23, 42, 0.04)",
		Dark: &styles.Style{
			Bg:         "#111827",
			Border:     "1px solid #1e293b",
			BorderLeft: "3px solid " + color,
		},
	}
}

// EventItemTimeStyle styles the timestamp row inside an agenda card.
func EventItemTimeStyle() styles.Style {
	return styles.Style{
		Display:            "inline-flex",
		AlignItems:         "center",
		Gap:                "5px",
		FontSize:           "0.74rem",
		FontWeight:         "600",
		FontVariantNumeric: "tabular-nums",
		Color:              "#64748b",
		Dark:               &styles.Style{Color: "#94a3b8"},
	}
}

// EventItemTitleStyle styles the event title inside an agenda card.
func EventItemTitleStyle() styles.Style {
	return styles.Style{
		Margin:     "0",
		FontSize:   "0.86rem",
		FontWeight: "650",
		Color:      theme.Active.Light.BaseContent,
		Dark:       &styles.Style{Color: theme.Active.Dark.BaseContent},
	}
}

// EventItemTagStyle styles the small semantic tag chip on an agenda card.
func EventItemTagStyle(color string) styles.Style {
	return styles.Style{
		Display:    "inline-flex",
		AlignSelf:  "flex-start",
		Padding:    "2px 7px",
		Radius:     "9999px",
		Bg:         "color-mix(in srgb, " + color + " 12%, transparent)",
		Color:      color,
		FontSize:   "0.7rem",
		FontWeight: "600",
		Dark: &styles.Style{
			Bg: "color-mix(in srgb, " + color + " 22%, transparent)",
		},
	}
}

// EventEmptyStateStyle styles the quiet empty-day message in EventCalendar.
func EventEmptyStateStyle() styles.Style {
	return styles.Style{
		Flex:           "1",
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "6px",
		Padding:        "28px 16px",
		TextAlign:      "center",
		FontSize:       "0.83rem",
		Color:          "#64748b",
		Dark:           &styles.Style{Color: "#94a3b8"},
	}
}

// --- HeatmapCalendar ---

// HeatmapCardStyle styles the outer contribution/activity heatmap card.
func HeatmapCardStyle(variant string) styles.Style {
	return CalendarSurfaceStyle(variant, "md").Merge(styles.Style{
		MaxWidth: "680px",
		Gap:      "14px",
	})
}

// HeatmapHeaderStyle holds the heatmap title and live selection summary.
func HeatmapHeaderStyle() styles.Style {
	return styles.Style{
		Display:        "flex",
		AlignItems:     "baseline",
		JustifyContent: "space-between",
		FlexWrap:       "wrap",
		Gap:            "8px",
	}
}

// HeatmapMetaStyle styles the right-hand summary readout in HeatmapCalendar.
func HeatmapMetaStyle() styles.Style {
	return styles.Style{
		FontSize:           "0.8rem",
		FontWeight:         "500",
		FontVariantNumeric: "tabular-nums",
		Color:              "#64748b",
		Dark:               &styles.Style{Color: "#94a3b8"},
	}
}

// HeatmapScrollStyle allows horizontal scrolling on narrow viewports.
func HeatmapScrollStyle() styles.Style {
	return styles.Style{
		OverflowX:     "auto",
		PaddingBottom: "4px",
		Extra: map[string]string{
			"scrollbar-width": "thin",
		},
	}
}

// HeatmapWeeksRowStyle aligns the weekly columns horizontally.
func HeatmapWeeksRowStyle() styles.Style {
	return styles.Style{
		Display: "inline-flex",
		Gap:     "4px",
	}
}

// HeatmapWeekColStyle stacks month label + 7 day squares vertically.
func HeatmapWeekColStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "4px",
	}
}

// HeatmapMonthLabelStyle prints the month short name above the first week of each month.
func HeatmapMonthLabelStyle() styles.Style {
	return styles.Style{
		Height:     "14px",
		FontSize:   "0.68rem",
		FontWeight: "600",
		Color:      "#64748b",
		WhiteSpace: "nowrap",
		Overflow:   "visible",
		Dark:       &styles.Style{Color: "#94a3b8"},
	}
}

func heatmapBgForLevel(level int) (string, string) {
	primary := styles.Var("vx-primary", theme.Active.Light.Primary)
	darkPrimary := styles.Var("vx-primary", theme.Active.Dark.Primary)
	switch level {
	case 1:
		return "color-mix(in srgb, " + primary + " 22%, transparent)", "color-mix(in srgb, " + darkPrimary + " 28%, transparent)"
	case 2:
		return "color-mix(in srgb, " + primary + " 44%, transparent)", "color-mix(in srgb, " + darkPrimary + " 50%, transparent)"
	case 3:
		return "color-mix(in srgb, " + primary + " 70%, transparent)", "color-mix(in srgb, " + darkPrimary + " 74%, transparent)"
	case 4:
		return primary, darkPrimary
	default:
		return "#f1f5f9", "#1e293b"
	}
}

// HeatmapCellBtnStyle styles one interactive day square inside HeatmapCalendar.
func HeatmapCellBtnStyle(level int, selected, inRange bool) styles.Style {
	bg, darkBg := heatmapBgForLevel(level)
	primary := styles.Var("vx-primary", theme.Active.Light.Primary)
	border, darkBorder := "1px solid rgba(15, 23, 42, 0.05)", "1px solid rgba(148, 163, 184, 0.08)"
	if selected {
		border = "2px solid #0f172a"
		darkBorder = "2px solid #f8fafc"
	}
	opacity, cursor := "1", "pointer"
	if !inRange {
		opacity, cursor = "0", "default"
	}
	return styles.Style{
		Width:        "15px",
		Height:       "15px",
		Padding:      "0",
		Radius:       "4px",
		Bg:           bg,
		Border:       border,
		Opacity:      opacity,
		Cursor:       cursor,
		Outline:      "none",
		BoxSizing:    "border-box",
		MotionSafe:   &styles.Style{Transition: "transform 0.1s ease, border-color 0.12s ease"},
		Hover:        &styles.Style{Transform: "scale(1.18)", BorderColor: primary},
		FocusVisible: &styles.Style{Outline: "2px solid " + primary, OutlineOffset: "1px"},
		ForcedColors: &styles.Style{FocusVisible: &styles.Style{Outline: "2px solid CanvasText", OutlineOffset: "1px"}},
		Dark: &styles.Style{
			Bg:     darkBg,
			Border: darkBorder,
		},
	}
}

// HeatmapFooterStyle renders the bottom caption and color intensity legend.
func HeatmapFooterStyle() styles.Style {
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		FlexWrap:       "wrap",
		Gap:            "8px",
		FontSize:       "0.75rem",
		Color:          "#64748b",
		Dark:           &styles.Style{Color: "#94a3b8"},
	}
}

// HeatmapLegendStyle aligns "Less [][][][][] More".
func HeatmapLegendStyle() styles.Style {
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "4px",
	}
}

// HeatmapLegendSwatchStyle renders a static 12px intensity swatch inside the legend.
func HeatmapLegendSwatchStyle(level int) styles.Style {
	bg, darkBg := heatmapBgForLevel(level)
	return styles.Style{
		Width:   "12px",
		Height:  "12px",
		Radius:  "3px",
		Bg:      bg,
		Border:  "1px solid rgba(15, 23, 42, 0.06)",
		Display: "inline-block",
		Dark:    &styles.Style{Bg: darkBg, Border: "1px solid rgba(148, 163, 184, 0.10)"},
	}
}
