package forms

import (
	"github.com/Nehonix-Team/VexUI/theme"
	"github.com/newoxanamerym/GoVex/pkg/styles"
)

// InputShellStyle builds the outer interactive container style for a VexUI Input.
//
// Supported variants: "bordered" (default), "filled", "underlined", "ghost", "pill", "floating".
// Supported sizes: "sm", "md" (default), "lg".
// Supported statuses: "", "success", "warning", "error".
func InputShellStyle(variant, size, status string, disabled bool) styles.Style {
	t := theme.Active

	borderLight := t.Light.Border
	borderDark := t.Dark.Border
	focusLight := styles.Var("vx-primary", t.Light.Primary)
	focusDark := styles.Var("vx-primary", t.Dark.Primary)
	ringLight := styles.Var("vx-focus-ring", t.Light.FocusRing)
	ringDark := styles.Var("vx-focus-ring", t.Dark.FocusRing)
	hoverBorderLight := "#94a3b8"
	hoverBorderDark := "#64748b"

	switch status {
	case "success":
		borderLight = t.Light.Success
		borderDark = t.Dark.Success
		focusLight = t.Light.Success
		focusDark = t.Dark.Success
		ringLight = "rgba(22, 163, 74, 0.22)"
		ringDark = "rgba(34, 197, 94, 0.30)"
		hoverBorderLight = t.Light.Success
		hoverBorderDark = t.Dark.Success
	case "warning":
		borderLight = t.Light.Warning
		borderDark = t.Dark.Warning
		focusLight = t.Light.Warning
		focusDark = t.Dark.Warning
		ringLight = "rgba(217, 119, 6, 0.22)"
		ringDark = "rgba(245, 158, 11, 0.30)"
		hoverBorderLight = t.Light.Warning
		hoverBorderDark = t.Dark.Warning
	case "error":
		borderLight = t.Light.Error
		borderDark = t.Dark.Error
		focusLight = t.Light.Error
		focusDark = t.Dark.Error
		ringLight = "rgba(220, 38, 38, 0.22)"
		ringDark = "rgba(239, 68, 68, 0.32)"
		hoverBorderLight = t.Light.Error
		hoverBorderDark = t.Dark.Error
	}

	bgLight := t.Light.Base100
	bgDark := t.Dark.Base100
	radius := t.Radius.Field
	border := "1px solid " + borderLight
	darkBorder := "1px solid " + borderDark
	borderBottom := ""
	darkBorderBottom := ""
	focusShadowLight := "0 0 0 3px " + ringLight
	focusShadowDark := "0 0 0 3px " + ringDark

	switch variant {
	case "filled":
		bgLight = t.Light.Base200
		bgDark = t.Dark.Base200
		border = "1px solid transparent"
		darkBorder = "1px solid transparent"
		if status != "" {
			border = "1px solid " + borderLight
			darkBorder = "1px solid " + borderDark
		}
	case "underlined":
		bgLight = "transparent"
		bgDark = "transparent"
		radius = "0"
		border = "none"
		darkBorder = "none"
		borderBottom = "2px solid " + borderLight
		darkBorderBottom = "2px solid " + borderDark
		focusShadowLight = "0 2px 0 0 " + focusLight
		focusShadowDark = "0 2px 0 0 " + focusDark
	case "ghost":
		bgLight = "transparent"
		bgDark = "transparent"
		border = "1px solid transparent"
		darkBorder = "1px solid transparent"
	case "pill":
		radius = t.Radius.Pill
	}

	if disabled {
		bgLight = t.Light.Base200
		bgDark = t.Dark.Base200
	}

	padX := "12px"
	switch size {
	case "sm":
		padX = "10px"
	case "lg":
		padX = "16px"
	}
	if variant == "pill" {
		padX = "16px"
		if size == "sm" {
			padX = "14px"
		} else if size == "lg" {
			padX = "20px"
		}
	} else if variant == "underlined" {
		padX = "2px"
	}

	cursor := "text"
	opacity := "1"
	if disabled {
		cursor = "not-allowed"
		opacity = "0.62"
	}

	lightRules := map[string]*styles.Style{
		":focus-within": {
			BorderColor: focusLight,
			Shadow:      focusShadowLight,
		},
	}
	darkRules := map[string]*styles.Style{
		":focus-within": {
			BorderColor: focusDark,
			Shadow:      focusShadowDark,
		},
	}

	if variant == "filled" || variant == "ghost" {
		lightRules[":focus-within"].Bg = t.Light.Base100
		darkRules[":focus-within"].Bg = t.Dark.Base100
	} else if variant == "underlined" {
		lightRules[":focus-within"].BorderBottom = "2px solid " + focusLight
		darkRules[":focus-within"].BorderBottom = "2px solid " + focusDark
	}

	if !disabled {
		if variant == "underlined" {
			lightRules[":hover:not(:has(input:disabled))"] = &styles.Style{BorderBottom: "2px solid " + hoverBorderLight}
			darkRules[":hover:not(:has(input:disabled))"] = &styles.Style{BorderBottom: "2px solid " + hoverBorderDark}
		} else {
			lightRules[":hover:not(:has(input:disabled))"] = &styles.Style{BorderColor: hoverBorderLight}
			darkRules[":hover:not(:has(input:disabled))"] = &styles.Style{BorderColor: hoverBorderDark}
		}
	}

	if variant == "floating" {
		floatY := "-12px"
		floatSize := "0.7rem"
		if size == "sm" {
			floatY = "-10px"
			floatSize = "0.66rem"
		} else if size == "lg" {
			floatY = "-14px"
			floatSize = "0.75rem"
		}
		lightRules[":has(input:not(:placeholder-shown)) [data-vx-float]"] = &styles.Style{
			Transform:  "translateY(" + floatY + ")",
			FontSize:   floatSize,
			FontWeight: t.Typography.WeightMedium,
			Color:      t.Light.BaseMuted,
		}
		lightRules[":has(input:focus) [data-vx-float]"] = &styles.Style{
			Transform:  "translateY(" + floatY + ")",
			FontSize:   floatSize,
			FontWeight: t.Typography.WeightMedium,
			Color:      focusLight,
		}
		darkRules[":has(input:not(:placeholder-shown)) [data-vx-float]"] = &styles.Style{
			Transform:  "translateY(" + floatY + ")",
			FontSize:   floatSize,
			FontWeight: t.Typography.WeightMedium,
			Color:      t.Dark.BaseMuted,
		}
		darkRules[":has(input:focus) [data-vx-float]"] = &styles.Style{
			Transform:  "translateY(" + floatY + ")",
			FontSize:   floatSize,
			FontWeight: t.Typography.WeightMedium,
			Color:      focusDark,
		}
	}

	shell := styles.Style{
		Position:     "relative",
		Display:      "flex",
		AlignItems:   "center",
		Gap:          "8px",
		Width:        "100%",
		PaddingLeft:  padX,
		PaddingRight: padX,
		Radius:       radius,
		Bg:           bgLight,
		Border:       border,
		BorderBottom: borderBottom,
		Cursor:       cursor,
		Opacity:      opacity,
		BoxSizing:    "border-box",
		Transition:   "border-color 0.18s ease, box-shadow 0.18s ease, background 0.18s ease",
		ThemeDefs:    theme.AllThemeDefs,
		Rules:        lightRules,
		Dark: &styles.Style{
			Bg:           bgDark,
			Border:       darkBorder,
			BorderBottom: darkBorderBottom,
			Rules:        darkRules,
		},
	}

	if status == "error" && !disabled {
		shell.Animation = "vexui-shake 0.32s ease"
		shell.Keyframe = &InputShakeKeyframes
		shell.ReducedMotion = styles.ReducedMotionNone()
	}

	return shell
}

