package ui

import (
	"reflect"
	"slices"
	"testing"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

// tableColumnWidthForTest reads widget.Table's unexported
// columnWidths map via reflection.
func tableColumnWidthForTest(t *widget.Table, col int) (float32, bool) {
	v := reflect.ValueOf(t).Elem().FieldByName("columnWidths")
	v = reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
	m, ok := v.Interface().(map[int]float32)
	if !ok {
		return 0, false
	}
	w, ok := m[col]
	return w, ok
}

// Pressing on the Name column grip and moving +100px must resize the
// column and persist the width. The drag is mouse-driven
// (MouseDown/MouseMoved/MouseUp): the Table's full-size dividerLayer
// clip is Draggable and wins the driver's Draggable hit test, so a
// plain Draggable grip never fires.
func TestM31GripDragResizesNameColumn(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	c := &controller{
		app:             app,
		store:           model.NewStore(),
		visibleColumns:  slices.Clone(defaultVisibleColumns),
		selectedRows:    make(map[int]bool),
		anchorRow:       -1,
		selectedRow:     -1,
		rowHeight:       32,
		detailsStatus:   widget.NewLabel(""),
		generalLabel:    widget.NewLabel(""),
		peerTable:       widget.NewTable(func() (int, int) { return 0, 0 }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(widget.TableCellID, fyne.CanvasObject) {}),
		trackerTable:    widget.NewTable(func() (int, int) { return 0, 0 }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(widget.TableCellID, fyne.CanvasObject) {}),
	}
	c.store.ApplySnapshot([]model.Torrent{{ID: 1, Name: "t1"}})
	c.table = c.buildTable()
	table := c.table
	w := test.NewWindow(table)
	defer w.Close()
	w.Resize(fyne.NewSize(1200, 800))
	table.Refresh()

	// Take the name header cell from the table's top clip (do not use
	// test.LaidOutObjects: it calls Table.CreateRenderer, which
	// replaces the clips and leaves the found grips orphaned).
	var nameGrip *headerGrip
	{
		topV := reflect.NewAt(reflect.ValueOf(table).Elem().FieldByName("top").Type(),
			unsafe.Pointer(reflect.ValueOf(table).Elem().FieldByName("top").UnsafeAddr())).Elem()
		contentV := topV.Elem().FieldByName("Content")
		cont := reflect.NewAt(contentV.Type(), unsafe.Pointer(contentV.UnsafeAddr())).Elem().Interface().(*fyne.Container)
		for _, o := range cont.Objects {
			if hc, ok := o.(*headerCell); ok && hc.grip.colID == colIDName {
				nameGrip = hc.grip
			}
		}
	}
	if nameGrip == nil {
		t.Fatal("no name header grip in top clip")
	}
	// The grip sits at absolute x=312 (table padding 4 + name column
	// 320 - grip 16 + 4): the name column is now first, with the status
	// icon drawn inside it instead of a separate 32px icon column.
	gripX := fyne.CurrentApp().Driver().AbsolutePositionForObject(nameGrip).X
	if gripX == 0 {
		t.Fatal("name grip has no absolute position")
	}

	nameGrip.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(8, 10), AbsolutePosition: fyne.NewPos(gripX+8, 10)},
		Button:     desktop.MouseButtonPrimary,
	})
	nameGrip.parent.MouseMoved(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(8, 10), AbsolutePosition: fyne.NewPos(gripX+108, 10)},
		Button:     desktop.MouseButtonPrimary,
	})
	nameGrip.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(8, 10), AbsolutePosition: fyne.NewPos(gripX+108, 10)},
		Button:     desktop.MouseButtonPrimary,
	})

	if got := c.columnWidths[colIDName]; got != 420 {
		t.Fatalf("columnWidths[name] = %d, want 420 (320+100); pref = %q", got, app.Preferences().String(prefColumnWidths))
	}
	if got := app.Preferences().String(prefColumnWidths); got != "name:420" {
		t.Fatalf("pref = %q, want %q", got, "name:420")
	}
	// The table itself must have taken the new width (name = column 0).
	if w2, ok := tableColumnWidthForTest(table, 0); !ok || w2 != 420 {
		t.Fatalf("table column 0 width = %v (ok=%v), want 420", w2, ok)
	}
}
