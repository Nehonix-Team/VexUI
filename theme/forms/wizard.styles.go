package forms

import (
	"strconv"

	"github.com/Nehonix-Team/VexUI/theme"
	"github.com/govex-go/govex/pkg/styles"
)

const (
	// Shared brand accents
	wizardCyan         = "#00d4ff"
	wizardCyanDeep     = "#00a4d8"
	wizardCyanText     = "#04141a"
	wizardEmerald      = "#10b981"
	wizardEmeraldLight = "#34d399"
	wizardFocusOutline = "2px solid #00d4ff"
	wizardLightFocus   = "2px solid #0891b2"
	wizardFocusOffset  = "2px"
	wizardPrimaryBg    = "linear-gradient(135deg, #00d4ff 0%, #00a4d8 100%)"
	wizardProgressBg   = "linear-gradient(90deg, #10b981 0%, #00d4ff 100%)"

	// Light palette (default)
	wizardLightBg          = "#ffffff"
	wizardLightStageBg     = "#f1f5f9"
	wizardLightBorder      = "rgba(15, 23, 42, 0.10)"
	wizardLightBorderSoft  = "rgba(15, 23, 42, 0.07)"
	wizardLightBorderHard  = "rgba(15, 23, 42, 0.18)"
	wizardLightInputBg     = "rgba(15, 23, 42, 0.03)"
	wizardLightInputLine   = "rgba(15, 23, 42, 0.14)"
	wizardLightInputHover  = "rgba(15, 23, 42, 0.30)"
	wizardLightCyan        = "#0891b2"
	wizardLightCyanText    = "#0e7490"
	wizardLightText        = "#0f172a"
	wizardLightTextStrong  = "#090d16"
	wizardLightTextSoft    = "#334155"
	wizardLightMuted       = "#64748b"
	wizardLightMutedSoft   = "#94a3b8"
	wizardLightError       = "#dc2626"
	wizardLightPlaceholder = "#94a3b8"
	wizardLightSuccess     = "#059669"

	// Dark palette (body.dark)
	wizardBg           = "#131316"
	wizardStageBg      = "#0a0a0a"
	wizardBorder       = "rgba(255, 255, 255, 0.08)"
	wizardBorderSoft   = "rgba(255, 255, 255, 0.06)"
	wizardBorderStrong = "rgba(255, 255, 255, 0.12)"
	wizardInputBg      = "rgba(255, 255, 255, 0.04)"
	wizardInputBorder  = "rgba(255, 255, 255, 0.10)"
	wizardInputHover   = "rgba(255, 255, 255, 0.18)"
	wizardError        = "#f87171"
	wizardText         = "#f4f4f5"
	wizardTextStrong   = "#fafafa"
	wizardTextSoft     = "#d4d4d8"
	wizardMuted        = "#a1a1aa"
	wizardMutedSoft    = "#8b8b96"
)

var (
	wizardNextKeyframes = []styles.Keyframes{
		styles.DefineKeyframes("vexui-wizard-next-1", map[string]styles.Style{
			"0%":   {Opacity: "0", Transform: "translateX(28px)"},
			"100%": {Opacity: "1", Transform: "translateX(0)"},
		}),
		styles.DefineKeyframes("vexui-wizard-next-2", map[string]styles.Style{
			"0%":   {Opacity: "0", Transform: "translateX(28px)"},
			"100%": {Opacity: "1", Transform: "translateX(0)"},
		}),
		styles.DefineKeyframes("vexui-wizard-next-3", map[string]styles.Style{
			"0%":   {Opacity: "0", Transform: "translateX(28px)"},
			"100%": {Opacity: "1", Transform: "translateX(0)"},
		}),
		styles.DefineKeyframes("vexui-wizard-next-4", map[string]styles.Style{
			"0%":   {Opacity: "0", Transform: "translateX(28px)"},
			"100%": {Opacity: "1", Transform: "translateX(0)"},
		}),
	}
	wizardBackKeyframes = []styles.Keyframes{
		styles.DefineKeyframes("vexui-wizard-back-1", map[string]styles.Style{
			"0%":   {Opacity: "0", Transform: "translateX(-28px)"},
			"100%": {Opacity: "1", Transform: "translateX(0)"},
		}),
		styles.DefineKeyframes("vexui-wizard-back-2", map[string]styles.Style{
			"0%":   {Opacity: "0", Transform: "translateX(-28px)"},
			"100%": {Opacity: "1", Transform: "translateX(0)"},
		}),
		styles.DefineKeyframes("vexui-wizard-back-3", map[string]styles.Style{
			"0%":   {Opacity: "0", Transform: "translateX(-28px)"},
			"100%": {Opacity: "1", Transform: "translateX(0)"},
		}),
		styles.DefineKeyframes("vexui-wizard-back-4", map[string]styles.Style{
			"0%":   {Opacity: "0", Transform: "translateX(-28px)"},
			"100%": {Opacity: "1", Transform: "translateX(0)"},
		}),
	}
	wizardFadeKeyframes = []styles.Keyframes{
		styles.DefineKeyframes("vexui-wizard-fade-1", map[string]styles.Style{
			"0%":   {Opacity: "0"},
			"100%": {Opacity: "1"},
		}),
		styles.DefineKeyframes("vexui-wizard-fade-2", map[string]styles.Style{
			"0%":   {Opacity: "0"},
			"100%": {Opacity: "1"},
		}),
		styles.DefineKeyframes("vexui-wizard-fade-3", map[string]styles.Style{
			"0%":   {Opacity: "0"},
			"100%": {Opacity: "1"},
		}),
		styles.DefineKeyframes("vexui-wizard-fade-4", map[string]styles.Style{
			"0%":   {Opacity: "0"},
			"100%": {Opacity: "1"},
		}),
	}
	// WizardDotPopKeyframes animates a stepper dot when its step completes.
	WizardDotPopKeyframes = styles.DefineKeyframes("vexui-wizard-dot-pop", map[string]styles.Style{
		"0%":   {Opacity: "0.4", Transform: "scale(0.72)"},
		"60%":  {Opacity: "1", Transform: "scale(1.12)"},
		"100%": {Opacity: "1", Transform: "scale(1)"},
	})
	// WizardDotGlowKeyframes pulses the active stepper dot glow.
	WizardDotGlowKeyframes = styles.DefineKeyframes("vexui-wizard-dot-glow", map[string]styles.Style{
		"0%":   {Shadow: "0 0 0 3px rgba(0, 212, 255, 0.16), 0 0 16px rgba(0, 212, 255, 0.35)"},
		"50%":  {Shadow: "0 0 0 5px rgba(0, 212, 255, 0.08), 0 0 24px rgba(0, 212, 255, 0.55)"},
		"100%": {Shadow: "0 0 0 3px rgba(0, 212, 255, 0.16), 0 0 16px rgba(0, 212, 255, 0.35)"},
	})
	// WizardDotFadeKeyframes is the reduced-motion fallback for stepper dot transitions.
	WizardDotFadeKeyframes = styles.DefineKeyframes("vexui-wizard-dot-fade", map[string]styles.Style{
		"0%":   {Opacity: "0.25"},
		"100%": {Opacity: "1"},
	})
)

