package toast

import (
	"testing"

	"github.com/govex-go/govex/pkg/runtime"
)

func TestPublicToastFacade(t *testing.T) {
	ctx := runtime.NewContext()
	h := Store.Use(ctx)
	id := h.Actions.Push(Input{
		Kind:        "success",
		Title:       "Facade check",
		Description: "Public toast package works.",
	})
	h.Sync()
	if id == 0 || len(h.Data.Items) != 1 || h.Data.Items[0].Title != "Facade check" {
		t.Fatalf("unexpected toast facade state: id=%d items=%+v", id, h.Data.Items)
	}
}
