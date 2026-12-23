package forms

import (
	"github.com/Nehonix-Team/VexUI/theme"
	"github.com/govex-go/govex/pkg/styles"
)

// SelectOption describes one entry of a VexUI Select.
type SelectOption struct {
	Value    string
	Label    string
	Disabled bool
}

// Opts builds a []SelectOption from plain strings (value == label).
func Opts(values ...string) []SelectOption {
	out := make([]SelectOption, 0, len(values))
	for _, v := range values {
		out = append(out, SelectOption{Value: v, Label: v})
	}
	return out
}

// SelectChevron is the inline SVG chevron used as the select arrow (neutral slate, readable in both modes).
const selectChevron = `url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='%2394a3b8' stroke-width='2.5' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='m6 9 6 6 6-6'/%3E%3C/svg%3E")`

// SelectControlStyle styles the native <select> element itself.
//
// Supported variants: "bordered" (default), "filled", "ghost". Sizes: "sm", "md", "lg".
// Supported statuses: "", "success", "warning", "error".
func SelectControlStyle(variant, size, status string, disabled bool) styles.Style {
	t := theme.Active

	pad, fontSize := "9px 36px 9px 12px", t.Typography.TextSM
	switch size {
	case "sm":
		pad, fontSize = "6px 32px 6px 10px", t.Typography.TextXS
	case "lg":
		pad, fontSize = "12px 40px 12px 14px", t.Typography.TextLG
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
		Transition:         "border-color 0.15s ease, box-shadow 0.15s ease, background-color 0.15s ease",
		BackgroundSize:     "16px 16px",
		BackgroundPosition: "right 10px center",
		Extra: map[string]string{
			"background-image":  selectChevron,
			"background-repeat": "no-repeat",
		},
		Hover: &styles.Style{BorderColor: focusL},
		Focus: &styles.Style{
			BorderColor: focusL,
			Shadow:      "0 0 0 3px " + ringL,
		},
		Dark: &styles.Style{
			Bg:     bgD,
			Color:  t.Dark.BaseContent,
			Border: darkBorder,
			Hover:  &styles.Style{BorderColor: focusD},
			Focus:  &styles.Style{BorderColor: focusD, Shadow: "0 0 0 3px " + ringD},
		},
		ReducedMotion: &styles.Style{Transition: "none"},
	}
}
