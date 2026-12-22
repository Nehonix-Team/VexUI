package theme

// Theme aggregates light/dark palettes and shared design tokens.
type Theme struct {
	Light      Palette
	Dark       Palette
	Spacing    Spacing
	Radius     Radius
	Typography Typography
	Shadow     Shadow
}

// Default returns the built-in VexUI theme.
func Default() Theme {
	return Theme{
		Light:      LightPalette,
		Dark:       DarkPalette,
		Spacing:    DefaultSpacing,
		Radius:     DefaultRadius,
		Typography: DefaultTypography,
		Shadow:     DefaultShadow,
	}
}

// Active is the default global theme instance used by VexUI components.
var Active = Default()