// InputControlStyle returns the borderless inner <input> style inside an InputShell.
func InputControlStyle(variant, size string) styles.Style {
	t := theme.Active

	padTop := "9px"
	padBottom := "9px"
	fontSize := t.Typography.TextSM

	switch size {
	case "sm":
		padTop = "6px"
		padBottom = "6px"
		fontSize = t.Typography.TextXS
	case "lg":
		padTop = "12px"
		padBottom = "12px"
		fontSize = t.Typography.TextLG
	}

	if variant == "floating" {
		switch size {
		case "sm":
			padTop = "15px"
			padBottom = "4px"
		case "lg":
			padTop = "20px"
			padBottom = "7px"
		default:
			padTop = "18px"
			padBottom = "6px"
		}
	}

	return styles.Style{
		Flex:          "1",
		MinWidth:      "0",
		Width:         "100%",
		PaddingTop:    padTop,
		PaddingBottom: padBottom,
		PaddingLeft:   "0",
		PaddingRight:  "0",
		FontFamily:    t.Typography.FontSans,
		FontSize:      fontSize,
		LineHeight:    "1.4",
		Bg:            "transparent",
		Color:         t.Light.BaseContent,
		Border:        "none",
		Outline:       "none",
		BoxSizing:     "border-box",
		Disabled: &styles.Style{
			Cursor: "not-allowed",
		},
		Rules: map[string]*styles.Style{
			"::placeholder": {Color: "#94a3b8"},
		},
		Dark: &styles.Style{
			Color: t.Dark.BaseContent,
			Rules: map[string]*styles.Style{
				"::placeholder": {Color: "#64748b"},
			},
		},
	}
}

// InputAddonStyle returns the style for prefix/suffix text addons inside an Input shell.
func InputAddonStyle(size string) styles.Style {
	t := theme.Active
	fontSize := t.Typography.TextSM
	if size == "sm" {
		fontSize = t.Typography.TextXS
	}
	return styles.Style{
		FontSize:   fontSize,
		FontWeight: t.Typography.WeightMedium,
		Color:      t.Light.BaseMuted,
		WhiteSpace: "nowrap",
		UserSelect: "none",
		FlexShrink: "0",
		Dark: &styles.Style{
			Color: t.Dark.BaseMuted,
		},
	}
}

// InputFloatingLabelStyle returns the animated floating label style inside variant="floating".
func InputFloatingLabelStyle(size string) styles.Style {
	t := theme.Active
	left := "12px"
	fontSize := t.Typography.TextSM
	switch size {
	case "sm":
		left = "10px"
		fontSize = t.Typography.TextXS
	case "lg":
		left = "16px"
		fontSize = t.Typography.TextMD
	}
	return styles.Style{
		Position:      "absolute",
		Left:          left,
		Top:           "50%",
		Transform:     "translateY(-50%)",
		FontSize:      fontSize,
		Color:         t.Light.BaseMuted,
		PointerEvents: "none",
		LineHeight:    "1",
		Transition:    "transform 0.2s cubic-bezier(0.22, 1, 0.36, 1), font-size 0.2s cubic-bezier(0.22, 1, 0.36, 1), color 0.18s ease",
		Dark: &styles.Style{
			Color: t.Dark.BaseMuted,
		},
	}
}
