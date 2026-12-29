package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

// TestM52SelectionFollowsTorrentAfterResort guards the id-based
// selection: when a poll re-sorts the view by progress, the
// highlight must move with the selected torrent instead of staying
// on the row number it occupied before the re-sort.
func TestM52SelectionFollowsTorrentAfterResort(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.rowHeight = 32
	c.client = rpc.NewClient("http://127.0.0.1:1/transmission/rpc", "", "")
	// Progress desc: c (90%) first, then b (50%), then a (10%).
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "a", Status: model.StatusDownloading, SizeWhenDone: 1000, LeftUntilDone: 900},
		{ID: 2, Name: "b", Status: model.StatusDownloading, SizeWhenDone: 1000, LeftUntilDone: 500},
		{ID: 3, Name: "c", Status: model.StatusDownloading, SizeWhenDone: 1000, LeftUntilDone: 100},
	})
	c.store.SetSort(model.SortByProgress, true)
	if tor, ok := c.store.TorrentAt(2); !ok || tor.ID != 1 {
		t.Fatalf("precondition: row 2 = %+v, want torrent id 1", tor)
	}
	_ = c.buildDetailsPane()
	table := c.buildTable()
	c.table = table
	w.SetContent(table)
	w.Resize(fyne.NewSize(1400, 900))

	table.Select(widget.TableCellID{Row: 2, Col: 0})
	if !c.hasSelection || c.selectedID != 1 || c.primaryRow() != 2 {
		t.Fatalf("after select: has=%v id=%d primaryRow=%d, want true/1/2", c.hasSelection, c.selectedID, c.primaryRow())
	}

	// Poll: torrent a jumps to 95% progress and moves to row 0.
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "a", Status: model.StatusDownloading, SizeWhenDone: 1000, LeftUntilDone: 50},
		{ID: 2, Name: "b", Status: model.StatusDownloading, SizeWhenDone: 1000, LeftUntilDone: 500},
		{ID: 3, Name: "c", Status: model.StatusDownloading, SizeWhenDone: 1000, LeftUntilDone: 100},
	})
	if tor, ok := c.store.TorrentAt(0); !ok || tor.ID != 1 {
		t.Fatalf("precondition: row 0 after poll = %+v, want torrent id 1", tor)
	}
	// pollOnce calls syncSelectedRow before table.Refresh.
	c.syncSelectedRow()
	if c.selectedRow != 0 || c.primaryRow() != 0 {
		t.Fatalf("after resort: selectedRow=%d primaryRow=%d, want 0", c.selectedRow, c.primaryRow())
	}
	if !c.selectedIDs[1] || len(c.selectedIDs) != 1 {
		t.Fatalf("selectedIDs = %v, want only {1}", c.selectedIDs)
	}
	if ids := c.selectedTorrentIDs(); len(ids) != 1 || ids[0] != 1 {
		t.Fatalf("selectedTorrentIDs = %v, want [1]", ids)
	}
}
