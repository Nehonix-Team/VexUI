package theme

import "github.com/govex-go/govex/pkg/styles"

// ToastViewportStyle positions the fixed non-blocking notification stack container.
// position: "bottom-right" (default), "top-right", "bottom-left", "top-left", "bottom-center", "top-center".
func ToastViewportStyle(position string) styles.Style {
	pos := normalizeToastPosition(position)
	s := styles.Style{
		Position:      "fixed",
		ZIndex:        "1100",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "10px",
		Width:         "min(392px, calc(100vw - 32px))",
		MaxWidth:      "calc(100vw - 32px)",
		PointerEvents: "none",
		BoxSizing:     "border-box",
	}

	switch pos {
	case "top-right":
		s.Top = "20px"
		s.Right = "20px"
		s.AlignItems = "flex-end"
	case "top-left":
		s.Top = "20px"
		s.Left = "20px"
		s.AlignItems = "flex-start"
	case "top-center":
		s.Top = "20px"
		s.Left = "50%"
		s.Transform = "translateX(-50%)"
		s.AlignItems = "center"
	case "bottom-left":
		s.Bottom = "20px"
		s.Left = "20px"
		s.AlignItems = "flex-start"
		s.FlexDirection = "column-reverse"
	case "bottom-center":
		s.Bottom = "20px"
		s.Left = "50%"
		s.Transform = "translateX(-50%)"
		s.AlignItems = "center"
		s.FlexDirection = "column-reverse"
	default: // bottom-right
		s.Bottom = "20px"
		s.Right = "20px"
		s.AlignItems = "flex-end"
		s.FlexDirection = "column-reverse"
	}

	return s
}

func toastAccentColors(kind string) (accentL, accentD, tintL, tintD string) {
	switch normalizeToastKind(kind) {
	case "success":
		return "#16a34a", "#22c55e", "#f0fdf4", "rgba(22, 163, 74, 0.16)"
	case "warning":
		return "#d97706", "#f59e0b", "#fffbeb", "rgba(217, 119, 6, 0.16)"
	case "error":
		return "#dc2626", "#ef4444", "#fef2f2", "rgba(220, 38, 38, 0.16)"
	default:
		return "#0284c7", "#38bdf8", "#f0f9ff", "rgba(2, 132, 199, 0.16)"
	}
}

// ToastCardStyle styles one notification card with semantic left accent,
// @starting-style entrance animation, and [data-gox-leaving] exit transition.
func ToastCardStyle(kind string) styles.Style {
	t := Active
	accentL, accentD, _, _ := toastAccentColors(kind)

	return styles.Style{
		PointerEvents: "auto",
		Display:       "flex",
		AlignItems:    "flex-start",
		Gap:           "12px",
		Width:         "100%",
		Padding:       "13px 14px",
		Bg:            t.Light.Base100,
		Color:         t.Light.BaseContent,
		Border:        "1px solid " + t.Light.Base300,
		BorderLeft:    "3.5px solid " + accentL,
		Radius:        "12px",
		Shadow:        "0 14px 32px -8px rgba(15, 23, 42, 0.18), 0 4px 10px -2px rgba(15, 23, 42, 0.06)",
		FontFamily:    t.Typography.FontSans,
		BoxSizing:     "border-box",
		MotionSafe: &styles.Style{
			Transition: "opacity 0.22s cubic-bezier(0.16, 1, 0.3, 1), transform 0.22s cubic-bezier(0.16, 1, 0.3, 1), box-shadow 0.18s ease",
		},
		Starting: &styles.Style{
			Opacity:   "0",
			Transform: "translateY(10px) scale(0.97)",
		},
		Exit: &styles.Style{
			Opacity:   "0",
			Transform: "translateX(14px) scale(0.96)",
		},
		ForcedColors: &styles.Style{
			Border: "1px solid CanvasText",
		},
		Dark: &styles.Style{
			Bg:         "#111827",
			Color:      t.Dark.BaseContent,
			Border:     "1px solid #1e293b",
			BorderLeft: "3.5px solid " + accentD,
			Shadow:     "0 18px 38px -8px rgba(0, 0, 0, 0.55), 0 4px 12px rgba(0, 0, 0, 0.34)",
		},
	}
}