func clampWizardStep(step int) int {
	if step < 0 {
		return 0
	}
	if step >= WizardStepCount {
		return WizardStepCount - 1
	}
	return step
}

func wizardPanelAnimation(direction string, step int) (string, []styles.Keyframes, string) {
	idx := clampWizardStep(step)
	slide := wizardNextKeyframes[idx]
	if direction == "back" {
		slide = wizardBackKeyframes[idx]
	}
	fade := wizardFadeKeyframes[idx]
	animation := slide.Name + " 0.3s cubic-bezier(0.4, 0, 0.2, 1) both"
	return animation, []styles.Keyframes{slide, fade}, fade.Name
}

// WizardStageStyle renders the demo backdrop around a drop-in wizard card, adapting to light and dark themes.
func WizardStageStyle() styles.Style {
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "100%",
		Padding:        "16px 8px",
		Bg:             wizardLightStageBg,
		Radius:         "18px",
		BoxSizing:      "border-box",
		Sm:             &styles.Style{Padding: "24px 12px"},
		Dark: &styles.Style{
			Bg: wizardStageBg,
		},
	}
}

// WizardCardStyle renders the wizard card surface, with a light card by default and #131316 under body.dark.
func WizardCardStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Position:      "relative",
		Display:       "flex",
		FlexDirection: "column",
		Width:         "100%",
		MaxWidth:      "580px",
		MinHeight:     "540px",
		Margin:        "0 auto",
		Bg:            wizardLightBg,
		Color:         wizardLightText,
		Border:        "1px solid " + wizardLightBorder,
		Radius:        "14px",
		Shadow:        "0 12px 32px rgba(15, 23, 42, 0.12)",
		Overflow:      "hidden",
		BoxSizing:     "border-box",
		FontFamily:    t.Typography.FontSans,
		Dark: &styles.Style{
			Bg:     wizardBg,
			Color:  wizardText,
			Border: "1px solid " + wizardBorder,
			Shadow: "0 12px 32px rgba(0, 0, 0, 0.45)",
		},
	}
}

// WizardProgressTrackStyle renders the 2px progress track across the top of the form.
func WizardProgressTrackStyle() styles.Style {
	return styles.Style{
		Width:      "100%",
		Height:     "2px",
		Bg:         "rgba(15, 23, 42, 0.08)",
		Overflow:   "hidden",
		FlexShrink: "0",
		Dark: &styles.Style{
			Bg: "rgba(255, 255, 255, 0.06)",
		},
	}
}

// WizardProgressFillStyle renders the animated gradient progress fill at the given percentage width.
func WizardProgressFillStyle(percent string) styles.Style {
	return styles.Style{
		Height:     "100%",
		Width:      percent,
		Bg:         wizardProgressBg,
		Shadow:     "0 0 12px rgba(0, 212, 255, 0.45)",
		MotionSafe: &styles.Style{Transition: "width 0.3s cubic-bezier(0.4, 0, 0.2, 1)"},
	}
}

// WizardStepperStyle lays out the horizontal stepper row above the form.
func WizardStepperStyle() styles.Style {
	return styles.Style{
		Display:        "flex",
		AlignItems:     "flex-start",
		JustifyContent: "center",
		Padding:        "22px 14px 4px",
		BoxSizing:      "border-box",
		Sm:             &styles.Style{Padding: "26px 24px 6px"},
	}
}

// WizardStepItemStyle wraps one dot and its label.
func WizardStepItemStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "center",
		Gap:           "7px",
		FlexShrink:    "0",
		MinWidth:      "0",
	}
}

