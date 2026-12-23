package theme

// Set aggregates all modular website style groups into theme.Site.
// Field names are kept disjoint across groups so callers can keep using theme.Site.<Field>.
type Set struct {
	LayoutStyles
	SidebarStyles
	HomeStyles
	DocsStyles
	SpotlightStyles
	HeroArtworkStyles
}

// Site holds all shared styles for the VexUI public documentation website (100% govex/styles).
var Site = Set{
	LayoutStyles:      defaultLayoutStyles,
	SidebarStyles:     defaultSidebarStyles,
	HomeStyles:        defaultHomeStyles,
	DocsStyles:        defaultDocsStyles,
	SpotlightStyles:   defaultSpotlightStyles,
	HeroArtworkStyles: defaultHeroArtworkStyles,
}
