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
		Bg:             "radial-gradient(120% 90% at 50% 0%, rgba(63, 123, 255, 0.10) 0%, rgba(139, 92, 246, 0.06) 42%, transparent 72%)",
		Extra:          map[string]string{"isolation": "isolate"},
		Md:             &styles.Style{Padding: "40px 28px"},
		Dark: &styles.Style{
			Bg: "radial-gradient(120% 90% at 50% 0%, rgba(59, 130, 246, 0.16) 0%, rgba(139, 92, 246, 0.10) 42%, transparent 72%)",
		},
	},
	SpotlightGlow: styles.Style{
		Position:      "absolute",
		Inset:         "18% 22% 6% 22%",
		ZIndex:        "0",
		Radius:        "9999px",
		PointerEvents: "none",
		Bg:            "conic-gradient(from 180deg, #3f7bff, #8b5cf6, #10a37f, #f0932b, #e2557a, #3f7bff)",
		Filter:        "blur(64px)",
		Opacity:       "0.16",
		Dark:          &styles.Style{Opacity: "0.24"},
	},
	SpotlightCardSlot: styles.Style{
		Position:       "relative",
		ZIndex:         "1",
		Width:          "100%",
		Display:        "flex",
		JustifyContent: "center",
	},
}
