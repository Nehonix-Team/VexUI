package forms

import (
	"github.com/Nehonix-Team/VexUI/theme"
	"github.com/govex-go/govex/pkg/styles"
)

// SelectOption describes one entry of a VexUI Select, SearchableSelect, or MultiSelect.
type SelectOption struct {
	Value       string
	Label       string
	Description string
	Badge       string
	Disabled    bool
}

// Opts builds a []SelectOption from plain strings (value == label).
func Opts(values ...string) []SelectOption {
	out := make([]SelectOption, 0, len(values))
	for _, v := range values {
		out = append(out, SelectOption{Value: v, Label: v})
	}
	return out
}

// selectChevron is the inline SVG chevron used as the fallback arrow when
// appearance: base-select is not supported (e.g. Firefox).
const selectChevron = `url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='%2394a3b8' stroke-width='2.5' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='m6 9 6 6 6-6'/%3E%3C/svg%3E")`

// SelectBasePickerSupports returns a @supports (appearance: base-select) style block
// that upgrades a native <select> dropdown into a modern floating, animated picker
// with rounded options, right-aligned checkmark, rotating chevron, and Light/Dark support.
func SelectBasePickerSupports(triggerPad, optPad, fontSize, focusL, focusD string) *styles.Style {
	t := theme.Active
	return &styles.Style{
		Appearance:     "base-select",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "8px",
		Padding:        triggerPad,
		Extra: map[string]string{
			"background-image": "none",
		},
		Rules: map[string]*styles.Style{
			"::picker-icon": {
				Color:      "#64748b",
				FontSize:   "0.78em",
				MarginLeft: "auto",
				Display:    "inline-flex",
				AlignItems: "center",
				MotionSafe: &styles.Style{
					Transition: "transform 0.22s cubic-bezier(0.16, 1, 0.3, 1), color 0.15s ease",
				},
				Dark: &styles.Style{
					Color: "#94a3b8",
				},
			},
			":open::picker-icon": {
				Transform: "rotate(180deg)",
				Color:     focusL,
				Dark: &styles.Style{
					Color: focusD,
				},
			},
			"::picker(select)": {
				Appearance:      "base-select",
				Bg:              t.Light.Base100,
				Color:           t.Light.BaseContent,
				Border:          "1px solid " + t.Light.Base300,
				Radius:          "12px",
				Padding:         "6px",
				MarginTop:       "6px",
				MinWidth:        "anchor-size(width)",
				MaxHeight:       "280px",
				OverflowY:       "auto",
				BoxSizing:       "border-box",
				Shadow:          "0 16px 36px -8px rgba(15, 23, 42, 0.14), 0 4px 12px -2px rgba(15, 23, 42, 0.06)",
				Opacity:         "0",
				Transform:       "translateY(-6px) scale(0.98)",
				TransformOrigin: "top center",
				Extra: map[string]string{
					"scrollbar-width":     "thin",
					"scrollbar-color":     "#94a3b8 transparent",
					"overscroll-behavior": "contain",
				},
				MotionSafe: &styles.Style{
					Transition: "display 0.2s ease, overlay 0.2s ease, opacity 0.2s cubic-bezier(0.16, 1, 0.3, 1), transform 0.2s cubic-bezier(0.16, 1, 0.3, 1)",
					Extra: map[string]string{
						"transition-behavior": "allow-discrete",
					},
				},
				Dark: &styles.Style{
					Bg:     "#111827",
					Color:  t.Dark.BaseContent,
					Border: "1px solid #1e293b",
					Shadow: "0 20px 44px -8px rgba(0, 0, 0, 0.55), 0 4px 14px rgba(0, 0, 0, 0.35)",
				},
			},
			":open::picker(select)": {
				Opacity:   "1",
				Transform: "translateY(0) scale(1)",
				Starting: &styles.Style{
					Opacity:   "0",
					Transform: "translateY(-6px) scale(0.98)",
				},
			},
			" option": {
				Display:    "flex",
				AlignItems: "center",
				Gap:        "10px",
				Padding:    optPad,
				Margin:     "2px 0",
				Radius:     "8px",
				FontSize:   fontSize,
				FontWeight: "450",
				LineHeight: "1.35",
				Color:      t.Light.BaseContent,
				Bg:         "transparent",
				Cursor:     "pointer",
				Outline:    "none",
				MotionSafe: &styles.Style{
					Transition: "background-color 0.12s ease, color 0.12s ease",
				},
				Dark: &styles.Style{
					Color: t.Dark.BaseContent,
				},
			},
			" option:first-child": {
				MarginTop: "0",
			},
			" option:last-child": {
				MarginBottom: "0",
			},
			" option:hover": {
				Bg:    "#f1f5f9",
				Color: t.Light.BaseContent,
				Dark: &styles.Style{
					Bg:    "#1e293b",
					Color: t.Dark.BaseContent,
				},
			},
			" option:focus-visible": {
				Bg:            "#f1f5f9",
				Outline:       "2px solid " + focusL,
				OutlineOffset: "-2px",
				Dark: &styles.Style{
					Bg:      "#1e293b",
					Outline: "2px solid " + focusD,
				},
				ForcedColors: &styles.Style{
					Outline: "2px solid CanvasText",
				},
			},
			" option:checked": {
				Bg:         "color-mix(in srgb, " + focusL + " 12%, transparent)",
				Color:      focusL,
				FontWeight: "600",
				Dark: &styles.Style{
					Bg:    "color-mix(in srgb, " + focusD + " 20%, transparent)",
					Color: "#93c5fd",
				},
			},
			" option::checkmark": {
				MarginLeft: "auto",
				Color:      focusL,
				FontWeight: "700",
				FontSize:   "0.85em",
				Extra: map[string]string{
					"order": "1",
				},
				Dark: &styles.Style{
					Color: "#93c5fd",
				},
			},
			" option:disabled": {
				Opacity: "0.45",
				Cursor:  "not-allowed",
				Color:   t.Light.BaseMuted,
				Bg:      "transparent",
				Hover:   &styles.Style{Bg: "transparent"},
				Dark: &styles.Style{
					Color: t.Dark.BaseMuted,
				},
			},
		},
	}
}

