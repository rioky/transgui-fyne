package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

// TestM61SortPersistsAcrossControllers checks setSort writes the
// field/direction to Preferences and a fresh controller (a new app
// run) restores them into its store.
func TestM61SortPersistsAcrossControllers(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.setSort(model.SortByProgress, true)
	if c.store.SortField() != model.SortByProgress || !c.store.SortDesc() {
		t.Fatalf("store sort = %v desc=%v", c.store.SortField(), c.store.SortDesc())
	}
	c2 := newController(app, w)
	if c2.store.SortField() != model.SortByProgress {
		t.Errorf("restored sort field = %v, want SortByProgress", c2.store.SortField())
	}
	if !c2.store.SortDesc() {
		t.Error("restored sort desc = false, want true")
	}
	c2.setSort(model.SortByName, false)
	c3 := newController(app, w)
	if c3.store.SortField() != model.SortByName || c3.store.SortDesc() {
		t.Errorf("restored sort = %v desc=%v, want Name asc", c3.store.SortField(), c3.store.SortDesc())
	}
}
