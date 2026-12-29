package ui

import (
	"sort"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

func selectedIDKeys(m map[int64]bool) []int64 {
	keys := make([]int64, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys
}

// viewIDsForSelectTest is a view in which ids 1..10 appear in
// ascending order, so a Shift range 3..6 means ids 3,4,5,6.
var viewIDsForSelectTest = []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

func TestApplyMultiSelectPlain(t *testing.T) {
	m := make(map[int64]bool)
	anchor := applyMultiSelect(m, 0, 3, viewIDsForSelectTest, 0)
	if anchor != 3 {
		t.Fatalf("anchor = %d, want 3", anchor)
	}
	if got := selectedIDKeys(m); len(got) != 1 || got[0] != 3 {
		t.Fatalf("selected = %v, want [3]", got)
	}
	// Plain click on another torrent clears the previous selection.
	anchor = applyMultiSelect(m, anchor, 5, viewIDsForSelectTest, 0)
	if anchor != 5 {
		t.Fatalf("anchor = %d, want 5", anchor)
	}
	if got := selectedIDKeys(m); len(got) != 1 || got[0] != 5 {
		t.Fatalf("selected = %v, want [5]", got)
	}
}

func TestApplyMultiSelectCtrlToggle(t *testing.T) {
	m := make(map[int64]bool)
	anchor := applyMultiSelect(m, 0, 2, viewIDsForSelectTest, 0)
	if anchor != 2 {
		t.Fatalf("anchor = %d, want 2", anchor)
	}
	// Ctrl adds a torrent, anchor unchanged.
	anchor = applyMultiSelect(m, anchor, 4, viewIDsForSelectTest, fyne.KeyModifierControl)
	if anchor != 2 {
		t.Fatalf("anchor after Ctrl add = %d, want 2", anchor)
	}
	if got := selectedIDKeys(m); len(got) != 2 || got[0] != 2 || got[1] != 4 {
		t.Fatalf("selected = %v, want [2 4]", got)
	}
	// Ctrl on an already-selected torrent toggles it off.
	anchor = applyMultiSelect(m, anchor, 4, viewIDsForSelectTest, fyne.KeyModifierControl)
	if anchor != 2 {
		t.Fatalf("anchor after Ctrl toggle off = %d, want 2", anchor)
	}
	if got := selectedIDKeys(m); len(got) != 1 || got[0] != 2 {
		t.Fatalf("selected = %v, want [2]", got)
	}
	// Ctrl toggling the anchor itself off keeps the anchor.
	anchor = applyMultiSelect(m, anchor, 2, viewIDsForSelectTest, fyne.KeyModifierControl)
	if len(m) != 0 {
		t.Fatalf("selected = %v, want empty", selectedIDKeys(m))
	}
	if anchor != 2 {
		t.Fatalf("anchor = %d, want 2 (unchanged)", anchor)
	}
}

func TestApplyMultiSelectShiftRange(t *testing.T) {
	m := make(map[int64]bool)
	anchor := applyMultiSelect(m, 0, 3, viewIDsForSelectTest, 0)
	// Shift down selects 3..6 inclusive, anchor unchanged.
	anchor = applyMultiSelect(m, anchor, 6, viewIDsForSelectTest, fyne.KeyModifierShift)
	if anchor != 3 {
		t.Fatalf("anchor = %d, want 3", anchor)
	}
	if got := selectedIDKeys(m); len(got) != 4 || got[0] != 3 || got[3] != 6 {
		t.Fatalf("selected = %v, want [3 4 5 6]", got)
	}
	// Shift up selects 1..3 inclusive.
	anchor = applyMultiSelect(m, anchor, 1, viewIDsForSelectTest, fyne.KeyModifierShift)
	if anchor != 3 {
		t.Fatalf("anchor = %d, want 3", anchor)
	}
	if got := selectedIDKeys(m); len(got) != 3 || got[0] != 1 || got[2] != 3 {
		t.Fatalf("selected = %v, want [1 2 3]", got)
	}
	// Shift with no anchor behaves like a plain click.
	m2 := make(map[int64]bool)
	anchor = applyMultiSelect(m2, 0, 4, viewIDsForSelectTest, fyne.KeyModifierShift)
	if anchor != 4 {
		t.Fatalf("anchor = %d, want 4", anchor)
	}
	if got := selectedIDKeys(m2); len(got) != 1 || got[0] != 4 {
		t.Fatalf("selected = %v, want [4]", got)
	}
}

func TestSelectedTorrentIDsUsesSelectedRows(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore(), selectedIDs: make(map[int64]bool), anchorID: 0}
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "a"},
		{ID: 2, Name: "b"},
		{ID: 3, Name: "c"},
	})
	c.selectedIDs[3] = true
	c.selectedIDs[1] = true
	ids := c.selectedTorrentIDs()
	if len(ids) != 2 || ids[0] != 1 || ids[1] != 3 {
		t.Fatalf("selectedTorrentIDs = %v, want [1 3]", ids)
	}
	c.clearMultiSelection()
	if len(c.selectedIDs) != 0 || c.anchorID != 0 || c.hasSelection {
		t.Fatalf("after clear: ids=%v anchor=%d hasSelection=%v", c.selectedIDs, c.anchorID, c.hasSelection)
	}
}

func TestOverlayMouseDownStoresModifiers(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	o := &tableContextOverlay{}
	o.ExtendBaseWidget(o)
	// Without a table, MouseDown returns early before storing; use a
	// dummy table so the store runs.
	o.table = widget.NewTable(
		func() (int, int) { return 3, 1 },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, obj fyne.CanvasObject) {},
	)
	o.table.Resize(fyne.NewSize(300, 200))
	o.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(10, 10)}, Button: desktop.MouseButtonPrimary, Modifier: fyne.KeyModifierControl})
	if o.pendingModifiers != fyne.KeyModifierControl {
		t.Fatalf("pendingModifiers = %v, want KeyModifierControl", o.pendingModifiers)
	}
	o.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(10, 10)}, Button: desktop.MouseButtonPrimary, Modifier: fyne.KeyModifierShift})
	if o.pendingModifiers != fyne.KeyModifierShift {
		t.Fatalf("pendingModifiers = %v, want KeyModifierShift", o.pendingModifiers)
	}
}
