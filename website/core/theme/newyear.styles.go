package theme

import "govex/styles"

// BeyondMidnight defines typed styles for the Beyond Midnight 2027 New Year showcase.
type BeyondMidnightStyles struct {
	Root         styles.Style
	CanvasLayer  styles.Style
	ConfettiHint styles.Style

	// Navigation
	Nav        styles.Style
	NavInner   styles.Style
	NavBrand   styles.Style
	NavDot     styles.Style
	NavActions styles.Style
	NavBtn     styles.Style
	NavBtnGold styles.Style

	// Hero
	Hero          styles.Style
	HeroBackdrop  styles.Style
	HeroGlow      styles.Style
	HeroSkyline   styles.Style
	HeroInner     styles.Style
	HeroEyebrow   styles.Style
	HeroTitleTop  styles.Style
	HeroTitleMain styles.Style
	HeroTagline   styles.Style
	HeroActions   styles.Style
	CTAPrimary    styles.Style
	CTASecondary  styles.Style
	ScrollHint    styles.Style

	// Sections
	Section        styles.Style
	SectionInner   styles.Style
	SectionEyebrow styles.Style
	SectionTitle   styles.Style
	SectionLead    styles.Style

	// Countdown 3D
	CountdownGrid   styles.Style
	CountdownStage  styles.Style
	CountdownCard   styles.Style
	CountdownDigit  styles.Style
	CountdownLabel  styles.Style
	CountdownSweep  styles.Style
	CountdownBanner styles.Style

	// Fireworks controls
	FwDeck      styles.Style
	FwBtn       styles.Style
	FwBtnGold   styles.Style
	FwBtnActive styles.Style
	FwHint      styles.Style

	// Explore 3D section
	ExploreGrid  styles.Style
	ExploreCard  styles.Style
	ExploreTitle styles.Style
	ExploreDesc  styles.Style

	// 3D Orb
	OrbStage styles.Style
	OrbRing1 styles.Style
	OrbRing2 styles.Style
	OrbCore  styles.Style
	OrbAura  styles.Style

	// 3D Gift Box
	GiftStage      styles.Style
	GiftBox        styles.Style
	GiftLid        styles.Style
	GiftLidOpen    styles.Style
	GiftBody       styles.Style
	GiftRibbonV    styles.Style
	GiftRibbonH    styles.Style
	GiftBow        styles.Style
	GiftGlow       styles.Style
	GiftGlowOpen   styles.Style
	GiftRevealText styles.Style

	// Floating 2027
	Num3DStage styles.Style
	Num3DGlyph styles.Style

	// Midnight Sequence overlay
	SeqOverlay  styles.Style
	SeqFlash    styles.Style
	SeqEyebrow  styles.Style
	SeqCountNum styles.Style
	SeqTitle    styles.Style
	SeqSubtitle styles.Style
	SeqMessage  styles.Style

	// Floating scene controls dock
	Dock         styles.Style
	DockBtn      styles.Style
	DockBtnOn    styles.Style
	DockDivider  styles.Style
	DockSegGroup styles.Style
	DockSegBtn   styles.Style
	DockSegOn    styles.Style

	// Footer
	Footer      styles.Style
	FooterInner styles.Style
	FooterTitle styles.Style
	FooterSub   styles.Style
}

