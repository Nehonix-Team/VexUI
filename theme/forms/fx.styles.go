package forms

import (
	"fmt"

	"github.com/Nehonix-Team/VexUI/theme"
	"github.com/govex-go/govex/pkg/styles"
)

const fxGrad = "linear-gradient(110deg, #2563eb, #0284c7, #0d9488, #0ea5e9, #2563eb)"

// FxFlowKeyframes animates the horizontal gradient flow on aurora borders and chips.
var FxFlowKeyframes = styles.DefineKeyframes("vexui-flow", map[string]styles.Style{
	"0%":   {BackgroundPosition: "0% 50%"},
	"100%": {BackgroundPosition: "300% 50%"},
})

// FxPopKeyframes pops in OTP digits and tag chips with a spring scale.
var FxPopKeyframes = styles.DefineKeyframes("vexui-fx-pop", map[string]styles.Style{
	"0%":   {Transform: "scale(0.6)", Opacity: "0"},
	"70%":  {Transform: "scale(1.1)", Opacity: "1"},
	"100%": {Transform: "scale(1)"},
})

// FxCol is the shared vertical flex stack for compound Fx inputs.
var FxCol = styles.Style{
	Display:       "flex",
	FlexDirection: "column",
	Gap:           "8px",
	Width:         "100%",
	FontFamily:    theme.Active.Typography.FontSans,
	BoxSizing:     "border-box",
}

// FxRow is the shared horizontal wrapping flex row for Fx controls.
var FxRow = styles.Style{
	Display:    "flex",
	Gap:        "8px",
	FlexWrap:   "wrap",
	AlignItems: "center",
}

// FxBare is the unstyled inner input/textarea inside an FxShell.
var FxBare = styles.Style{
	Flex:       "1",
	MinWidth:   "80px",
	Width:      "100%",
	Bg:         "transparent",
	Border:     "none",
	Outline:    "none",
	Color:      "inherit",
	FontFamily: theme.Active.Typography.FontSans,
	FontSize:   "0.95rem",
	Padding:    "8px 0",
}

// FxShell is the shared elevated field surface that lifts and glows on focus.
func FxShell(radius string) styles.Style {
	t := theme.Active
	return styles.Style{
		Position:   "relative",
		Display:    "flex",
		AlignItems: "center",
		Gap:        "10px",
		Width:      "100%",
		Padding:    "4px 14px",
		MinHeight:  "46px",
		BoxSizing:  "border-box",
		Radius:     radius,
		Bg:         t.Light.Base100,
		Color:      t.Light.BaseContent,
		Border:     "1px solid " + t.Light.Border,
		Transition: "box-shadow .25s ease, transform .25s ease, border-color .2s ease",
		ThemeDefs:  theme.AllThemeDefs,
		Rules: map[string]*styles.Style{
			":focus-within": {
				BorderColor: styles.Var("vx-primary", t.Light.Primary),
				Shadow:      "0 0 0 3px rgba(37, 99, 235, 0.22), 0 10px 26px -12px rgba(2, 132, 199, 0.40)",
				Transform:   "translateY(-1px)",
			},
		},
		Dark: &styles.Style{
			Bg:     t.Dark.Base100,
			Color:  t.Dark.BaseContent,
			Border: "1px solid " + t.Dark.Border,
		},
	}
}

// FxAurora wraps a field in a 2px animated rainbow gradient border.
func FxAurora() styles.Style {
	return styles.Style{
		Width:          "100%",
		Padding:        "2px",
		Radius:         "14px",
		Bg:             fxGrad,
		BackgroundSize: "300% 100%",
		BoxSizing:      "border-box",
		Animation:      "vexui-flow 5s linear infinite",
		Keyframe:       &FxFlowKeyframes,
		ReducedMotion:  styles.ReducedMotionNone(),
	}
}

// FxIcon styles leading decorative SVG icons inside Fx fields.
func FxIcon() styles.Style {
	t := theme.Active
	return styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Color:      t.Light.BaseMuted,
		FlexShrink: "0",
		Dark: &styles.Style{
			Color: t.Dark.BaseMuted,
		},
	}
}

// FxButton styles compact action buttons inside Fx fields (show/hide, clear, +/-).
func FxButton() styles.Style {
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "5px",
		Border:         "none",
		Bg:             "transparent",
		Color:          styles.Var("vx-primary", "#2563eb"),
		Cursor:         "pointer",
		FontWeight:     "700",
		FontSize:       "0.85rem",
		Padding:        "6px 8px",
		Radius:         "8px",
		Transition:     "transform .12s ease, background .2s ease",
		Hover:          &styles.Style{Bg: "rgba(37, 99, 235, 0.12)"},
		Active:         &styles.Style{Transform: "scale(0.88)"},
		Dark: &styles.Style{
			Color: "#60a5fa",
			Hover: &styles.Style{Bg: "rgba(56, 189, 248, 0.16)"},
		},
	}
}

// FxMeter styles one segment of the password strength bar (bounds-safe).
func FxMeter(on bool, score int) styles.Style {
	colors := []string{"#ef4444", "#ef4444", "#f59e0b", "#84cc16", "#22c55e"}
	if score < 0 {
		score = 0
	}
	if score >= len(colors) {
		score = len(colors) - 1
	}
	bg := "rgba(148,163,184,.25)"
	if on {
		bg = colors[score]
	}
	return styles.Style{
		Flex:       "1",
		Height:     "5px",
		Radius:     "9px",
		Bg:         bg,
		Transition: "background .35s ease",
	}
}

