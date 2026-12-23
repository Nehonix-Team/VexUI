package theme

import "govex/styles"

// SpotlightStyles holds styles for the home page "signature component" spotlight band
// presenting the interactive IntegrationCard.
type SpotlightStyles struct {
	SpotlightHeader   styles.Style
	SpotlightStage    styles.Style
	SpotlightGlow     styles.Style
	SpotlightCardSlot styles.Style
}

var defaultSpotlightStyles = SpotlightStyles{
	SpotlightHeader: styles.Style{
		Display:       "flex",
		FlexDirection: "column",
		AlignItems:    "center",
		TextAlign:     "center",
		Gap:           "14px",
		MaxWidth:      "720px",
		Margin:        "0 auto 40px auto",
	},
	SpotlightStage: styles.Style{
		Position:       "relative",
		Display:        "flex",
		JustifyContent: "center",
		AlignItems:     "center",
		Padding:        "32px 12px",
		Radius:         "28px",
		Bg:             "radial-gradient(120% 90% at 50% 0%, rgba(2, 132, 199, 0.10) 0%, rgba(13, 148, 136, 0.06) 44%, transparent 74%)",
		Isolation:      "isolate",
		Md:             &styles.Style{Padding: "40px 28px"},
		Dark: &styles.Style{
			Bg: "radial-gradient(120% 90% at 50% 0%, rgba(14, 165, 233, 0.15) 0%, rgba(20, 184, 166, 0.09) 44%, transparent 74%)",
		},
	},
	SpotlightGlow: styles.Style{
		Position:      "absolute",
		Inset:         "18% 22% 6% 22%",
		ZIndex:        "0",
		Radius:        "9999px",
		PointerEvents: "none",
		Bg:            "conic-gradient(from 180deg, #2563eb, #0284c7, #0d9488, #f59e0b, #2563eb)",
		Filter:        "blur(64px)",
		Opacity:       "0.14",
		Dark:          &styles.Style{Opacity: "0.20"},
	},
	SpotlightCardSlot: styles.Style{
		Position:       "relative",
		ZIndex:         "1",
		Width:          "100%",
		Display:        "flex",
		JustifyContent: "center",
	},
}