var bmKeyframes = []styles.Keyframes{
	styles.DefineKeyframes("bmFadeUp", map[string]styles.Style{
		"0%":   {Opacity: "0", Transform: "translateY(24px)"},
		"100%": {Opacity: "1", Transform: "translateY(0)"},
	}),
	styles.DefineKeyframes("bmBreathingGlow", map[string]styles.Style{
		"0%, 100%": {Opacity: "0.72", Transform: "scale(1)"},
		"50%":      {Opacity: "1", Transform: "scale(1.06)"},
	}),
	styles.DefineKeyframes("bmFloat", map[string]styles.Style{
		"0%, 100%": {Transform: "translateY(0px) rotate(0deg)"},
		"50%":      {Transform: "translateY(-12px) rotate(1.5deg)"},
	}),
	styles.DefineKeyframes("bmOrbit", map[string]styles.Style{
		"0%":   {Transform: "rotateZ(0deg) rotateX(68deg)"},
		"100%": {Transform: "rotateZ(360deg) rotateX(68deg)"},
	}),
	styles.DefineKeyframes("bmOrbitRev", map[string]styles.Style{
		"0%":   {Transform: "rotateZ(360deg) rotateY(58deg)"},
		"100%": {Transform: "rotateZ(0deg) rotateY(58deg)"},
	}),
	styles.DefineKeyframes("bmShimmer", map[string]styles.Style{
		"0%":   {Extra: map[string]string{"background-position": "-200% center"}},
		"100%": {Extra: map[string]string{"background-position": "200% center"}},
	}),
	styles.DefineKeyframes("bmScrollBounce", map[string]styles.Style{
		"0%, 100%": {Transform: "translateY(0)"},
		"50%":      {Transform: "translateY(7px)"},
	}),
	styles.DefineKeyframes("bmSeqPop", map[string]styles.Style{
		"0%":   {Opacity: "0", Transform: "scale(0.6) perspective(800px) rotateX(24deg)"},
		"35%":  {Opacity: "1", Transform: "scale(1.06) perspective(800px) rotateX(0deg)"},
		"100%": {Opacity: "1", Transform: "scale(1) perspective(800px) rotateX(0deg)"},
	}),
	styles.DefineKeyframes("bmFlash", map[string]styles.Style{
		"0%":   {Opacity: "0"},
		"25%":  {Opacity: "0.95"},
		"100%": {Opacity: "0"},
	}),
	styles.DefineKeyframes("bmSweep", map[string]styles.Style{
		"0%":   {Transform: "translateX(-120%) skewX(-18deg)", Opacity: "0"},
		"45%":  {Opacity: "0.75"},
		"100%": {Transform: "translateX(220%) skewX(-18deg)", Opacity: "0"},
	}),
	styles.DefineKeyframes("bmDigitFlip", map[string]styles.Style{
		"0%":   {Transform: "perspective(600px) rotateX(-68deg) translateZ(-24px)", Opacity: "0.2"},
		"100%": {Transform: "perspective(600px) rotateX(0deg) translateZ(0px)", Opacity: "1"},
	}),
}