// FxOTPWrap wraps the OTP digit boxes and hidden interactive input overlay.
func FxOTPWrap() styles.Style {
	return styles.Style{
		Position: "relative",
		Display:  "flex",
		Gap:      "8px",
		Width:    "fit-content",
		Cursor:   "text",
	}
}

// FxOTPHiddenInput covers the OTP digit cells transparently for native keyboard & paste input.
func FxOTPHiddenInput() styles.Style {
	return styles.Style{
		Position: "absolute",
		Inset:    "0",
		Width:    "100%",
		Height:   "100%",
		Opacity:  "0",
		Cursor:   "text",
	}
}

// FxCell styles one OTP digit box.
func FxCell(filled, next bool) styles.Style {
	t := theme.Active
	s := styles.Style{
		Width:          "44px",
		Height:         "54px",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Radius:         "12px",
		Bg:             t.Light.Base100,
		Color:          t.Light.BaseContent,
		Border:         "2px solid rgba(148,163,184,.35)",
		FontSize:       "1.35rem",
		FontWeight:     "700",
		Transition:     "border-color .2s ease, box-shadow .2s ease",
		Dark: &styles.Style{
			Bg:    t.Dark.Base100,
			Color: t.Dark.BaseContent,
		},
	}
	if filled {
		s.Border = "2px solid " + styles.Var("vx-primary", "#2563eb")
		s.Animation = "vexui-fx-pop .25s ease"
		s.Keyframe = &FxPopKeyframes
		s.ReducedMotion = styles.ReducedMotionNone()
	}
	if next {
		s.Shadow = "0 0 0 4px rgba(37, 99, 235, 0.22)"
	}
	return s
}

// FxChip styles an animated tag chip inside TagInput (Light/Dark reactive, zero purple gradient).
func FxChip() styles.Style {
	t := theme.Active
	primaryL := styles.Var("vx-primary", t.Light.Primary)
	primaryD := styles.Var("vx-primary", t.Dark.Primary)
	return styles.Style{
		Display:       "inline-flex",
		AlignItems:    "center",
		Gap:           "5px",
		Padding:       "3px 7px 3px 11px",
		Radius:        "9999px",
		Bg:            "color-mix(in srgb, " + primaryL + " 12%, #eff6ff)",
		Border:        "1px solid color-mix(in srgb, " + primaryL + " 28%, #bfdbfe)",
		Color:         primaryL,
		FontSize:      "0.8rem",
		FontWeight:    "600",
		LineHeight:    "1.35",
		Animation:     "vexui-fx-pop .22s ease",
		Keyframe:      &FxPopKeyframes,
		ReducedMotion: styles.ReducedMotionNone(),
		Dark: &styles.Style{
			Bg:     "color-mix(in srgb, " + primaryD + " 20%, rgba(14, 165, 233, 0.12))",
			Border: "1px solid color-mix(in srgb, " + primaryD + " 38%, rgba(56, 189, 248, 0.32))",
			Color:  "#bae6fd",
		},
	}
}

// FxChipClose styles the remove button inside a tag chip.
func FxChipClose() styles.Style {
	return styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Bg:             "transparent",
		Border:         "none",
		Color:          "inherit",
		Opacity:        "0.75",
		Cursor:         "pointer",
		Padding:        "2px",
		Radius:         "9999px",
		Hover: &styles.Style{
			Opacity: "1",
			Bg:      "rgba(37, 99, 235, 0.15)",
		},
		Dark: &styles.Style{
			Hover: &styles.Style{
				Opacity: "1",
				Bg:      "rgba(56, 189, 248, 0.22)",
			},
		},
	}
}

// FxStepperValue styles the centered numeric output in StepperInput.
func FxStepperValue() styles.Style {
	return styles.Style{
		Flex:       "1",
		TextAlign:  "center",
		FontSize:   "1.25rem",
		FontWeight: "700",
	}
}

// FxCounterTrack styles the background track of CounterTextarea's progress bar.
func FxCounterTrack() styles.Style {
	return styles.Style{
		Width:    "100%",
		Height:   "4px",
		Radius:   "9px",
		Bg:       "rgba(148,163,184,.22)",
		Overflow: "hidden",
	}
}

// FxCounterBar styles the live fill bar of CounterTextarea.
func FxCounterBar(count, maxLen int) styles.Style {
	if maxLen <= 0 {
		maxLen = 160
	}
	pct := count * 100 / maxLen
	if pct > 100 {
		pct = 100
	}
	if pct < 0 {
		pct = 0
	}
	color := styles.Var("vx-primary", "#2563eb")
	if pct >= 100 {
		color = theme.Active.Light.Error
	} else if pct >= 85 {
		color = theme.Active.Light.Warning
	}
	return styles.Style{
		Height:     "100%",
		Radius:     "9px",
		Bg:         color,
		Width:      fmt.Sprintf("%d%%", pct),
		Transition: "width .25s ease, background .25s ease",
	}
}

// FxSliderValue styles the numeric readout above GlowSlider.
func FxSliderValue() styles.Style {
	return styles.Style{
		FontSize:   "1.75rem",
		FontWeight: "700",
		Color:      styles.Var("vx-accent", "#0d9488"),
		Dark: &styles.Style{
			Color: "#2dd4bf",
		},
	}
}

// FxSliderInput styles the range input with a dynamic glow filter proportional to level.
func FxSliderInput(level int) styles.Style {
	glow := level / 10
	if glow < 0 {
		glow = 0
	}
	if glow > 16 {
		glow = 16
	}
	return styles.Style{
		Width:       "100%",
		AccentColor: styles.Var("vx-accent", "#0d9488"),
		Cursor:      "pointer",
		Filter:      fmt.Sprintf("drop-shadow(0 0 %dpx rgba(13, 148, 136, 0.65))", glow),
	}
}
