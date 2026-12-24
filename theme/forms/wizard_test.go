package forms

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestValidateWizardProjectName(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"empty", "", "Project name is required."},
		{"whitespace", "   \t\n ", "Project name is required."},
		{"too short after trim", "  ab  ", "Project name must be at least 3 characters."},
		{"minimum valid", "  abc  ", ""},
		{"maximum valid", strings.Repeat("a", 60), ""},
		{"too long", strings.Repeat("a", 61), "Project name must be 60 characters or fewer."},
		{"unicode counts runes", "  ééé  ", ""},
		{"unicode too short", "  éé  ", "Project name must be at least 3 characters."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ValidateWizardProjectName(tc.raw); got != tc.want {
				t.Fatalf("ValidateWizardProjectName(%q) = %q, want %q", tc.raw, got, tc.want)
			}
			if tc.want == "" && !WizardNameValid(tc.raw) {
				t.Fatalf("WizardNameValid(%q) = false, want true", tc.raw)
			}
			if tc.want != "" && WizardNameValid(tc.raw) {
				t.Fatalf("WizardNameValid(%q) = true, want false", tc.raw)
			}
		})
	}
}

func TestValidateWizardDescription(t *testing.T) {
	if got := ValidateWizardDescription(""); got != "" {
		t.Fatalf("empty description should be valid, got %q", got)
	}
	if got := ValidateWizardDescription(strings.Repeat("b", 240)); got != "" {
		t.Fatalf("240-rune description should be valid, got %q", got)
	}
	if got := ValidateWizardDescription("  " + strings.Repeat("b", 241) + "  "); got != "Description must be 240 characters or fewer." {
		t.Fatalf("unexpected error for oversized description: %q", got)
	}
	if got := WizardDescriptionCounter("hello"); got != "5 / 240" {
		t.Fatalf("counter = %q, want %q", got, "5 / 240")
	}
	if got := WizardDescriptionCounter("éé"); got != "2 / 240" {
		t.Fatalf("unicode counter = %q, want %q", got, "2 / 240")
	}
}

func TestWizardTeamHelpers(t *testing.T) {
	if !WizardTeamValid("solo") || !WizardTeamValid("enterprise") {
		t.Fatal("expected known team values to be valid")
	}
	if WizardTeamValid("") || WizardTeamValid("giant") || WizardTeamValid("Solo") {
		t.Fatal("expected unknown team values to be invalid")
	}
	if got := WizardNormalizeTeam("  medium  "); got != "medium" {
		t.Fatalf("normalize team = %q, want %q", got, "medium")
	}
	if got := WizardNormalizeTeam("unknown"); got != "" {
		t.Fatalf("normalize unknown team = %q, want empty", got)
	}
	if got := WizardTeamSummary("small"); got != "Small — 2–5 people" {
		t.Fatalf("team summary = %q", got)
	}
	if got := WizardTeamSummary(""); got != "Not selected" {
		t.Fatalf("empty team summary = %q, want %q", got, "Not selected")
	}
}

func TestWizardStackHelpers(t *testing.T) {
	if len(WizardStackOptions) < 8 || len(WizardStackOptions) > 10 {
		t.Fatalf("stack option count = %d, want 8–10", len(WizardStackOptions))
	}
	if !WizardStackValid("nextjs") || WizardStackValid("angular") {
		t.Fatal("unexpected stack validation result")
	}
	norm := WizardNormalizeStack([]string{"rust", "react", "react", "invalid", " go "})
	if got := strings.Join(norm, ","); got != "react,go,rust" {
		t.Fatalf("normalized stack = %q, want canonical order", got)
	}
	if got := WizardSelectedStack(true, false, false, false, false, false, false, true, false, false); strings.Join(got, ",") != "react,go" {
		t.Fatalf("selected stack = %v, want [react go]", got)
	}
	if got := WizardStackSummary([]string{"go", "react"}); got != "React, Go" {
		t.Fatalf("stack summary = %q, want %q", got, "React, Go")
	}
	if got := WizardStackSummary(nil); got != "No technologies selected" {
		t.Fatalf("empty stack summary = %q", got)
	}
	if !WizardHasStack([]string{"go", "react"}, "go") || WizardHasStack([]string{"go"}, "rust") {
		t.Fatal("unexpected WizardHasStack result")
	}
}

