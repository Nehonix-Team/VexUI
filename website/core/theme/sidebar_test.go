package theme

import (
	"strings"
	"testing"
)

func TestShellLocksViewportForDocsLayout(t *testing.T) {
	_, css := Site.Shell.CompileClass()
	for _, want := range []string{
		":has([data-docs-layout])",
		"height:100dvh",
		"overflow:hidden",
		"[data-site-footer]{display:none;}",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("expected %q in Shell CSS, got:\n%s", want, css)
		}
	}
}

func TestIndependentScrollAndCustomScrollbars(t *testing.T) {
	for name, st := range map[string]string{
		"SidebarDesktop": func() string { _, c := Site.SidebarDesktop.CompileClass(); return c }(),
		"ContentMain":    func() string { _, c := Site.ContentMain.CompileClass(); return c }(),
	} {
		for _, want := range []string{
			"overflow-y:auto",
			"overscroll-behavior:contain",
			"scrollbar-width:thin",
			"scrollbar-color:",
			"@supports not (scrollbar-color: auto)",
			"::-webkit-scrollbar-thumb",
		} {
			if !strings.Contains(st, want) {
				t.Errorf("%s: expected %q in compiled CSS, got:\n%s", name, want, st)
			}
		}
	}
}
