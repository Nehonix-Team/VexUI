package forms

import (
	"github.com/Nehonix-Team/VexUI/theme"
	"github.com/newoxanamerym/GoVex/pkg/styles"
)

// CheckPopKeyframes defines a subtle spring pop animation when a checkbox is checked.
var CheckPopKeyframes = styles.DefineKeyframes("vexui-check-pop", map[string]styles.Style{
	"0%":   {Transform: "scale(0.82)"},
	"55%":  {Transform: "scale(1.12)"},
	"100%": {Transform: "scale(1)"},
})

// InputShakeKeyframes defines a subtle horizontal shake animation for error inputs.
var InputShakeKeyframes = styles.DefineKeyframes("vexui-shake", map[string]styles.Style{
	"0%":   {Transform: "translateX(0)"},
	"25%":  {Transform: "translateX(-3px)"},
	"50%":  {Transform: "translateX(3px)"},
	"75%":  {Transform: "translateX(-2px)"},
	"100%": {Transform: "translateX(0)"},
})

func variantColors(variant string) (light, dark, tintLight, tintDark string) {
	t := theme.Active
	switch variant {
	case "secondary":
		c := styles.Var("vx-secondary", t.Light.Secondary)
		return c, c, "rgba(124, 58, 237, 0.08)", "rgba(139, 92, 246, 0.16)"
	case "accent":
		c := styles.Var("vx-accent", t.Light.Accent)
		return c, c, "rgba(13, 148, 136, 0.08)", "rgba(20, 184, 166, 0.16)"
	case "success":
		return t.Light.Success, t.Dark.Success, "rgba(22, 163, 74, 0.08)", "rgba(34, 197, 94, 0.16)"
	case "warning":
		return t.Light.Warning, t.Dark.Warning, "rgba(217, 119, 6, 0.09)", "rgba(245, 158, 11, 0.16)"
	case "error":
		return t.Light.Error, t.Dark.Error, "rgba(220, 38, 38, 0.08)", "rgba(239, 68, 68, 0.16)"
	default:
		c := styles.Var("vx-primary", t.Light.Primary)
		return c, c, "rgba(37, 99, 235, 0.08)", "rgba(59, 130, 246, 0.16)"
	}
}

// FieldWrapperStyle returns the vertical container style for a form label, control, and feedback text.
func FieldWrapperStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "6px",
		Width:         "100%",
		FontFamily:    theme.Active.Typography.FontSans,
		BoxSizing:     "border-box",
	}
}

// LabelStyle returns the style for a form field label.
func LabelStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		FontSize:   t.Typography.TextSM,
		FontWeight: t.Typography.WeightMedium,
		Color:      t.Light.BaseContent,
		LineHeight: "1.3",
		Dark: &styles.Style{
			Color: t.Dark.BaseContent,
		},
	}
}

// HintStyle returns the muted helper text style below a form control.
func HintStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		FontSize:   t.Typography.TextXS,
		Color:      t.Light.BaseMuted,
		LineHeight: "1.35",
		Dark: &styles.Style{
			Color: t.Dark.BaseMuted,
		},
	}
}

// ErrorStyle returns the error feedback text style below a form control.
func ErrorStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		FontSize:   t.Typography.TextXS,
		FontWeight: t.Typography.WeightMedium,
		Color:      t.Light.Error,
		LineHeight: "1.35",
		Dark: &styles.Style{
			Color: t.Dark.Error,
		},
	}
}

// SuccessStyle returns the success feedback text style below a form control.
func SuccessStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		FontSize:   t.Typography.TextXS,
		FontWeight: t.Typography.WeightMedium,
		Color:      t.Light.Success,
		LineHeight: "1.35",
		Dark: &styles.Style{
			Color: t.Dark.Success,
		},
	}
}
