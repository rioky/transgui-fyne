package ui

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

// TestArrowKeySelectsWithoutSecondScroll guards the keyboard-focus
// lag fix: Table.TypedKey already ScrollTo's the highlight into
// view, so OnHighlighted must select the row through
// OnUnselected/OnSelected instead of table.Select, which would
// ScrollTo a second time (four full cell sweeps per arrow press).
func TestArrowKeySelectsWithoutSecondScroll(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.rowHeight = 32
	c.client = rpc.NewClient("http://127.0.0.1:1/transmission/rpc", "", "")
	var torrents []model.Torrent
	for i := 0; i < 1745; i++ {
		torrents = append(torrents, model.Torrent{
			ID: int64(i + 1), Name: fmt.Sprintf("torrent-%d", i), Status: model.StatusDownloading,
			SizeWhenDone: 1000, LeftUntilDone: int64(1000 - (i*137)%1000),
			DownSpeed: int64(i * 100), UpSpeed: int64(i * 50),
		})
	}
	c.store.ApplySnapshot(torrents)
	_ = c.buildDetailsPane()
	table := c.buildTable()
	c.table = table
	calls := 0
	orig := table.UpdateCell
	table.UpdateCell = func(id widget.TableCellID, obj fyne.CanvasObject) {
		calls++
		orig(id, obj)
	}
	content := makeTableWithOverlayForRowHeight(c, table)
	w.SetContent(content)
	w.Resize(fyne.NewSize(1400, 900))
	table.Refresh()

	table.Select(widget.TableCellID{Row: 0, Col: 0})
	if !c.hasSelection || c.selectedRow != 0 {
		t.Fatalf("initial select: hasSelection=%v selectedRow=%d, want row 0", c.hasSelection, c.selectedRow)
	}
	calls = 0
	table.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if !c.hasSelection || c.selectedRow != 1 {
		t.Fatalf("after Down: hasSelection=%v selectedRow=%d, want row 1", c.hasSelection, c.selectedRow)
	}
	if !c.selectedIDs[2] || c.selectedIDs[1] {
		t.Fatalf("selectedIDs=%v, want only torrent id 2 (row 1)", c.selectedIDs)
	}
	// Two full sweeps (224 UpdateCell each) plus a handful of
	// RefreshItem calls; the old table.Select path took ~914.
	if calls >= 600 {
		t.Fatalf("Down UpdateCell calls=%d, want < 600 (no second ScrollTo)", calls)
	}
}
