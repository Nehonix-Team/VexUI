package theme

import (
	"strings"
	"testing"

	"github.com/govex-go/govex/pkg/runtime"
)

func TestToastsSessionIsolationAndActions(t *testing.T) {
	ctxA := runtime.NewContext()
	ctxB := runtime.NewContext()

	a := Toasts.Use(ctxA)
	b := Toasts.Use(ctxB)

	id1 := a.Actions.Info("Synced", "Workspace is up to date.")
	id2 := a.Actions.Success("Saved", "Profile updated.")
	a.Actions.Warning("Quota", "80% storage used.")
	a.Actions.Error("Failed", "Unable to reach API.")

	a.Sync()
	b.Sync()
	if len(b.Data.Items) != 0 {
		t.Fatalf("expected session B to stay isolated, got %d toasts", len(b.Data.Items))
	}
	if len(a.Data.Items) != 4 {
		t.Fatalf("expected 4 toasts in session A, got %d", len(a.Data.Items))
	}
	if !strings.Contains(a.Data.LastAnnouncement, "Error: Failed") {
		t.Fatalf("unexpected LastAnnouncement: %q", a.Data.LastAnnouncement)
	}

	// Dismiss one item
	a.Actions.Dismiss(id1)
	a.Sync()
	if len(a.Data.Items) != 3 {
		t.Fatalf("expected 3 toasts after dismiss, got %d", len(a.Data.Items))
	}
	for _, it := range a.Data.Items {
		if it.ID == id1 {
			t.Fatalf("toast %d should have been dismissed", id1)
		}
	}
	if id2 == 0 {
		t.Fatal("expected non-zero toast id")
	}

	// Position validation
	a.Actions.SetPosition("top-center")
	a.Sync()
	if a.Data.Position != "top-center" {
		t.Fatalf("expected position top-center, got %q", a.Data.Position)
	}
	a.Actions.SetPosition("invalid-pos")
	a.Sync()
	if a.Data.Position != "bottom-right" {
		t.Fatalf("expected fallback bottom-right, got %q", a.Data.Position)
	}

	// Queue cap (MaxVisibleToasts = 5) evicts oldest transient toast
	a.Actions.Push(ToastInput{Kind: "info", Title: "Persistent", Persistent: true})
	a.Actions.Info("One", "")
	a.Actions.Info("Two", "")
	a.Sync()
	if len(a.Data.Items) != MaxVisibleToasts {
		t.Fatalf("expected queue cap %d, got %d", MaxVisibleToasts, len(a.Data.Items))
	}
	foundPersistent := false
	for _, it := range a.Data.Items {
		if it.Title == "Persistent" && it.DurationMs == 0 {
			foundPersistent = true
		}
	}
	if !foundPersistent {
		t.Fatal("expected persistent toast to survive transient eviction")
	}

	a.Actions.Clear()
	a.Sync()
	if len(a.Data.Items) != 0 {
		t.Fatalf("expected 0 toasts after Clear, got %d", len(a.Data.Items))
	}
}

func TestToastAndDrawerStyleCompilation(t *testing.T) {
	cls, css := ToastCardStyle("success").CompileClass()
	if cls == "" {
		t.Fatal("expected non-empty class for ToastCardStyle")
	}
	for _, want := range []string{"@starting-style", "data-gox-leaving", "body.dark", "forced-colors"} {
		if !strings.Contains(css, want) {
			t.Errorf("ToastCardStyle CSS missing %q:\n%s", want, css)
		}
	}

	dCls, dCSS := DrawerPanelStyle("right", "md").CompileClass()
	if dCls == "" {
		t.Fatal("expected non-empty class for DrawerPanelStyle")
	}
	for _, want := range []string{"data-gox-leaving", "body.dark", "prefers-reduced-motion"} {
		if !strings.Contains(dCSS, want) {
			t.Errorf("DrawerPanelStyle CSS missing %q:\n%s", want, dCSS)
		}
	}
}