// WizardDotStyle renders one numbered stepper dot for its visual state in both light and dark themes.
func WizardDotStyle(state string, interactive bool) styles.Style {
	t := theme.Active
	st := styles.Style{
		Display:            "inline-flex",
		AlignItems:         "center",
		JustifyContent:     "center",
		Width:              "32px",
		Height:             "32px",
		Padding:            "0",
		Radius:             "9999px",
		Border:             "1px solid rgba(15, 23, 42, 0.22)",
		Bg:                 "transparent",
		Color:              wizardLightMutedSoft,
		FontFamily:         t.Typography.FontSans,
		FontSize:           "0.78rem",
		FontWeight:         "600",
		FontVariantNumeric: "tabular-nums",
		LineHeight:         "1",
		Cursor:             "default",
		Outline:            "none",
		BoxSizing:          "border-box",
		UserSelect:         "none",
		FlexShrink:         "0",
		MotionSafe:         &styles.Style{Transition: "border-color 0.16s ease, background-color 0.16s ease, box-shadow 0.16s ease, transform 0.12s ease"},
		Dark: &styles.Style{
			Border: "1px solid rgba(255, 255, 255, 0.18)",
			Color:  wizardMutedSoft,
		},
	}

	switch state {
	case "active":
		st.Bg = "rgba(8, 145, 178, 0.10)"
		st.Color = wizardLightCyan
		st.Border = "1px solid rgba(8, 145, 178, 0.65)"
		st.Shadow = "0 0 0 3px rgba(8, 145, 178, 0.14), 0 0 16px rgba(8, 145, 178, 0.24)"
		st.Animation = WizardDotGlowKeyframes.Name + " 2.2s ease-in-out infinite"
		st.Keyframes = []styles.Keyframes{WizardDotGlowKeyframes, WizardDotFadeKeyframes}
		st.ReducedMotion = &styles.Style{Animation: WizardDotFadeKeyframes.Name + " 0.24s ease both"}
		st.Dark = &styles.Style{
			Bg:     "rgba(0, 212, 255, 0.12)",
			Color:  wizardCyan,
			Border: "1px solid rgba(0, 212, 255, 0.75)",
			Shadow: "0 0 0 3px rgba(0, 212, 255, 0.16), 0 0 18px rgba(0, 212, 255, 0.42)",
		}
	case "complete":
		st.Bg = wizardEmerald
		st.Color = "#04140d"
		st.Border = "1px solid rgba(16, 185, 129, 0.9)"
		st.Shadow = "0 0 16px rgba(16, 185, 129, 0.22)"
		st.Animation = WizardDotPopKeyframes.Name + " 0.32s cubic-bezier(0.4, 0, 0.2, 1) both"
		st.Keyframes = []styles.Keyframes{WizardDotPopKeyframes, WizardDotFadeKeyframes}
		st.ReducedMotion = &styles.Style{Animation: WizardDotFadeKeyframes.Name + " 0.24s ease both"}
		st.Dark = &styles.Style{
			Bg:     wizardEmerald,
			Color:  "#04140d",
			Border: "1px solid rgba(16, 185, 129, 0.9)",
			Shadow: "0 0 16px rgba(16, 185, 129, 0.28)",
		}
		if interactive {
			st.Cursor = "pointer"
			st.Hover = &styles.Style{Transform: "scale(1.07)", Shadow: "0 0 0 3px rgba(16, 185, 129, 0.16), 0 0 18px rgba(16, 185, 129, 0.28)"}
			st.Dark.Hover = &styles.Style{Transform: "scale(1.07)", Shadow: "0 0 0 3px rgba(16, 185, 129, 0.18), 0 0 20px rgba(16, 185, 129, 0.4)"}
			st.FocusVisible = &styles.Style{Outline: wizardLightFocus, OutlineOffset: wizardFocusOffset}
			st.Dark.FocusVisible = &styles.Style{Outline: wizardFocusOutline, OutlineOffset: wizardFocusOffset}
			st.ForcedColors = &styles.Style{FocusVisible: &styles.Style{Outline: "2px solid CanvasText", OutlineOffset: wizardFocusOffset}}
		}
	}
	return st
}

// WizardStepLabelStyle styles the label beneath each stepper dot.
func WizardStepLabelStyle(state string) styles.Style {
	color := wizardLightMutedSoft
	darkColor := wizardMutedSoft
	weight := "500"
	switch state {
	case "active":
		color = wizardLightTextStrong
		darkColor = wizardTextStrong
		weight = "650"
	case "complete":
		color = wizardLightTextSoft
		darkColor = wizardTextSoft
		weight = "600"
	}
	return styles.Style{
		FontSize:      "0.65rem",
		FontWeight:    weight,
		Color:         color,
		LetterSpacing: "0.01em",
		WhiteSpace:    "nowrap",
		UserSelect:    "none",
		LineHeight:    "1.2",
		Sm:            &styles.Style{FontSize: "0.74rem"},
		Dark:          &styles.Style{Color: darkColor},
	}
}

// WizardConnectorStyle styles the flexible connector track between two stepper dots.
func WizardConnectorStyle() styles.Style {
	return styles.Style{
		Flex:      "1 1 auto",
		MinWidth:  "12px",
		Height:    "2px",
		MarginTop: "15px",
		Bg:        "rgba(15, 23, 42, 0.12)",
		Radius:    "9999px",
		Overflow:  "hidden",
		AlignSelf: "flex-start",
		BoxSizing: "border-box",
		Dark: &styles.Style{
			Bg: "rgba(255, 255, 255, 0.10)",
		},
	}
}

// WizardConnectorFillStyle styles the gradient fill that grows left to right between dots.
func WizardConnectorFillStyle(filled bool) styles.Style {
	transform := "scaleX(0)"
	if filled {
		transform = "scaleX(1)"
	}
	return styles.Style{
		Width:           "100%",
		Height:          "100%",
		Bg:              wizardProgressBg,
		TransformOrigin: "left center",
		Transform:       transform,
		MotionSafe:      &styles.Style{Transition: "transform 0.35s cubic-bezier(0.4, 0, 0.2, 1)"},
	}
}

