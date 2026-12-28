package ui

import (
	"fmt"
	"strings"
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
	h.grip.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(50, 0)})
	if got := c.columnWidths[colIDSize]; got != 160 {
		t.Fatalf("drag +50: got %d, want 160", got)
	}
	h.grip.Dragged(fyneDragEvent(-20))
	h.grip.DragEnd()
	if got := c.columnWidths[colIDSize]; got != 140 {
		t.Fatalf("DragEnd width = %d, want 140", got)
	}
	// Clamp on large drag.
	h2 := newHeaderCell(c)
	h2.setHeader(colIDSize, 1, "Size", true)
	h2.grip.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(1000, 0)})
	if got := c.columnWidths[colIDSize]; got != maxColumnWidth {
		t.Fatalf("clamped drag = %d, want %d", got, maxColumnWidth)
	}
	h2.grip.DragEnd()
}

func TestHeaderCellCursor(t *testing.T) {
	h := newHeaderCell(nil)
	if got := h.grip.Cursor(); got != desktop.HResizeCursor {
		t.Fatalf("grip Cursor = %v, want HResizeCursor", got)
	}
	// Sort button reports the explicit default cursor, so HResize
	// only appears over the 16px grip.
	if _, ok := interface{}(h.sortButton).(desktop.Cursorable); !ok {
		t.Fatal("sort button should be Cursorable")
	}
	if got := h.sortButton.Cursor(); got != desktop.DefaultCursor {
		t.Fatalf("sort button Cursor = %v, want DefaultCursor", got)
	}
}

func TestHeaderGripWidthSixteen(t *testing.T) {
	h := newHeaderCell(nil)
	r := &headerCellRenderer{cell: h}
	r.Layout(fyne.NewSize(200, 32))
	if got := h.grip.Size().Width; got != 16 {
		t.Fatalf("grip width = %v, want 16", got)
	}
	if got := h.grip.Position().X; got != 184 {
		t.Fatalf("grip X = %v, want 184", got)
	}
	if got := h.sortButton.Size().Width; got != 184 {
		t.Fatalf("sort button width = %v, want 184", got)
	}
	gripR := &headerGripRenderer{}
	if got := gripR.MinSize().Width; got != 16 {
		t.Fatalf("grip MinSize width = %v, want 16", got)
	}
}

func TestHeaderGripDraggableOnly(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, columnWidths: map[string]int{}}
	h := newHeaderCell(c)
	h.setHeader(colIDSize, 1, "Size", true)
	// The grip is Mouseable (press starts the mouse-driven drag
	// tracked on the header cell) and Draggable (fallback). It is
	// not Hoverable: the header cell takes hover so MouseMoved
	// keeps tracking the drag after the grip moves.
	if _, ok := interface{}(h.grip).(desktop.Mouseable); !ok {
		t.Fatal("grip should be Mouseable")
	}
	if _, ok := interface{}(h.grip).(desktop.Hoverable); ok {
		t.Fatal("grip should not be Hoverable")
	}
	if _, ok := interface{}(h).(desktop.Hoverable); !ok {
		t.Fatal("header cell should be Hoverable")
	}
	// Sequential Dragged deltas accumulate from the start width, in
	// either direction.
	h.grip.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(50, 0)})
	if got := c.columnWidths[colIDSize]; got != 160 {
		t.Fatalf("Dragged +50: got %d, want 160", got)
	}
	h.grip.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-30, 0)})
	if got := c.columnWidths[colIDSize]; got != 130 {
		t.Fatalf("Dragged +50-30: got %d, want 130", got)
	}
	h.grip.DragEnd()
	if got := c.columnWidths[colIDSize]; got != 130 {
		t.Fatalf("DragEnd width = %d, want 130", got)
	}
}

