package forms

import (
	"strings"
	"testing"
)

func TestSelectControlStyleBaseSelectPicker(t *testing.T) {
	_, css := SelectControlStyle("bordered", "md", "", false).CompileClass()

	for _, want := range []string{
		"appearance:none",
		"@supports (appearance: base-select)",
		"::picker(select)",
		"appearance:base-select",
		"min-width:anchor-size(width)",
		"overflow-y:auto",
		"@starting-style",
		"transition-behavior:allow-discrete",
		"prefers-reduced-motion: no-preference",
		"::picker-icon",
		":open::picker-icon",
		"rotate(180deg)",
		" option:checked",
		"font-weight:600",
		" option::checkmark",
		"order:1",
		" option:disabled",
		"body.dark",
		"forced-colors: active",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("expected %q in compiled Select CSS, got:\n%s", want, css)
		}
	}

	// Ensure ::picker(select) never sets overflow:hidden so options stay scrollable.
	if strings.Contains(css, "::picker(select){") && strings.Contains(css, "overflow:hidden") {
		t.Errorf("did not expect overflow:hidden alongside ::picker(select), got:\n%s", css)
	}
}

func TestSelectControlStyleFallbackOptionDarkMode(t *testing.T) {
	_, css := SelectControlStyle("filled", "sm", "error", false).CompileClass()
	if !strings.Contains(css, " option{background:#ffffff;color:#0f172a;}") {
		t.Errorf("expected fallback light option colors in Select CSS, got:\n%s", css)
	}
	if !strings.Contains(css, "body.dark ") {
		t.Errorf("expected dark mode rules in Select CSS, got:\n%s", css)
	}
}