// WizardFormStyle lays out the single form element that fills the card.
func WizardFormStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Flex:          "1 1 auto",
		MinHeight:     "0",
		BoxSizing:     "border-box",
	}
}

// WizardBodyStyle pads the form body and lets it grow above the pinned footer.
func WizardBodyStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Flex:          "1 1 auto",
		Padding:       "14px 16px 20px",
		BoxSizing:     "border-box",
		Sm:            &styles.Style{Padding: "18px 24px 24px"},
	}
}

// WizardFooterStyle pins the action bar to the bottom of the card with a top border.
func WizardFooterStyle() styles.Style {
	return styles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "10px 12px",
		MarginTop:      "auto",
		Padding:        "14px 16px",
		BorderTop:      "1px solid " + wizardLightBorder,
		Bg:             "rgba(15, 23, 42, 0.02)",
		BoxSizing:      "border-box",
		Sm:             &styles.Style{Padding: "16px 24px"},
		Dark: &styles.Style{
			BorderTop: "1px solid " + wizardBorder,
			Bg:        "rgba(255, 255, 255, 0.015)",
		},
	}
}

// WizardPanelStyle animates the active step panel sliding in from the step direction.
func WizardPanelStyle(direction string, step int) styles.Style {
	animation, frames, fadeName := wizardPanelAnimation(direction, step)
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "18px",
		Width:         "100%",
		Animation:     animation,
		Keyframes:     frames,
		ReducedMotion: &styles.Style{Animation: fadeName + " 0.24s ease both"},
	}
}

// WizardEyebrowStyle styles the "Step N of 4" label above the step heading.
func WizardEyebrowStyle() styles.Style {
	return styles.Style{
		FontSize:      "0.68rem",
		FontWeight:    "650",
		LetterSpacing: "0.09em",
		TextTransform: "uppercase",
		Color:         "#0284c7",
		LineHeight:    "1.2",
		Dark: &styles.Style{
			Color: "rgba(0, 212, 255, 0.86)",
		},
	}
}

// WizardPanelTitleStyle styles the step heading.
func WizardPanelTitleStyle() styles.Style {
	return styles.Style{
		Margin:        "5px 0 0",
		FontSize:      "1.35rem",
		FontWeight:    "650",
		LetterSpacing: "-0.015em",
		Color:         wizardLightTextStrong,
		LineHeight:    "1.25",
		Sm:            &styles.Style{FontSize: "1.5rem"},
		Dark:          &styles.Style{Color: wizardTextStrong},
	}
}

// WizardPanelSubtitleStyle styles the supporting text beneath the step heading.
func WizardPanelSubtitleStyle() styles.Style {
	return styles.Style{
		Margin:     "5px 0 0",
		FontSize:   "0.86rem",
		Color:      wizardLightMuted,
		LineHeight: "1.5",
		Dark:       &styles.Style{Color: wizardMuted},
	}
}

// WizardFieldStyle stacks a label row, field control, and error region.
func WizardFieldStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "6px",
		Width:         "100%",
		BoxSizing:     "border-box",
	}
}

// WizardLabelRowStyle aligns a field label with its meta text or counter.
func WizardLabelRowStyle() styles.Style {
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "10px",
	}
}

// WizardLabelStyle styles visible field labels and group legends.
func WizardLabelStyle() styles.Style {
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "4px",
		FontSize:   "0.82rem",
		FontWeight: "600",
		Color:      "#1e293b",
		LineHeight: "1.3",
		Dark:       &styles.Style{Color: "#e4e4e7"},
	}
}

// WizardAsteriskStyle colors the required marker.
func WizardAsteriskStyle() styles.Style {
	return styles.Style{
		Color:      wizardLightCyan,
		FontWeight: "700",
		Dark:       &styles.Style{Color: wizardCyan},
	}
}

// WizardMetaStyle styles optional tags and helper metadata.
func WizardMetaStyle() styles.Style {
	return styles.Style{
		FontSize:   "0.73rem",
		Color:      wizardLightMutedSoft,
		WhiteSpace: "nowrap",
		LineHeight: "1.3",
		Dark:       &styles.Style{Color: wizardMutedSoft},
	}
}

