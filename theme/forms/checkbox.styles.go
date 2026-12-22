package forms

import (
	"github.com/Nehonix-Team/VexUI/theme"
	"github.com/newoxanamerym/GoVex/pkg/styles"
)

// CheckboxWrapperStyle returns the container style for a Checkbox.
// Supports "card" (bordered option card), "row" (selectable list row), and inline kinds.
func CheckboxWrapperStyle(kind, variant string, disabled bool) styles.Style {
	t := theme.Active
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
			ThemeDefs:  theme.AllThemeDefs,
			Rules: map[string]*styles.Style{
				":has(input:checked)": {
					Bg:          tintLight,
					BorderColor: light,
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
		}
		return st
	}

	if kind == "card" {
		light, dark, tintLight, tintDark := variantColors(variant)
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
			ThemeDefs:  theme.AllThemeDefs,
			Rules: map[string]*styles.Style{
				":has(input:checked)": {
					BorderColor: light,
					Bg:          tintLight,
					Shadow:      "0 4px 14px rgba(15, 23, 42, 0.06)",
				},
			},
			Dark: &styles.Style{
				Bg:     t.Dark.Base200,
				Border: "1.5px solid " + t.Dark.Base300,
				Color:  t.Dark.BaseContent,
				Rules: map[string]*styles.Style{
					":has(input:checked)": {
						BorderColor: dark,
						Bg:          tintDark,
						Shadow:      "0 4px 14px rgba(0, 0, 0, 0.25)",
					},
				},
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
	t := theme.Active
	light, dark, _, _ := variantColors(variant)

	if kind == "switch-labeled" {
		trackW, trackH, thumbW, thumbH, shift, fontSize := "62px", "28px", "24px", "22px", "32px", "0.66rem"
		switch size {
		case "sm":
			trackW, trackH, thumbW, thumbH, shift, fontSize = "52px", "24px", "20px", "18px", "26px", "0.6rem"
		case "lg":
			trackW, trackH, thumbW, thumbH, shift, fontSize = "74px", "32px", "28px", "26px", "40px", "0.72rem"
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
			ThemeDefs:  theme.AllThemeDefs,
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
					":checked::before": {Color: dark},
				},
			},
			ReducedMotion: styles.ReducedMotionNone(),
		}
	}

	if kind == "switch" {
		trackW, trackH, thumb, shift := "42px", "24px", "18px", "18px"
		switch size {
		case "sm":
			trackW, trackH, thumb, shift = "34px", "20px", "14px", "14px"
		case "lg":
			trackW, trackH, thumb, shift = "52px", "28px", "22px", "24px"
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
			ThemeDefs:  theme.AllThemeDefs,
			FocusVisible: &styles.Style{
				Outline:       "2px solid " + t.Light.FocusRing,
				OutlineOffset: "2px",
			},
			Disabled: &styles.Style{Cursor: "not-allowed"},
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
					":checked": {Bg: dark},
				},
			},
			ReducedMotion: styles.ReducedMotionNone(),
		}
	}

	if kind == "ring" {
		dim, ringW := "20px", "6px"
		switch size {
		case "sm":
			dim, ringW = "16px", "4.5px"
		case "lg":
			dim, ringW = "24px", "7px"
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
			ThemeDefs:  theme.AllThemeDefs,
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
		dim, inset := "20px", "3px"
		switch size {
		case "sm":
			dim, inset = "16px", "2.5px"
		case "lg":
			dim, inset = "24px", "3.5px"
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
			ThemeDefs:  theme.AllThemeDefs,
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
	dim, checkW, checkH, checkTop, checkLeft, radius := "19px", "5px", "9px", "2px", "5.5px", "6px"
	switch size {
	case "sm":
		dim, checkW, checkH, checkTop, checkLeft, radius = "16px", "4px", "7.5px", "1.5px", "4.5px", "5px"
	case "lg":
		dim, checkW, checkH, checkTop, checkLeft, radius = "23px", "6px", "11px", "2.5px", "7px", "7px"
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
		ThemeDefs:  theme.AllThemeDefs,
		Hover: &styles.Style{
			BorderColor: light,
		},
		FocusVisible: &styles.Style{
			Outline:       "2px solid " + t.Light.FocusRing,
			OutlineOffset: "2px",
		},
		Disabled: &styles.Style{Cursor: "not-allowed"},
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
		FontWeight:     theme.Active.Typography.WeightMedium,
	}
}

// CheckboxCardBadgeStyle renders a compact semantic pill inside a Checkbox card.
func CheckboxCardBadgeStyle(variant string) styles.Style {
	light, dark, tintLight, tintDark := variantColors(variant)
	return styles.Style{
		FontSize:   "0.7rem",
		FontWeight: theme.Active.Typography.WeightBold,
		Padding:    "2px 8px",
		Radius:     theme.Active.Radius.Pill,
		Bg:         tintLight,
		Color:      light,
		WhiteSpace: "nowrap",
		Dark: &styles.Style{
			Bg:    tintDark,
			Color: dark,
		},
	}
}
