package theme

import "github.com/govex-go/govex/pkg/styles"

// ModalFadeKeyframes fades the backdrop in.
var ModalFadeKeyframes = styles.DefineKeyframes("vexui-modal-fade", map[string]styles.Style{
	"0%":   {Opacity: "0"},
	"100%": {Opacity: "1"},
})

// ModalPopKeyframes slides and scales the dialog panel in.
var ModalPopKeyframes = styles.DefineKeyframes("vexui-modal-pop", map[string]styles.Style{
	"0%":   {Opacity: "0", Transform: "translateY(12px) scale(0.97)"},
	"100%": {Opacity: "1", Transform: "translateY(0) scale(1)"},
})

// ModalRootStyle is the fixed full-screen layer that centers the dialog.
func ModalRootStyle() styles.Style {
	return styles.Style{
		Position:       "fixed",
		Inset:          "0",
		ZIndex:         "1000",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Padding:        "16px",
		BoxSizing:      "border-box",
	}
}

// ModalBackdropStyle is the dimmed full-screen close button behind the panel.
func ModalBackdropStyle(blur bool) styles.Style {
	s := styles.Style{
		Position:  "absolute",
		Inset:     "0",
		Width:     "100%",
		Height:    "100%",
		Padding:   "0",
		Border:    "none",
		Bg:        "rgba(15, 23, 42, 0.55)",
		Cursor:    "default",
		Keyframe:  &ModalFadeKeyframes,
		Animation: "vexui-modal-fade 0.18s ease-out",
		MotionSafe: &styles.Style{
			Transition: "opacity 0.18s ease-out",
		},
		Exit: &styles.Style{
			Opacity: "0",
		},
		ReducedMotion: styles.ReducedMotionNone(),
	}
	if blur {
		s.BackdropFilter = "blur(3px)"
	}
	return s
}

// ModalPanelStyle is the dialog surface. size: "sm", "md" (default), "lg", "xl", "full".
func ModalPanelStyle(size string) styles.Style {
	t := Active
	maxW := "520px"
	switch size {
	case "sm":
		maxW = "400px"
	case "lg":
		maxW = "720px"
	case "xl":
		maxW = "960px"
	case "full":
		maxW = "calc(100vw - 32px)"
	}
	return styles.Style{
		Position:      "relative",
		Display:       "flex",
		FlexDirection: "column",
		Width:         "100%",
		MaxWidth:      maxW,
		MaxHeight:     "calc(100vh - 32px)",
		Bg:            t.Light.Base100,
		Color:         t.Light.BaseContent,
		Border:        "1px solid " + t.Light.Base300,
		Radius:        t.Radius.Box,
		Shadow:        "0 24px 60px rgba(15, 23, 42, 0.35)",
		FontFamily:    t.Typography.FontSans,
		BoxSizing:     "border-box",
		Overflow:      "hidden",
		Keyframe:      &ModalPopKeyframes,
		Animation:     "vexui-modal-pop 0.2s cubic-bezier(0.16, 1, 0.3, 1)",
		MotionSafe: &styles.Style{
			Transition: "opacity 0.16s ease-out, transform 0.16s ease-out",
		},
		Exit: &styles.Style{
			Opacity:   "0",
			Transform: "translateY(8px) scale(0.97)",
		},
		Dark: &styles.Style{
			Bg:     t.Dark.Base100,
			Color:  t.Dark.BaseContent,
			Border: "1px solid " + t.Dark.Base300,
		},
		ReducedMotion: &styles.Style{Animation: "none"},
	}
}

// ModalHeaderStyle lays out the title block and the close button.
func ModalHeaderStyle() styles.Style {
	t := Active
	return styles.Style{
		Display:        "flex",
		AlignItems:     "flex-start",
		JustifyContent: "space-between",
		Gap:            t.Spacing.MD,
		Padding:        "20px 24px 8px",
	}
}

// ModalTitleStyle styles the dialog title.
func ModalTitleStyle() styles.Style {
	t := Active
	return styles.Style{
		Margin:     "0",
		FontSize:   t.Typography.TextLG,
		FontWeight: t.Typography.WeightBold,
		LineHeight: "1.3",
	}
}

// ModalDescriptionStyle styles the muted description under the title.
func ModalDescriptionStyle() styles.Style {
	t := Active
	return styles.Style{
		Margin: "4px 0 0", FontSize: t.Typography.TextSM, Color: t.Light.BaseMuted,
		Dark: &styles.Style{Color: t.Dark.BaseMuted},
	}
}

// ModalCloseStyle styles the round "×" button.
func ModalCloseStyle() styles.Style {
	t := Active
	return styles.Style{
		Display: "inline-flex", AlignItems: "center", JustifyContent: "center",
		Width: "32px", Height: "32px", FlexShrink: "0", Padding: "0",
		Border: "none", Radius: t.Radius.Selector, Bg: "transparent",
		Color: t.Light.BaseMuted, FontSize: "20px", LineHeight: "1", Cursor: "pointer",
		Transition:   "background-color 0.15s ease",
		Hover:        &styles.Style{Bg: t.Light.Base200},
		FocusVisible: &styles.Style{Outline: "2px solid " + t.Light.Primary, OutlineOffset: "2px"},
		Dark: &styles.Style{
			Color: t.Dark.BaseMuted,
			Hover: &styles.Style{Bg: t.Dark.Base200},
		},
	}
}

// ModalBodyStyle is the scrollable content area.
func ModalBodyStyle() styles.Style {
	t := Active
	return styles.Style{
		Padding:    "8px 24px 20px",
		OverflowY:  "auto",
		FontSize:   t.Typography.TextSM,
		LineHeight: "1.6",
		Extra: map[string]string{
			"overscroll-behavior": "contain",
		},
	}
}

// ModalFooterStyle holds the action buttons, right aligned.
func ModalFooterStyle() styles.Style {
	t := Active
	return styles.Style{
		Display: "flex", JustifyContent: "flex-end", AlignItems: "center", FlexWrap: "wrap", Gap: t.Spacing.SM,
		Margin: "20px -24px -20px", Padding: "14px 24px", BorderTop: "1px solid " + t.Light.Base300, Bg: t.Light.Base200,
		Dark: &styles.Style{BorderTop: "1px solid " + t.Dark.Base300, Bg: t.Dark.Base200},
	}
}

// ModalHiddenStyle hides the programmatic Escape-target button from view and from tab order.
func ModalHiddenStyle() styles.Style {
	return styles.Style{
		Position:      "absolute",
		Width:         "0",
		Height:        "0",
		Padding:       "0",
		Border:        "none",
		Overflow:      "hidden",
		Opacity:       "0",
		PointerEvents: "none",
	}
}
