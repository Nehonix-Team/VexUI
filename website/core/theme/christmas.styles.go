package theme

import "govex/styles"

// Keyframes for the Christmas Wonderland showcase (pure govex/styles).
var (
	xmasSnowFall = styles.DefineKeyframes("xmasSnowFall", map[string]styles.Style{
		"0%":   {Transform: "translate3d(0, -10vh, 0) rotate(0deg)", Opacity: "0"},
		"12%":  {Opacity: "0.9"},
		"85%":  {Opacity: "0.75"},
		"100%": {Transform: "translate3d(38px, 108vh, 0) rotate(360deg)", Opacity: "0"},
	})

	xmasSnowFallSlow = styles.DefineKeyframes("xmasSnowFallSlow", map[string]styles.Style{
		"0%":   {Transform: "translate3d(0, -12vh, 0)", Opacity: "0"},
		"15%":  {Opacity: "0.55"},
		"80%":  {Opacity: "0.45"},
		"100%": {Transform: "translate3d(-32px, 110vh, 0)", Opacity: "0"},
	})

	xmasTwinkle = styles.DefineKeyframes("xmasTwinkle", map[string]styles.Style{
		"0%, 100%": {Opacity: "0.35", Transform: "scale(0.88)"},
		"50%":      {Opacity: "1", Transform: "scale(1.16)"},
	})

	xmasFloat = styles.DefineKeyframes("xmasFloat", map[string]styles.Style{
		"0%, 100%": {Transform: "translateY(0)"},
		"50%":      {Transform: "translateY(-10px)"},
	})

	xmasStarPulse = styles.DefineKeyframes("xmasStarPulse", map[string]styles.Style{
		"0%, 100%": {Transform: "scale(1) rotate(0deg)", Opacity: "0.92"},
		"50%":      {Transform: "scale(1.12) rotate(6deg)", Opacity: "1"},
	})

	xmasRiseIn = styles.DefineKeyframes("xmasRiseIn", map[string]styles.Style{
		"from": {Opacity: "0", Transform: "translateY(20px)"},
		"to":   {Opacity: "1", Transform: "translateY(0)"},
	})

	xmasScrollBounce = styles.DefineKeyframes("xmasScrollBounce", map[string]styles.Style{
		"0%, 100%": {Transform: "translateY(0)", Opacity: "0.65"},
		"50%":      {Transform: "translateY(8px)", Opacity: "1"},
	})

	xmasSparkBurst = styles.DefineKeyframes("xmasSparkBurst", map[string]styles.Style{
		"0%":   {Transform: "scale(0.5) translateY(0)", Opacity: "1"},
		"100%": {Transform: "scale(1.35) translateY(-42px)", Opacity: "0"},
	})
)

// ChristmasStyles defines typed Go styles for the Christmas Wonderland template.
type ChristmasStyles struct {
	Root            styles.Style
	Nav             styles.Style
	NavInner        styles.Style
	Brand           styles.Style
	BrandStar       styles.Style
	BrandText       styles.Style
	NavLinks        styles.Style
	NavLink         styles.Style
	NavActions      styles.Style
	NavBackLink     styles.Style
	NavIconBtn      styles.Style
	NavMobileToggle styles.Style
	NavMobilePanel  styles.Style

	Hero          styles.Style
	HeroSky       styles.Style
	Moon          styles.Style
	SnowLayer     styles.Style
	HeroInner     styles.Style
	HeroText      styles.Style
	HeroEyebrow   styles.Style
	HeroTitle     styles.Style
	HeroSubtitle  styles.Style
	HeroCTAs      styles.Style
	CTAPrimary    styles.Style
	CTASecondary  styles.Style
	HeroVisual    styles.Style
	TreeStage     styles.Style
	TreeStar      styles.Style
	TreeTierTop   styles.Style
	TreeTierMid   styles.Style
	TreeTierBot   styles.Style
	TreeTrunk     styles.Style
	TreeBaseGlow  styles.Style
	ScrollHint    styles.Style
	ScrollHintBtn styles.Style

	Section        styles.Style
	SectionAlt     styles.Style
	SectionInner   styles.Style
	SectionEyebrow styles.Style
	SectionTitle   styles.Style
	SectionLead    styles.Style

	CountdownGrid   styles.Style
	CountdownCard   styles.Style
	CountdownNum    styles.Style
	CountdownLabel  styles.Style
	ChristmasBanner styles.Style

	LightsStage   styles.Style
	LightsStageOff styles.Style
	LightsWire    styles.Style
	LightsRow     styles.Style
	BulbWrap      styles.Style
	BulbCap       styles.Style
	LightsControl styles.Style

	GiftsGrid    styles.Style
	GiftCard     styles.Style
	GiftBox      styles.Style
	GiftLid      styles.Style
	GiftLidOpen  styles.Style
	GiftBody     styles.Style
	GiftRibbonV  styles.Style
	GiftRibbonH  styles.Style
	GiftBow      styles.Style
	GiftLabel    styles.Style
	GiftHint     styles.Style
	GiftBurst    styles.Style

	WishCard      styles.Style
	WishRevealBtn styles.Style
	WishMessage   styles.Style
	WishSuccess   styles.Style

	FinalScene  styles.Style
	FinalInner  styles.Style
	FinalTitle  styles.Style
	FinalLead   styles.Style
	HillsWrap   styles.Style
	CabinWindow styles.Style
	Footer      styles.Style
	FooterSig   styles.Style
}

