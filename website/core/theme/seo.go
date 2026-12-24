package theme

import (
	"encoding/json"
	"os"
	"strings"
)

// DefaultSiteBaseURL is the fallback canonical origin when VEXUI_SITE_URL is unset.
const DefaultSiteBaseURL = "https://vexui.nehonix.com"

// PageNavigator matches *router.Nav from govex/router without coupling tests to router internals.
type PageNavigator interface {
	SetTitle(title string)
	SetMeta(name, content string)
	SetProperty(property, content string)
	SetCanonical(href string)
	SetHeadHTML(fragment string)
	Path() string
}

// PageSEO describes route-specific metadata, Open Graph fields, and structured data hints.
type PageSEO struct {
	Title       string
	Description string
	Path        string
	OGType      string // "website" or "article"
	Section     string // e.g. "Components"
	NoIndex     bool
}

// SiteBaseURL returns VEXUI_SITE_URL (trimmed of trailing slash) or DefaultSiteBaseURL.
func SiteBaseURL() string {
	raw := strings.TrimSpace(os.Getenv("VEXUI_SITE_URL"))
	if raw == "" {
		return DefaultSiteBaseURL
	}
	return strings.TrimRight(raw, "/")
}

// CanonicalURL builds an absolute canonical URL for routePath.
func CanonicalURL(routePath string) string {
	base := SiteBaseURL()
	p := strings.TrimSpace(routePath)
	if p == "" || p == "/" {
		return base + "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return base + strings.TrimRight(p, "/")
}

func jsonLDScriptTag(payload any) string {
	raw, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	// Escape "</" inside JSON strings so inline </script> can never terminate the tag early.
	safe := strings.ReplaceAll(string(raw), "</", `<\/`)
	return `<script type="application/ld+json" id="vexui-jsonld">` + safe + `</script>`
}

// ApplySEO populates document title, meta description, robots, canonical URL, Open Graph, and Twitter tags.
func ApplySEO(nav PageNavigator, seo PageSEO) {
	if nav == nil {
		return
	}
	routePath := seo.Path
	if routePath == "" {
		routePath = nav.Path()
	}
	canonical := CanonicalURL(routePath)
	ogImage := SiteBaseURL() + "/hero.jpg"

	fullTitle := seo.Title
	if fullTitle == "" {
		fullTitle = "VexUI — Pure-Go UI Components for GoVex"
	} else if !strings.Contains(fullTitle, "VexUI") {
		fullTitle = seo.Title + " | VexUI"
	}

	nav.SetTitle(seo.Title)
	if seo.Description != "" {
		nav.SetMeta("description", seo.Description)
		nav.SetProperty("og:description", seo.Description)
		nav.SetMeta("twitter:description", seo.Description)
	}

	if seo.NoIndex {
		nav.SetMeta("robots", "noindex, nofollow")
	} else {
		nav.SetMeta("robots", "index, follow, max-image-preview:large, max-snippet:-1, max-video-preview:-1")
		nav.SetCanonical(canonical)
	}

	ogType := seo.OGType
	if ogType == "" {
		ogType = "website"
	}
	nav.SetProperty("og:type", ogType)
	nav.SetProperty("og:title", fullTitle)
	nav.SetProperty("og:url", canonical)
	nav.SetProperty("og:image", ogImage)
	nav.SetMeta("twitter:title", fullTitle)
	nav.SetMeta("twitter:image", ogImage)
}

// ApplyHomeSEO configures landing-page metadata and SoftwareSourceCode + WebSite JSON-LD.
func ApplyHomeSEO(nav PageNavigator) {
	desc := "Open-source pure-Go UI component library for GoVex built 100% with typed govex/styles. Accessible components, Light/Dark mode, 5 color themes, and zero Node.js tooling."
	ApplySEO(nav, PageSEO{
		Title:       "Pure-Go UI Components for GoVex",
		Description: desc,
		Path:        "/",
		OGType:      "website",
	})
	if nav == nil {
		return
	}
	base := SiteBaseURL()
	ld := map[string]any{
		"@context": "https://schema.org",
		"@graph": []any{
			map[string]any{
				"@type":       "WebSite",
				"name":        "VexUI",
				"url":         base + "/",
				"description": desc,
				"inLanguage":  "en",
			},
			map[string]any{
				"@type":               "SoftwareSourceCode",
				"name":                "VexUI",
				"description":         desc,
				"url":                 base + "/",
				"codeRepository":      "https://github.com/Nehonix-Team/VexUI",
				"programmingLanguage": "Go",
				"runtimePlatform":     "GoVex",
				"license":             "https://opensource.org/licenses/MIT",
				"author": map[string]any{
					"@type": "Organization",
					"name":  "Nehonix-Team",
					"url":   "https://github.com/Nehonix-Team",
				},
			},
		},
	}
	if tag := jsonLDScriptTag(ld); tag != "" {
		nav.SetHeadHTML(tag)
	}
}

// ApplyPageSEO configures metadata and TechArticle JSON-LD for top-level documentation pages.
func ApplyPageSEO(nav PageNavigator, title, description string) {
	ApplySEO(nav, PageSEO{
		Title:       title,
		Description: description,
		OGType:      "website",
	})
	if nav == nil {
		return
	}
	canonical := CanonicalURL(nav.Path())
	ld := map[string]any{
		"@context":    "https://schema.org",
		"@type":       "TechArticle",
		"headline":    title + " | VexUI",
		"description": description,
		"url":         canonical,
		"inLanguage":  "en",
		"author": map[string]any{
			"@type": "Organization",
			"name":  "Nehonix-Team",
		},
	}
	if tag := jsonLDScriptTag(ld); tag != "" {
		nav.SetHeadHTML(tag)
	}
}

// ApplyComponentSEO configures rich component documentation metadata + BreadcrumbList & TechArticle JSON-LD.
func ApplyComponentSEO(nav PageNavigator, componentName, description string) {
	title := componentName + " Component"
	ApplySEO(nav, PageSEO{
		Title:       title,
		Description: description,
		OGType:      "article",
		Section:     "Components",
	})
	if nav == nil {
		return
	}
	base := SiteBaseURL()
	canonical := CanonicalURL(nav.Path())
	ld := map[string]any{
		"@context": "https://schema.org",
		"@graph": []any{
			map[string]any{
				"@type":            "TechArticle",
				"headline":         title + " — VexUI for GoVex",
				"description":      description,
				"url":              canonical,
				"articleSection":   "UI Components",
				"proficiencyLevel": "Beginner",
				"inLanguage":       "en",
				"isPartOf": map[string]any{
					"@type": "WebSite",
					"name":  "VexUI",
					"url":   base + "/",
				},
			},
			map[string]any{
				"@type": "BreadcrumbList",
				"itemListElement": []any{
					map[string]any{
						"@type":    "ListItem",
						"position": 1,
						"name":     "Home",
						"item":     base + "/",
					},
					map[string]any{
						"@type":    "ListItem",
						"position": 2,
						"name":     "Components",
						"item":     base + "/components",
					},
					map[string]any{
						"@type":    "ListItem",
						"position": 3,
						"name":     componentName,
						"item":     canonical,
					},
				},
			},
		},
	}
	if tag := jsonLDScriptTag(ld); tag != "" {
		nav.SetHeadHTML(tag)
	}
}

// ApplyNotFoundSEO marks 404 views as noindex so search engines never index broken routes.
func ApplyNotFoundSEO(nav PageNavigator) {
	ApplySEO(nav, PageSEO{
		Title:       "404 — Page Not Found",
		Description: "The requested VexUI page could not be found.",
		NoIndex:     true,
	})
}
