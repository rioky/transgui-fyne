package ui

import (
	"reflect"
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// tableCellSizeHeight reads the Table's unexported cellSize, whose
// height drives the data-row height (max of the cell and header
// template MinSizes). SetRowHeight(-1, ...) alone is not enough to
// observe it: when the header MinSize already equals the height,
// Fyne returns early without touching rowHeights.
func tableCellSizeHeight(t *testing.T, tbl *widget.Table) float32 {
	t.Helper()
	v := reflect.ValueOf(tbl).Elem().FieldByName("cellSize")
	if !v.IsValid() {
		t.Fatalf("cellSize field missing on %T", tbl)
	}
	return float32(v.FieldByName("Height").Float())
}

func TestM36DetailsPaneUsesRestoredRowHeight(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	// Simulate a restored setting: height saved in a previous run.
	c.rowHeight = 48
	_ = c.buildDetailsPane()
	for name, tbl := range map[string]*widget.Table{
		"peers": c.peerTable, "trackers": c.trackerTable, "files": c.fileTable,
	} {
		if got := tableCellSizeHeight(t, tbl); got != 48 {
			t.Fatalf("%s cellSize height = %v, want 48 (restored setting)", name, got)
		}
	}
	// Changing the setting (Appearance Save path) must reach the
	// already-built tables without reselecting a torrent.
	c.rowHeight = 20
	c.applyRowHeight()
	if got := tableCellSizeHeight(t, c.peerTable); got != 20 {
		t.Fatalf("peerTable cellSize height after applyRowHeight = %v, want 20", got)
	}
	if got := tableCellSizeHeight(t, c.trackerTable); got != 20 {
		t.Fatalf("trackerTable cellSize height after applyRowHeight = %v, want 20", got)
	}
	// Files keep their 40px floor for the in-grid controls.
	if got := tableCellSizeHeight(t, c.fileTable); got != 40 {
		t.Fatalf("fileTable cellSize height after applyRowHeight = %v, want 40 (floor)", got)
	}
}
