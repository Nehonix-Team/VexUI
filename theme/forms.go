package theme

import "govex/styles"

// InputFieldWrapperStyle returns the vertical container style for an Input label, control, and hint/error.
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

// InputStyle builds a typed govex/styles.Style for a VexUI text Input.
//
// Supported sizes: "sm", "md" (default), "lg".
func InputStyle(size string, hasError bool) styles.Style {
	t := Active

	borderColor := t.Light.Border
	darkBorderColor := t.Dark.Border
	focusColor := t.Light.Primary
	darkFocusColor := t.Dark.Primary
	focusRing := t.Light.FocusRing
	darkFocusRing := t.Dark.FocusRing

	if hasError {
		borderColor = t.Light.Error
		darkBorderColor = t.Dark.Error
		focusColor = t.Light.Error
		darkFocusColor = t.Dark.Error
		focusRing = "rgba(220, 38, 38, 0.25)"
		darkFocusRing = "rgba(239, 68, 68, 0.35)"
	}

	base := styles.Style{
		Width:      "100%",
		FontFamily: t.Typography.FontSans,
		LineHeight: "1.4",
		Radius:     t.Radius.Field,
		Bg:         t.Light.Base100,
		Color:      t.Light.BaseContent,
		Border:     "1px solid " + borderColor,
		Outline:    "none",
		BoxSizing:  "border-box",
		Transition: "border-color 0.15s ease, box-shadow 0.15s ease, background 0.15s ease",
		Focus: &styles.Style{
			BorderColor: focusColor,
			Shadow:      "0 0 0 3px " + focusRing,
		},
		Disabled: &styles.Style{
			Opacity: "0.6",
			Bg:      t.Light.Base200,
			Cursor:  "not-allowed",
		},
		Dark: &styles.Style{
			Bg:     t.Dark.Base100,
			Color:  t.Dark.BaseContent,
			Border: "1px solid " + darkBorderColor,
			Focus: &styles.Style{
				BorderColor: darkFocusColor,
				Shadow:      "0 0 0 3px " + darkFocusRing,
			},
			Disabled: &styles.Style{
				Opacity: "0.6",
				Bg:      t.Dark.Base200,
				Cursor:  "not-allowed",
			},
		},
	}

	var sizeStyle styles.Style
	switch size {
	case "sm":
		sizeStyle = styles.Style{
			Padding:  "6px 10px",
			FontSize: t.Typography.TextXS,
		}
	case "lg":
		sizeStyle = styles.Style{
			Padding:  "12px 16px",
			FontSize: t.Typography.TextLG,
		}
	default: // "md"
		sizeStyle = styles.Style{
			Padding:  "9px 12px",
			FontSize: t.Typography.TextSM,
		}
	}

	return base.Merge(sizeStyle)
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

// CheckboxWrapperStyle returns the inline label container style for a Checkbox.
func CheckboxWrapperStyle(disabled bool) styles.Style {
	t := Active
	cursor := "pointer"
	opacity := "1"
	if disabled {
		cursor = "not-allowed"
		opacity = "0.6"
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

// CheckboxInputStyle builds a typed govex/styles.Style for a native accessible Checkbox input.
//
// Supported variants: "primary" (default), "secondary", "accent", "success", "warning", "error".
// Supported sizes: "sm", "md" (default), "lg".
func CheckboxInputStyle(variant, size string) styles.Style {
	t := Active

	dim := "18px"
	switch size {
	case "sm":
		dim = "15px"
	case "lg":
		dim = "22px"
	}

	accent := t.Light.Primary
	darkAccent := t.Dark.Primary
	switch variant {
	case "secondary":
		accent = t.Light.Secondary
		darkAccent = t.Dark.Secondary
	case "accent":
		accent = t.Light.Accent
		darkAccent = t.Dark.Accent
	case "success":
		accent = t.Light.Success
		darkAccent = t.Dark.Success
	case "warning":
		accent = t.Light.Warning
		darkAccent = t.Dark.Warning
	case "error":
		accent = t.Light.Error
		darkAccent = t.Dark.Error
	}

	return styles.Style{
		Width:       dim,
		Height:      dim,
		Margin:      "2px 0 0 0",
		AccentColor: accent,
		Cursor:      "pointer",
		FlexShrink:  "0",
		Radius:      t.Radius.Selector,
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + t.Light.FocusRing,
			OutlineOffset: "2px",
		},
		Disabled: &styles.Style{
			Cursor: "not-allowed",
		},
		Dark: &styles.Style{
			AccentColor: darkAccent,
			FocusVisible: &styles.Style{
				Outline:       "2px solid " + t.Dark.FocusRing,
				OutlineOffset: "2px",
			},
		},
	}
}

// CheckboxTextGroupStyle returns the stacked label + hint style beside a Checkbox.
func CheckboxTextGroupStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "2px",
	}
}
