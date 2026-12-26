package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

func TestHeaderCellDragResize(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, columnWidths: map[string]int{}}
	h := newHeaderCell(c)
	h.setHeader(colIDSize, 1, "Size", true)
	// No saved width: default for size is 110.
	h.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(50, 0)})
	if got := c.columnWidths[colIDSize]; got != 160 {
		t.Fatalf("drag +50: got %d, want 160", got)
	}
	h.Dragged(fyneDragEvent(-20))
	h.DragEnd()
	if got := c.columnWidths[colIDSize]; got != 140 {
		t.Fatalf("DragEnd width = %d, want 140", got)
	}
	// Clamp on large drag.
	h2 := newHeaderCell(c)
	h2.setHeader(colIDSize, 1, "Size", true)
	h2.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(1000, 0)})
	if got := c.columnWidths[colIDSize]; got != maxColumnWidth {
		t.Fatalf("clamped drag = %d, want %d", got, maxColumnWidth)
	}
	h2.DragEnd()
}

func TestHeaderCellCursor(t *testing.T) {
	h := newHeaderCell(nil)
	if got := h.Cursor(); got != desktop.HResizeCursor {
		t.Fatalf("Cursor = %v, want HResizeCursor", got)
	}
}

func TestHeaderCellTappedSorts(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore(), columnWidths: map[string]int{}}
	h := newHeaderCell(c)
	h.setHeader(colIDName, 0, "Name", true)
	// Default sort is Name ascending; first tap toggles to descending.
	h.Tapped(&fyne.PointEvent{})
	if !c.store.SortDesc() {
		t.Fatal("first tap on Name should sort descending")
	}
	h.Tapped(&fyne.PointEvent{})
	if c.store.SortDesc() {
		t.Fatal("second tap on Name should sort ascending")
	}
	// Non-sortable columns do not change the sort.
	h.setHeader(colIDPrivate, 5, "Private", false)
	h.Tapped(&fyne.PointEvent{})
	if c.store.SortField() != model.SortByName {
		t.Fatalf("non-sortable tap changed sort to %v", c.store.SortField())
	}
}

func TestRowHeightHelpers(t *testing.T) {
	for _, h := range allowedRowHeights {
		if !isAllowedRowHeight(h) {
			t.Fatalf("%d should be allowed", h)
		}
		if rowHeightForLabel(rowHeightLabel(h)) != h {
			t.Fatalf("round-trip for %d failed", h)
		}
	}
	if isAllowedRowHeight(30) {
		t.Fatal("30 should not be allowed")
	}
	if rowHeightForLabel("bogus") != 32 {
		t.Fatal("unknown label should fall back to 32")
	}
}

func TestSortOptionsVisibleOnly(t *testing.T) {
	// Default visible columns: Name, Status, Progress, Down, Up, ETA,
	// Size, Seeds/Peers. Only sortable ones appear, in column order.
	opts := sortOptionsForVisible(nil)
	if len(opts) != 7 {
		t.Fatalf("default sort options = %v, want 7 (seedsPeers excluded)", opts)
	}
	// Enabling a hidden sortable column adds its sort option.
	opts = sortOptionsForVisible([]string{colIDName, colIDRatio})
	found := false
	for _, o := range opts {
		if o == sortFieldLabel(model.SortByRatio) {
			found = true
		}
	}
	if !found {
		t.Fatalf("ratio should be a sort option when visible: %v", opts)
	}
}

func fyneDragEvent(dx float32) *fyne.DragEvent {
	return &fyne.DragEvent{Dragged: fyne.NewDelta(dx, 0)}
}
