package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

func TestM18LightButtonThemeDarkensButtonDelegatesBackground(t *testing.T) {
	wrapped := lightButtonTheme{theme.LightTheme()}

	// Buttons must be #d9d9d9, not the stock #f5f5f5 that merges
	// into the white background.
	r, g, b, a := wrapped.Color(theme.ColorNameButton, theme.VariantLight).RGBA()
	if r != 0xd9d9 || g != 0xd9d9 || b != 0xd9d9 || a != 0xffff {
		t.Fatalf("ColorNameButton = %v, want #d9d9d9", wrapped.Color(theme.ColorNameButton, theme.VariantLight))
	}

	// Other colours delegate to the wrapped LightTheme: the
	// background stays #ffffff.
	r, g, b, a = wrapped.Color(theme.ColorNameBackground, theme.VariantLight).RGBA()
	if r != 0xffff || g != 0xffff || b != 0xffff || a != 0xffff {
		t.Fatalf("ColorNameBackground = %v, want #ffffff", wrapped.Color(theme.ColorNameBackground, theme.VariantLight))
	}
	br, bg, bb, ba := theme.LightTheme().Color(theme.ColorNameBackground, theme.VariantLight).RGBA()
	if r != br || g != bg || b != bb || a != ba {
		t.Fatal("ColorNameBackground should delegate to LightTheme")
	}
}

func TestM18HeaderGripMouseOutEndsMouseDrag(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, columnWidths: map[string]int{}}
	h := newHeaderCell(c)
	h.setHeader(colIDSize, 1, "Size", true)
	// Default size width is 110. Press at X=8, then leave the grip
	// (release happened over a non-Mouseable object, so no MouseUp),
	// then move far: the stale press must not resize.
	h.grip.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary, PointEvent: fyne.PointEvent{Position: fyne.NewPos(8, 0)}})
	if !h.grip.mouseDragging {
		t.Fatal("mouseDragging should be true after MouseDown")
	}
	h.grip.MouseOut()
	if h.grip.mouseDragging {
		t.Fatal("MouseOut without a drag should clear mouseDragging")
	}
	h.grip.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(58, 0)}})
	if got := c.columnWidthForID(colIDSize); got != 110 {
		t.Fatalf("MouseMoved after MouseOut resized to %d, want 110", got)
	}
}

func TestM18HeaderGripDraggedClearsMouseDragging(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, columnWidths: map[string]int{}}
	h := newHeaderCell(c)
	h.setHeader(colIDSize, 1, "Size", true)
	// Default size width is 110. Press, then a Draggable drag of
	// +50: the first Dragged hands over from the Mouseable press.
	h.grip.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary, PointEvent: fyne.PointEvent{Position: fyne.NewPos(8, 0)}})
	h.grip.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(50, 0)})
	if h.grip.mouseDragging {
		t.Fatal("first Dragged should clear mouseDragging")
	}
	if got := c.columnWidths[colIDSize]; got != 160 {
		t.Fatalf("Dragged +50: got %d, want 160", got)
	}
	h.grip.DragEnd()
	if got := c.columnWidths[colIDSize]; got != 160 {
		t.Fatalf("DragEnd width = %d, want 160", got)
	}
	// A later MouseMoved far away (e.g. a stray move with no press)
	// must not resize again.
	h.grip.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(1008, 0)}})
	if got := c.columnWidths[colIDSize]; got != 160 {
		t.Fatalf("MouseMoved after DragEnd resized to %d, want 160", got)
	}
}

// TestM18OnHighlightedStaleHoverSelectsRow verifies that a keyboard
// arrow highlight (lastHoverAt long ago / never stamped) promotes
// to a whole-row selection via table.Select -> OnSelected, even
// when the highlight is on a non-zero column.
func TestM18OnHighlightedStaleHoverSelectsRow(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	c := &controller{
		app:           app,
		store:         model.NewStore(),
		selectedRows:  make(map[int]bool),
		anchorRow:     -1,
		selectedRow:   -1,
		detailsStatus: widget.NewLabel(""),
		client:        rpc.NewClient("http://127.0.0.1:1/transmission/rpc", "", ""),
	}
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "t0"},
		{ID: 2, Name: "t1"},
		{ID: 3, Name: "t2"},
	})
	if c.store.ViewLen() != 3 {
		t.Fatalf("ViewLen = %d, want 3", c.store.ViewLen())
	}

	table := c.buildTable()
	if table.OnHighlighted == nil {
		t.Fatal("buildTable did not set table.OnHighlighted")
	}
	table.Resize(fyne.NewSize(1200, 800))

	// Zero lastHoverAt: stale, as after a keyboard arrow.
	c.lastHoverAt = time.Time{}
	table.OnHighlighted(widget.TableCellID{Row: 1, Col: 3})
	if c.selectedRow != 1 {
		t.Fatalf("selectedRow = %d, want 1", c.selectedRow)
	}
	if !c.hasSelection {
		t.Fatal("hasSelection = false, want true after OnHighlighted")
	}
	if !c.selectedRows[1] {
		t.Fatalf("selectedRows = %v, want row 1 selected", c.selectedRows)
	}
}

// TestM18OnHighlightedRecentHoverDoesNotSelect verifies that a
// highlight fired immediately after MouseMoved (recent
// lastHoverAt) is the mouse hover itself, not a keyboard arrow,
// and does not change the row selection.
func TestM18OnHighlightedRecentHoverDoesNotSelect(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	c := &controller{
		app:           app,
		store:         model.NewStore(),
		selectedRows:  make(map[int]bool),
		anchorRow:     -1,
		selectedRow:   -1,
		detailsStatus: widget.NewLabel(""),
		client:        rpc.NewClient("http://127.0.0.1:1/transmission/rpc", "", ""),
	}
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "t0"},
		{ID: 2, Name: "t1"},
		{ID: 3, Name: "t2"},
	})
	if c.store.ViewLen() != 3 {
		t.Fatalf("ViewLen = %d, want 3", c.store.ViewLen())
	}

	table := c.buildTable()
	if table.OnHighlighted == nil {
		t.Fatal("buildTable did not set table.OnHighlighted")
	}
	table.Resize(fyne.NewSize(1200, 800))

	c.lastHoverAt = time.Now()
	table.OnHighlighted(widget.TableCellID{Row: 2, Col: 0})
	if c.selectedRow != -1 || c.hasSelection {
		t.Fatalf("recent hover selected row %d (hasSelection=%v), want no selection", c.selectedRow, c.hasSelection)
	}
	// Header highlight (Row -1) is ignored even when stale.
	c.lastHoverAt = time.Time{}
	table.OnHighlighted(widget.TableCellID{Row: -1, Col: 0})
	if c.selectedRow != -1 || c.hasSelection {
		t.Fatalf("header highlight selected row %d (hasSelection=%v), want no selection", c.selectedRow, c.hasSelection)
	}
}
