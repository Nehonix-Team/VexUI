package theme

import "github.com/govex-go/govex/pkg/styles"

// DrawerSlideRightKeyframes slides a right-edge drawer into view.
var DrawerSlideRightKeyframes = styles.DefineKeyframes("vexui-drawer-right", map[string]styles.Style{
	"0%":   {Opacity: "0.7", Transform: "translateX(100%)"},
	"100%": {Opacity: "1", Transform: "translateX(0)"},
})

// DrawerSlideLeftKeyframes slides a left-edge drawer into view.
var DrawerSlideLeftKeyframes = styles.DefineKeyframes("vexui-drawer-left", map[string]styles.Style{
	"0%":   {Opacity: "0.7", Transform: "translateX(-100%)"},
	"100%": {Opacity: "1", Transform: "translateX(0)"},
})

// DrawerSlideBottomKeyframes slides a bottom sheet dialog into view.
var DrawerSlideBottomKeyframes = styles.DefineKeyframes("vexui-drawer-bottom", map[string]styles.Style{
	"0%":   {Opacity: "0.7", Transform: "translateY(100%)"},
	"100%": {Opacity: "1", Transform: "translateY(0)"},
})

// ConfirmHeaderLayoutStyle aligns the semantic icon badge next to the title block.
func ConfirmHeaderLayoutStyle() styles.Style {
	return styles.Style{
		Display:    "flex",
		AlignItems: "flex-start",
		Gap:        "14px",
		Padding:    "22px 24px 10px",
	}
}

// ConfirmTitleWrapStyle lets the dialog title and description wrap cleanly.
func ConfirmTitleWrapStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "4px",
		MinWidth:      "0",
		Flex:          "1",
	}
}

// ConfirmIconBadgeStyle renders a semantic circular/rounded icon badge for ConfirmDialog.
// kind: "danger" (default), "warning", "success", "info".
func ConfirmIconBadgeStyle(kind string) styles.Style {
	bgL, fgL, bdL := "#fef2f2", "#dc2626", "#fecaca"
	bgD, fgD, bdD := "rgba(220, 38, 38, 0.16)", "#f87171", "rgba(239, 68, 68, 0.35)"

	switch kind {
	case "warning":
		bgL, fgL, bdL = "#fffbeb", "#d97706", "#fde68a"
		bgD, fgD, bdD = "rgba(217, 119, 6, 0.16)", "#fbbf24", "rgba(245, 158, 11, 0.35)"
	case "success":
		bgL, fgL, bdL = "#f0fdf4", "#16a34a", "#bbf7d0"
		bgD, fgD, bdD = "rgba(22, 163, 74, 0.16)", "#4ade80", "rgba(34, 197, 94, 0.35)"
	case "info":
		bgL, fgL, bdL = "#f0f9ff", "#0284c7", "#bae6fd"
		bgD, fgD, bdD = "rgba(2, 132, 199, 0.16)", "#38bdf8", "rgba(56, 189, 248, 0.35)"
	}

	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "42px",
		Height:         "42px",
		FlexShrink:     "0",
		Radius:         "12px",
		Bg:             bgL,
		Color:          fgL,
		Border:         "1px solid " + bdL,
		BoxSizing:      "border-box",
		Dark: &styles.Style{
			Bg:     bgD,
			Color:  fgD,
			Border: "1px solid " + bdD,
		},
	}
}

// ConfirmActionsStyle styles the footer action bar of ConfirmDialog and PromptDialog.
func ConfirmActionsStyle() styles.Style {
	t := Active
	return styles.Style{
		Display:        "flex",
		JustifyContent: "flex-end",
		AlignItems:     "center",
		FlexWrap:       "wrap",
		Gap:            t.Spacing.SM,
		Padding:        "14px 24px",
		BorderTop:      "1px solid " + t.Light.Base300,
		Bg:             t.Light.Base200,
		Dark: &styles.Style{
			BorderTop: "1px solid " + t.Dark.Base300,
			Bg:        t.Dark.Base200,
		},
	}
}

// ConfirmBodyContentStyle formats optional body content inside ConfirmDialog.
func ConfirmBodyContentStyle() styles.Style {
	t := Active
	return styles.Style{
		Padding:    "0 24px 20px",
		FontSize:   t.Typography.TextSM,
		LineHeight: "1.55",
		Color:      t.Light.BaseMuted,
		Dark:       &styles.Style{Color: t.Dark.BaseMuted},
	}
}

// PromptFormStyle lays out the form inside PromptDialog.
func PromptFormStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Margin:        "0",
	}
}

// PromptFormBodyStyle adds comfortable padding around the PromptDialog input.
func PromptFormBodyStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "12px",
		Padding:       "8px 24px 22px",
	}
}

// DrawerRootStyle positions a slide-over drawer dialog against one viewport edge.
// side: "right" (default), "left", "bottom".
func DrawerRootStyle(side string) styles.Style {
	align, justify := "stretch", "flex-end"
	switch side {
	case "left":
		align, justify = "stretch", "flex-start"
	case "bottom":
		align, justify = "flex-end", "center"
	}
	return styles.Style{
		Position:       "fixed",
		Inset:          "0",
		ZIndex:         "1000",
		Display:        "flex",
		AlignItems:     align,
		JustifyContent: justify,
		BoxSizing:      "border-box",
	}
}

