package theme

import "govex/styles"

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
			Bg:    t.Light.Primary,
			Color: t.Light.PrimaryContent,
			Dark:  &styles.Style{Bg: t.Dark.Primary, Color: t.Dark.PrimaryContent},
		}
	case "secondary":
		variantStyle = styles.Style{
			Bg:    t.Light.Secondary,
			Color: t.Light.SecondaryContent,
			Dark:  &styles.Style{Bg: t.Dark.Secondary, Color: t.Dark.SecondaryContent},
		}
	case "accent":
		variantStyle = styles.Style{
			Bg:    t.Light.Accent,
			Color: t.Light.AccentContent,
			Dark:  &styles.Style{Bg: t.Dark.Accent, Color: t.Dark.AccentContent},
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
// Supported shadow levels: "none", "sm" (default), "md", "lg".
func CardStyle(bordered, compact bool, shadow string) styles.Style {
	t := Active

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

	return styles.Style{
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
		Dark: &styles.Style{
			Bg:     t.Dark.Base200,
			Color:  t.Dark.BaseContent,
			Border: darkBorder,
		},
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
