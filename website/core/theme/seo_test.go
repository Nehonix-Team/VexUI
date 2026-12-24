package theme

import (
	"strings"
	"testing"
)

type stubNav struct {
	path      string
	title     string
	canonical string
	meta      map[string]string
	props     map[string]string
	heads     []string
}

func newStubNav(path string) *stubNav {
	return &stubNav{
		path:  path,
		meta:  make(map[string]string),
		props: make(map[string]string),
	}
}

func (s *stubNav) SetTitle(t string)        { s.title = t }
func (s *stubNav) SetMeta(k, v string)      { s.meta[k] = v }
func (s *stubNav) SetProperty(k, v string)  { s.props[k] = v }
func (s *stubNav) SetCanonical(href string) { s.canonical = href }
func (s *stubNav) SetHeadHTML(f string)     { s.heads = append(s.heads, f) }
func (s *stubNav) Path() string             { return s.path }

func TestCanonicalURLNormalization(t *testing.T) {
	if got := CanonicalURL("/"); got != "https://vexui.nehonix.com/" {
		t.Fatalf("root canonical = %q", got)
	}
	if got := CanonicalURL("/components/toast/"); got != "https://vexui.nehonix.com/components/toast" {
		t.Fatalf("subpath canonical = %q", got)
	}
}

func TestApplyComponentSEOAndJSONLD(t *testing.T) {
	nav := newStubNav("/components/toast")
	ApplyComponentSEO(nav, "Toast", "Accessible stackable toast notifications for GoVex.")

	if nav.title != "Toast Component" {
		t.Fatalf("unexpected title %q", nav.title)
	}
	if nav.canonical != "https://vexui.nehonix.com/components/toast" {
		t.Fatalf("unexpected canonical %q", nav.canonical)
	}
	if nav.props["og:type"] != "article" {
		t.Fatalf("expected og:type=article, got %q", nav.props["og:type"])
	}
	if nav.props["og:title"] != "Toast Component | VexUI" {
		t.Fatalf("unexpected og:title %q", nav.props["og:title"])
	}
	if len(nav.heads) != 1 || !strings.Contains(nav.heads[0], `"BreadcrumbList"`) || !strings.Contains(nav.heads[0], `"TechArticle"`) {
		t.Fatalf("expected BreadcrumbList + TechArticle JSON-LD, got %v", nav.heads)
	}
}

func TestApplyNotFoundSEOSetsNoIndex(t *testing.T) {
	nav := newStubNav("/missing-route")
	ApplyNotFoundSEO(nav)

	if nav.meta["robots"] != "noindex, nofollow" {
		t.Fatalf("expected noindex, nofollow on 404, got %q", nav.meta["robots"])
	}
	if nav.canonical != "" {
		t.Fatalf("expected no canonical tag on 404, got %q", nav.canonical)
	}
}
