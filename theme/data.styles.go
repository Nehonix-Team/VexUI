package theme

import "github.com/newoxanamerym/GoVex/pkg/styles"

// BadgeStyle builds a typed govex/styles.Style for a VexUI Badge.
//
// Supported variants: "default", "primary", "secondary", "accent", "info", "success", "warning", "error", "outline".
// Supported sizes: "sm", "md" (default), "lg".
func BadgeStyle(variant, size string) styles.Style {
	t := Active

	base := styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "4px",
		FontFamily:     t.Typography.FontSans,
		FontWeight:     t.Typography.WeightMedium,
		LineHeight:     "1",
		Radius:         t.Radius.Pill,
		Border:         "1px solid transparent",
		WhiteSpace:     "nowrap",
		VerticalAlign:  "middle",
		BoxSizing:      "border-box",
	}

	var sizeStyle styles.Style
	switch size {
	case "sm":
		sizeStyle = styles.Style{
			Padding:  "2px 8px",
			FontSize: "0.7rem",
		}
	case "lg":
		sizeStyle = styles.Style{
			Padding:  "6px 12px",
			FontSize: t.Typography.TextSM,
		}
	default: // "md"
		sizeStyle = styles.Style{
			Padding:  "4px 10px",
			FontSize: t.Typography.TextXS,
		}
	}

	var variantStyle styles.Style
	switch variant {
	case "primary":
		variantStyle = styles.Style{
			Bg:        styles.Var("vx-primary", t.Light.Primary),
			Color:     t.Light.PrimaryContent,
			ThemeDefs: AllThemeDefs,
		}
	case "secondary":
		variantStyle = styles.Style{
			Bg:        styles.Var("vx-secondary", t.Light.Secondary),
			Color:     t.Light.SecondaryContent,
			ThemeDefs: AllThemeDefs,
		}
	case "accent":
		variantStyle = styles.Style{
			Bg:        styles.Var("vx-accent", t.Light.Accent),
			Color:     t.Light.AccentContent,
			ThemeDefs: AllThemeDefs,
		}
	case "info":
		variantStyle = styles.Style{
			Bg:    t.Light.Info,
			Color: t.Light.InfoContent,
			Dark:  &styles.Style{Bg: t.Dark.Info, Color: t.Dark.InfoContent},
		}
	case "success":
		variantStyle = styles.Style{
			Bg:    t.Light.Success,
			Color: t.Light.SuccessContent,
			Dark:  &styles.Style{Bg: t.Dark.Success, Color: t.Dark.SuccessContent},
		}
	case "warning":
		variantStyle = styles.Style{
			Bg:    t.Light.Warning,
			Color: t.Light.WarningContent,
			Dark:  &styles.Style{Bg: t.Dark.Warning, Color: t.Dark.WarningContent},
		}
	case "error":
		variantStyle = styles.Style{
			Bg:    t.Light.Error,
			Color: t.Light.ErrorContent,
			Dark:  &styles.Style{Bg: t.Dark.Error, Color: t.Dark.ErrorContent},
		}
	case "outline":
		variantStyle = styles.Style{
			Bg:     "transparent",
			Color:  t.Light.BaseContent,
			Border: "1px solid " + t.Light.Border,
			Dark: &styles.Style{
				Color:  t.Dark.BaseContent,
				Border: "1px solid " + t.Dark.Border,
			},
		}
	default: // "default"
		variantStyle = styles.Style{
			Bg:    t.Light.Base300,
			Color: t.Light.BaseContent,
			Dark: &styles.Style{
				Bg:    t.Dark.Base300,
				Color: t.Dark.BaseContent,
			},
		}
	}

	return base.Merge(sizeStyle).Merge(variantStyle)
}