// WizardInputStyle styles text inputs and textareas with light tokens by default and dark tokens under body.dark.
func WizardInputStyle(hasError bool) styles.Style {
	border := "1px solid " + wizardLightInputLine
	hoverBorder := wizardLightInputHover
	focusBorder := "1px solid rgba(8, 145, 178, 0.70)"
	focusRing := "0 0 0 3px rgba(8, 145, 178, 0.16)"
	darkBorder := "1px solid " + wizardInputBorder
	darkHoverBorder := wizardInputHover
	darkFocusBorder := "1px solid rgba(0, 212, 255, 0.65)"
	darkFocusRing := "0 0 0 3px rgba(0, 212, 255, 0.16)"
	if hasError {
		border = "1px solid rgba(220, 38, 38, 0.60)"
		hoverBorder = "rgba(220, 38, 38, 0.85)"
		focusBorder = border
		focusRing = "0 0 0 3px rgba(220, 38, 38, 0.15)"
		darkBorder = "1px solid rgba(248, 113, 113, 0.65)"
		darkHoverBorder = "rgba(248, 113, 113, 0.85)"
		darkFocusBorder = darkBorder
		darkFocusRing = "0 0 0 3px rgba(248, 113, 113, 0.18)"
	}
	return styles.Style{
		Width:      "100%",
		Padding:    "11px 12px",
		Bg:         wizardLightInputBg,
		Color:      wizardLightText,
		Border:     border,
		Radius:     "10px",
		FontFamily: theme.Active.Typography.FontSans,
		FontSize:   "0.9rem",
		LineHeight: "1.45",
		BoxSizing:  "border-box",
		Outline:    "none",
		Appearance: "none",
		MotionSafe: &styles.Style{Transition: "border-color 0.16s ease, box-shadow 0.16s ease, background-color 0.16s ease"},
		Rules: map[string]*styles.Style{
			":hover":        {BorderColor: hoverBorder},
			"::placeholder": {Color: wizardLightPlaceholder},
		},
		Focus: &styles.Style{
			Border: focusBorder,
			Bg:     "#ffffff",
			Shadow: focusRing,
		},
		FocusVisible: &styles.Style{Outline: wizardLightFocus, OutlineOffset: wizardFocusOffset},
		ForcedColors: &styles.Style{FocusVisible: &styles.Style{Outline: "2px solid CanvasText", OutlineOffset: wizardFocusOffset}},
		Dark: &styles.Style{
			Bg:     wizardInputBg,
			Color:  wizardText,
			Border: darkBorder,
			Rules: map[string]*styles.Style{
				":hover":        {BorderColor: darkHoverBorder},
				"::placeholder": {Color: "#71717a"},
			},
			Focus: &styles.Style{
				Border: darkFocusBorder,
				Bg:     "rgba(255, 255, 255, 0.055)",
				Shadow: darkFocusRing,
			},
			FocusVisible: &styles.Style{Outline: wizardFocusOutline, OutlineOffset: wizardFocusOffset},
		},
	}
}

// WizardTextareaStyle styles the multiline description field.
func WizardTextareaStyle(hasError bool) styles.Style {
	st := WizardInputStyle(hasError)
	st.MinHeight = "96px"
	st.Resize = "vertical"
	st.LineHeight = "1.5"
	return st
}

// WizardErrorRegionStyle reserves space for polite live error text below a control.
func WizardErrorRegionStyle() styles.Style {
	return styles.Style{
		Margin:     "0",
		MinHeight:  "17px",
		FontSize:   "0.76rem",
		FontWeight: "500",
		Color:      wizardLightError,
		LineHeight: "1.35",
		Dark:       &styles.Style{Color: wizardError},
	}
}

// WizardGroupStyle stacks a radiogroup/checkbox group label, options, and error region.
func WizardGroupStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "10px",
		Width:         "100%",
		BoxSizing:     "border-box",
	}
}

// WizardTeamGridStyle lays out the four team cards in a single column on narrow screens and two columns from 640px.
func WizardTeamGridStyle() styles.Style {
	return styles.Style{
		Display:   "grid",
		GridCols:  "minmax(0, 1fr)",
		Gap:       "10px",
		Width:     "100%",
		BoxSizing: "border-box",
		Sm:        &styles.Style{GridCols: "repeat(2, minmax(0, 1fr))"},
	}
}

// WizardRadioCardStyle styles one team size radio card with a visible focus ring on its label.
func WizardRadioCardStyle(selected bool) styles.Style {
	bg := "rgba(15, 23, 42, 0.02)"
	border := "1px solid " + wizardLightInputLine
	shadow := "none"
	hoverBorder := "rgba(15, 23, 42, 0.28)"
	darkBg := "rgba(255, 255, 255, 0.03)"
	darkBorder := "1px solid " + wizardInputBorder
	darkShadow := "none"
	darkHoverBorder := "rgba(255, 255, 255, 0.24)"
	if selected {
		bg = "rgba(8, 145, 178, 0.07)"
		border = "1px solid rgba(8, 145, 178, 0.55)"
		shadow = "0 0 0 1px rgba(8, 145, 178, 0.18), 0 6px 18px rgba(8, 145, 178, 0.08)"
		hoverBorder = "rgba(8, 145, 178, 0.75)"
		darkBg = "rgba(0, 212, 255, 0.08)"
		darkBorder = "1px solid rgba(0, 212, 255, 0.65)"
		darkShadow = "0 0 0 1px rgba(0, 212, 255, 0.30), 0 0 22px rgba(0, 212, 255, 0.10)"
		darkHoverBorder = "rgba(0, 212, 255, 0.85)"
	}
	return styles.Style{
		Position:      "relative",
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "5px",
		Padding:       "12px",
		Bg:            bg,
		Border:        border,
		Radius:        "12px",
		Shadow:        shadow,
		Cursor:        "pointer",
		BoxSizing:     "border-box",
		UserSelect:    "none",
		Outline:       "none",
		MotionSafe:    &styles.Style{Transition: "border-color 0.16s ease, background-color 0.16s ease, box-shadow 0.16s ease"},
		Hover:         &styles.Style{BorderColor: hoverBorder},
		Rules: map[string]*styles.Style{
			":has(input:focus-visible)": {Outline: wizardLightFocus, OutlineOffset: wizardFocusOffset},
		},
		Dark: &styles.Style{
			Bg:     darkBg,
			Border: darkBorder,
			Shadow: darkShadow,
			Hover:  &styles.Style{BorderColor: darkHoverBorder},
			Rules: map[string]*styles.Style{
				":has(input:focus-visible)": {Outline: wizardFocusOutline, OutlineOffset: wizardFocusOffset},
			},
		},
	}
}

// WizardRadioTopStyle aligns a team card title with its radio indicator.
func WizardRadioTopStyle() styles.Style {
	return styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "8px",
	}
}

// WizardRadioTitleStyle styles the team card label.
func WizardRadioTitleStyle() styles.Style {
	return styles.Style{
		FontSize:   "0.88rem",
		FontWeight: "600",
		Color:      wizardLightText,
		LineHeight: "1.25",
		Dark:       &styles.Style{Color: wizardText},
	}
}