// Christmas holds the compiled-ready style tokens for the Christmas Wonderland showcase.
var Christmas = ChristmasStyles{
	Root: styles.Style{
		MinHeight:  "100vh",
		Position:   "relative",
		OverflowX:  "clip",
		Bg:         "linear-gradient(180deg, #F8FAFC 0%, #EEF4FA 42%, #E6EEF8 100%)",
		Color:      "#101D32",
		FontFamily: "system-ui, -apple-system, 'Segoe UI', sans-serif",
		Transition: "background 0.45s ease, color 0.35s ease",
		Dark: &styles.Style{
			Bg:    "linear-gradient(180deg, #08111F 0%, #0C182B 38%, #0F2329 72%, #08111F 100%)",
			Color: "#F8FAFC",
		},
	},
	Nav: styles.Style{
		Position:       "fixed",
		Top:            "14px",
		Left:           "14px",
		Right:          "14px",
		ZIndex:         "60",
		MaxWidth:       "1160px",
		Margin:         "0 auto",
		Border:         "1px solid rgba(16, 29, 50, 0.12)",
		Radius:         "9999px",
		Bg:             "rgba(248, 250, 252, 0.78)",
		BackdropFilter: "blur(16px)",
		Shadow:         "0 12px 32px rgba(8, 17, 31, 0.08)",
		Transition:     "background 0.3s ease, border-color 0.3s ease",
		Dark: &styles.Style{
			Border: "1px solid rgba(232, 189, 114, 0.22)",
			Bg:     "rgba(8, 17, 31, 0.72)",
			Shadow: "0 14px 36px rgba(0, 0, 0, 0.35)",
		},
	},
	NavInner: styles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Padding:        "10px 16px",
		Md:             &styles.Style{Padding: "10px 22px"},
	},
	Brand: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "8px",
		TextDecoration: "none",
		Color:          "#123D32",
		FontFamily:     "Georgia, 'Times New Roman', serif",
		FontWeight:     "700",
		FontSize:       "1rem",
		LetterSpacing:  "0.01em",
		Dark:           &styles.Style{Color: "#F5E5C5"},
	},
	BrandStar: styles.Style{
		Display:       "inline-flex",
		Color:         "#B8862D",
		Animation:     xmasStarPulse.Name + " 3.2s ease-in-out infinite",
		Keyframes:     []styles.Keyframes{xmasStarPulse},
		ReducedMotion: styles.ReducedMotionNone(),
		Dark:          &styles.Style{Color: "#E8BD72"},
	},
	BrandText: styles.Style{
		WhiteSpace: "nowrap",
	},
	NavLinks: styles.Style{
		Display:    "none",
		AlignItems: "center",
		Gap:        "20px",
		Md:         &styles.Style{Display: "flex"},
	},
	NavLink: styles.Style{
		FontSize:       "0.875rem",
		FontWeight:     "500",
		Color:          "rgba(16, 29, 50, 0.8)",
		TextDecoration: "none",
		Transition:     "color 0.2s ease",
		Hover:          &styles.Style{Color: "#176B4D"},
		Dark: &styles.Style{
			Color: "rgba(248, 250, 252, 0.82)",
			Hover: &styles.Style{Color: "#E8BD72"},
		},
	},
	NavActions: styles.Style{
		Display:    "none",
		AlignItems: "center",
		Gap:        "8px",
		Md:         &styles.Style{Display: "flex"},
	},
	NavBackLink: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "6px",
		Padding:        "6px 12px",
		Radius:         "9999px",
		FontSize:       "0.8rem",
		FontWeight:     "600",
		TextDecoration: "none",
		Color:          "#123D32",
		Border:         "1px solid rgba(18, 61, 50, 0.22)",
		Bg:             "rgba(18, 61, 50, 0.06)",
		Transition:     "all 0.2s ease",
		Hover:          &styles.Style{Bg: "rgba(18, 61, 50, 0.12)"},
		Dark: &styles.Style{
			Color:  "#F5E5C5",
			Border: "1px solid rgba(232, 189, 114, 0.3)",
			Bg:     "rgba(232, 189, 114, 0.08)",
			Hover:  &styles.Style{Bg: "rgba(232, 189, 114, 0.18)"},
		},
	},
	NavIconBtn: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "34px",
		Height:         "34px",
		Radius:         "9999px",
		Border:         "1px solid rgba(16, 29, 50, 0.14)",
		Bg:             "rgba(255, 255, 255, 0.65)",
		Color:          "#101D32",
		Cursor:         "pointer",
		Transition:     "transform 0.2s ease, border-color 0.2s ease, background 0.2s ease",
		Hover:          &styles.Style{Transform: "translateY(-1px)", BorderColor: "#176B4D"},
		Dark: &styles.Style{
			Border: "1px solid rgba(232, 189, 114, 0.28)",
			Bg:     "rgba(16, 29, 50, 0.72)",
			Color:  "#F5E5C5",
			Hover:  &styles.Style{BorderColor: "#E8BD72", Bg: "rgba(232, 189, 114, 0.14)"},
		},
	},
	NavMobileToggle: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Width:          "36px",
		Height:         "36px",
		Radius:         "9999px",
		Border:         "1px solid rgba(16, 29, 50, 0.16)",
		Bg:             "rgba(255, 255, 255, 0.7)",
		Color:          "#101D32",
		Cursor:         "pointer",
		Md:             &styles.Style{Display: "none"},
		Dark: &styles.Style{
			Border: "1px solid rgba(232, 189, 114, 0.3)",
			Bg:     "rgba(16, 29, 50, 0.75)",
			Color:  "#F5E5C5",
		},
	},
	NavMobilePanel: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "12px",
		Padding:       "12px 18px 18px",
		BorderTop:     "1px solid rgba(16, 29, 50, 0.1)",
		Md:            &styles.Style{Display: "none"},
		Dark:          &styles.Style{BorderTop: "1px solid rgba(232, 189, 114, 0.16)"},
	},

	Hero: styles.Style{
		Position:       "relative",
		Width:          "100%",
		BoxSizing:      "border-box",
		MinHeight:      "100vh",
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		JustifyContent: "center",
		Padding:        "108px 20px 64px",
		Overflow:       "hidden",
		Md:             &styles.Style{Padding: "120px 32px 72px"},
	},
	HeroSky: styles.Style{
		Position:      "absolute",
		Inset:         "0",
		PointerEvents: "none",
		ZIndex:        "0",
		Bg:            "radial-gradient(ellipse 70% 55% at 72% 28%, rgba(23, 107, 77, 0.14) 0%, transparent 65%), radial-gradient(ellipse 50% 40% at 22% 18%, rgba(232, 189, 114, 0.18) 0%, transparent 70%)",
		Dark: &styles.Style{
			Bg: "radial-gradient(ellipse 68% 54% at 72% 30%, rgba(23, 107, 77, 0.28) 0%, transparent 65%), radial-gradient(ellipse 46% 36% at 18% 20%, rgba(232, 189, 114, 0.12) 0%, transparent 70%)",
		},
	},
	Moon: styles.Style{
		Position:      "absolute",
		Top:           "96px",
		Right:         "8%",
		Width:         "92px",
		Height:        "92px",
		Radius:        "9999px",
		PointerEvents: "none",
		Bg:            "radial-gradient(circle at 35% 35%, #FFFBEB 0%, #F5E5C5 62%, #E8BD72 100%)",
		Shadow:        "0 0 60px rgba(232, 189, 114, 0.32)",
		Opacity:       "0.55",
		Dark:          &styles.Style{Opacity: "0.92", Shadow: "0 0 80px rgba(245, 229, 197, 0.28)"},
	},
	SnowLayer: styles.Style{
		Position:      "absolute",
		Inset:         "0",
		PointerEvents: "none",
		Overflow:      "hidden",
		ZIndex:        "1",
	},
	HeroInner: styles.Style{
		Position:            "relative",
		ZIndex:              "2",
		MaxWidth:            "1140px",
		Width:               "100%",
		Margin:              "0 auto",
		Display:             "grid",
		GridTemplateColumns: "1fr",
		Gap:                 "48px",
		AlignItems:          "center",
		Lg:                  &styles.Style{GridTemplateColumns: "1.12fr 0.88fr", Gap: "56px"},
	},
	HeroText: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		Gap:           "20px",
		TextAlign:     "center",
		AlignItems:    "center",
		Lg:            &styles.Style{TextAlign: "left", AlignItems: "flex-start"},
	},
	HeroEyebrow: styles.Style{
		Display:       "inline-flex",
		AlignItems:    "center",
		Gap:           "8px",
		Padding:       "6px 14px",
		Radius:        "9999px",
		FontSize:      "0.75rem",
		FontWeight:    "700",
		LetterSpacing: "0.14em",
		Color:         "#123D32",
		Border:        "1px solid rgba(18, 61, 50, 0.2)",
		Bg:            "rgba(255, 255, 255, 0.65)",
		Animation:     xmasRiseIn.Name + " 0.7s ease-out both",
		Keyframes:     []styles.Keyframes{xmasRiseIn},
		ReducedMotion: styles.ReducedMotionNone(),
		Dark: &styles.Style{
			Color:  "#E8BD72",
			Border: "1px solid rgba(232, 189, 114, 0.34)",
			Bg:     "rgba(16, 29, 50, 0.6)",
		},
	},
	HeroTitle: styles.Style{
		FontFamily:    "Georgia, 'Times New Roman', serif",
		FontSize:      styles.Fluid("2.8rem", "6vw", "4.8rem"),
		FontWeight:    "700",
		LineHeight:    "1.04",
		LetterSpacing: "-0.02em",
		Margin:        "0",
		Color:         "#0E2239",
		Animation:     xmasRiseIn.Name + " 0.85s ease-out 0.12s both",
		ReducedMotion: styles.ReducedMotionNone(),
		Dark:          &styles.Style{Color: "#F5E5C5", TextShadow: "0 6px 32px rgba(232, 189, 114, 0.22)"},
	},
	HeroSubtitle: styles.Style{
		FontSize:      styles.Fluid("1.05rem", "2vw", "1.28rem"),
		LineHeight:    "1.65",
		MaxWidth:      "46ch",
		Margin:        "0",
		Color:         "rgba(16, 29, 50, 0.78)",
		Animation:     xmasRiseIn.Name + " 0.95s ease-out 0.24s both",
		ReducedMotion: styles.ReducedMotionNone(),
		Dark:          &styles.Style{Color: "rgba(248, 250, 252, 0.8)"},
	},
	HeroCTAs: styles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		Gap:            "12px",
		JustifyContent: "center",
		MarginTop:      "8px",
		Animation:      xmasRiseIn.Name + " 1s ease-out 0.36s both",
		ReducedMotion:  styles.ReducedMotionNone(),
		Lg:             &styles.Style{JustifyContent: "flex-start"},
	},
	CTAPrimary: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "8px",
		Padding:        "13px 26px",
		Radius:         "9999px",
		FontSize:       "0.95rem",
		FontWeight:     "600",
		TextDecoration: "none",
		Bg:             "#123D32",
		Color:          "#F5E5C5",
		Border:         "1px solid #176B4D",
		Shadow:         "0 10px 28px rgba(18, 61, 50, 0.26)",
		Transition:     "transform 0.2s ease, box-shadow 0.2s ease",
		Hover:          &styles.Style{Transform: "translateY(-2px)", Shadow: "0 14px 32px rgba(18, 61, 50, 0.34)"},
		Dark: &styles.Style{
			Bg:     "#E8BD72",
			Color:  "#08111F",
			Border: "1px solid #F5E5C5",
			Shadow: "0 10px 30px rgba(232, 189, 114, 0.28)",
			Hover:  &styles.Style{Transform: "translateY(-2px)", Shadow: "0 16px 38px rgba(232, 189, 114, 0.4)"},
		},
	},
	CTASecondary: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "8px",
		Padding:        "13px 26px",
		Radius:         "9999px",
		FontSize:       "0.95rem",
		FontWeight:     "600",
		TextDecoration: "none",
		Bg:             "rgba(255, 255, 255, 0.72)",
		Color:          "#123D32",
		Border:         "1px solid rgba(18, 61, 50, 0.24)",
		Transition:     "transform 0.2s ease, background 0.2s ease",
		Hover:          &styles.Style{Transform: "translateY(-2px)", Bg: "#ffffff"},
		Dark: &styles.Style{
			Bg:     "rgba(16, 29, 50, 0.68)",
			Color:  "#F8FAFC",
			Border: "1px solid rgba(245, 229, 197, 0.26)",
			Hover:  &styles.Style{Transform: "translateY(-2px)", Bg: "rgba(23, 107, 77, 0.38)"},
		},
	},
	HeroVisual: styles.Style{
		Display:        "flex",
		JustifyContent: "center",
		AlignItems:     "center",
		Position:       "relative",
	},
	TreeStage: styles.Style{
		Position:       "relative",
		Width:          "290px",
		Height:         "360px",
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		JustifyContent: "flex-end",
		Md:             &styles.Style{Width: "340px", Height: "410px"},
		Animation:      xmasRiseIn.Name + " 1.1s ease-out 0.18s both",
		ReducedMotion:  styles.ReducedMotionNone(),
	},
	TreeStar: styles.Style{
		Position:      "absolute",
		Top:           "4px",
		Color:         "#D49E3B",
		ZIndex:        "5",
		Animation:     xmasStarPulse.Name + " 2.4s ease-in-out infinite",
		ReducedMotion: styles.ReducedMotionNone(),
		Dark:          &styles.Style{Color: "#F5E5C5"},
	},
	TreeTierTop: styles.Style{
		Width:        "0",
		Height:       "0",
		BorderLeft:   "68px solid transparent",
		BorderRight:  "68px solid transparent",
		BorderBottom: "104px solid #176B4D",
		MarginBottom: "-42px",
		Position:     "relative",
		ZIndex:       "4",
	},
	TreeTierMid: styles.Style{
		Width:        "0",
		Height:       "0",
		BorderLeft:   "100px solid transparent",
		BorderRight:  "100px solid transparent",
		BorderBottom: "132px solid #12523B",
		MarginBottom: "-52px",
		Position:     "relative",
		ZIndex:       "3",
	},
	TreeTierBot: styles.Style{
		Width:        "0",
		Height:       "0",
		BorderLeft:   "132px solid transparent",
		BorderRight:  "132px solid transparent",
		BorderBottom: "152px solid #123D32",
		Position:     "relative",
		ZIndex:       "2",
	},
	TreeTrunk: styles.Style{
		Width:    "44px",
		Height:   "44px",
		Bg:       "linear-gradient(180deg, #5C3A21 0%, #3E2514 100%)",
		Radius:   "4px 4px 10px 10px",
		ZIndex:   "1",
		Shadow:   "0 8px 18px rgba(0, 0, 0, 0.28)",
	},
	TreeBaseGlow: styles.Style{
		Position:      "absolute",
		Bottom:        "-6px",
		Width:         "260px",
		Height:        "46px",
		Radius:        "9999px",
		Bg:            "radial-gradient(ellipse at center, rgba(232, 189, 114, 0.34) 0%, transparent 72%)",
		PointerEvents: "none",
		ZIndex:        "0",
		Dark:          &styles.Style{Bg: "radial-gradient(ellipse at center, rgba(232, 189, 114, 0.42) 0%, transparent 72%)"},
	},
	ScrollHint: styles.Style{
		Position:       "absolute",
		Bottom:         "22px",
		Left:           "0",
		Right:          "0",
		Display:        "flex",
		JustifyContent: "center",
		ZIndex:         "3",
	},
	ScrollHintBtn: styles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		Gap:            "6px",
		FontSize:       "0.78rem",
		LetterSpacing:  "0.12em",
		TextTransform:  "uppercase",
		TextDecoration: "none",
		Color:          "rgba(16, 29, 50, 0.64)",
		Animation:      xmasScrollBounce.Name + " 2.4s ease-in-out infinite",
		Keyframes:      []styles.Keyframes{xmasScrollBounce},
		ReducedMotion:  styles.ReducedMotionNone(),
		Dark:           &styles.Style{Color: "rgba(245, 229, 197, 0.72)"},
	},

	Section: styles.Style{
		Position: "relative",
		Padding:  "84px 20px",
		Md:       &styles.Style{Padding: "104px 32px"},
	},
	SectionAlt: styles.Style{
		Position: "relative",
		Padding:  "84px 20px",
		Bg:       "rgba(18, 61, 50, 0.04)",
		Md:       &styles.Style{Padding: "104px 32px"},
		Dark:     &styles.Style{Bg: "rgba(16, 29, 50, 0.45)"},
	},
	SectionInner: styles.Style{
		MaxWidth:  "1100px",
		Margin:    "0 auto",
		TextAlign: "center",
	},
	SectionEyebrow: styles.Style{
		Display:       "inline-flex",
		AlignItems:    "center",
		Gap:           "6px",
		FontSize:      "0.75rem",
		FontWeight:    "700",
		LetterSpacing: "0.14em",
		TextTransform: "uppercase",
		Color:         "#176B4D",
		MarginBottom:  "12px",
		Dark:          &styles.Style{Color: "#E8BD72"},
	},
	SectionTitle: styles.Style{
		FontFamily:    "Georgia, 'Times New Roman', serif",
		FontSize:      styles.Fluid("2rem", "4vw", "3rem"),
		FontWeight:    "700",
		Margin:        "0 0 12px",
		Color:         "#0E2239",
		LetterSpacing: "-0.015em",
		Dark:          &styles.Style{Color: "#F5E5C5"},
	},
	SectionLead: styles.Style{
		FontSize:   "1.05rem",
		LineHeight: "1.65",
		MaxWidth:   "56ch",
		Margin:     "0 auto 44px",
		Color:      "rgba(16, 29, 50, 0.74)",
		Dark:       &styles.Style{Color: "rgba(248, 250, 252, 0.76)"},
	},

	CountdownGrid: styles.Style{
		Display:             "grid",
		GridTemplateColumns: "repeat(2, minmax(0, 1fr))",
		Gap:                 "16px",
		MaxWidth:            "760px",
		Margin:              "0 auto",
		Md:                  &styles.Style{GridTemplateColumns: "repeat(4, minmax(0, 1fr))", Gap: "22px"},
	},
	CountdownCard: styles.Style{
		Padding:        "28px 16px",
		Radius:         "20px",
		Border:         "1px solid rgba(18, 61, 50, 0.14)",
		Bg:             "rgba(255, 255, 255, 0.74)",
		BackdropFilter: "blur(14px)",
		Shadow:         "0 12px 30px rgba(8, 17, 31, 0.06)",
		Display:        "flex",
		FlexDirection:  "column",
		Gap:            "6px",
		Dark: &styles.Style{
			Border: "1px solid rgba(232, 189, 114, 0.22)",
			Bg:     "rgba(16, 29, 50, 0.72)",
			Shadow: "0 14px 34px rgba(0, 0, 0, 0.28)",
		},
	},
	CountdownNum: styles.Style{
		FontFamily:         "Georgia, 'Times New Roman', serif",
		FontSize:           styles.Fluid("2.2rem", "4vw", "3.2rem"),
		FontWeight:         "700",
		FontVariantNumeric: "tabular-nums",
		Color:              "#123D32",
		LineHeight:         "1",
		Dark:               &styles.Style{Color: "#F5E5C5"},
	},
	CountdownLabel: styles.Style{
		FontSize:      "0.78rem",
		FontWeight:    "600",
		LetterSpacing: "0.14em",
		TextTransform: "uppercase",
		Color:         "rgba(16, 29, 50, 0.6)",
		Dark:          &styles.Style{Color: "rgba(232, 189, 114, 0.85)"},
	},
	ChristmasBanner: styles.Style{
		MaxWidth:       "680px",
		Margin:         "0 auto",
		Padding:        "36px 28px",
		Radius:         "24px",
		Border:         "1px solid rgba(232, 189, 114, 0.45)",
		Bg:             "linear-gradient(135deg, #123D32 0%, #176B4D 100%)",
		Color:          "#F5E5C5",
		FontFamily:     "Georgia, 'Times New Roman', serif",
		FontSize:       styles.Fluid("1.6rem", "3vw", "2.2rem"),
		FontWeight:     "700",
		Shadow:         "0 18px 44px rgba(18, 61, 50, 0.28)",
	},

	LightsStage: styles.Style{
		Position:   "relative",
		MaxWidth:   "920px",
		Margin:     "0 auto",
		Padding:    "44px 24px 38px",
		Radius:     "26px",
		Border:     "1px solid rgba(18, 61, 50, 0.14)",
		Bg:         "linear-gradient(180deg, #101D32 0%, #0A1424 100%)",
		Color:      "#F8FAFC",
		Shadow:     "0 20px 50px rgba(8, 17, 31, 0.22)",
		Transition: "filter 0.55s ease, opacity 0.55s ease, box-shadow 0.55s ease",
	},
	LightsStageOff: styles.Style{
		Position:   "relative",
		MaxWidth:   "920px",
		Margin:     "0 auto",
		Padding:    "44px 24px 38px",
		Radius:     "26px",
		Border:     "1px solid rgba(255, 255, 255, 0.06)",
		Bg:         "#050A12",
		Color:      "rgba(248, 250, 252, 0.55)",
		Shadow:     "0 12px 30px rgba(0, 0, 0, 0.4)",
		Transition: "filter 0.55s ease, opacity 0.55s ease, box-shadow 0.55s ease",
	},
	LightsWire: styles.Style{
		Height:       "3px",
		Width:        "100%",
		Bg:           "linear-gradient(90deg, transparent, #2B3B4E 12%, #2B3B4E 88%, transparent)",
		MarginBottom: "0",
		Radius:       "9999px",
	},
	LightsRow: styles.Style{
		Display:        "flex",
		FlexDirection:  "row",
		FlexWrap:       "wrap",
		JustifyContent: "center",
		AlignItems:     "flex-start",
		Width:          "100%",
		Gap:            "18px",
		MarginTop:      "-2px",
		Md:             &styles.Style{Gap: "26px"},
	},
	BulbWrap: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "center",
		FlexShrink:    "0",
	},
	BulbCap: styles.Style{
		Width:  "12px",
		Height: "10px",
		Bg:     "#2C3A47",
		Radius: "2px 2px 0 0",
	},
	LightsControl: styles.Style{
		MarginTop:      "34px",
		Display:        "flex",
		JustifyContent: "center",
		AlignItems:     "center",
		Gap:            "12px",
	},

	GiftsGrid: styles.Style{
		Display:             "grid",
		GridTemplateColumns: "1fr",
		Gap:                 "28px",
		MaxWidth:            "940px",
		Margin:              "0 auto",
		Md:                  &styles.Style{GridTemplateColumns: "repeat(3, minmax(0, 1fr))", Gap: "32px"},
	},
	GiftCard: styles.Style{
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		JustifyContent: "center",
		TextAlign:      "center",
		Width:          "100%",
		BoxSizing:      "border-box",
		Gap:            "14px",
		Padding:        "32px 20px 26px",
		Radius:         "24px",
		Border:         "1px solid rgba(18, 61, 50, 0.14)",
		Bg:             "rgba(255, 255, 255, 0.72)",
		BackdropFilter: "blur(12px)",
		Cursor:         "pointer",
		Transition:     "transform 0.28s ease, box-shadow 0.28s ease, border-color 0.28s ease",
		Hover:          &styles.Style{Transform: "translateY(-6px)", Shadow: "0 18px 40px rgba(18, 61, 50, 0.16)", BorderColor: "#E8BD72"},
		Dark: &styles.Style{
			Border: "1px solid rgba(232, 189, 114, 0.2)",
			Bg:     "rgba(16, 29, 50, 0.68)",
			Hover:  &styles.Style{Transform: "translateY(-6px)", Shadow: "0 20px 44px rgba(232, 189, 114, 0.2)", BorderColor: "#E8BD72"},
		},
	},
	GiftBox: styles.Style{
		Position:      "relative",
		Width:         "118px",
		Height:        "108px",
		FlexShrink:    "0",
		Margin:        "0 auto",
		Animation:     xmasFloat.Name + " 3.8s ease-in-out infinite",
		Keyframes:     []styles.Keyframes{xmasFloat},
		ReducedMotion: styles.ReducedMotionNone(),
	},
	GiftLid: styles.Style{
		Position:   "absolute",
		Top:        "12px",
		Left:       "-4px",
		Right:      "-4px",
		Height:     "28px",
		Radius:     "8px",
		ZIndex:     "3",
		Shadow:     "0 6px 14px rgba(0, 0, 0, 0.18)",
		Transition: "transform 0.45s cubic-bezier(0.34, 1.56, 0.64, 1)",
	},
	GiftLidOpen: styles.Style{
		Position:   "absolute",
		Top:        "12px",
		Left:       "-4px",
		Right:      "-4px",
		Height:     "28px",
		Radius:     "8px",
		ZIndex:     "3",
		Shadow:     "0 6px 14px rgba(0, 0, 0, 0.18)",
		Transform:  "translateY(-26px) rotate(-18deg)",
		Transition: "transform 0.45s cubic-bezier(0.34, 1.56, 0.64, 1)",
	},
	GiftBody: styles.Style{
		Position: "absolute",
		Top:      "36px",
		Left:     "7px",
		Width:    "104px",
		Height:   "72px",
		Radius:   "6px 6px 12px 12px",
		ZIndex:   "2",
		Shadow:   "0 12px 24px rgba(0, 0, 0, 0.2)",
	},
	GiftRibbonV: styles.Style{
		Position: "absolute",
		Top:      "0",
		Bottom:   "0",
		Left:     "50%",
		Width:    "14px",
		Margin:   "0 0 0 -7px",
		Bg:       "#E8BD72",
	},
	GiftRibbonH: styles.Style{
		Position: "absolute",
		Left:     "0",
		Right:    "0",
		Top:      "50%",
		Height:   "12px",
		Margin:   "-6px 0 0 0",
		Bg:       "#E8BD72",
	},
	GiftBow: styles.Style{
		Position:       "absolute",
		Top:            "-6px",
		Left:           "50%",
		Transform:      "translateX(-50%)",
		ZIndex:         "4",
		Color:          "#F5E5C5",
		Display:        "inline-flex",
	},
	GiftLabel: styles.Style{
		FontFamily: "Georgia, 'Times New Roman', serif",
		FontSize:   "1.12rem",
		FontWeight: "700",
		Color:      "#101D32",
		Dark:       &styles.Style{Color: "#F5E5C5"},
	},
	GiftHint: styles.Style{
		FontSize:   "0.82rem",
		FontWeight: "500",
		Color:      "#176B4D",
		Dark:       &styles.Style{Color: "#E8BD72"},
	},
	GiftBurst: styles.Style{
		Position:      "absolute",
		Top:           "4px",
		Left:          "50%",
		Margin:        "0 0 0 -10px",
		Color:         "#F5E5C5",
		PointerEvents: "none",
		Animation:     xmasSparkBurst.Name + " 0.85s ease-out forwards",
		Keyframes:     []styles.Keyframes{xmasSparkBurst},
		ReducedMotion: styles.ReducedMotionNone(),
	},

	WishCard: styles.Style{
		MaxWidth:       "720px",
		Margin:         "0 auto",
		Padding:        "44px 28px",
		Radius:         "28px",
		Border:         "1px solid rgba(18, 61, 50, 0.16)",
		Bg:             "rgba(255, 255, 255, 0.78)",
		BackdropFilter: "blur(14px)",
		Shadow:         "0 18px 46px rgba(8, 17, 31, 0.08)",
		Display:        "flex",
		FlexDirection:  "column",
		AlignItems:     "center",
		Gap:            "22px",
		Md:             &styles.Style{Padding: "52px 44px"},
		Dark: &styles.Style{
			Border: "1px solid rgba(232, 189, 114, 0.28)",
			Bg:     "rgba(16, 29, 50, 0.76)",
			Shadow: "0 20px 52px rgba(0, 0, 0, 0.34)",
		},
	},
	WishRevealBtn: styles.Style{
		Display:    "inline-flex",
		AlignItems: "center",
		Gap:        "8px",
		Padding:    "13px 28px",
		Radius:     "9999px",
		FontSize:   "0.95rem",
		FontWeight: "600",
		Bg:         "#B83A43",
		Color:      "#F8FAFC",
		Border:     "1px solid rgba(245, 229, 197, 0.35)",
		Cursor:     "pointer",
		Shadow:     "0 10px 26px rgba(184, 58, 67, 0.32)",
		Transition: "transform 0.2s ease, box-shadow 0.2s ease",
		Hover:      &styles.Style{Transform: "translateY(-2px)", Shadow: "0 14px 32px rgba(184, 58, 67, 0.42)"},
	},
	WishMessage: styles.Style{
		FontFamily:    "Georgia, 'Times New Roman', serif",
		FontSize:      styles.Fluid("1.15rem", "2.2vw", "1.45rem"),
		FontStyle:     "italic",
		LineHeight:    "1.7",
		Color:         "#123D32",
		MaxWidth:      "48ch",
		Margin:        "0",
		Animation:     xmasRiseIn.Name + " 0.75s ease-out both",
		ReducedMotion: styles.ReducedMotionNone(),
		Dark:          &styles.Style{Color: "#F5E5C5"},
	},
	WishSuccess: styles.Style{
		Display:       "inline-flex",
		AlignItems:    "center",
		Gap:           "6px",
		Padding:       "6px 14px",
		Radius:        "9999px",
		FontSize:      "0.8rem",
		FontWeight:    "600",
		Color:         "#123D32",
		Bg:            "rgba(23, 107, 77, 0.14)",
		Animation:     xmasRiseIn.Name + " 0.55s ease-out both",
		ReducedMotion: styles.ReducedMotionNone(),
		Dark: &styles.Style{
			Color: "#F5E5C5",
			Bg:    "rgba(232, 189, 114, 0.18)",
		},
	},

	FinalScene: styles.Style{
		Position:  "relative",
		Overflow:  "hidden",
		Padding:   "96px 20px 44px",
		Bg:        "linear-gradient(180deg, #E6EEF8 0%, #101D32 45%, #08111F 100%)",
		Color:     "#F8FAFC",
		TextAlign: "center",
		Dark: &styles.Style{
			Bg: "linear-gradient(180deg, #08111F 0%, #0E2232 52%, #060C17 100%)",
		},
	},
	FinalInner: styles.Style{
		Position:      "relative",
		ZIndex:        "2",
		MaxWidth:      "780px",
		Margin:        "0 auto",
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "center",
		Gap:           "16px",
	},
	FinalTitle: styles.Style{
		FontFamily: "Georgia, 'Times New Roman', serif",
		FontSize:   styles.Fluid("2rem", "4.4vw", "3.3rem"),
		FontWeight: "700",
		Margin:     "0",
		Color:      "#F5E5C5",
		TextShadow: "0 4px 28px rgba(232, 189, 114, 0.24)",
	},
	FinalLead: styles.Style{
		FontSize: "1.1rem",
		Margin:   "0",
		Color:    "rgba(248, 250, 252, 0.8)",
	},
	HillsWrap: styles.Style{
		Position:       "relative",
		ZIndex:         "2",
		MarginTop:      "42px",
		Display:        "flex",
		JustifyContent: "center",
		AlignItems:     "flex-end",
		Gap:            "16px",
		Color:          "#123D32",
	},
	CabinWindow: styles.Style{
		Display: "inline-block",
		Width:   "14px",
		Height:  "18px",
		Radius:  "3px",
		Bg:      "#E8BD72",
		Shadow:  "0 0 18px rgba(232, 189, 114, 0.85)",
	},
	Footer: styles.Style{
		Position:  "relative",
		ZIndex:    "2",
		MarginTop: "48px",
		PaddingTop: "24px",
		BorderTop: "1px solid rgba(245, 229, 197, 0.14)",
		Display:   "flex",
		FlexDirection: "column",
		Gap:       "6px",
		AlignItems: "center",
		FontSize:  "0.9rem",
		Color:     "rgba(248, 250, 252, 0.72)",
	},
	FooterSig: styles.Style{
		FontSize:      "0.78rem",
		LetterSpacing: "0.08em",
		Color:         "rgba(232, 189, 114, 0.76)",
	},
}