// BeyondMidnight holds all typed styles for the New Year 2027 experience.
var BeyondMidnight = BeyondMidnightStyles{
	Root: styles.Style{
		Position:  "relative",
		MinHeight: "100vh",
		Width:     "100%",
		Bg:        "linear-gradient(180deg, #070912 0%, #0D1230 38%, #090C1C 72%, #070912 100%)",
		Color:     "#F8FAFF",
		OverflowX: "hidden",
		FontFamily: "system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif",
		Keyframes: bmKeyframes,
		Dark: &styles.Style{
			Bg:    "linear-gradient(180deg, #070912 0%, #0D1230 38%, #090C1C 72%, #070912 100%)",
			Color: "#F8FAFF",
		},
	},

	CanvasLayer: styles.Style{
		Position:      "fixed",
		Top:           "0",
		Left:          "0",
		Width:         "100vw",
		Height:        "100vh",
		ZIndex:        "82",
		PointerEvents: "none",
	},

	// Navigation
	Nav: styles.Style{
		Position: "sticky",
		Top:      "0",
		ZIndex:   "40",
		Width:    "100%",
		Bg:       "rgba(7, 9, 18, 0.72)",
		BorderBottom: "1px solid rgba(245, 202, 121, 0.16)",
		Extra: map[string]string{
			"backdrop-filter": "blur(14px)",
		},
	},
	NavInner: styles.Style{
		MaxWidth:       "1240px",
		Margin:         "0 auto",
		Padding:        "12px 20px",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		FlexWrap:       "wrap",
	},
	NavBrand: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "10px",
		Color:          "#F8FAFF",
		TextDecoration: "none",
		FontWeight:     "700",
		FontSize:       "0.95rem",
		LetterSpacing:  "0.08em",
		TextTransform:  "uppercase",
	},
	NavDot: styles.Style{
		Width:  "9px",
		Height: "9px",
		Radius: "999px",
		Bg:     "#F5CA79",
		Shadow: "0 0 12px rgba(245, 202, 121, 0.85)",
	},
	NavActions: styles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "8px",
		FlexWrap:   "wrap",
	},
	NavBtn: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "6px",
		Padding:        "7px 12px",
		Radius:         "999px",
		Border:         "1px solid rgba(168, 85, 247, 0.35)",
		Bg:             "rgba(13, 18, 48, 0.65)",
		Color:          "#F8FAFF",
		FontSize:       "0.8rem",
		FontWeight:     "600",
		Cursor:         "pointer",
		TextDecoration: "none",
		Transition:     "all 180ms ease",
		Hover: &styles.Style{
			Border:    "1px solid rgba(245, 202, 121, 0.7)",
			Bg:        "rgba(66, 99, 255, 0.25)",
			Transform: "translateY(-1px)",
		},
	},
	NavBtnGold: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "6px",
		Padding:        "7px 14px",
		Radius:         "999px",
		Border:         "1px solid rgba(245, 202, 121, 0.75)",
		Bg:             "linear-gradient(135deg, #F5CA79 0%, #DDAA45 100%)",
		Color:          "#070912",
		FontSize:       "0.8rem",
		FontWeight:     "700",
		Cursor:         "pointer",
		TextDecoration: "none",
		Shadow:         "0 0 18px rgba(245, 202, 121, 0.3)",
		Transition:     "all 180ms ease",
		Hover: &styles.Style{
			Transform: "translateY(-1px)",
			Shadow:    "0 0 26px rgba(245, 202, 121, 0.55)",
		},
	},

	// Hero
	Hero: styles.Style{
		Position:       "relative",
		ZIndex:         "2",
		MinHeight:      "calc(100vh - 60px)",
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		JustifyContent: "center",
		Padding:        "72px 20px 56px",
		Overflow:       "hidden",
		TextAlign:      "center",
	},
	HeroBackdrop: styles.Style{
		Position:      "absolute",
		Inset:         "0",
		PointerEvents: "none",
		Overflow:      "hidden",
	},
	HeroGlow: styles.Style{
		Position:  "absolute",
		Top:       "42%",
		Left:      "50%",
		Width:     "720px",
		Height:    "720px",
		MarginTop: "-360px",
		MarginLeft: "-360px",
		Radius:    "999px",
		Bg:        "radial-gradient(circle, rgba(117, 72, 255, 0.34) 0%, rgba(66, 99, 255, 0.16) 38%, rgba(245, 202, 121, 0.08) 58%, transparent 72%)",
		Animation: "bmBreathingGlow 6s ease-in-out infinite",
	},
	HeroSkyline: styles.Style{
		Position:      "absolute",
		Bottom:        "0",
		Left:          "0",
		Width:         "100%",
		Opacity:       "0.52",
		PointerEvents: "none",
	},
	HeroInner: styles.Style{
		Position: "relative",
		ZIndex:   "3",
		MaxWidth: "980px",
		Margin:   "0 auto",
		Animation: "bmFadeUp 800ms ease-out both",
	},
	HeroEyebrow: styles.Style{
		Display:       "inline-flex",
		AlignItems:    "center",
		Gap:           "8px",
		Padding:       "6px 14px",
		Radius:        "999px",
		Border:        "1px solid rgba(245, 202, 121, 0.35)",
		Bg:            "rgba(13, 18, 48, 0.55)",
		Color:         "#F5CA79",
		FontSize:      "0.72rem",
		FontWeight:    "700",
		LetterSpacing: "0.2em",
		TextTransform: "uppercase",
		MarginBottom:  "22px",
	},
	HeroTitleTop: styles.Style{
		FontSize:      "clamp(1.6rem, 4vw, 3rem)",
		FontWeight:    "700",
		LetterSpacing: "0.14em",
		Color:         "rgba(248, 250, 255, 0.72)",
		Margin:        "0 0 6px",
		TextTransform: "uppercase",
	},
	HeroTitleMain: styles.Style{
		FontSize:      "clamp(3.2rem, 11vw, 8.2rem)",
		FontWeight:    "900",
		LineHeight:    "0.95",
		LetterSpacing: "-0.02em",
		Margin:        "0 0 20px",
		Color:         "#F5CA79",
		Animation:     "bmShimmer 6s linear infinite",
		Extra: map[string]string{
			"background":              "linear-gradient(110deg, #DDAA45 0%, #F5CA79 25%, #F8FAFF 48%, #F5CA79 70%, #A855F7 100%)",
			"background-size":         "220% auto",
			"-webkit-background-clip": "text",
			"background-clip":         "text",
			"-webkit-text-fill-color": "transparent",
			"filter":                  "drop-shadow(0 12px 34px rgba(117, 72, 255, 0.45))",
		},
	},
	HeroTagline: styles.Style{
		FontSize:     "clamp(1rem, 2.2vw, 1.32rem)",
		Color:        "rgba(248, 250, 255, 0.8)",
		FontStyle:    "italic",
		MaxWidth:     "560px",
		Margin:       "0 auto 32px",
		LineHeight:   "1.6",
	},
	HeroActions: styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "14px",
		FlexWrap:       "wrap",
	},
	CTAPrimary: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "9px",
		Padding:        "13px 26px",
		Radius:         "999px",
		Border:         "1px solid rgba(245, 202, 121, 0.9)",
		Bg:             "linear-gradient(135deg, #F5CA79 0%, #DDAA45 100%)",
		Color:          "#070912",
		FontSize:       "0.95rem",
		FontWeight:     "700",
		Cursor:         "pointer",
		TextDecoration: "none",
		Shadow:         "0 8px 32px rgba(245, 202, 121, 0.35)",
		Transition:     "all 200ms ease",
		Hover: &styles.Style{
			Transform: "translateY(-2px) scale(1.02)",
			Shadow:    "0 12px 40px rgba(245, 202, 121, 0.55)",
		},
	},
	CTASecondary: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "9px",
		Padding:        "13px 26px",
		Radius:         "999px",
		Border:         "1px solid rgba(168, 85, 247, 0.55)",
		Bg:             "rgba(13, 18, 48, 0.68)",
		Color:          "#F8FAFF",
		FontSize:       "0.95rem",
		FontWeight:     "600",
		Cursor:         "pointer",
		TextDecoration: "none",
		Shadow:         "0 8px 28px rgba(66, 99, 255, 0.25)",
		Transition:     "all 200ms ease",
		Hover: &styles.Style{
			Border:    "1px solid #F5CA79",
			Bg:        "rgba(117, 72, 255, 0.28)",
			Transform: "translateY(-2px)",
		},
	},
	ScrollHint: styles.Style{
		MarginTop:      "54px",
		Display:        "inline-flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		Gap:            "6px",
		Color:          "rgba(248, 250, 255, 0.58)",
		FontSize:       "0.72rem",
		LetterSpacing:  "0.16em",
		TextTransform:  "uppercase",
		TextDecoration: "none",
		Animation:      "bmScrollBounce 2.2s ease-in-out infinite",
	},

	// Sections
	Section: styles.Style{
		Position: "relative",
		ZIndex:   "2",
		Padding:  "88px 20px",
	},
	SectionInner: styles.Style{
		MaxWidth: "1160px",
		Margin:   "0 auto",
		TextAlign: "center",
	},
	SectionEyebrow: styles.Style{
		Display:       "inline-flex",
		AlignItems:    "center",
		Gap:           "7px",
		Color:         "#F5CA79",
		FontSize:      "0.74rem",
		FontWeight:    "700",
		LetterSpacing: "0.2em",
		TextTransform: "uppercase",
		MarginBottom:  "12px",
	},
	SectionTitle: styles.Style{
		FontSize:      "clamp(2rem, 5vw, 3.3rem)",
		FontWeight:    "800",
		LetterSpacing: "-0.02em",
		Margin:        "0 0 12px",
		Color:         "#F8FAFF",
	},
	SectionLead: styles.Style{
		FontSize:   "1.02rem",
		Color:      "rgba(248, 250, 255, 0.72)",
		MaxWidth:   "620px",
		Margin:     "0 auto 44px",
		LineHeight: "1.65",
	},

	// Countdown 3D
	CountdownStage: styles.Style{
		Extra: map[string]string{
			"perspective": "1200px",
		},
	},
	CountdownGrid: styles.Style{
		Display:             "grid",
		GridTemplateColumns: "repeat(2, minmax(0, 1fr))",
		Gap:                 "16px",
		MaxWidth:            "860px",
		Margin:              "0 auto",
		Md: &styles.Style{
			GridTemplateColumns: "repeat(4, minmax(0, 1fr))",
			Gap:                 "22px",
		},
	},
	CountdownCard: styles.Style{
		Position:      "relative",
		Overflow:      "hidden",
		Padding:       "28px 14px 22px",
		Radius:        "20px",
		Bg:            "linear-gradient(160deg, rgba(22, 29, 70, 0.92) 0%, rgba(10, 13, 30, 0.96) 100%)",
		Border:        "1px solid rgba(245, 202, 121, 0.32)",
		Shadow:        "0 24px 54px rgba(0, 0, 0, 0.55), inset 0 1px 0 rgba(248, 250, 255, 0.2), inset 0 -4px 0 rgba(221, 170, 69, 0.28)",
		Transition:    "transform 260ms ease, border-color 260ms ease",
		Extra: map[string]string{
			"transform-style": "preserve-3d",
		},
		Hover: &styles.Style{
			Transform: "translateY(-4px) rotateX(6deg)",
			Border:    "1px solid rgba(245, 202, 121, 0.65)",
		},
	},
	CountdownSweep: styles.Style{
		Position:      "absolute",
		Top:           "0",
		Left:          "0",
		Width:         "55%",
		Height:        "100%",
		Bg:            "linear-gradient(90deg, transparent, rgba(245, 202, 121, 0.24), transparent)",
		PointerEvents: "none",
		Animation:     "bmSweep 3.8s ease-in-out infinite",
	},
	CountdownDigit: styles.Style{
		FontSize:   "clamp(2.8rem, 6.2vw, 4.6rem)",
		FontWeight: "900",
		LineHeight: "1",
		Margin:     "0 0 10px",
		Color:      "#F5CA79",
		Animation:  "bmDigitFlip 360ms ease-out",
		Extra: map[string]string{
			"font-variant-numeric":    "tabular-nums",
			"background":              "linear-gradient(180deg, #F8FAFF 0%, #F5CA79 52%, #DDAA45 100%)",
			"-webkit-background-clip": "text",
			"background-clip":         "text",
			"-webkit-text-fill-color": "transparent",
			"filter":                  "drop-shadow(0 6px 14px rgba(245, 202, 121, 0.28))",
		},
	},
	CountdownLabel: styles.Style{
		FontSize:      "0.72rem",
		FontWeight:    "700",
		LetterSpacing: "0.2em",
		TextTransform: "uppercase",
		Color:         "rgba(248, 250, 255, 0.68)",
	},
	CountdownBanner: styles.Style{
		Padding:    "36px 24px",
		Radius:     "22px",
		MaxWidth:   "720px",
		Margin:     "0 auto",
		Bg:         "linear-gradient(135deg, rgba(117, 72, 255, 0.3), rgba(245, 202, 121, 0.2))",
		Border:     "1px solid rgba(245, 202, 121, 0.6)",
		FontSize:   "clamp(2rem, 6vw, 4rem)",
		FontWeight: "900",
		Color:      "#F5CA79",
		Shadow:     "0 0 60px rgba(245, 202, 121, 0.3)",
	},

	// Fireworks controls
	FwDeck: styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
		FlexWrap:       "wrap",
		Gap:            "10px",
		MaxWidth:       "900px",
		Margin:         "0 auto",
		Padding:        "18px",
		Radius:         "20px",
		Bg:             "rgba(13, 18, 48, 0.62)",
		Border:         "1px solid rgba(117, 72, 255, 0.32)",
		Extra: map[string]string{
			"backdrop-filter": "blur(12px)",
		},
	},
	FwBtn: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "7px",
		Padding:    "9px 16px",
		Radius:     "999px",
		Border:     "1px solid rgba(168, 85, 247, 0.38)",
		Bg:         "rgba(7, 9, 18, 0.72)",
		Color:      "#F8FAFF",
		FontSize:   "0.84rem",
		FontWeight: "600",
		Cursor:     "pointer",
		Transition: "all 180ms ease",
		Hover: &styles.Style{
			Border:    "1px solid #F5CA79",
			Bg:        "rgba(66, 99, 255, 0.28)",
			Transform: "translateY(-1px)",
		},
	},
	FwBtnGold: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "7px",
		Padding:    "9px 18px",
		Radius:     "999px",
		Border:     "1px solid rgba(245, 202, 121, 0.85)",
		Bg:         "linear-gradient(135deg, #F5CA79 0%, #DDAA45 100%)",
		Color:      "#070912",
		FontSize:   "0.84rem",
		FontWeight: "700",
		Cursor:     "pointer",
		Shadow:     "0 0 20px rgba(245, 202, 121, 0.3)",
		Transition: "all 180ms ease",
		Hover: &styles.Style{
			Transform: "translateY(-1px) scale(1.03)",
			Shadow:    "0 0 28px rgba(245, 202, 121, 0.55)",
		},
	},
	FwBtnActive: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "7px",
		Padding:    "9px 16px",
		Radius:     "999px",
		Border:     "1px solid rgba(244, 114, 182, 0.7)",
		Bg:         "rgba(244, 114, 182, 0.16)",
		Color:      "#F8FAFF",
		FontSize:   "0.84rem",
		FontWeight: "600",
		Cursor:     "pointer",
		Transition: "all 180ms ease",
	},
	FwHint: styles.Style{
		MarginTop:  "14px",
		FontSize:   "0.84rem",
		Color:      "rgba(248, 250, 255, 0.58)",
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "6px",
	},

	// Explore 3D section
	ExploreGrid: styles.Style{
		Display:             "grid",
		GridTemplateColumns: "1fr",
		Gap:                 "24px",
		Md: &styles.Style{
			GridTemplateColumns: "repeat(3, minmax(0, 1fr))",
		},
	},
	ExploreCard: styles.Style{
		Padding:        "28px 22px",
		Radius:         "22px",
		Bg:             "linear-gradient(170deg, rgba(16, 22, 54, 0.85) 0%, rgba(7, 9, 18, 0.9) 100%)",
		Border:         "1px solid rgba(117, 72, 255, 0.3)",
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		JustifyContent: "space-between",
		MinHeight:      "380px",
		Shadow:         "0 20px 44px rgba(0, 0, 0, 0.4)",
		Transition:     "border-color 220ms ease, transform 220ms ease",
		Hover: &styles.Style{
			Border: "1px solid rgba(245, 202, 121, 0.55)",
		},
	},
	ExploreTitle: styles.Style{
		FontSize:   "1.25rem",
		FontWeight: "700",
		Color:      "#F8FAFF",
		Margin:     "16px 0 8px",
	},
	ExploreDesc: styles.Style{
		FontSize:   "0.88rem",
		Color:      "rgba(248, 250, 255, 0.68)",
		LineHeight: "1.55",
		Margin:     "0 0 16px",
	},

	// 3D Orb
	OrbStage: styles.Style{
		Position:       "relative",
		Width:          "176px",
		Height:         "176px",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Cursor:         "grab",
		UserSelect:     "none",
		Extra: map[string]string{
			"perspective":     "700px",
			"transform-style": "preserve-3d",
		},
	},
	OrbAura: styles.Style{
		Position:      "absolute",
		Inset:         "10px",
		Radius:        "999px",
		Bg:            "radial-gradient(circle, rgba(245, 202, 121, 0.42), rgba(117, 72, 255, 0.22), transparent 70%)",
		Animation:     "bmBreathingGlow 3.6s ease-in-out infinite",
		PointerEvents: "none",
	},
	OrbCore: styles.Style{
		Width:      "112px",
		Height:     "112px",
		Radius:     "999px",
		Bg:         "radial-gradient(circle at 32% 28%, #F8FAFF 0%, #F5CA79 26%, #A855F7 62%, #0D1230 100%)",
		Shadow:     "0 0 38px rgba(168, 85, 247, 0.55), inset -14px -18px 28px rgba(7, 9, 18, 0.65)",
		Transition: "transform 120ms linear, box-shadow 220ms ease",
	},
	OrbRing1: styles.Style{
		Position:      "absolute",
		Width:         "164px",
		Height:        "164px",
		Radius:        "999px",
		Border:        "2px solid rgba(245, 202, 121, 0.62)",
		PointerEvents: "none",
		Animation:     "bmOrbit 7s linear infinite",
	},
	OrbRing2: styles.Style{
		Position:      "absolute",
		Width:         "148px",
		Height:        "148px",
		Radius:        "999px",
		Border:        "1.5px solid rgba(66, 99, 255, 0.65)",
		PointerEvents: "none",
		Animation:     "bmOrbitRev 9s linear infinite",
	},

	// 3D Gift Box
	GiftStage: styles.Style{
		Position:       "relative",
		Width:          "168px",
		Height:         "176px",
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		JustifyContent: "flex-end",
		Cursor:         "pointer",
		PaddingBottom:  "12px",
		Extra: map[string]string{
			"perspective": "700px",
		},
	},
	GiftBox: styles.Style{
		Position:  "relative",
		Width:     "118px",
		Height:    "112px",
		Animation: "bmFloat 4.2s ease-in-out infinite",
		Extra: map[string]string{
			"transform-style": "preserve-3d",
		},
	},
	GiftBody: styles.Style{
		Position: "absolute",
		Bottom:   "0",
		Left:     "6px",
		Width:    "106px",
		Height:   "78px",
		Radius:   "8px",
		Bg:       "linear-gradient(145deg, #7548FF 0%, #261A5E 100%)",
		Border:   "1px solid rgba(245, 202, 121, 0.45)",
		Shadow:   "0 18px 34px rgba(0, 0, 0, 0.55)",
	},
	GiftLid: styles.Style{
		Position:        "absolute",
		Top:             "12px",
		Left:            "0",
		Width:           "118px",
		Height:          "28px",
		Radius:          "7px",
		Bg:              "linear-gradient(145deg, #A855F7 0%, #4263FF 100%)",
		Border:          "1px solid rgba(245, 202, 121, 0.65)",
		Shadow:          "0 6px 16px rgba(0, 0, 0, 0.35)",
		Transition:      "transform 620ms cubic-bezier(0.22, 1, 0.36, 1)",
		Extra: map[string]string{
			"transform-origin": "50% 100%",
		},
	},
	GiftLidOpen: styles.Style{
		Position:        "absolute",
		Top:             "12px",
		Left:            "0",
		Width:           "118px",
		Height:          "28px",
		Radius:          "7px",
		Bg:              "linear-gradient(145deg, #A855F7 0%, #4263FF 100%)",
		Border:          "1px solid rgba(245, 202, 121, 0.85)",
		Shadow:          "0 6px 16px rgba(0, 0, 0, 0.35)",
		Transform:       "translateY(-44px) rotateX(118deg) rotateZ(-8deg)",
		Transition:      "transform 620ms cubic-bezier(0.22, 1, 0.36, 1)",
		Extra: map[string]string{
			"transform-origin": "50% 100%",
		},
	},
	GiftRibbonV: styles.Style{
		Position: "absolute",
		Top:      "0",
		Bottom:   "0",
		Left:     "50%",
		Width:    "16px",
		MarginLeft: "-8px",
		Bg:       "linear-gradient(90deg, #DDAA45 0%, #F5CA79 50%, #DDAA45 100%)",
	},
	GiftRibbonH: styles.Style{
		Position: "absolute",
		Left:     "0",
		Right:    "0",
		Top:      "50%",
		Height:   "14px",
		MarginTop: "-7px",
		Bg:       "linear-gradient(180deg, #DDAA45 0%, #F5CA79 50%, #DDAA45 100%)",
	},
	GiftBow: styles.Style{
		Position:   "absolute",
		Top:        "-14px",
		Left:       "50%",
		MarginLeft: "-18px",
		Width:      "36px",
		Height:     "16px",
		Radius:     "999px",
		Bg:         "linear-gradient(135deg, #F5CA79 0%, #DDAA45 100%)",
		Shadow:     "0 0 14px rgba(245, 202, 121, 0.65)",
	},
	GiftGlow: styles.Style{
		Position:      "absolute",
		Top:           "26px",
		Left:          "50%",
		MarginLeft:    "-42px",
		Width:         "84px",
		Height:        "84px",
		Radius:        "999px",
		Bg:            "radial-gradient(circle, rgba(245, 202, 121, 0.85), rgba(244, 114, 182, 0.25), transparent 72%)",
		Opacity:       "0",
		Transform:     "scale(0.5)",
		Transition:    "all 500ms ease",
		PointerEvents: "none",
	},
	GiftGlowOpen: styles.Style{
		Position:      "absolute",
		Top:           "12px",
		Left:          "50%",
		MarginLeft:    "-58px",
		Width:         "116px",
		Height:        "116px",
		Radius:        "999px",
		Bg:            "radial-gradient(circle, rgba(245, 202, 121, 0.95), rgba(244, 114, 182, 0.35), transparent 72%)",
		Opacity:       "1",
		Transform:     "scale(1.2)",
		Transition:    "all 500ms ease",
		PointerEvents: "none",
	},
	GiftRevealText: styles.Style{
		FontSize:   "0.9rem",
		FontStyle:  "italic",
		Color:      "#F5CA79",
		Margin:     "6px 0 12px",
		LineHeight: "1.5",
	},

	// Floating 2027
	Num3DStage: styles.Style{
		Width:          "100%",
		Height:         "176px",
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "6px",
		Cursor:         "pointer",
		UserSelect:     "none",
		Extra: map[string]string{
			"perspective": "800px",
		},
	},
	Num3DGlyph: styles.Style{
		Display:    "inline-block",
		FontSize:   "clamp(3rem, 5vw, 4.2rem)",
		FontWeight: "900",
		Color:      "#F5CA79",
		Animation:  "bmFloat 3.8s ease-in-out infinite",
		Transition: "transform 220ms ease",
		Extra: map[string]string{
			"background":              "linear-gradient(180deg, #F8FAFF 0%, #F5CA79 45%, #A855F7 100%)",
			"-webkit-background-clip": "text",
			"background-clip":         "text",
			"-webkit-text-fill-color": "transparent",
			"filter":                  "drop-shadow(0 10px 18px rgba(117, 72, 255, 0.5))",
		},
		Hover: &styles.Style{
			Transform: "scale(1.18) rotateY(22deg)",
		},
	},

	// Midnight Sequence Overlay
	SeqOverlay: styles.Style{
		Position:       "fixed",
		Inset:          "0",
		ZIndex:         "80",
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		JustifyContent: "center",
		Padding:        "24px",
		TextAlign:      "center",
		Bg:             "rgba(4, 5, 14, 0.56)",
		Extra: map[string]string{
			"backdrop-filter": "blur(4px)",
		},
	},
	SeqFlash: styles.Style{
		Position:      "fixed",
		Inset:         "0",
		ZIndex:        "85",
		PointerEvents: "none",
		Bg:            "radial-gradient(circle, #F8FAFF 0%, #F5CA79 45%, rgba(117, 72, 255, 0.4) 80%, transparent 100%)",
		Animation:     "bmFlash 900ms ease-out forwards",
	},
	SeqEyebrow: styles.Style{
		FontSize:      "0.8rem",
		FontWeight:    "700",
		LetterSpacing: "0.28em",
		TextTransform: "uppercase",
		Color:         "#F5CA79",
		MarginBottom:  "16px",
	},
	SeqCountNum: styles.Style{
		FontSize:   "clamp(7rem, 26vw, 18rem)",
		FontWeight: "900",
		LineHeight: "0.9",
		Animation:  "bmSeqPop 700ms ease-out both",
		Extra: map[string]string{
			"background":              "linear-gradient(180deg, #F8FAFF 0%, #F5CA79 52%, #DDAA45 100%)",
			"-webkit-background-clip": "text",
			"background-clip":         "text",
			"-webkit-text-fill-color": "transparent",
			"filter":                  "drop-shadow(0 0 48px rgba(245, 202, 121, 0.55))",
		},
	},
	SeqTitle: styles.Style{
		FontSize:   "clamp(2.6rem, 9vw, 6.2rem)",
		FontWeight: "900",
		Margin:     "0 0 12px",
		Animation:  "bmSeqPop 750ms ease-out both",
		Extra: map[string]string{
			"background":              "linear-gradient(120deg, #F8FAFF 0%, #F5CA79 42%, #F472B6 78%, #A855F7 100%)",
			"-webkit-background-clip": "text",
			"background-clip":         "text",
			"-webkit-text-fill-color": "transparent",
			"filter":                  "drop-shadow(0 0 38px rgba(245, 202, 121, 0.45))",
		},
	},
	SeqSubtitle: styles.Style{
		FontSize:      "clamp(1.2rem, 3.6vw, 2.2rem)",
		FontWeight:    "800",
		LetterSpacing: "0.22em",
		Color:         "#F5CA79",
		Margin:        "0 0 18px",
	},
	SeqMessage: styles.Style{
		FontSize:   "1.12rem",
		Color:      "rgba(248, 250, 255, 0.85)",
		MaxWidth:   "540px",
		Margin:     "0 auto 28px",
		LineHeight: "1.6",
	},

	// Floating scene controls dock
	Dock: styles.Style{
		Position:   "fixed",
		Bottom:     "16px",
		Right:      "16px",
		ZIndex:     "50",
		Display:    "flex",
		AlignItems: "center",
		Gap:        "6px",
		Padding:    "8px 10px",
		Radius:     "999px",
		Bg:         "rgba(7, 9, 18, 0.82)",
		Border:     "1px solid rgba(245, 202, 121, 0.3)",
		Shadow:     "0 12px 32px rgba(0, 0, 0, 0.5)",
		Extra: map[string]string{
			"backdrop-filter": "blur(14px)",
		},
	},
	DockBtn: styles.Style{
		Width:          "32px",
		Height:         "32px",
		Radius:         "999px",
		Border:         "1px solid rgba(248, 250, 255, 0.16)",
		Bg:             "rgba(13, 18, 48, 0.7)",
		Color:          "rgba(248, 250, 255, 0.78)",
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Cursor:         "pointer",
		Transition:     "all 160ms ease",
		Hover: &styles.Style{
			Border: "1px solid #F5CA79",
			Color:  "#F5CA79",
		},
	},
	DockBtnOn: styles.Style{
		Width:          "32px",
		Height:         "32px",
		Radius:         "999px",
		Border:         "1px solid rgba(245, 202, 121, 0.75)",
		Bg:             "rgba(245, 202, 121, 0.18)",
		Color:          "#F5CA79",
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Cursor:         "pointer",
		Transition:     "all 160ms ease",
	},
	DockDivider: styles.Style{
		Width:  "1px",
		Height: "20px",
		Bg:     "rgba(248, 250, 255, 0.14)",
	},
	DockSegGroup: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "2px",
		Padding:    "2px",
		Radius:     "999px",
		Bg:         "rgba(248, 250, 255, 0.06)",
	},
	DockSegBtn: styles.Style{
		Padding:    "4px 8px",
		Radius:     "999px",
		Border:     "none",
		Bg:         "transparent",
		Color:      "rgba(248, 250, 255, 0.62)",
		FontSize:   "0.7rem",
		FontWeight: "600",
		Cursor:     "pointer",
	},
	DockSegOn: styles.Style{
		Padding:    "4px 8px",
		Radius:     "999px",
		Border:     "none",
		Bg:         "#F5CA79",
		Color:      "#070912",
		FontSize:   "0.7rem",
		FontWeight: "700",
		Cursor:     "pointer",
	},

	// Footer
	Footer: styles.Style{
		Position:  "relative",
		ZIndex:    "2",
		Padding:   "64px 20px 88px",
		TextAlign: "center",
		BorderTop: "1px solid rgba(245, 202, 121, 0.14)",
	},
	FooterInner: styles.Style{
		MaxWidth: "700px",
		Margin:   "0 auto",
	},
	FooterTitle: styles.Style{
		FontSize:   "clamp(1.6rem, 4vw, 2.5rem)",
		FontWeight: "800",
		Color:      "#F5CA79",
		Margin:     "0 0 10px",
	},
	FooterSub: styles.Style{
		FontSize:   "0.92rem",
		Color:      "rgba(248, 250, 255, 0.64)",
		LineHeight: "1.6",
		Margin:     "0",
	},
}