func TestWizardPrefixAndDotState(t *testing.T) {
	if !WizardPrefixValid(0, true, false, false) {
		t.Fatal("step 0 should be valid with basics only")
	}
	if WizardPrefixValid(1, true, false, false) {
		t.Fatal("step 1 should require team")
	}
	if WizardPrefixValid(2, true, true, false) {
		t.Fatal("step 2 should require stack")
	}
	if !WizardPrefixValid(3, true, true, true) {
		t.Fatal("step 3 should be valid when all steps are valid")
	}
	if WizardPrefixValid(4, true, true, true) {
		t.Fatal("out-of-range index should be invalid")
	}

	if got := WizardDotState(0, 1, 1, true, false, false, false); got != "complete" {
		t.Fatalf("dot 0 state = %q, want complete", got)
	}
	if got := WizardDotState(1, 1, 1, true, false, false, false); got != "active" {
		t.Fatalf("dot 1 state = %q, want active", got)
	}
	if got := WizardDotState(2, 1, 1, true, false, false, false); got != "pending" {
		t.Fatalf("dot 2 state = %q, want pending", got)
	}
	if got := WizardDotState(2, 1, 1, true, true, false, false); got != "pending" {
		t.Fatalf("dot 2 should stay pending when stack is missing, got %q", got)
	}
	if got := WizardDotState(0, 3, 3, true, true, true, true); got != "complete" {
		t.Fatalf("submitted dot state = %q, want complete", got)
	}
}

func TestWizardConnectorAndProgress(t *testing.T) {
	if WizardConnectorFilled(0, 3, true, true, true, false) {
		t.Fatal("connector 0 never fills")
	}
	if !WizardConnectorFilled(1, 1, true, false, false, false) {
		t.Fatal("connector 1 should fill after basics")
	}
	if WizardConnectorFilled(2, 1, true, false, false, false) {
		t.Fatal("connector 2 should not fill before step 2 is reached")
	}
	if WizardConnectorFilled(2, 2, true, false, false, false) {
		t.Fatal("connector 2 should not fill when step 1 is invalid")
	}
	if !WizardConnectorFilled(2, 2, true, true, false, false) {
		t.Fatal("connector 2 should fill when prefix is valid and maxStep reached")
	}
	if !WizardConnectorFilled(3, 0, false, false, false, true) {
		t.Fatal("submitted wizard should fill all connectors")
	}

	want := []string{"25%", "50%", "75%", "100%"}
	for i, w := range want {
		if got := WizardProgressPercent(i); got != w {
			t.Fatalf("WizardProgressPercent(%d) = %q, want %q", i, got, w)
		}
	}
	if got := WizardProgressPercent(-5); got != "25%" {
		t.Fatalf("negative step progress = %q", got)
	}
	if got := WizardProgressPercent(99); got != "100%" {
		t.Fatalf("out-of-range step progress = %q", got)
	}
	if got := WizardStepLabel(2); got != "Step 3 of 4" {
		t.Fatalf("step label = %q", got)
	}
	if got := WizardStepNumber(3); got != "4" {
		t.Fatalf("step number = %q", got)
	}
}

func TestEncodeDecodeWizardStateSanitizes(t *testing.T) {
	longName := "  " + strings.Repeat("n", 70) + "  "
	raw := EncodeWizardState(WizardState{
		Step:        3,
		MaxStep:     3,
		ProjectName: longName,
		Description: strings.Repeat("d", 300),
		Team:        "bogus",
		Stack:       []string{"go", "nope", "go", "react"},
	})
	// Team is invalid, so the snapshot must not allow progress past step 1.
	st, ok := DecodeWizardState(raw)
	if !ok {
		t.Fatalf("DecodeWizardState(%q) failed", raw)
	}
	if WizardRuneCount(st.ProjectName) != WizardMaxNameLength {
		t.Fatalf("project name length = %d, want %d", WizardRuneCount(st.ProjectName), WizardMaxNameLength)
	}
	if WizardRuneCount(st.Description) != WizardMaxDescriptionLength {
		t.Fatalf("description length = %d, want %d", WizardRuneCount(st.Description), WizardMaxDescriptionLength)
	}
	if st.Team != "" {
		t.Fatalf("invalid team should be cleared, got %q", st.Team)
	}
	if got := strings.Join(st.Stack, ","); got != "react,go" {
		t.Fatalf("stack = %q, want react,go", got)
	}
	if st.Step != 1 || st.MaxStep != 1 {
		t.Fatalf("step/maxStep = %d/%d, want 1/1 for invalid team", st.Step, st.MaxStep)
	}

	// A fully valid snapshot keeps its step and maxStep.
	valid := EncodeWizardState(WizardState{
		Step:        3,
		MaxStep:     3,
		ProjectName: "Atlas",
		Description: "A dashboard",
		Team:        "small",
		Stack:       []string{"go", "react"},
	})
	vst, ok := DecodeWizardState(valid)
	if !ok {
		t.Fatalf("DecodeWizardState(%q) failed", valid)
	}
	if vst.Step != 3 || vst.MaxStep != 3 || vst.Team != "small" || vst.ProjectName != "Atlas" {
		t.Fatalf("unexpected decoded state: %+v", vst)
	}
	var roundTrip map[string]any
	if err := json.Unmarshal([]byte(valid), &roundTrip); err != nil {
		t.Fatalf("encoded state is not valid JSON: %v", err)
	}
}

