package theme

import (
	"github.com/newoxanamerym/GoVex/pkg/styles"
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
// Supported variants: "primary" (default), "secondary", "accent", "outline", "ghost", "danger",
// plus animated variants: "gradient", "shimmer", "glow".
// Supported sizes: "sm", "md" (default), "lg".
func ButtonStyle(variant, size string, fullWidth bool) styles.Style {
	t := Active

	primary := styles.Var("vx-primary", t.Light.Primary)
	primaryHover := styles.Var("vx-primary-hover", t.Light.PrimaryHover)
	secondary := styles.Var("vx-secondary", t.Light.Secondary)
	secondaryHover := styles.Var("vx-secondary-hover", t.Light.SecondaryHover)
	accent := styles.Var("vx-accent", t.Light.Accent)
	accentHover := styles.Var("vx-accent-hover", t.Light.AccentHover)
	focusRing := styles.Var("vx-focus-ring", t.Light.FocusRing)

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
		Transition:     "background 0.18s ease, border-color 0.18s ease, color 0.18s ease, opacity 0.18s ease, transform 0.14s ease, box-shadow 0.2s ease",
		Active: &styles.Style{
			Transform: "translateY(1px) scale(0.98)",
		},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + focusRing,
			OutlineOffset: "2px",
		},
		Disabled: &styles.Style{
			Opacity:       "0.55",
			Cursor:        "not-allowed",
			PointerEvents: "none",
		},
		ThemeDefs:     AllThemeDefs,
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

	// Variant tokens (Theme-aware Light + Dark + Animated)
	var variantStyle styles.Style
	switch variant {
	case "secondary":
		variantStyle = styles.Style{
			Bg:    secondary,
			Color: t.Light.SecondaryContent,
			Hover: &styles.Style{Bg: secondaryHover},
		}
	case "accent":
		variantStyle = styles.Style{
			Bg:    accent,
			Color: t.Light.AccentContent,
			Hover: &styles.Style{Bg: accentHover},
		}
	case "outline":
		variantStyle = styles.Style{
			Bg:     "transparent",
			Color:  t.Light.BaseContent,
			Border: "1px solid " + t.Light.Border,
			Hover: &styles.Style{
				Bg:          t.Light.Base200,
				BorderColor: primary,
			},
			Dark: &styles.Style{
				Color:  t.Dark.BaseContent,
				Border: "1px solid " + t.Dark.Border,
				Hover: &styles.Style{
					Bg:          t.Dark.Base200,
					BorderColor: primary,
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
	case "gradient":
		variantStyle = styles.Style{
			Bg:             "linear-gradient(120deg, " + primary + ", " + secondary + ", " + accent + ", " + primary + ")",
			BackgroundSize: "240% 240%",
			Color:          "#ffffff",
			FontWeight:     t.Typography.WeightBold,
			Shadow:         "0 6px 18px rgba(37, 99, 235, 0.28)",
			Animation:      "vexui-gradient-flow 4.5s ease infinite",
			Keyframe:       &GradientFlowKeyframes,
			WillChange:     "background-position, transform",
			Hover: &styles.Style{
				Transform: "translateY(-1px)",
				Shadow:    "0 10px 24px rgba(37, 99, 235, 0.36)",
			},
		}
	case "shimmer":
		variantStyle = styles.Style{
			Position:   "relative",
			Overflow:   "hidden",
			Bg:         "linear-gradient(135deg, " + primary + ", " + secondary + ")",
			Color:      "#ffffff",
			FontWeight: t.Typography.WeightBold,
			Shadow:     "0 6px 18px rgba(37, 99, 235, 0.25)",
			Keyframe:   &ShimmerKeyframes,
			Hover: &styles.Style{
				Transform: "translateY(-1px)",
				Shadow:    "0 10px 24px rgba(37, 99, 235, 0.34)",
			},
			Rules: map[string]*styles.Style{
				"::before": {
					Content:       `""`,
					Position:      "absolute",
					Top:           "0",
					Left:          "0",
					Width:         "42%",
					Height:        "100%",
					Bg:            "linear-gradient(90deg, transparent, rgba(255,255,255,0.42), transparent)",
					PointerEvents: "none",
					Animation:     "vexui-shimmer 2.4s ease-in-out infinite",
					WillChange:    "transform",
				},
			},
		}
	case "glow":
		// True CSS Houdini @property --vx-angle rotating conic-gradient border
		variantStyle = styles.Style{
			Bg:         "linear-gradient(" + t.Light.Base100 + ", " + t.Light.Base100 + ") padding-box, conic-gradient(from var(--vx-angle), " + primary + ", " + secondary + ", " + accent + ", " + primary + ") border-box",
			Color:      t.Light.BaseContent,
			Border:     "2px solid transparent",
			FontWeight: t.Typography.WeightBold,
			Shadow:     "0 4px 16px rgba(37, 99, 235, 0.16)",
			Animation:  "vexui-angle-spin 3.2s linear infinite",
			Property:   &AngleProperty,
			Keyframe:   &AngleSpinKeyframes,
			Hover: &styles.Style{
				Transform: "translateY(-1px)",
				Shadow:    "0 8px 24px rgba(37, 99, 235, 0.28)",
			},
			Dark: &styles.Style{
				Bg:    "linear-gradient(" + t.Dark.Base200 + ", " + t.Dark.Base200 + ") padding-box, conic-gradient(from var(--vx-angle), " + primary + ", " + secondary + ", " + accent + ", " + primary + ") border-box",
				Color: t.Dark.BaseContent,
			},
		}
	default: // "primary"
		variantStyle = styles.Style{
			Bg:    primary,
			Color: t.Light.PrimaryContent,
			Hover: &styles.Style{Bg: primaryHover},
		}
	}

	return base.Merge(sizeStyle).Merge(variantStyle)
}
