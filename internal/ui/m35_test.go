package ui

import (
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// tableRowHeight reads the Table's unexported rowHeights map (the
// height set via SetRowHeight(-1, ...)); there is no public getter.
func tableRowHeight(t *testing.T, tbl *widget.Table) float32 {
	t.Helper()
	m := reflect.ValueOf(tbl).Elem().FieldByName("rowHeights")
	if !m.IsValid() || m.Kind() != reflect.Map {
		t.Fatalf("rowHeights field missing on %T", tbl)
	}
	v := m.MapIndex(reflect.ValueOf(-1))
	if !v.IsValid() {
		t.Fatalf("no row height set for row -1")
	}
	return float32(v.Float())
}

func TestM35ApplyRowHeightPushesToDetailsTables(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	makeTable := func() *widget.Table {
		return widget.NewTable(
			func() (int, int) { return 2, 1 },
			func() fyne.CanvasObject { return widget.NewLabel("") },
			func(id widget.TableCellID, obj fyne.CanvasObject) {},
		)
	}
	c := &controller{rowHeight: 48}
	c.peerTable = makeTable()
	c.trackerTable = makeTable()
	c.fileTable = makeTable()
	tables := map[string]*widget.Table{
		"peers": c.peerTable, "trackers": c.trackerTable, "files": c.fileTable,
	}
	for _, tbl := range tables {
		tbl.SetRowHeight(-1, 32)
	}
	c.applyRowHeight()
	// Peers/Trackers take the setting verbatim; Files keep their
	// 40px floor, so 48 still passes through. (The makeTable
	// templates are plain labels, so cellSize follows the row
	// height set via SetRowHeight(-1, ...) here.)
	for name, tbl := range tables {
		if got := tableRowHeight(t, tbl); got != 48 {
			t.Fatalf("%s table row height = %v, want 48 after applyRowHeight", name, got)
		}
	}
	// Nil tables are a no-op.
	(&controller{rowHeight: 48}).applyRowHeight()
	// effectiveRowHeight defaults to 32 when unset.
	if got := (&controller{}).effectiveRowHeight(); got != 32 {
		t.Fatalf("effectiveRowHeight = %v, want 32", got)
	}
}