// WizardRadioDescStyle styles the team card description.
func WizardRadioDescStyle() styles.Style {
	return styles.Style{
		FontSize:   "0.75rem",
		Color:      wizardLightMuted,
		LineHeight: "1.35",
		Dark:       &styles.Style{Color: wizardMuted},
	}
}

// WizardRadioIndicatorStyle styles the outer radio ring on a team card.
func WizardRadioIndicatorStyle(selected bool) styles.Style {
	borderColor := "rgba(15, 23, 42, 0.30)"
	darkBorderColor := "rgba(255, 255, 255, 0.28)"
	if selected {
		borderColor = wizardLightCyan
		darkBorderColor = wizardCyan
	}
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "16px",
		Height:         "16px",
		FlexShrink:     "0",
		Radius:         "9999px",
		Border:         "1px solid " + borderColor,
		Bg:             "transparent",
		BoxSizing:      "border-box",
		MotionSafe:     &styles.Style{Transition: "border-color 0.16s ease"},
		Dark:           &styles.Style{Border: "1px solid " + darkBorderColor},
	}
}

// WizardRadioDotStyle styles the inner cyan dot of a selected team card radio.
func WizardRadioDotStyle(selected bool) styles.Style {
	scale := "scale(0)"
	opacity := "0"
	if selected {
		scale = "scale(1)"
		opacity = "1"
	}
	return styles.Style{
		Width:      "8px",
		Height:     "8px",
		Radius:     "9999px",
		Bg:         wizardLightCyan,
		Shadow:     "0 0 8px rgba(8, 145, 178, 0.35)",
		Transform:  scale,
		Opacity:    opacity,
		MotionSafe: &styles.Style{Transition: "transform 0.16s cubic-bezier(0.4, 0, 0.2, 1), opacity 0.16s ease"},
		Dark: &styles.Style{
			Bg:     wizardCyan,
			Shadow: "0 0 10px rgba(0, 212, 255, 0.6)",
		},
	}
}

// WizardSrOnlyStyle visually hides a real input while keeping it focusable and keyboard-navigable.
func WizardSrOnlyStyle() styles.Style {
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
		Opacity:    "0",
	}
}

// WizardChipGroupStyle wraps the technology chip labels.
func WizardChipGroupStyle() styles.Style {
	return styles.Style{
		Display:   "flex",
		FlexWrap:  "wrap",
		Gap:       "8px",
		Width:     "100%",
		BoxSizing: "border-box",
	}
}

// WizardChipStyle styles one technology checkbox chip label with a visible focus ring.
func WizardChipStyle(selected bool) styles.Style {
	bg := "rgba(15, 23, 42, 0.03)"
	border := "1px solid " + wizardLightInputLine
	color := wizardLightTextSoft
	shadow := "none"
	hoverBorder := "rgba(15, 23, 42, 0.28)"
	darkBg := "rgba(255, 255, 255, 0.04)"
	darkBorder := "1px solid " + wizardInputBorder
	darkColor := wizardTextSoft
	darkShadow := "none"
	darkHoverBorder := "rgba(255, 255, 255, 0.24)"
	if selected {
		bg = "rgba(8, 145, 178, 0.08)"
		border = "1px solid rgba(8, 145, 178, 0.55)"
		color = wizardLightCyanText
		shadow = "0 0 12px rgba(8, 145, 178, 0.08)"
		hoverBorder = "rgba(8, 145, 178, 0.75)"
		darkBg = "rgba(0, 212, 255, 0.10)"
		darkBorder = "1px solid rgba(0, 212, 255, 0.65)"
		darkColor = "#e6fbff"
		darkShadow = "0 0 14px rgba(0, 212, 255, 0.10)"
		darkHoverBorder = "rgba(0, 212, 255, 0.85)"
	}
	return styles.Style{
		Position:   "relative",
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "7px",
		Padding:    "8px 12px",
		Bg:         bg,
		Border:     border,
		Radius:     "9999px",
		Color:      color,
		FontSize:   "0.82rem",
		FontWeight: "500",
		LineHeight: "1.2",
		Cursor:     "pointer",
		UserSelect: "none",
		BoxSizing:  "border-box",
		Outline:    "none",
		Shadow:     shadow,
		MotionSafe: &styles.Style{Transition: "border-color 0.16s ease, background-color 0.16s ease, color 0.16s ease, box-shadow 0.16s ease"},
		Hover:      &styles.Style{BorderColor: hoverBorder},
		Rules: map[string]*styles.Style{
			":has(input:focus-visible)": {Outline: wizardLightFocus, OutlineOffset: wizardFocusOffset},
		},
		Dark: &styles.Style{
			Bg:     darkBg,
			Border: darkBorder,
			Color:  darkColor,
			Shadow: darkShadow,
			Hover:  &styles.Style{BorderColor: darkHoverBorder},
			Rules: map[string]*styles.Style{
				":has(input:focus-visible)": {Outline: wizardFocusOutline, OutlineOffset: wizardFocusOffset},
			},
		},
	}
}

// WizardChipBoxStyle styles the custom checkbox square inside a technology chip.
func WizardChipBoxStyle(selected bool) styles.Style {
	bg := "transparent"
	border := "1px solid rgba(15, 23, 42, 0.30)"
	darkBorder := "1px solid rgba(255, 255, 255, 0.28)"
	if selected {
		bg = wizardPrimaryBg
		border = "1px solid transparent"
		darkBorder = "1px solid transparent"
	}
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "16px",
		Height:         "16px",
		FlexShrink:     "0",
		Radius:         "5px",
		Bg:             bg,
		Border:         border,
		Color:          wizardCyanText,
		BoxSizing:      "border-box",
		MotionSafe:     &styles.Style{Transition: "background-color 0.14s ease, border-color 0.14s ease"},
		Dark:           &styles.Style{Border: darkBorder},
	}
}

