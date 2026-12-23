package forms

import (
	"reflect"
	"strings"
	"testing"
)

func TestFilterSelectOptions(t *testing.T) {
	opts := []SelectOption{
		{Value: "fr", Label: "France", Description: "Paris region", Badge: "EU"},
		{Value: "ci", Label: "Côte d'Ivoire", Description: "Abidjan", Badge: "WA"},
		{Value: "jp", Label: "Japan", Description: "Tokyo", Badge: "APAC"},
		{Value: "us", Label: "United States", Description: "New York", Badge: "NA"},
	}

	if got := FilterSelectOptions(opts, "   "); len(got) != 4 {
		t.Fatalf("empty query expected 4 results, got %d", len(got))
	}
	if got := FilterSelectOptions(opts, "tokyo"); len(got) != 1 || got[0].Value != "jp" {
		t.Fatalf("expected match on description 'tokyo' -> jp, got %+v", got)
	}
	if got := FilterSelectOptions(opts, "EU"); len(got) != 1 || got[0].Value != "fr" {
		t.Fatalf("expected match on badge 'EU' -> fr, got %+v", got)
	}
	if got := FilterSelectOptions(opts, "france"); len(got) != 1 || got[0].Value != "fr" {
		t.Fatalf("expected case-insensitive label match, got %+v", got)
	}
	if got := FilterSelectOptions(opts, "zzz"); len(got) != 0 {
		t.Fatalf("expected 0 results for 'zzz', got %d", len(got))
	}
}

func TestStringSliceHelpers(t *testing.T) {
	items := []string{"go", "rust"}
	if !ContainsString(items, "go") || ContainsString(items, "ts") {
		t.Fatalf("ContainsString mismatch on %v", items)
	}
	added := ToggleString(items, "ts")
	if !reflect.DeepEqual(added, []string{"go", "rust", "ts"}) {
		t.Fatalf("ToggleString add = %v", added)
	}
	if len(items) != 2 {
		t.Fatalf("ToggleString mutated original slice: %v", items)
	}
	removed := ToggleString(added, "rust")
	if !reflect.DeepEqual(removed, []string{"go", "ts"}) {
		t.Fatalf("ToggleString remove = %v", removed)
	}
}

func TestNextEnabledIndex(t *testing.T) {
	opts := []SelectOption{
		{Value: "a", Label: "A", Disabled: true},
		{Value: "b", Label: "B"},
		{Value: "c", Label: "C", Disabled: true},
		{Value: "d", Label: "D"},
	}

	if got := NextEnabledIndex(opts, -1, 1); got != 1 {
		t.Fatalf("initial next expected 1, got %d", got)
	}
	if got := NextEnabledIndex(opts, 1, 1); got != 3 {
		t.Fatalf("next from 1 expected 3, got %d", got)
	}
	if got := NextEnabledIndex(opts, 3, 1); got != 1 {
		t.Fatalf("wrap next from 3 expected 1, got %d", got)
	}
	if got := NextEnabledIndex(opts, 1, -1); got != 3 {
		t.Fatalf("wrap prev from 1 expected 3, got %d", got)
	}
	allDisabled := []SelectOption{{Value: "x", Label: "X", Disabled: true}}
	if got := NextEnabledIndex(allDisabled, -1, 1); got != -1 {
		t.Fatalf("expected -1 when all disabled, got %d", got)
	}
}

func TestComboPopoverStyleCompilation(t *testing.T) {
	cls, css := ComboPopoverStyle().CompileClass()
	if cls == "" {
		t.Fatal("expected generated class name for ComboPopoverStyle")
	}
	for _, want := range []string{"@starting-style", "data-gox-leaving", "body.dark"} {
		if !strings.Contains(css, want) {
			t.Errorf("ComboPopoverStyle CSS missing %q:\n%s", want, css)
		}
	}
}