// ToastIconWrapStyle styles the semantic status icon chip on a toast card.
func ToastIconWrapStyle(kind string) styles.Style {
	accentL, accentD, tintL, tintD := toastAccentColors(kind)
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "28px",
		Height:         "28px",
		Radius:         "8px",
		Bg:             tintL,
		Color:          accentL,
		FlexShrink:     "0",
		MarginTop:      "1px",
		Dark: &styles.Style{
			Bg:    tintD,
			Color: accentD,
		},
	}
}

// ToastContentStyle stacks the toast title, description, and optional action button.
func ToastContentStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "3px",
		Flex:          "1",
		MinWidth:      "0",
	}
}

// ToastTitleStyle styles the toast headline.
func ToastTitleStyle() styles.Style {
	t := Active
	return styles.Style{
		Margin:     "0",
		FontSize:   t.Typography.TextSM,
		FontWeight: t.Typography.WeightBold,
		LineHeight: "1.35",
		Color:      t.Light.BaseContent,
		Dark:       &styles.Style{Color: t.Dark.BaseContent},
	}
}

// ToastDescriptionStyle styles secondary toast body copy.
func ToastDescriptionStyle() styles.Style {
	t := Active
	return styles.Style{
		Margin:     "0",
		FontSize:   "0.8125rem",
		LineHeight: "1.45",
		Color:      t.Light.BaseMuted,
		Dark:       &styles.Style{Color: t.Dark.BaseMuted},
	}
}

// ToastActionRowStyle aligns the optional inline action button below description text.
func ToastActionRowStyle() styles.Style {
	return styles.Style{
		Display:   "flex",
		MarginTop: "6px",
	}
}

// ToastActionBtnStyle styles an optional action trigger inside a toast.
func ToastActionBtnStyle(kind string) styles.Style {
	t := Active
	accentL, accentD, _, _ := toastAccentColors(kind)
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Padding:    "4px 10px",
		Radius:     "6px",
		Border:     "1px solid color-mix(in srgb, " + accentL + " 35%, transparent)",
		Bg:         "color-mix(in srgb, " + accentL + " 9%, transparent)",
		Color:      accentL,
		FontFamily: t.Typography.FontSans,
		FontSize:   t.Typography.TextXS,
		FontWeight: t.Typography.WeightBold,
		Cursor:     "pointer",
		MotionSafe: &styles.Style{
			Transition: "background-color 0.14s ease, border-color 0.14s ease",
		},
		Hover: &styles.Style{
			Bg: "color-mix(in srgb, " + accentL + " 16%, transparent)",
		},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + accentL,
			OutlineOffset: "2px",
		},
		Dark: &styles.Style{
			Border: "1px solid color-mix(in srgb, " + accentD + " 40%, transparent)",
			Bg:     "color-mix(in srgb, " + accentD + " 14%, transparent)",
			Color:  accentD,
			Hover: &styles.Style{
				Bg: "color-mix(in srgb, " + accentD + " 24%, transparent)",
			},
		},
	}
}

// ToastCloseBtnStyle styles the keyboard-focusable dismiss button on a toast card.
func ToastCloseBtnStyle() styles.Style {
	t := Active
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "26px",
		Height:         "26px",
		Padding:        "0",
		Border:         "none",
		Radius:         "6px",
		Bg:             "transparent",
		Color:          t.Light.BaseMuted,
		Cursor:         "pointer",
		FlexShrink:     "0",
		MotionSafe: &styles.Style{
			Transition: "background-color 0.14s ease, color 0.14s ease",
		},
		Hover: &styles.Style{
			Bg:    t.Light.Base200,
			Color: t.Light.BaseContent,
		},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + styles.Var("vx-primary", t.Light.Primary),
			OutlineOffset: "1px",
		},
		Dark: &styles.Style{
			Color: t.Dark.BaseMuted,
			Hover: &styles.Style{
				Bg:    t.Dark.Base200,
				Color: t.Dark.BaseContent,
			},
		},
	}
}

// ToastLiveRegionStyle visually hides the polite aria-live announcer for screen readers.
func ToastLiveRegionStyle() styles.Style {
	return styles.Style{
		Position:   "absolute",
		Width:      "1px",
		Height:     "1px",
		Padding:    "0",
		Margin:     "-1px",
		Overflow:   "hidden",
		ClipPath:   "inset(50%)",
		WhiteSpace: "nowrap",
		Border:     "0",
	}
}
