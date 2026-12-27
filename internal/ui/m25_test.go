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

func TestM25TablePageStep(t *testing.T) {
	cases := []struct {
		viewport float32
		header   int
		row      int
		want     int
	}{
		{800, 32, 32, 24}, // (800-32)/32
		{800, 32, 0, 24},  // rowHeight falls back to 32
		{100, 32, 32, 2},  // (100-32)/32
		{64, 32, 32, 1},   // one data row fits
		{32, 32, 32, 1},   // only the header fits: at least one
		{0, 32, 32, 1},    // not laid out yet: at least one
		{800, 20, 16, 48}, // small rows, short header
		{800, -1, 32, 25}, // negative header clamped to 0
	}
	for _, tc := range cases {
		if got := tablePageStep(tc.viewport, tc.header, tc.row); got != tc.want {
			t.Fatalf("tablePageStep(%v, %d, %d) = %d, want %d", tc.viewport, tc.header, tc.row, got, tc.want)
		}
	}
}

func TestM25OverlayPageKeysMoveSelection(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	c := &controller{
		app:           app,
		store:         model.NewStore(),
		selectedRows:  make(map[int]bool),
		anchorRow:     -1,
		selectedRow:   -1,
		rowHeight:     32,
		detailsStatus: widget.NewLabel(""),
		generalLabel:  widget.NewLabel(""),
		peerTable:     widget.NewTable(func() (int, int) { return 0, 0 }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(widget.TableCellID, fyne.CanvasObject) {}),
		trackerTable:  widget.NewTable(func() (int, int) { return 0, 0 }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(widget.TableCellID, fyne.CanvasObject) {}),
		client:        rpc.NewClient("http://127.0.0.1:1/transmission/rpc", "", ""),
	}
	all := make([]model.Torrent, 0, 100)
	for i := 1; i <= 100; i++ {
		all = append(all, model.Torrent{ID: int64(i), Name: fmt.Sprintf("t%d", i)})
	}
	c.store.ApplySnapshot(all)
	if c.store.ViewLen() != 100 {
		t.Fatalf("ViewLen = %d, want 100", c.store.ViewLen())
	}
	table := c.buildTable()
	// 800px viewport, 32px header, 32px rows: a page is 24 rows.
	table.Resize(fyne.NewSize(1200, 800))
	overlay := &tableContextOverlay{ctrl: c, table: table, headerHeight: 32}
	overlay.ExtendBaseWidget(overlay)

	key := func(name fyne.KeyName) {
		overlay.TypedKey(&fyne.KeyEvent{Name: name})
	}
	if c.selectedRow != -1 {
		t.Fatalf("initial selectedRow = %d, want -1", c.selectedRow)
	}
	key(fyne.KeyPageDown)
	if c.selectedRow != 24 || !c.hasSelection || !c.selectedRows[24] {
		t.Fatalf("PageDown from no selection: selectedRow=%d has=%v rows=%v, want 24", c.selectedRow, c.hasSelection, c.selectedRows)
	}
	key(fyne.KeyPageDown)
	if c.selectedRow != 48 {
		t.Fatalf("second PageDown: selectedRow = %d, want 48", c.selectedRow)
	}
	key(fyne.KeyPageUp)
	if c.selectedRow != 24 {
		t.Fatalf("PageUp: selectedRow = %d, want 24", c.selectedRow)
	}
	key(fyne.KeyHome)
	if c.selectedRow != 0 {
		t.Fatalf("Home: selectedRow = %d, want 0", c.selectedRow)
	}
	key(fyne.KeyEnd)
	if c.selectedRow != 99 {
		t.Fatalf("End: selectedRow = %d, want 99", c.selectedRow)
	}
	// Clamped at the edges.
	key(fyne.KeyPageDown)
	if c.selectedRow != 99 {
		t.Fatalf("PageDown at last row: selectedRow = %d, want 99", c.selectedRow)
	}
	key(fyne.KeyPageUp)
	if c.selectedRow != 75 {
		t.Fatalf("PageUp from last row: selectedRow = %d, want 75", c.selectedRow)
	}
	// Other keys still delegate to the Table (Down moves by one).
	key(fyne.KeyDown)
	if c.selectedRow != 76 {
		t.Fatalf("Down after PageUp: selectedRow = %d, want 76", c.selectedRow)
	}
}

func TestM25OverlayPageKeysOnEmptyStore(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{
		app:           app,
		store:         model.NewStore(),
		selectedRows:  make(map[int]bool),
		anchorRow:     -1,
		selectedRow:   -1,
		rowHeight:     32,
		detailsStatus: widget.NewLabel(""),
		client:        rpc.NewClient("http://127.0.0.1:1/transmission/rpc", "", ""),
	}
	table := c.buildTable()
	table.Resize(fyne.NewSize(1200, 800))
	overlay := &tableContextOverlay{ctrl: c, table: table, headerHeight: 32}
	overlay.ExtendBaseWidget(overlay)
	for _, name := range []fyne.KeyName{fyne.KeyPageDown, fyne.KeyPageUp, fyne.KeyHome, fyne.KeyEnd} {
		overlay.TypedKey(&fyne.KeyEvent{Name: name}) // must not panic
	}
	if c.hasSelection || c.selectedRow != -1 {
		t.Fatalf("empty store page keys: selectedRow=%d has=%v, want -1/false", c.selectedRow, c.hasSelection)
	}
}

func TestM25SidebarLocationTooltipFullPath(t *testing.T) {
	if got := sidebarLocationTooltip("/home/user/Downloads"); got != "/home/user/Downloads" {
		t.Fatalf("tooltip = %q, want full path", got)
	}
	if got := sidebarLocationTooltip(""); got != "" {
		t.Fatalf("tooltip(empty) = %q, want \"\"", got)
	}
	if got := sidebarLocationTooltip("   "); got != "" {
		t.Fatalf("tooltip(blank) = %q, want \"\"", got)
	}

	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore(), serverDownloadDir: "/home/user/Downloads"}
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "a", Status: model.StatusDownloading, DownloadDir: "/home/user/Downloads"},
		{ID: 2, Name: "b", Status: model.StatusStopped, DownloadDir: "/home/user/Downloads/Torrents"},
	})
	c.store.UpdateDownloadDirs([]model.Torrent{
		{ID: 1, DownloadDir: "/home/user/Downloads"},
		{ID: 2, DownloadDir: "/home/user/Downloads/Torrents"},
	})
	_ = c.buildFilterSidebar()
	byLoc := make(map[string]*sidebarLocationRow, len(c.sidebarLocationButtons))
	for _, row := range c.sidebarLocationButtons {
		byLoc[row.loc] = row
	}
	if row := byLoc[""]; row == nil || row.tooltip != "" {
		t.Fatalf("All row = %+v, want present with empty tooltip", row)
	}
	if row := byLoc["/home/user/Downloads"]; row == nil || row.text != "Downloads (1)" || row.tooltip != "/home/user/Downloads" {
		t.Fatalf("default row text=%q tooltip=%q, want shortened text with full-path tooltip", row.text, row.tooltip)
	}
	if row := byLoc["/home/user/Downloads/Torrents"]; row == nil || row.text != "Torrents (1)" || row.tooltip != "/home/user/Downloads/Torrents" {
		t.Fatalf("subdir row text=%q tooltip=%q, want shortened text with full-path tooltip", row.text, row.tooltip)
	}
}