// DrawerPanelStyle styles the sliding panel of DrawerModal.
// side: "right" (default), "left", "bottom".
// size: "sm", "md" (default), "lg", "xl".
func DrawerPanelStyle(side, size string) styles.Style {
	t := Active

	width := "440px"
	switch size {
	case "sm":
		width = "340px"
	case "lg":
		width = "580px"
	case "xl":
		width = "740px"
	}

	height := "100%"
	maxHeight := "100%"
	maxWidth := "100vw"
	radius := "0"
	borderL, borderD := "none", "none"
	borderLeftL, borderLeftD := "1px solid "+t.Light.Base300, "1px solid "+t.Dark.Base300
	borderRightL, borderRightD := "", ""
	borderTopL, borderTopD := "", ""
	kf := &DrawerSlideRightKeyframes
	anim := "vexui-drawer-right 0.24s cubic-bezier(0.16, 1, 0.3, 1)"
	exitTransform := "translateX(100%)"

	switch side {
	case "left":
		borderLeftL, borderLeftD = "", ""
		borderRightL, borderRightD = "1px solid "+t.Light.Base300, "1px solid "+t.Dark.Base300
		kf = &DrawerSlideLeftKeyframes
		anim = "vexui-drawer-left 0.24s cubic-bezier(0.16, 1, 0.3, 1)"
		exitTransform = "translateX(-100%)"
	case "bottom":
		width = "100%"
		height = "auto"
		maxHeight = "85vh"
		radius = "20px 20px 0 0"
		borderLeftL, borderLeftD = "", ""
		borderTopL, borderTopD = "1px solid "+t.Light.Base300, "1px solid "+t.Dark.Base300
		kf = &DrawerSlideBottomKeyframes
		anim = "vexui-drawer-bottom 0.26s cubic-bezier(0.16, 1, 0.3, 1)"
		exitTransform = "translateY(100%)"
	}

	return styles.Style{
		Position:      "relative",
		Display:       "flex",
		FlexDirection: "column",
		Width:         width,
		MaxWidth:      maxWidth,
		Height:        height,
		MaxHeight:     maxHeight,
		Bg:            t.Light.Base100,
		Color:         t.Light.BaseContent,
		Border:        borderL,
		BorderLeft:    borderLeftL,
		BorderRight:   borderRightL,
		BorderTop:     borderTopL,
		Radius:        radius,
		Shadow:        "0 24px 60px rgba(15, 23, 42, 0.30)",
		FontFamily:    t.Typography.FontSans,
		BoxSizing:     "border-box",
		Overflow:      "hidden",
		Keyframe:      kf,
		Animation:     anim,
		MotionSafe: &styles.Style{
			Transition: "transform 0.2s cubic-bezier(0.16, 1, 0.3, 1), opacity 0.2s ease-out",
		},
		Exit: &styles.Style{
			Opacity:   "0",
			Transform: exitTransform,
		},
		ReducedMotion: &styles.Style{
			Animation: "none",
		},
		Dark: &styles.Style{
			Bg:          t.Dark.Base100,
			Color:       t.Dark.BaseContent,
			Border:      borderD,
			BorderLeft:  borderLeftD,
			BorderRight: borderRightD,
			BorderTop:   borderTopD,
			Shadow:      "0 24px 64px rgba(0, 0, 0, 0.58)",
		},
	}
}

// DrawerHeaderStyle styles the sticky header inside DrawerModal.
func DrawerHeaderStyle() styles.Style {
	t := Active
	return styles.Style{
		Display:        "flex",
		AlignItems:     "flex-start",
		JustifyContent: "space-between",
		Gap:            t.Spacing.MD,
		Padding:        "20px 24px 16px",
		BorderBottom:   "1px solid " + t.Light.Base300,
		FlexShrink:     "0",
		Dark: &styles.Style{
			BorderBottom: "1px solid " + t.Dark.Base300,
		},
	}
}

// DrawerBodyStyle is the scrollable body inside DrawerModal.
func DrawerBodyStyle() styles.Style {
	t := Active
	return styles.Style{
		Flex:       "1",
		OverflowY:  "auto",
		Padding:    "20px 24px",
		FontSize:   t.Typography.TextSM,
		LineHeight: "1.6",
		Extra: map[string]string{
			"scrollbar-width":     "thin",
			"scrollbar-color":     "#94a3b8 transparent",
			"overscroll-behavior": "contain",
		},
	}
}

// DrawerFooterStyle holds sticky right-aligned actions at the bottom of DrawerModal.
func DrawerFooterStyle() styles.Style {
	t := Active
	return styles.Style{
		Display:        "flex",
		JustifyContent: "flex-end",
		AlignItems:     "center",
		FlexWrap:       "wrap",
		Gap:            t.Spacing.SM,
		Padding:        "14px 24px",
		BorderTop:      "1px solid " + t.Light.Base300,
		Bg:             t.Light.Base200,
		FlexShrink:     "0",
		Dark: &styles.Style{
			BorderTop: "1px solid " + t.Dark.Base300,
			Bg:        t.Dark.Base200,
		},
	}
}

// DrawerHandleBarStyle draws the subtle pill handle at the top of a bottom sheet.
func DrawerHandleBarStyle() styles.Style {
	t := Active
	return styles.Style{
		Width:      "40px",
		Height:     "4px",
		Radius:     t.Radius.Pill,
		Bg:         t.Light.Base300,
		Margin:     "10px auto 0",
		FlexShrink: "0",
		Dark:       &styles.Style{Bg: t.Dark.Base300},
	}
}