// SelectControlStyle styles the native <select> element and progressively enhances its
// dropdown picker and <option> entries via CSS appearance: base-select.
//
// Supported variants: "bordered" (default), "filled", "ghost". Sizes: "sm", "md", "lg".
// Supported statuses: "", "success", "warning", "error".
func SelectControlStyle(variant, size, status string, disabled bool) styles.Style {
	t := theme.Active

	pad, triggerPad, optPad, fontSize := "9px 36px 9px 12px", "9px 12px", "8px 10px", t.Typography.TextSM
	switch size {
	case "sm":
		pad, triggerPad, optPad, fontSize = "6px 32px 6px 10px", "6px 10px", "6px 8px", t.Typography.TextXS
	case "lg":
		pad, triggerPad, optPad, fontSize = "12px 40px 12px 14px", "12px 14px", "10px 12px", t.Typography.TextLG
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
	switch variant {
	case "filled":
		bgL, bgD = t.Light.Base200, t.Dark.Base200
		if status == "" {
			border, darkBorder = "1px solid transparent", "1px solid transparent"
		}
	case "ghost":
		bgL, bgD = "transparent", "transparent"
		if status == "" {
			border, darkBorder = "1px solid transparent", "1px solid transparent"
		}
	}

	opacity, cursor := "1", "pointer"
	if disabled {
		opacity, cursor = "0.55", "not-allowed"
	}

	return styles.Style{
		Appearance:         "none",
		Width:              "100%",
		BoxSizing:          "border-box",
		Padding:            pad,
		FontFamily:         t.Typography.FontSans,
		FontSize:           fontSize,
		LineHeight:         "1.4",
		Color:              t.Light.BaseContent,
		Bg:                 bgL,
		Border:             border,
		Radius:             t.Radius.Field,
		Opacity:            opacity,
		Cursor:             cursor,
		Outline:            "none",
		BackgroundSize:     "16px 16px",
		BackgroundPosition: "right 10px center",
		ThemeDefs:          theme.AllThemeDefs,
		Extra: map[string]string{
			"background-image":  selectChevron,
			"background-repeat": "no-repeat",
		},
		MotionSafe: &styles.Style{
			Transition: "border-color 0.15s ease, box-shadow 0.15s ease, background-color 0.15s ease",
		},
		Rules: map[string]*styles.Style{
			// Fallback option colors for browsers without appearance: base-select
			" option": {
				Bg:    t.Light.Base100,
				Color: t.Light.BaseContent,
				Dark: &styles.Style{
					Bg:    t.Dark.Base200,
					Color: t.Dark.BaseContent,
				},
			},
		},
		Hover: &styles.Style{BorderColor: focusL},
		Focus: &styles.Style{
			BorderColor: focusL,
			Shadow:      "0 0 0 3px " + ringL,
		},
		FocusVisible: &styles.Style{
			BorderColor: focusL,
			Shadow:      "0 0 0 3px " + ringL,
		},
		ForcedColors: &styles.Style{
			FocusVisible: &styles.Style{
				Outline:       "2px solid CanvasText",
				OutlineOffset: "2px",
			},
		},
		Dark: &styles.Style{
			Bg:     bgD,
			Color:  t.Dark.BaseContent,
			Border: darkBorder,
			Hover:  &styles.Style{BorderColor: focusD},
			Focus:  &styles.Style{BorderColor: focusD, Shadow: "0 0 0 3px " + ringD},
		},
		Supports: map[string]*styles.Style{
			"appearance: base-select": SelectBasePickerSupports(triggerPad, optPad, fontSize, focusL, focusD),
		},
	}
}