func TestHeaderSortButtonTextCentred(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, columnWidths: map[string]int{}}
	h := newHeaderCell(c)
	h.setHeader(colIDName, 0, "Name", true)
	r := h.sortButton.CreateRenderer().(*headerSortButtonRenderer)
	r.Refresh()
	if r.text.Text != "Name" {
		t.Fatalf("text = %q, want Name", r.text.Text)
	}
	if !r.text.TextStyle.Bold {
		t.Fatalf("text style = %+v, want bold", r.text.TextStyle)
	}
	if r.text.TextSize < 13 || r.text.TextSize > 14 {
		t.Fatalf("text size = %v, want 13-14 (theme text size)", r.text.TextSize)
	}
	// Layout must centre the text vertically and pad it 4px left.
	r.Layout(fyne.NewSize(200, 32))
	if r.text.Position().X != 4 {
		t.Fatalf("text X = %v, want 4", r.text.Position().X)
	}
	if got := r.text.Size().Width; got != 196 {
		t.Fatalf("text width = %v, want 196", got)
	}
	textH := headerTextHeight(r.text)
	if got := r.text.Position().Y; got != (32-textH)/2 {
		t.Fatalf("text Y = %v, want %v (centred)", got, (32-textH)/2)
	}
}

func TestHeaderCellTappedSorts(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore(), columnWidths: map[string]int{}}
	h := newHeaderCell(c)
	h.setHeader(colIDName, 0, "Name", true)
	// Default sort is Name ascending; first tap toggles to descending.
	h.sortButton.Tapped(&fyne.PointEvent{})
	if !c.store.SortDesc() {
		t.Fatal("first tap on Name should sort descending")
	}
	h.sortButton.Tapped(&fyne.PointEvent{})
	if c.store.SortDesc() {
		t.Fatal("second tap on Name should sort ascending")
	}
	// Non-sortable columns do not change the sort.
	h.setHeader(colIDPrivate, 5, "Private", false)
	h.sortButton.Tapped(&fyne.PointEvent{})
	if c.store.SortField() != model.SortByName {
		t.Fatalf("non-sortable tap changed sort to %v", c.store.SortField())
	}
}

func TestHeaderGripDragSuppressesSort(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore(), columnWidths: map[string]int{}}
	h := newHeaderCell(c)
	h.setHeader(colIDName, 0, "Name", true)
	// Small drag (<=4px) does not suppress the next tap.
	h.grip.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(2, 0)})
	h.grip.DragEnd()
	h.sortButton.Tapped(&fyne.PointEvent{})
	if !c.store.SortDesc() {
		t.Fatal("small drag should not suppress sort tap")
	}
	// Large drag suppresses the tap that follows.
	h.grip.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(10, 0)})
	h.grip.DragEnd()
	h.sortButton.Tapped(&fyne.PointEvent{})
	if !c.store.SortDesc() {
		t.Fatal("large drag should suppress sort tap (still descending)")
	}
	// Next tap sorts again.
	h.sortButton.Tapped(&fyne.PointEvent{})
	if c.store.SortDesc() {
		t.Fatal("tap after suppressed tap should sort ascending")
	}
}

func TestHeaderHeightForRowHeight(t *testing.T) {
	if got := headerHeightForRowHeight(16); got != 20 {
		t.Fatalf("16 -> %d, want 20", got)
	}
	if got := headerHeightForRowHeight(20); got != 20 {
		t.Fatalf("20 -> %d, want 20", got)
	}
	if got := headerHeightForRowHeight(32); got != 32 {
		t.Fatalf("32 -> %d, want 32", got)
	}
	if got := headerHeightForRowHeight(48); got != 48 {
		t.Fatalf("48 -> %d, want 48", got)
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
	if !isAllowedRowHeight(16) || !isAllowedRowHeight(20) {
		t.Fatal("16 and 20 should be allowed")
	}
	if rowHeightForLabel("bogus") != 32 {
		t.Fatal("unknown label should fall back to 32")
	}
	// Labels must be unambiguous with px.
	for _, h := range []int{16, 20, 24, 32, 40, 48} {
		if got := rowHeightLabel(h); !containsPx(got, h) {
			t.Fatalf("rowHeightLabel(%d) = %q, want %d px", h, got, h)
		}
	}
}

func containsPx(s string, h int) bool {
	return strings.HasPrefix(s, fmt.Sprintf("%d px", h))
}

func TestSortOptionsVisibleOnly(t *testing.T) {
	// Default visible columns now include icon (non-sortable) plus
	// Name, Status, Progress, Down, Up, ETA, Size, Seeds/Peers.
	// Only sortable ones appear, in column order.
	opts := sortOptionsForVisible(nil)
	if len(opts) != 7 {
		t.Fatalf("default sort options = %v, want 7 (seedsPeers/icon excluded)", opts)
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
