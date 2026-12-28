package ui

import (
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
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

// TestM36DetailCellsCentreText checks that peer/tracker and file
// cells lay their text out vertically centred in a tall row (the
// old widget.Label templates sat at the top and spilled into the
// next row), and that General-tab cells report MinSize height from
// the row-height setting so GridWithColumns rows follow it.
func TestM36DetailCellsCentreText(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	cell := newDetailCell(func() int { return 48 })
	cell.setText("192.0.2.1")
	r, ok := cell.CreateRenderer().(*detailCellRenderer)
	if !ok || r.text == nil {
		t.Fatalf("detailCell renderer = %T, want *detailCellRenderer with text", cell.CreateRenderer())
	}
	if got := r.MinSize().Height; got != 48 {
		t.Fatalf("detailCell MinSize height = %v, want 48", got)
	}
	r.Layout(fyne.NewSize(200, 48))
	if y := r.text.Position().Y; y <= 0 || y+r.text.Size().Height > 48 {
		t.Fatalf("detailCell text y=%v height=%v in 48px row, want centred inside", y, r.text.Size().Height)
	}

	fcell := newFileTableCell(nil, nil)
	fcell.labelText = "some/file.txt"
	fcell.label.Show()
	fr, ok := fcell.CreateRenderer().(*fileTableCellRenderer)
	if !ok {
		t.Fatalf("fileTableCell renderer = %T, want *fileTableCellRenderer", fcell.CreateRenderer())
	}
	fr.Layout(fyne.NewSize(200, 48))
	if y := fcell.label.Position().Y; y <= 0 || y+fcell.label.Size().Height > 48 {
		t.Fatalf("file cell text y=%v height=%v in 48px row, want centred inside", y, fcell.label.Size().Height)
	}

	for rh, want := range map[int]float32{48: 48, 16: 20, 0: 32} {
		gc := newGeneralCell("Status", func() int { return rh })
		if got := gc.CreateRenderer().MinSize().Height; got != want {
			t.Fatalf("generalCell MinSize height for rowHeight %d = %v, want %v", rh, got, want)
		}
	}
	gc := newGeneralCell("some value", nil)
	if got := gc.CreateRenderer().MinSize().Height; got != 32 {
		t.Fatalf("generalCell MinSize height with nil rowHeight = %v, want 32", got)
	}
	gr, ok := gc.CreateRenderer().(*generalCellRenderer)
	if !ok || gr.text == nil {
		t.Fatalf("generalCell renderer = %T, want *generalCellRenderer with text", gc.CreateRenderer())
	}
	gr.Layout(fyne.NewSize(200, 48))
	if y := gr.text.Position().Y; y <= 0 || y+gr.text.Size().Height > 48 {
		t.Fatalf("generalCell text y=%v height=%v in 48px row, want centred inside", y, gr.text.Size().Height)
	}
}