// AlertStyle builds a typed govex/styles.Style for a VexUI Alert banner.
//
// Supported kinds: "info" (default), "success", "warning", "error".
func AlertStyle(kind string) styles.Style {
	t := Active

	base := styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "4px",
		Padding:       "12px 16px",
		Radius:        t.Radius.Box,
		FontFamily:    t.Typography.FontSans,
		FontSize:      t.Typography.TextSM,
		LineHeight:    "1.45",
		Border:        "1px solid transparent",
		BorderLeft:    "4px solid transparent",
		BoxSizing:     "border-box",
	}

	var kindStyle styles.Style
	switch kind {
	case "success":
		kindStyle = styles.Style{
			Bg:          "rgba(22, 163, 74, 0.10)",
			Color:       t.Light.BaseContent,
			BorderColor: "rgba(22, 163, 74, 0.25)",
			BorderLeft:  "4px solid " + t.Light.Success,
			Dark: &styles.Style{
				Bg:          "rgba(34, 197, 94, 0.14)",
				Color:       t.Dark.BaseContent,
				BorderColor: "rgba(34, 197, 94, 0.30)",
				BorderLeft:  "4px solid " + t.Dark.Success,
			},
		}
	case "warning":
		kindStyle = styles.Style{
			Bg:          "rgba(217, 119, 6, 0.10)",
			Color:       t.Light.BaseContent,
			BorderColor: "rgba(217, 119, 6, 0.28)",
			BorderLeft:  "4px solid " + t.Light.Warning,
			Dark: &styles.Style{
				Bg:          "rgba(245, 158, 11, 0.14)",
				Color:       t.Dark.BaseContent,
				BorderColor: "rgba(245, 158, 11, 0.32)",
				BorderLeft:  "4px solid " + t.Dark.Warning,
			},
		}
	case "error":
		kindStyle = styles.Style{
			Bg:          "rgba(220, 38, 38, 0.10)",
			Color:       t.Light.BaseContent,
			BorderColor: "rgba(220, 38, 38, 0.25)",
			BorderLeft:  "4px solid " + t.Light.Error,
			Dark: &styles.Style{
				Bg:          "rgba(239, 68, 68, 0.14)",
				Color:       t.Dark.BaseContent,
				BorderColor: "rgba(239, 68, 68, 0.30)",
				BorderLeft:  "4px solid " + t.Dark.Error,
			},
		}
	default: // "info"
		kindStyle = styles.Style{
			Bg:          "rgba(2, 132, 199, 0.10)",
			Color:       t.Light.BaseContent,
			BorderColor: "rgba(2, 132, 199, 0.25)",
			BorderLeft:  "4px solid " + t.Light.Info,
			Dark: &styles.Style{
				Bg:          "rgba(56, 189, 248, 0.14)",
				Color:       t.Dark.BaseContent,
				BorderColor: "rgba(56, 189, 248, 0.30)",
				BorderLeft:  "4px solid " + t.Dark.Info,
			},
		}
	}

	return base.Merge(kindStyle)
}

// AlertTitleStyle returns the heading style used inside an Alert when a title is provided.
func AlertTitleStyle() styles.Style {
	return styles.Style{
		FontWeight: Active.Typography.WeightBold,
		FontSize:   Active.Typography.TextSM,
		Margin:     "0",
	}
}