// WizardReviewListStyle renders the read-only review summary container.
func WizardReviewListStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Border:        "1px solid " + wizardLightBorder,
		Radius:        "12px",
		Bg:            "rgba(15, 23, 42, 0.02)",
		Overflow:      "hidden",
		BoxSizing:     "border-box",
		Dark: &styles.Style{
			Border: "1px solid " + wizardBorder,
			Bg:     "rgba(255, 255, 255, 0.02)",
		},
	}
}

// WizardReviewRowStyle renders one review row; last removes the bottom divider.
func WizardReviewRowStyle(last bool) styles.Style {
	st := styles.Style{
		Display:        "flex",
		AlignItems:     "flex-start",
		JustifyContent: "space-between",
		Gap:            "12px",
		Padding:        "12px 14px",
		BorderBottom:   "1px solid " + wizardLightBorderSoft,
		BoxSizing:      "border-box",
		Dark: &styles.Style{
			BorderBottom: "1px solid " + wizardBorderSoft,
		},
	}
	if last {
		st.BorderBottom = "none"
		st.Dark.BorderBottom = "none"
	}
	return st
}

// WizardReviewMetaStyle stacks a review row label above its value.
func WizardReviewMetaStyle() styles.Style {
	return styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "3px",
		MinWidth:      "0",
		Flex:          "1 1 auto",
	}
}

// WizardReviewLabelStyle styles the uppercase row label in the review step.
func WizardReviewLabelStyle() styles.Style {
	return styles.Style{
		FontSize:      "0.68rem",
		FontWeight:    "650",
		LetterSpacing: "0.07em",
		TextTransform: "uppercase",
		Color:         wizardLightMutedSoft,
		LineHeight:    "1.3",
		Dark:          &styles.Style{Color: wizardMutedSoft},
	}
}

// WizardReviewValueStyle styles the read-only answer value in the review step.
func WizardReviewValueStyle() styles.Style {
	return styles.Style{
		FontSize:     "0.88rem",
		Color:        wizardLightText,
		LineHeight:   "1.45",
		OverflowWrap: "anywhere",
		WhiteSpace:   "pre-wrap",
		Dark:         &styles.Style{Color: wizardText},
	}
}

// WizardEditButtonStyle styles the per-row Edit link button in the review step.
func WizardEditButtonStyle() styles.Style {
	return styles.Style{
		Display:      "inline-flex",
		AlignItems:   "center",
		Gap:          "4px",
		Padding:      "4px 7px",
		Border:       "none",
		Bg:           "transparent",
		Color:        wizardLightCyan,
		FontFamily:   theme.Active.Typography.FontSans,
		FontSize:     "0.76rem",
		FontWeight:   "600",
		LineHeight:   "1.2",
		Cursor:       "pointer",
		Radius:       "7px",
		Outline:      "none",
		FlexShrink:   "0",
		MotionSafe:   &styles.Style{Transition: "background-color 0.14s ease, color 0.14s ease"},
		Hover:        &styles.Style{Bg: "rgba(8, 145, 178, 0.08)", Color: wizardLightCyanText},
		FocusVisible: &styles.Style{Outline: wizardLightFocus, OutlineOffset: wizardFocusOffset},
		ForcedColors: &styles.Style{FocusVisible: &styles.Style{Outline: "2px solid CanvasText", OutlineOffset: wizardFocusOffset}},
		Dark: &styles.Style{
			Color:        wizardCyan,
			Hover:        &styles.Style{Bg: "rgba(0, 212, 255, 0.10)", Color: "#7fe9ff"},
			FocusVisible: &styles.Style{Outline: wizardFocusOutline, OutlineOffset: wizardFocusOffset},
		},
	}
}

// WizardPrimaryButtonStyle styles the cyan gradient Next/Submit/Restart buttons.
func WizardPrimaryButtonStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "8px",
		Padding:        "10px 18px",
		Border:         "none",
		Radius:         "10px",
		Bg:             wizardPrimaryBg,
		Color:          wizardCyanText,
		FontFamily:     t.Typography.FontSans,
		FontSize:       "0.86rem",
		FontWeight:     "700",
		LineHeight:     "1.2",
		Cursor:         "pointer",
		Outline:        "none",
		Shadow:         "0 6px 20px rgba(0, 164, 216, 0.28)",
		BoxSizing:      "border-box",
		WhiteSpace:     "nowrap",
		MotionSafe:     &styles.Style{Transition: "transform 0.12s ease, box-shadow 0.16s ease, filter 0.16s ease"},
		Rules: map[string]*styles.Style{
			":hover:not(:disabled)":  {Filter: "brightness(1.08)", Shadow: "0 8px 26px rgba(0, 164, 216, 0.36)", Transform: "translateY(-1px)"},
			":active:not(:disabled)": {Transform: "translateY(0)", Filter: "brightness(0.96)"},
		},
		FocusVisible: &styles.Style{Outline: wizardLightFocus, OutlineOffset: wizardFocusOffset},
		Disabled: &styles.Style{
			Opacity:   "0.42",
			Cursor:    "not-allowed",
			Shadow:    "none",
			Filter:    "saturate(0.55)",
			Transform: "none",
		},
		ForcedColors: &styles.Style{FocusVisible: &styles.Style{Outline: "2px solid CanvasText", OutlineOffset: wizardFocusOffset}},
		Dark: &styles.Style{
			Shadow:       "0 6px 20px rgba(0, 212, 255, 0.26)",
			FocusVisible: &styles.Style{Outline: wizardFocusOutline, OutlineOffset: wizardFocusOffset},
			Rules: map[string]*styles.Style{
				":hover:not(:disabled)": {Shadow: "0 8px 26px rgba(0, 212, 255, 0.34)"},
			},
		},
	}
}

