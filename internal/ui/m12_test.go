package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

func TestTorrentCellTextCentred(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	cellObj := newTorrentCell()
	cell, ok := cellObj.(*torrentCell)
	if !ok {
		t.Fatalf("newTorrentCell = %T, want *torrentCell", cellObj)
	}
	cell.text.Text = "ubuntu.iso"
	cell.text.Refresh()
	r := cell.CreateRenderer().(*torrentCellRenderer)
	// Row height 32: text is centred vertically, padded 4px left,
	// background fills the whole cell.
	r.Layout(fyne.NewSize(200, 32))
	if cell.text.Position().X != 4 {
		t.Fatalf("text X = %v, want 4", cell.text.Position().X)
	}
	if got := cell.bg.Size(); got.Width != 200 || got.Height != 32 {
		t.Fatalf("bg size = %v, want 200x32", got)
	}
	textH := headerTextHeight(cell.text)
	if got := cell.text.Position().Y; got != (32-textH)/2 {
		t.Fatalf("text Y at 32 = %v, want %v (centred)", got, (32-textH)/2)
	}
	// Row height 16: text height is clamped to the cell height, so
	// Y is 0 and the text does not overflow the row.
	r.Layout(fyne.NewSize(200, 16))
	if got := cell.text.Size().Height; got != 16 {
		t.Fatalf("text height at row 16 = %v, want 16 (clamped)", got)
	}
	if got := cell.text.Position().Y; got != 0 {
		t.Fatalf("text Y at 16 = %v, want 0", got)
	}
	if got := cell.text.Position().X; got != 4 {
		t.Fatalf("text X at 16 = %v, want 4", got)
	}
}

func TestIconHeaderEmpty(t *testing.T) {
	// UpdateHeader sets "" for colIDIcon; verify via column defs that
	// icon is non-sortable and first, and that the header path uses
	// the empty-text branch (checked by code inspection in buildTable).
	if _, ok := sortFieldForColumn(colIDIcon); ok {
		t.Fatal("icon should be non-sortable")
	}
	if allColumns[0].ID != colIDIcon {
		t.Fatalf("first column = %s, want icon", allColumns[0].ID)
	}
}

func TestSidebarStatusButtonsAndLocations(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore()}
	// Two torrents: one downloading, one stopped, both in same dir.
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "a", Status: model.StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50, DownloadDir: "/dl"},
		{ID: 2, Name: "b", Status: model.StatusStopped, SizeWhenDone: 100, LeftUntilDone: 100, DownloadDir: "/dl"},
	})
	c.store.UpdateDownloadDirs([]model.Torrent{
		{ID: 1, DownloadDir: "/dl"},
		{ID: 2, DownloadDir: "/dl"},
	})
	panel := c.buildFilterSidebar()
	if panel == nil {
		t.Fatal("buildFilterSidebar returned nil")
	}
	if len(c.sidebarFilterButtons) != len(sidebarFiltersOrder) {
		t.Fatalf("sidebar filter buttons = %d, want %d", len(c.sidebarFilterButtons), len(sidebarFiltersOrder))
	}
	c.refreshFilterSidebar()
	if got := c.sidebarFilterButtons[model.FilterAll].Text; got != "All (2)" {
		t.Fatalf("FilterAll button = %q, want %q", got, "All (2)")
	}
	if got := c.sidebarFilterButtons[model.FilterDownloading].Text; got != "Downloading (1)" {
		t.Fatalf("Downloading button = %q, want %q", got, "Downloading (1)")
	}
	if got := c.sidebarFilterButtons[model.FilterStopped].Text; got != "Stopped (1)" {
		t.Fatalf("Stopped button = %q, want %q", got, "Stopped (1)")
	}
	if c.sidebarFilterButtons[model.FilterAll].Importance != widget.HighImportance {
		t.Fatal("selected filter button should be HighImportance")
	}
	if c.sidebarFilterButtons[model.FilterDownloading].Importance != widget.LowImportance {
		t.Fatal("unselected filter button should be LowImportance")
	}
	// Location buttons: All + one dir. Helper text is "<dir> (count)"
	// with empty dir as Unknown.
	if got := sidebarLocationButtonText("/dl", 2); got != "/dl (2)" {
		t.Fatalf("sidebarLocationButtonText(/dl,2) = %q, want /dl (2)", got)
	}
	if got := sidebarLocationButtonText("", 1); got != "Unknown (1)" {
		t.Fatalf("sidebarLocationButtonText(empty,1) = %q, want Unknown (1)", got)
	}
	if got := c.sidebarLocationButtonTexts(); len(got) != 2 || got[0] != "All locations" || got[1] != "/dl (2)" {
		t.Fatalf("location buttons = %v, want [All locations /dl (2)]", got)
	}
	// Clicking a status button sets the filter.
	c.sidebarFilterButtons[model.FilterStopped].OnTapped()
	if c.store.Filter() != model.FilterStopped {
		t.Fatalf("after Stopped tap filter = %v, want Stopped", c.store.Filter())
	}
	// Clicking a location row sets the location filter.
	c.sidebarLocationButtons[1].Tapped(&fyne.PointEvent{})
	if c.store.Location() != "/dl" {
		t.Fatalf("location after /dl tap = %q, want /dl", c.store.Location())
	}
	c.sidebarLocationButtons[0].Tapped(&fyne.PointEvent{})
	if c.store.Location() != "" {
		t.Fatalf("location after All tap = %q, want empty", c.store.Location())
	}
}

func TestSidebarLocationUnknown(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore()}
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "a", Status: model.StatusStopped, SizeWhenDone: 100, LeftUntilDone: 100},
	})
	// Mark downloadDirs known (UpdateDownloadDirs sets the flag
	// even for an empty dir) so the unknown location is listed.
	c.store.UpdateDownloadDirs([]model.Torrent{{ID: 1}})
	_ = c.buildFilterSidebar()
	if got := c.sidebarLocationButtonTexts(); len(got) != 2 || got[1] != "Unknown (1)" {
		t.Fatalf("location buttons = %v, want [All locations Unknown (1)]", got)
	}
	c.sidebarLocationButtons[1].Tapped(&fyne.PointEvent{})
	if c.store.Location() != model.LocationUnknown {
		t.Fatalf("unknown location filter = %q, want LocationUnknown", c.store.Location())
	}
}

func TestQuitFromTraySetsQuittingAndClearsTray(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	fake := &fakeDesktopApp{App: app}
	w := app.NewWindow("test")
	defer w.Close()
	c := &controller{app: fake, window: w}
	c.quitFromTray()
	if !c.quitting {
		t.Fatal("quitFromTray should set quitting")
	}
	if fake.menuCalls != 1 || fake.iconCalls != 1 {
		t.Fatalf("menuCalls=%d iconCalls=%d, want 1 each", fake.menuCalls, fake.iconCalls)
	}
	// The delayed app.Quit() runs in a goroutine after 80ms; wait
	// for it to fire without panicking.
	time.Sleep(150 * time.Millisecond)
}
