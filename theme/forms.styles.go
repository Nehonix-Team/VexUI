package theme

import "github.com/newoxanamerym/GoVex/pkg/styles"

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
	t := Active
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

// InputFieldWrapperStyle returns the vertical container style for an Input label, control, and feedback text.
func InputFieldWrapperStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "6px",
		Width:         "100%",
		FontFamily:    Active.Typography.FontSans,
		BoxSizing:     "border-box",
	}
}

// InputLabelStyle returns the style for a form field label.
func InputLabelStyle() styles.Style {
	t := Active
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

// InputShellStyle builds the outer interactive container style for a VexUI Input.
//
// Supported variants: "bordered" (default), "filled", "underlined", "ghost", "pill", "floating".
// Supported sizes: "sm", "md" (default), "lg".
// Supported statuses: "", "success", "warning", "error".
func InputShellStyle(variant, size, status string, disabled bool) styles.Style {
	t := Active

	borderLight := t.Light.Border
	borderDark := t.Dark.Border
	focusLight := t.Light.Primary
	focusDark := t.Dark.Primary
	ringLight := t.Light.FocusRing
	ringDark := t.Dark.FocusRing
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

	if variant == "filled" {
		lightRules[":focus-within"].Bg = t.Light.Base100
		darkRules[":focus-within"].Bg = t.Dark.Base100
	} else if variant == "ghost" {
		lightRules[":focus-within"].Bg = t.Light.Base100
		darkRules[":focus-within"].Bg = t.Dark.Base100
	} else if variant == "underlined" {
		lightRules[":focus-within"].BorderBottom = "2px solid " + focusLight
		darkRules[":focus-within"].BorderBottom = "2px solid " + focusDark
	}

	if !disabled {
		if variant == "underlined" {
			lightRules[":hover:not(:has(input:disabled))"] = &styles.Style{
				BorderBottom: "2px solid " + hoverBorderLight,
			}
			darkRules[":hover:not(:has(input:disabled))"] = &styles.Style{
				BorderBottom: "2px solid " + hoverBorderDark,
			}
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
		lightFloat := &styles.Style{
			Transform:  "translateY(" + floatY + ")",
			FontSize:   floatSize,
			FontWeight: t.Typography.WeightMedium,
			Color:      focusLight,
		}
		lightFloatFilled := &styles.Style{
			Transform:  "translateY(" + floatY + ")",
			FontSize:   floatSize,
			FontWeight: t.Typography.WeightMedium,
			Color:      t.Light.BaseMuted,
		}
		darkFloat := &styles.Style{
			Transform:  "translateY(" + floatY + ")",
			FontSize:   floatSize,
			FontWeight: t.Typography.WeightMedium,
			Color:      focusDark,
		}
		darkFloatFilled := &styles.Style{
			Transform:  "translateY(" + floatY + ")",
			FontSize:   floatSize,
			FontWeight: t.Typography.WeightMedium,
			Color:      t.Dark.BaseMuted,
		}
		lightRules[":has(input:not(:placeholder-shown)) [data-vx-float]"] = lightFloatFilled
		lightRules[":has(input:focus) [data-vx-float]"] = lightFloat
		darkRules[":has(input:not(:placeholder-shown)) [data-vx-float]"] = darkFloatFilled
		darkRules[":has(input:focus) [data-vx-float]"] = darkFloat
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
	t := Active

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
	t := Active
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
	t := Active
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

// InputHintStyle returns the muted helper text style below a form control.
func InputHintStyle() styles.Style {
	t := Active
	return styles.Style{
		FontSize:   t.Typography.TextXS,
		Color:      t.Light.BaseMuted,
		LineHeight: "1.35",
		Dark: &styles.Style{
			Color: t.Dark.BaseMuted,
		},
	}
}

// InputErrorStyle returns the error feedback text style below a form control.
func InputErrorStyle() styles.Style {
	t := Active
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

// InputSuccessStyle returns the success feedback text style below a form control.
func InputSuccessStyle() styles.Style {
	t := Active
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

// CheckboxWrapperStyle returns the container style for a Checkbox.
// Supports "card" (bordered option card), "row" (selectable list row), and inline kinds.
func CheckboxWrapperStyle(kind, variant string, disabled bool) styles.Style {
	t := Active
	cursor := "pointer"
	opacity := "1"
	if disabled {
		cursor = "not-allowed"
		opacity = "0.58"
	}

	if kind == "row" {
		light, dark, tintLight, tintDark := variantColors(variant)
		st := styles.Style{
			Display:    "flex",
			AlignItems: "center",
			Gap:        "12px",
			Width:      "100%",
			Padding:    "9px 14px",
			Radius:     "10px",
			Border:     "1px solid transparent",
			Bg:         "transparent",
			FontFamily: t.Typography.FontSans,
			FontSize:   t.Typography.TextSM,
			FontWeight: t.Typography.WeightMedium,
			Color:      t.Light.BaseContent,
			Cursor:     cursor,
			Opacity:    opacity,
			UserSelect: "none",
			LineHeight: "1.4",
			BoxSizing:  "border-box",
			Transition: "background 0.16s ease, border-color 0.16s ease",
			ThemeDefs:  AllThemeDefs,
			Rules: map[string]*styles.Style{
				":has(input:checked)": {
					Bg:          tintLight,
					BorderColor: "rgba(37, 99, 235, 0.24)",
				},
			},
			Dark: &styles.Style{
				Color: t.Dark.BaseContent,
				Rules: map[string]*styles.Style{
					":has(input:checked)": {
						Bg:          tintDark,
						BorderColor: dark,
					},
				},
			},
		}
		if !disabled {
			st.Hover = &styles.Style{Bg: t.Light.Base200}
			st.Dark.Hover = &styles.Style{Bg: t.Dark.Base200}
			st.Rules[":has(input:checked)"].BorderColor = light
		}
		return st
	}

	if kind == "card" {
		light, dark, tintLight, tintDark := variantColors(variant)
		rules := map[string]*styles.Style{
			":has(input:checked)": {
				BorderColor: light,
				Bg:          tintLight,
				Shadow:      "0 4px 14px rgba(15, 23, 42, 0.06)",
			},
		}
		darkRules := map[string]*styles.Style{
			":has(input:checked)": {
				BorderColor: dark,
				Bg:          tintDark,
				Shadow:      "0 4px 14px rgba(0, 0, 0, 0.25)",
			},
		}
		st := styles.Style{
			Display:    "flex",
			AlignItems: "flex-start",
			Gap:        "12px",
			Width:      "100%",
			Padding:    "14px 16px",
			Radius:     t.Radius.Box,
			Border:     "1.5px solid " + t.Light.Base300,
			Bg:         t.Light.Base100,
			FontFamily: t.Typography.FontSans,
			FontSize:   t.Typography.TextSM,
			Color:      t.Light.BaseContent,
			Cursor:     cursor,
			Opacity:    opacity,
			UserSelect: "none",
			LineHeight: "1.4",
			BoxSizing:  "border-box",
			Transition: "border-color 0.18s ease, background 0.18s ease, box-shadow 0.18s ease, transform 0.15s ease",
			Rules:      rules,
			Dark: &styles.Style{
				Bg:     t.Dark.Base200,
				Border: "1.5px solid " + t.Dark.Base300,
				Color:  t.Dark.BaseContent,
				Rules:  darkRules,
			},
		}
		if !disabled {
			st.Hover = &styles.Style{
				BorderColor: light,
				Transform:   "translateY(-1px)",
			}
			st.Dark.Hover = &styles.Style{
				BorderColor: dark,
				Transform:   "translateY(-1px)",
			}
		}
		return st
	}

	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "flex-start",
		Gap:        "10px",
		FontFamily: t.Typography.FontSans,
		FontSize:   t.Typography.TextSM,
		Color:      t.Light.BaseContent,
		Cursor:     cursor,
		Opacity:    opacity,
		UserSelect: "none",
		LineHeight: "1.4",
		Dark: &styles.Style{
			Color: t.Dark.BaseContent,
		},
	}
}

// CheckboxInputStyle builds a custom animated govex/styles.Style for a Checkbox.
//
// Supported kinds: "box" (default), "outline", "circle", "ring", "rounded", "switch", "switch-labeled".
// Supported variants: "primary" (default), "secondary", "accent", "success", "warning", "error".
// Supported sizes: "sm", "md" (default), "lg".
func CheckboxInputStyle(kind, variant, size string) styles.Style {
	t := Active
	light, dark, _, _ := variantColors(variant)

	if kind == "switch-labeled" {
		trackW := "62px"
		trackH := "28px"
		thumbW := "24px"
		thumbH := "22px"
		shift := "32px"
		fontSize := "0.66rem"
		switch size {
		case "sm":
			trackW = "52px"
			trackH = "24px"
			thumbW = "20px"
			thumbH = "18px"
			shift = "26px"
			fontSize = "0.6rem"
		case "lg":
			trackW = "74px"
			trackH = "32px"
			thumbW = "28px"
			thumbH = "26px"
			shift = "40px"
			fontSize = "0.72rem"
		}

		return styles.Style{
			Appearance: "none",
			Position:   "relative",
			Width:      trackW,
			Height:     trackH,
			Margin:     "0",
			FlexShrink: "0",
			Radius:     t.Radius.Pill,
			Bg:         "#334155",
			Border:     "1px solid rgba(15, 23, 42, 0.25)",
			Shadow:     "inset 0 2px 4px rgba(0, 0, 0, 0.32)",
			Cursor:     "pointer",
			Outline:    "none",
			BoxSizing:  "border-box",
			Transition: "background 0.22s ease, box-shadow 0.2s ease",
			ThemeDefs:  AllThemeDefs,
			FocusVisible: &styles.Style{
				Outline:       "2px solid " + t.Light.FocusRing,
				OutlineOffset: "2px",
			},
			Disabled: &styles.Style{Cursor: "not-allowed"},
			Rules: map[string]*styles.Style{
				"::before": {
					Content:       `"OFF"`,
					Position:      "absolute",
					Top:           "50%",
					Right:         "8px",
					Transform:     "translateY(-50%)",
					FontSize:      fontSize,
					FontWeight:    "700",
					LetterSpacing: "0.04em",
					Color:         "#cbd5e1",
					PointerEvents: "none",
				},
				"::after": {
					Content:    `""`,
					Position:   "absolute",
					Top:        "2px",
					Left:       "2px",
					Width:      thumbW,
					Height:     thumbH,
					Radius:     t.Radius.Pill,
					Bg:         "linear-gradient(180deg, #ffffff, #e2e8f0)",
					Shadow:     "0 2px 5px rgba(0, 0, 0, 0.35)",
					Transition: "transform 0.24s cubic-bezier(0.34, 1.56, 0.64, 1)",
				},
				":checked": {
					Bg: "#1e293b",
				},
				":checked::before": {
					Content: `"ON"`,
					Left:    "9px",
					Right:   "auto",
					Color:   light,
				},
				":checked::after": {
					Transform: "translateX(" + shift + ")",
				},
			},
			Dark: &styles.Style{
				Bg:     "#0f172a",
				Border: "1px solid #334155",
				Rules: map[string]*styles.Style{
					":checked::before": {
						Color: dark,
					},
				},
			},
			ReducedMotion: styles.ReducedMotionNone(),
		}
	}

	if kind == "switch" {
		trackW := "42px"
		trackH := "24px"
		thumb := "18px"
		shift := "18px"
		switch size {
		case "sm":
			trackW = "34px"
			trackH = "20px"
			thumb = "14px"
			shift = "14px"
		case "lg":
			trackW = "52px"
			trackH = "28px"
			thumb = "22px"
			shift = "24px"
		}

		return styles.Style{
			Appearance: "none",
			Position:   "relative",
			Width:      trackW,
			Height:     trackH,
			Margin:     "0",
			FlexShrink: "0",
			Radius:     t.Radius.Pill,
			Bg:         t.Light.Base300,
			Border:     "1px solid transparent",
			Cursor:     "pointer",
			Outline:    "none",
			BoxSizing:  "border-box",
			Transition: "background 0.22s ease, box-shadow 0.2s ease",
			FocusVisible: &styles.Style{
				Outline:       "2px solid " + t.Light.FocusRing,
				OutlineOffset: "2px",
			},
			Disabled: &styles.Style{
				Cursor: "not-allowed",
			},
			Rules: map[string]*styles.Style{
				"::after": {
					Content:    `""`,
					Position:   "absolute",
					Top:        "2px",
					Left:       "2px",
					Width:      thumb,
					Height:     thumb,
					Radius:     t.Radius.Pill,
					Bg:         "#ffffff",
					Shadow:     "0 1px 4px rgba(15, 23, 42, 0.22)",
					Transition: "transform 0.24s cubic-bezier(0.34, 1.56, 0.64, 1)",
				},
				":checked": {
					Bg: light,
				},
				":checked::after": {
					Transform: "translateX(" + shift + ")",
				},
			},
			Dark: &styles.Style{
				Bg: t.Dark.Base300,
				FocusVisible: &styles.Style{
					Outline:       "2px solid " + t.Dark.FocusRing,
					OutlineOffset: "2px",
				},
				Rules: map[string]*styles.Style{
					":checked": {
						Bg: dark,
					},
				},
			},
			ReducedMotion: styles.ReducedMotionNone(),
		}
	}

	if kind == "ring" {
		dim := "20px"
		ringW := "6px"
		switch size {
		case "sm":
			dim = "16px"
			ringW = "4.5px"
		case "lg":
			dim = "24px"
			ringW = "7px"
		}
		return styles.Style{
			Appearance: "none",
			Position:   "relative",
			Width:      dim,
			Height:     dim,
			Margin:     "1px 0 0 0",
			FlexShrink: "0",
			Radius:     t.Radius.Pill,
			Border:     "2px solid " + t.Light.Border,
			Bg:         t.Light.Base100,
			Cursor:     "pointer",
			Outline:    "none",
			BoxSizing:  "border-box",
			Transition: "border-width 0.18s cubic-bezier(0.34, 1.56, 0.64, 1), border-color 0.18s ease, background 0.18s ease",
			ThemeDefs:  AllThemeDefs,
			Hover:      &styles.Style{BorderColor: light},
			FocusVisible: &styles.Style{
				Outline:       "2px solid " + t.Light.FocusRing,
				OutlineOffset: "2px",
			},
			Disabled: &styles.Style{Cursor: "not-allowed"},
			Rules: map[string]*styles.Style{
				":checked": {
					Border:    ringW + " solid " + light,
					Bg:        "#ffffff",
					Animation: "vexui-check-pop 0.24s cubic-bezier(0.34, 1.56, 0.64, 1)",
				},
			},
			Keyframe: &CheckPopKeyframes,
			Dark: &styles.Style{
				Bg:     t.Dark.Base100,
				Border: "2px solid " + t.Dark.Border,
				Hover:  &styles.Style{BorderColor: dark},
				Rules: map[string]*styles.Style{
					":checked": {
						Border: ringW + " solid " + dark,
						Bg:     "#ffffff",
					},
				},
			},
			ReducedMotion: styles.ReducedMotionNone(),
		}
	}

	if kind == "rounded" {
		dim := "20px"
		inset := "3px"
		switch size {
		case "sm":
			dim = "16px"
			inset = "2.5px"
		case "lg":
			dim = "24px"
			inset = "3.5px"
		}
		return styles.Style{
			Appearance: "none",
			Position:   "relative",
			Width:      dim,
			Height:     dim,
			Margin:     "1px 0 0 0",
			FlexShrink: "0",
			Radius:     "7px",
			Border:     "2px solid " + t.Light.Border,
			Bg:         t.Light.Base100,
			Cursor:     "pointer",
			Outline:    "none",
			BoxSizing:  "border-box",
			Transition: "border-color 0.18s ease, box-shadow 0.18s ease",
			ThemeDefs:  AllThemeDefs,
			Hover:      &styles.Style{BorderColor: light},
			FocusVisible: &styles.Style{
				Outline:       "2px solid " + t.Light.FocusRing,
				OutlineOffset: "2px",
			},
			Disabled: &styles.Style{Cursor: "not-allowed"},
			Rules: map[string]*styles.Style{
				"::after": {
					Content:    `""`,
					Position:   "absolute",
					Inset:      inset,
					Radius:     "3.5px",
					Bg:         light,
					Transform:  "scale(0)",
					Opacity:    "0",
					Transition: "transform 0.22s cubic-bezier(0.34, 1.56, 0.64, 1), opacity 0.14s ease",
				},
				":checked": {
					BorderColor: light,
				},
				":checked::after": {
					Transform: "scale(1)",
					Opacity:   "1",
				},
			},
			Dark: &styles.Style{
				Bg:     t.Dark.Base100,
				Border: "2px solid " + t.Dark.Border,
				Hover:  &styles.Style{BorderColor: dark},
				Rules: map[string]*styles.Style{
					"::after":  {Bg: dark},
					":checked": {BorderColor: dark},
				},
			},
			ReducedMotion: styles.ReducedMotionNone(),
		}
	}

	// Custom animated "box", "outline", or "circle"
	dim := "19px"
	checkW := "5px"
	checkH := "9px"
	checkTop := "2px"
	checkLeft := "5.5px"
	radius := "6px"
	switch size {
	case "sm":
		dim = "16px"
		checkW = "4px"
		checkH = "7.5px"
		checkTop = "1.5px"
		checkLeft = "4.5px"
		radius = "5px"
	case "lg":
		dim = "23px"
		checkW = "6px"
		checkH = "11px"
		checkTop = "2.5px"
		checkLeft = "7px"
		radius = "7px"
	}
	if kind == "circle" {
		radius = t.Radius.Pill
	}

	checkColor := "#ffffff"
	checkedBgLight := light
	checkedBgDark := dark
	if kind == "outline" {
		checkColor = light
		checkedBgLight = t.Light.Base100
		checkedBgDark = t.Dark.Base100
	}

	darkRules := map[string]*styles.Style{
		":checked": {
			Bg:          checkedBgDark,
			BorderColor: dark,
		},
	}
	if kind == "outline" {
		darkRules["::after"] = &styles.Style{
			BorderRight:  "2.2px solid " + dark,
			BorderBottom: "2.2px solid " + dark,
		}
	}

	return styles.Style{
		Appearance: "none",
		Position:   "relative",
		Width:      dim,
		Height:     dim,
		Margin:     "2px 0 0 0",
		FlexShrink: "0",
		Radius:     radius,
		Border:     "2px solid " + t.Light.Border,
		Bg:         t.Light.Base100,
		Cursor:     "pointer",
		Outline:    "none",
		BoxSizing:  "border-box",
		Transition: "background 0.18s ease, border-color 0.18s ease, box-shadow 0.18s ease",
		ThemeDefs:  AllThemeDefs,
		Hover: &styles.Style{
			BorderColor: light,
		},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + t.Light.FocusRing,
			OutlineOffset: "2px",
		},
		Disabled: &styles.Style{
			Cursor: "not-allowed",
		},
		Rules: map[string]*styles.Style{
			"::after": {
				Content:      `""`,
				Position:     "absolute",
				Top:          checkTop,
				Left:         checkLeft,
				Width:        checkW,
				Height:       checkH,
				BorderRight:  "2.2px solid " + checkColor,
				BorderBottom: "2.2px solid " + checkColor,
				Transform:    "rotate(45deg) scale(0)",
				Opacity:      "0",
				Transition:   "transform 0.2s cubic-bezier(0.34, 1.56, 0.64, 1), opacity 0.14s ease",
				BoxSizing:    "border-box",
			},
			":checked": {
				Bg:          checkedBgLight,
				BorderColor: light,
				Animation:   "vexui-check-pop 0.24s cubic-bezier(0.34, 1.56, 0.64, 1)",
			},
			":checked::after": {
				Transform: "rotate(45deg) scale(1)",
				Opacity:   "1",
			},
		},
		Keyframe: &CheckPopKeyframes,
		Dark: &styles.Style{
			Bg:     t.Dark.Base100,
			Border: "2px solid " + t.Dark.Border,
			Hover: &styles.Style{
				BorderColor: dark,
			},
			FocusVisible: &styles.Style{
				Outline:       "2px solid " + t.Dark.FocusRing,
				OutlineOffset: "2px",
			},
			Rules: darkRules,
		},
		ReducedMotion: styles.ReducedMotionNone(),
	}
}

// CheckboxTextGroupStyle returns the stacked label + hint style beside a Checkbox.
func CheckboxTextGroupStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "2px",
		Flex:          "1",
		MinWidth:      "0",
	}
}

// CheckboxCardHeaderStyle aligns the card title and optional badge pill on one row.
func CheckboxCardHeaderStyle() styles.Style {
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "8px",
		FontWeight:     Active.Typography.WeightMedium,
	}
}

// CheckboxCardBadgeStyle renders a compact semantic pill inside a Checkbox card.
func CheckboxCardBadgeStyle(variant string) styles.Style {
	light, dark, tintLight, tintDark := variantColors(variant)
	return styles.Style{
		FontSize:   "0.7rem",
		FontWeight: Active.Typography.WeightBold,
		Padding:    "2px 8px",
		Radius:     Active.Radius.Pill,
		Bg:         tintLight,
		Color:      light,
		WhiteSpace: "nowrap",
		Dark: &styles.Style{
			Bg:    tintDark,
			Color: dark,
		},
	}
}