// WizardSecondaryButtonStyle styles the transparent outlined Back button.
func WizardSecondaryButtonStyle() styles.Style {
	t := theme.Active
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "7px",
		Padding:        "10px 16px",
		Border:         "1px solid " + wizardLightBorderHard,
		Radius:         "10px",
		Bg:             "transparent",
		Color:          wizardLightTextSoft,
		FontFamily:     t.Typography.FontSans,
		FontSize:       "0.86rem",
		FontWeight:     "600",
		LineHeight:     "1.2",
		Cursor:         "pointer",
		Outline:        "none",
		BoxSizing:      "border-box",
		WhiteSpace:     "nowrap",
		MotionSafe:     &styles.Style{Transition: "background-color 0.16s ease, border-color 0.16s ease, color 0.16s ease"},
		Rules: map[string]*styles.Style{
			":hover:not(:disabled)": {Bg: "rgba(15, 23, 42, 0.04)", BorderColor: "rgba(15, 23, 42, 0.30)", Color: wizardLightText},
		},
		FocusVisible: &styles.Style{Outline: wizardLightFocus, OutlineOffset: wizardFocusOffset},
		Disabled:     &styles.Style{Opacity: "0.32", Cursor: "not-allowed"},
		ForcedColors: &styles.Style{FocusVisible: &styles.Style{Outline: "2px solid CanvasText", OutlineOffset: wizardFocusOffset}},
		Dark: &styles.Style{
			Border: "1px solid " + wizardBorderStrong,
			Color:  wizardTextSoft,
			Rules: map[string]*styles.Style{
				":hover:not(:disabled)": {Bg: "rgba(255, 255, 255, 0.05)", BorderColor: "rgba(255, 255, 255, 0.22)", Color: wizardText},
			},
			FocusVisible: &styles.Style{Outline: wizardFocusOutline, OutlineOffset: wizardFocusOffset},
		},
	}
}

// WizardSuccessPanelStyle lays out the post-submit success panel.
func WizardSuccessPanelStyle() styles.Style {
	fade := wizardFadeKeyframes[0]
	return styles.Style{
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		JustifyContent: "center",
		TextAlign:      "center",
		Flex:           "1 1 auto",
		Gap:            "10px",
		Padding:        "36px 20px 44px",
		BoxSizing:      "border-box",
		Animation:      fade.Name + " 0.3s cubic-bezier(0.4, 0, 0.2, 1) both",
		Keyframes:      []styles.Keyframes{fade},
		ReducedMotion:  &styles.Style{Animation: fade.Name + " 0.24s ease both"},
		Sm:             &styles.Style{Padding: "44px 32px 52px"},
	}
}

// WizardSuccessBadgeStyle styles the emerald success icon badge.
func WizardSuccessBadgeStyle() styles.Style {
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "56px",
		Height:         "56px",
		Radius:         "9999px",
		Bg:             "rgba(16, 185, 129, 0.12)",
		Border:         "1px solid rgba(16, 185, 129, 0.35)",
		Color:          wizardLightSuccess,
		Shadow:         "0 0 28px rgba(16, 185, 129, 0.16)",
		MarginBottom:   "4px",
		Dark: &styles.Style{
			Bg:     "rgba(16, 185, 129, 0.14)",
			Color:  wizardEmeraldLight,
			Shadow: "0 0 32px rgba(16, 185, 129, 0.20)",
		},
	}
}

// WizardSuccessTitleStyle styles the "Project created" heading.
func WizardSuccessTitleStyle() styles.Style {
	return styles.Style{
		Margin:        "0",
		FontSize:      "1.45rem",
		FontWeight:    "650",
		LetterSpacing: "-0.015em",
		Color:         wizardLightTextStrong,
		LineHeight:    "1.25",
		Dark:          &styles.Style{Color: wizardTextStrong},
	}
}

// WizardSuccessTextStyle styles the supporting copy inside the success panel.
func WizardSuccessTextStyle() styles.Style {
	return styles.Style{
		Margin:     "0",
		FontSize:   "0.88rem",
		Color:      wizardLightMuted,
		LineHeight: "1.55",
		MaxWidth:   "380px",
		Dark:       &styles.Style{Color: wizardMuted},
	}
}

// WizardSuccessNameStyle emphasizes the created project name in the success copy.
func WizardSuccessNameStyle() styles.Style {
	return styles.Style{
		Color:      wizardLightText,
		FontWeight: "600",
		Dark:       &styles.Style{Color: wizardText},
	}
}

// WizardHiddenControlStyle visually hides the hydration trigger button while keeping it clickable from JS.
func WizardHiddenControlStyle() styles.Style {
	return styles.Style{
		Position:      "absolute",
		Width:         "1px",
		Height:        "1px",
		Padding:       "0",
		Margin:        "-1px",
		Overflow:      "hidden",
		ClipPath:      "inset(50%)",
		WhiteSpace:    "nowrap",
		Border:        "0",
		Opacity:       "0",
		PointerEvents: "none",
	}
}

// WizardIndexLabel returns a step number as a string for display inside its dot.
func WizardIndexLabel(index int) string {
	return strconv.Itoa(index + 1)
}