func TestDecodeWizardStateRejectsInvalid(t *testing.T) {
	for _, raw := range []string{"", "   ", "{not json", `{"step":"x"}`, strings.Repeat("a", 9000)} {
		if _, ok := DecodeWizardState(raw); ok {
			t.Fatalf("DecodeWizardState(%q) should fail", raw[:min(len(raw), 32)])
		}
	}
	// Unknown extra fields and out-of-range steps are sanitized rather than rejected.
	st, ok := DecodeWizardState(`{"step":99,"maxStep":-4,"projectName":"ab","team":"solo","stack":["go"]}`)
	if !ok {
		t.Fatal("expected sanitizable payload to decode")
	}
	if st.Step != 0 || st.MaxStep != 0 {
		t.Fatalf("invalid name should clamp progress to step 0, got %d/%d", st.Step, st.MaxStep)
	}
	if st.Team != "solo" || len(st.Stack) != 1 || st.Stack[0] != "go" {
		t.Fatalf("unexpected sanitized state: %+v", st)
	}
}

func TestWizardSnapshotJSON(t *testing.T) {
	got := WizardSnapshotJSON(1, 2, "Atlas", "", "small", []string{"go"})
	st, ok := DecodeWizardState(got)
	if !ok {
		t.Fatalf("snapshot is not decodable: %q", got)
	}
	if st.Step != 1 || st.MaxStep != 2 || st.Team != "small" {
		t.Fatalf("unexpected snapshot round trip: %+v", st)
	}
	if got2 := WizardSnapshotJSON(1, 2, "Atlas", "", "small", []string{"go"}); got != got2 {
		t.Fatal("snapshot encoding should be deterministic")
	}
}

func TestWizardScriptsAndEffectKeys(t *testing.T) {
	hydrate := WizardHydrateScript()
	for _, want := range []string{"sessionStorage", WizardStorageKey, "data-vx-wizard-hydrate-input", "data-vx-wizard-hydrate-btn", ".click()"} {
		if !strings.Contains(hydrate, want) {
			t.Fatalf("hydrate script missing %q", want)
		}
	}
	persist := WizardPersistScript(`{"step":0}`)
	if !strings.Contains(persist, "setItem") || !strings.Contains(persist, `\"step\":0`) {
		t.Fatalf("unexpected persist script: %s", persist)
	}
	if !strings.Contains(WizardClearScript(), "removeItem") {
		t.Fatal("clear script must remove the storage key")
	}
	if WizardHydrateEffectKey == WizardClearEffectKey {
		t.Fatal("hydrate and clear effect keys must differ")
	}
	k1 := WizardPersistEffectKey(`{"step":0}`)
	k2 := WizardPersistEffectKey(`{"step":1}`)
	if k1 == k2 {
		t.Fatal("persist effect keys must differ for different snapshots")
	}
	if !strings.HasPrefix(k1, wizardSaveEffectKey) {
		t.Fatalf("persist effect key %q has unexpected prefix", k1)
	}
	if k1 != WizardPersistEffectKey(`{"step":0}`) {
		t.Fatal("persist effect key must be deterministic")
	}
	// Snapshot content with quotes must be safely escaped in the JS string literal.
	quoted := WizardPersistScript(`{"projectName":"a\"b"}`)
	if !strings.Contains(quoted, `\"projectName\":\"a\\\"b\"`) {
		t.Fatalf("persist script did not escape quotes safely: %s", quoted)
	}
}

func TestWizardTrimAndTruncate(t *testing.T) {
	if got := WizardTrim("  hello world \n"); got != "hello world" {
		t.Fatalf("WizardTrim = %q", got)
	}
	if got := WizardTruncateRunes("héllo", 2); got != "hé" {
		t.Fatalf("WizardTruncateRunes = %q, want hé", got)
	}
	if got := WizardTruncateRunes("abc", 0); got != "" {
		t.Fatalf("WizardTruncateRunes max 0 = %q", got)
	}
}
