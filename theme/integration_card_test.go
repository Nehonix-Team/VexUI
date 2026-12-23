package theme

import (
	"strings"
	"testing"
)

func TestDefaultTandemTools(t *testing.T) {
	tools := DefaultTandemTools()
	if len(tools) != 6 {
		t.Fatalf("expected 6 Tandem tools, got %d", len(tools))
	}
	wantColors := map[string]string{
		"calendar":  "#3f7bff",
		"email":     "#f0932b",
		"team-chat": "#8b5cf6",
		"docs":      "#10a37f",
		"payments":  "#e2557a",
		"storage":   "#4b5563",
	}
	for _, tool := range tools {
		want, ok := wantColors[tool.ID]
		if !ok {
			t.Errorf("unexpected tool id %q", tool.ID)
			continue
		}
		if tool.Color != want {
			t.Errorf("tool %q color = %q, want %q", tool.ID, tool.Color, want)
		}
	}
	conn := DefaultTandemConnected()
	if got := CountConnected(conn); got != 4 {
		t.Fatalf("expected 4 connected tools initially, got %d", got)
	}
}

func TestIntegrationHaloStyles(t *testing.T) {
	halo := IntegrationHaloStyle()
	_, rules := halo.CompileAtRules()
	joined := strings.Join(rules, "\n")
	if !strings.Contains(joined, "@property --vx-tandem-angle") {
		t.Errorf("expected @property --vx-tandem-angle in compiled rules, got:\n%s", joined)
	}
	if !strings.Contains(joined, "@keyframes vexui-tandem-halo-spin") {
		t.Errorf("expected @keyframes vexui-tandem-halo-spin in compiled rules, got:\n%s", joined)
	}
	_, css := halo.CompileClass()
	if !strings.Contains(css, "blur(10px)") {
		t.Errorf("expected blur(10px) in halo css, got:\n%s", css)
	}
	if !strings.Contains(css, "opacity:0.5") {
		t.Errorf("expected opacity:0.5 in halo css, got:\n%s", css)
	}
	if !strings.Contains(css, "prefers-reduced-motion: no-preference") || !strings.Contains(css, "vexui-tandem-halo-spin") {
		t.Errorf("expected MotionSafe opt-in animation in halo css, got:\n%s", css)
	}
}

func TestIntegrationTypedModernCSSFields(t *testing.T) {
	stageCSS := IntegrationStageStyle().CSS()
	if !strings.Contains(stageCSS, "isolation:isolate") {
		t.Errorf("expected isolation:isolate in stage css, got:\n%s", stageCSS)
	}

	gridCSS := IntegrationDotGridStyle().CSS()
	if !strings.Contains(gridCSS, "16px 16px") {
		t.Errorf("expected 16px 16px dot spacing in grid css, got:\n%s", gridCSS)
	}
	if !strings.Contains(gridCSS, "mask-image:") || !strings.Contains(gridCSS, "-webkit-mask-image:") {
		t.Errorf("expected mask-image and -webkit-mask-image in grid css, got:\n%s", gridCSS)
	}

	_, tileCSS := IntegrationToolTileStyle(true).CompileClass()
	if !strings.Contains(tileCSS, "forced-colors: active") {
		t.Errorf("expected forced-colors: active focus fallback in tool tile css, got:\n%s", tileCSS)
	}

	_, pillCSS := IntegrationPillLinkStyle().CompileClass()
	if !strings.Contains(pillCSS, "forced-colors: active") {
		t.Errorf("expected forced-colors: active focus fallback in pill link css, got:\n%s", pillCSS)
	}

	statusCSS := IntegrationStatusRowStyle().CSS()
	if !strings.Contains(statusCSS, "tabular-nums") {
		t.Errorf("expected font-variant-numeric:tabular-nums in status row css, got:\n%s", statusCSS)
	}
}

func TestIntegrationCardScriptFormatting(t *testing.T) {
	js := IntegrationCardScript("vx-ic-test")
	if !strings.Contains(js, `"vx-ic-test"`) {
		t.Errorf("expected escaped card ID in generated JS")
	}
	if strings.Contains(js, "%%") {
		t.Errorf("found unescaped double percent in generated JS")
	}
	if strings.Contains(js, "pointerover") || strings.Contains(js, "focusin") {
		t.Errorf("expected hover/focus selection to use native GoVex events, not manual DOM listeners")
	}
}
