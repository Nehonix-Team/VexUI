package theme

import (
	"govex/styles"
)

// SpinKeyframes defines the shared loading spinner rotation animation.
var SpinKeyframes = styles.DefineKeyframes("vexui-spin", map[string]styles.Style{
	"from": {Transform: "rotate(0deg)"},
	"to":   {Transform: "rotate(360deg)"},
})

// SpinnerStyle returns a minimal inline spinner style for loading states.
func SpinnerStyle(size string) styles.Style {
	if size == "" {
		size = "14px"
	}
	return styles.Style{
		Display:       "inline-block",
		Width:         size,
		Height:        size,
		Radius:        Active.Radius.Pill,
		Border:        "2px solid currentColor",
		BorderTop:     "2px solid transparent",
		Animation:     "vexui-spin 0.65s linear infinite",
		Keyframe:      &SpinKeyframes,
		ReducedMotion: styles.ReducedMotionNone(),
		BoxSizing:     "border-box",
	}
}

// ButtonStyle builds a typed govex/styles.Style for a VexUI Button.
//
// Supported variants: "primary" (default), "secondary", "accent", "outline", "ghost", "danger".
// Supported sizes: "sm", "md" (default), "lg".
func ButtonStyle(variant, size string, fullWidth bool) styles.Style {
	t := Active

	base := styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            t.Spacing.SM,
		FontFamily:     t.Typography.FontSans,
		FontWeight:     t.Typography.WeightMedium,
		LineHeight:     "1.25",
		Radius:         t.Radius.Field,
		Border:         "1px solid transparent",
		Cursor:         "pointer",
		TextDecoration: "none",
		WhiteSpace:     "nowrap",
		UserSelect:     "none",
		BoxSizing:      "border-box",
		Transition:     "background 0.15s ease, border-color 0.15s ease, color 0.15s ease, opacity 0.15s ease, transform 0.1s ease",
		Active: &styles.Style{
			Transform: "translateY(1px)",
		},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + t.Light.FocusRing,
			OutlineOffset: "2px",
		},
		Disabled: &styles.Style{
			Opacity:       "0.55",
			Cursor:        "not-allowed",
			PointerEvents: "none",
		},
		ReducedMotion: styles.ReducedMotionNone(),
	}

	if fullWidth {
		base.Width = "100%"
	}

	// Size tokens
	var sizeStyle styles.Style
	switch size {
	case "sm":
		sizeStyle = styles.Style{
			Padding:  "6px 12px",
			FontSize: t.Typography.TextXS,
		}
	case "lg":
		sizeStyle = styles.Style{
			Padding:  "12px 22px",
			FontSize: t.Typography.TextLG,
		}
	default: // "md"
		sizeStyle = styles.Style{
			Padding:  "9px 16px",
			FontSize: t.Typography.TextSM,
		}
	}

	// Variant tokens (Light + Dark)
	var variantStyle styles.Style
	switch variant {
	case "secondary":
		variantStyle = styles.Style{
			Bg:    t.Light.Secondary,
			Color: t.Light.SecondaryContent,
			Hover: &styles.Style{Bg: t.Light.SecondaryHover},
			Dark: &styles.Style{
				Bg:    t.Dark.Secondary,
				Color: t.Dark.SecondaryContent,
				Hover: &styles.Style{Bg: t.Dark.SecondaryHover},
			},
		}
	case "accent":
		variantStyle = styles.Style{
			Bg:    t.Light.Accent,
			Color: t.Light.AccentContent,
			Hover: &styles.Style{Bg: t.Light.AccentHover},
			Dark: &styles.Style{
				Bg:    t.Dark.Accent,
				Color: t.Dark.AccentContent,
				Hover: &styles.Style{Bg: t.Dark.AccentHover},
			},
		}
	case "outline":
		variantStyle = styles.Style{
			Bg:     "transparent",
			Color:  t.Light.BaseContent,
			Border: "1px solid " + t.Light.Border,
			Hover: &styles.Style{
				Bg:          t.Light.Base200,
				BorderColor: t.Light.Primary,
			},
			Dark: &styles.Style{
				Color:  t.Dark.BaseContent,
				Border: "1px solid " + t.Dark.Border,
				Hover: &styles.Style{
					Bg:          t.Dark.Base200,
					BorderColor: t.Dark.Primary,
				},
			},
		}
	case "ghost":
		variantStyle = styles.Style{
			Bg:    "transparent",
			Color: t.Light.BaseContent,
			Hover: &styles.Style{Bg: t.Light.Base200},
			Dark: &styles.Style{
				Color: t.Dark.BaseContent,
				Hover: &styles.Style{Bg: t.Dark.Base200},
			},
		}
	case "danger":
		variantStyle = styles.Style{
			Bg:    t.Light.Error,
			Color: t.Light.ErrorContent,
			Hover: &styles.Style{Bg: t.Light.ErrorHover},
			Dark: &styles.Style{
				Bg:    t.Dark.Error,
				Color: t.Dark.ErrorContent,
				Hover: &styles.Style{Bg: t.Dark.ErrorHover},
			},
		}
	default: // "primary"
		variantStyle = styles.Style{
			Bg:    t.Light.Primary,
			Color: t.Light.PrimaryContent,
			Hover: &styles.Style{Bg: t.Light.PrimaryHover},
			Dark: &styles.Style{
				Bg:    t.Dark.Primary,
				Color: t.Dark.PrimaryContent,
				Hover: &styles.Style{Bg: t.Dark.PrimaryHover},
			},
		}
	}

	return base.Merge(sizeStyle).Merge(variantStyle)
}
