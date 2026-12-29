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

// m33Controller builds a controller with n view torrents (IDs
// 1..n) and a real table, following the m25/m28 test setup, so
// selectAllRows exercises the loadDetails / table.Refresh paths.
func m33Controller(t *testing.T, n int) *controller {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)
	c := &controller{
		app:           app,
		store:         model.NewStore(),
		selectedIDs: make(map[int64]bool),
		anchorID: 0,
		selectedRow:   -1,
		rowHeight:     32,
		detailsStatus: widget.NewLabel(""),
		generalLabel:  widget.NewLabel(""),
		peerTable:     widget.NewTable(func() (int, int) { return 0, 0 }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(widget.TableCellID, fyne.CanvasObject) {}),
		trackerTable:  widget.NewTable(func() (int, int) { return 0, 0 }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(widget.TableCellID, fyne.CanvasObject) {}),
		client:        rpc.NewClient("http://127.0.0.1:1/transmission/rpc", "", ""),
	}
	if n > 0 {
		all := make([]model.Torrent, 0, n)
		for i := 1; i <= n; i++ {
			all = append(all, model.Torrent{ID: int64(i), Name: fmt.Sprintf("t%d", i)})
		}
		c.store.ApplySnapshot(all)
	}
	if c.store.ViewLen() != n {
		t.Fatalf("ViewLen = %d, want %d", c.store.ViewLen(), n)
	}
	c.table = c.buildTable()
	return c
}

func m33AssertAllRowsSelected(t *testing.T, c *controller, n int) {
	t.Helper()
	if len(c.selectedIDs) != n {
		t.Fatalf("len(selectedIDs) = %d, want %d (%v)", len(c.selectedIDs), n, c.selectedIDs)
	}
	for id := int64(1); id <= int64(n); id++ {
		if !c.selectedIDs[id] {
			t.Fatalf("selectedIDs missing torrent id %d: %v", id, c.selectedIDs)
		}
	}
}

func TestM33SelectAllRowsNoPrimary(t *testing.T) {
	c := m33Controller(t, 5)
	c.selectedIDs[3] = true // stale partial selection must be replaced

	c.selectAllRows()

	m33AssertAllRowsSelected(t, c, 5)
	if !c.hasSelection || c.selectedRow != 0 || c.selectedID != 1 {
		t.Fatalf("primary = has:%v row:%d id:%d, want has:true row:0 id:1", c.hasSelection, c.selectedRow, c.selectedID)
	}
	if c.anchorID != 1 {
		t.Fatalf("anchorID = %d, want 1 (no valid anchor)", c.anchorID)
	}
}

func TestM33SelectAllRowsKeepsPrimary(t *testing.T) {
	c := m33Controller(t, 5)
	c.hasSelection = true
	c.selectedRow = 3
	c.selectedID = 4
	c.anchorID = 4
	c.selectedIDs[4] = true

	c.selectAllRows()

	m33AssertAllRowsSelected(t, c, 5)
	if !c.hasSelection || c.selectedRow != 3 || c.selectedID != 4 {
		t.Fatalf("primary = has:%v row:%d id:%d, want has:true row:3 id:4 (kept)", c.hasSelection, c.selectedRow, c.selectedID)
	}
	if c.anchorID != 4 {
		t.Fatalf("anchorID = %d, want 4 (kept)", c.anchorID)
	}
}

func TestM33SelectAllRowsEmptyAndNilStore(t *testing.T) {
	c := m33Controller(t, 0)
	c.selectAllRows() // must not panic
	if c.hasSelection || c.selectedRow != -1 || len(c.selectedIDs) != 0 || c.anchorID != 0 {
		t.Fatalf("empty store: has:%v row:%d ids:%v anchor:%d, want no-op", c.hasSelection, c.selectedRow, c.selectedIDs, c.anchorID)
	}

	// Nil store: no-op, no panic.
	nilStore := &controller{selectedIDs: make(map[int64]bool), anchorID: 0, selectedRow: -1}
	nilStore.selectAllRows()
	if nilStore.hasSelection || nilStore.selectedRow != -1 || len(nilStore.selectedIDs) != 0 {
		t.Fatalf("nil store: has:%v row:%d ids:%v, want no-op", nilStore.hasSelection, nilStore.selectedRow, nilStore.selectedIDs)
	}
}

func TestM33OverlayCtrlASelectsAll(t *testing.T) {
	c := m33Controller(t, 5)
	overlay := &tableContextOverlay{ctrl: c, table: c.table, headerHeight: 32}
	overlay.ExtendBaseWidget(overlay)

	// Plain KeyA delegates to the Table and selects nothing.
	overlay.TypedKey(&fyne.KeyEvent{Name: fyne.KeyA})
	if c.hasSelection || c.selectedRow != -1 || len(c.selectedIDs) != 0 {
		t.Fatalf("plain KeyA: has:%v row:%d ids:%v, want no selection", c.hasSelection, c.selectedRow, c.selectedIDs)
	}

	// Ctrl+A (driver-reported as ShortcutSelectAll) selects every
	// row and makes row 0 the primary.
	overlay.TypedShortcut(&fyne.ShortcutSelectAll{})
	m33AssertAllRowsSelected(t, c, 5)
	if !c.hasSelection || c.selectedRow != 0 || c.selectedID != 1 {
		t.Fatalf("Ctrl+A: primary = has:%v row:%d id:%d, want has:true row:0 id:1", c.hasSelection, c.selectedRow, c.selectedID)
	}
	if c.anchorID != 1 {
		t.Fatalf("Ctrl+A: anchorID = %d, want 1", c.anchorID)
	}

	// With a primary on another row, Ctrl+A keeps it.
	c.hasSelection = true
	c.selectedRow = 2
	c.selectedID = 3
	c.anchorID = 3
	overlay.TypedShortcut(&fyne.ShortcutSelectAll{})
	m33AssertAllRowsSelected(t, c, 5)
	if c.selectedRow != 2 || c.selectedID != 3 {
		t.Fatalf("Ctrl+A with primary: row:%d id:%d, want row:2 id:3 (kept)", c.selectedRow, c.selectedID)
	}
	if c.anchorID != 3 {
		t.Fatalf("Ctrl+A with primary: anchorID = %d, want 3 (kept)", c.anchorID)
	}
}