// CardStyle builds a typed govex/styles.Style for a VexUI Card container.
//
// Supported variants: "default", "glow" (CSS @property conic border), "glass", "interactive".
// Supported shadow levels: "none", "sm" (default), "md", "lg".
func CardStyle(variant string, bordered, compact bool, shadow string) styles.Style {
	t := Active
	primary := styles.Var("vx-primary", t.Light.Primary)
	secondary := styles.Var("vx-secondary", t.Light.Secondary)
	accent := styles.Var("vx-accent", t.Light.Accent)

	pad := t.Spacing.XL
	if compact {
		pad = t.Spacing.LG
	}

	sh := t.Shadow.SM
	switch shadow {
	case "none":
		sh = t.Shadow.None
	case "md":
		sh = t.Shadow.MD
	case "lg":
		sh = t.Shadow.LG
	}

	border := "1px solid transparent"
	darkBorder := "1px solid transparent"
	if bordered {
		border = "1px solid " + t.Light.Base300
		darkBorder = "1px solid " + t.Dark.Base300
	}

	base := styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           t.Spacing.MD,
		Padding:       pad,
		Radius:        t.Radius.Box,
		Bg:            t.Light.Base100,
		Color:         t.Light.BaseContent,
		Border:        border,
		Shadow:        sh,
		FontFamily:    t.Typography.FontSans,
		BoxSizing:     "border-box",
		Transition:    "transform 0.2s ease, box-shadow 0.2s ease, border-color 0.2s ease, opacity 0.25s ease",
		Starting: &styles.Style{
			Opacity:   "0",
			Transform: "translateY(6px)",
		},
		ThemeDefs:     AllThemeDefs,
		ReducedMotion: styles.ReducedMotionNone(),
		Dark: &styles.Style{
			Bg:     t.Dark.Base200,
			Color:  t.Dark.BaseContent,
			Border: darkBorder,
		},
	}

	switch variant {
	case "glow":
		return base.Merge(styles.Style{
			Bg:        "linear-gradient(" + t.Light.Base100 + ", " + t.Light.Base100 + ") padding-box, conic-gradient(from var(--vx-angle), " + primary + ", " + secondary + ", " + accent + ", " + primary + ") border-box",
			Border:    "2px solid transparent",
			Shadow:    "0 10px 30px rgba(37, 99, 235, 0.14)",
			Animation: "vexui-angle-spin 4.5s linear infinite",
			Property:  &AngleProperty,
			Keyframe:  &AngleSpinKeyframes,
			Dark: &styles.Style{
				Bg:     "linear-gradient(" + t.Dark.Base200 + ", " + t.Dark.Base200 + ") padding-box, conic-gradient(from var(--vx-angle), " + primary + ", " + secondary + ", " + accent + ", " + primary + ") border-box",
				Border: "2px solid transparent",
				Shadow: "0 10px 32px rgba(0, 0, 0, 0.35)",
			},
		})
	case "glass":
		return base.Merge(styles.Style{
			Bg:             "rgba(255, 255, 255, 0.68)",
			BackdropFilter: "blur(14px)",
			Border:         "1px solid rgba(255, 255, 255, 0.55)",
			Shadow:         "0 8px 32px rgba(15, 23, 42, 0.08)",
			Dark: &styles.Style{
				Bg:     "rgba(30, 41, 59, 0.65)",
				Border: "1px solid rgba(148, 163, 184, 0.22)",
				Shadow: "0 8px 32px rgba(0, 0, 0, 0.35)",
			},
		})
	case "interactive":
		return base.Merge(styles.Style{
			Cursor: "pointer",
			Hover: &styles.Style{
				Transform:   "translateY(-4px)",
				BorderColor: primary,
				Shadow:      "0 14px 32px rgba(37, 99, 235, 0.14)",
			},
			Dark: &styles.Style{
				Hover: &styles.Style{
					Transform:   "translateY(-4px)",
					BorderColor: primary,
					Shadow:      "0 14px 32px rgba(0, 0, 0, 0.40)",
				},
			},
		})
	default:
		return base
	}
}

// CardTitleStyle returns the title style used inside a Card header.
func CardTitleStyle() styles.Style {
	return styles.Style{
		Margin:     "0",
		FontSize:   Active.Typography.TextLG,
		FontWeight: Active.Typography.WeightBold,
		LineHeight: "1.3",
	}
}

// CardSubtitleStyle returns the muted subtitle style used inside a Card header.
func CardSubtitleStyle() styles.Style {
	return styles.Style{
		Margin:     "0",
		FontSize:   Active.Typography.TextSM,
		Color:      Active.Light.BaseMuted,
		LineHeight: "1.4",
		Dark: &styles.Style{
			Color: Active.Dark.BaseMuted,
		},
	}
}

// CardHeaderStyle returns the vertical stack style for Card title and subtitle.
func CardHeaderStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "4px",
	}
}
