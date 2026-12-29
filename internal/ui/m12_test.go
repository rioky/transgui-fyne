package ui

import (
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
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

// With showIcon the icon gets a fixed 20px slot at x=4 and the
// text starts at x=28, whatever glyph is shown; without it the
// text keeps the old x=4 behaviour.
func TestTorrentCellIconFixedSlot(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	cellObj := newTorrentCell()
	cell, ok := cellObj.(*torrentCell)
	if !ok {
		t.Fatalf("newTorrentCell = %T, want *torrentCell", cellObj)
	}
	if cell.icon == nil {
		t.Fatal("newTorrentCell should create an icon")
	}
	cell.showIcon = true
	cell.icon.Text = "⏸"
	cell.text.Text = "ubuntu.iso"
	cell.icon.Refresh()
	cell.text.Refresh()
	r := cell.CreateRenderer().(*torrentCellRenderer)
	r.Refresh()
	if cell.icon.TextSize != headerTextSize() {
		t.Fatalf("icon TextSize = %v, want %v", cell.icon.TextSize, headerTextSize())
	}
	if cell.icon.TextStyle.Bold {
		t.Fatal("icon should not be bold")
	}
	r.Layout(fyne.NewSize(200, 32))
	if cell.icon.Position().X != 4 || cell.icon.Size().Width != 20 {
		t.Fatalf("icon at %v x %v, want x=4 width 20", cell.icon.Position(), cell.icon.Size())
	}
	if cell.text.Position().X != 28 || cell.text.Size().Width != 200-28 {
		t.Fatalf("text at %v x %v, want x=28 width %v", cell.text.Position(), cell.text.Size(), 200-28)
	}
	textH := headerTextHeight(cell.text)
	if got := cell.text.Position().Y; got != (32-textH)/2 {
		t.Fatalf("text Y at 32 = %v, want %v (centred)", got, (32-textH)/2)
	}
	if cell.icon.Position().Y != cell.text.Position().Y {
		t.Fatalf("icon Y = %v, want centred like text (%v)", cell.icon.Position().Y, cell.text.Position().Y)
	}
	// Objects must include the icon immediately before the text
	// (the split-progress second text follows the text).
	objs := r.Objects()
	iconIdx, textIdx := -1, -1
	for i, o := range objs {
		if o == fyne.CanvasObject(cell.icon) {
			iconIdx = i
		}
		if o == fyne.CanvasObject(cell.text) {
			textIdx = i
		}
	}
	if iconIdx < 0 || textIdx != iconIdx+1 {
		t.Fatalf("Objects() = %v, want icon immediately before text", objs)
	}
	// Switching the same template to a non-name column restores x=4.
	cell.showIcon = false
	r.Layout(fyne.NewSize(200, 32))
	if cell.text.Position().X != 4 || cell.text.Size().Width != 200-4 {
		t.Fatalf("text without icon at %v x %v, want x=4 width %v", cell.text.Position(), cell.text.Size(), 200-4)
	}
	if cell.icon.Size().Width != 0 {
		t.Fatalf("hidden icon width = %v, want 0", cell.icon.Size().Width)
	}
}

func TestBuildTableUpdateCellNameSetsIconSlot(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{
		app:             app,
		store:           model.NewStore(),
		visibleColumns:  slices.Clone(defaultVisibleColumns),
		selectedIDs: make(map[int64]bool),
		anchorID: 0,
		selectedRow:     -1,
		rowHeight:       32,
		detailsStatus:   widget.NewLabel(""),
		generalLabel:    widget.NewLabel(""),
		peerTable:       widget.NewTable(func() (int, int) { return 0, 0 }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(widget.TableCellID, fyne.CanvasObject) {}),
		trackerTable:    widget.NewTable(func() (int, int) { return 0, 0 }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(widget.TableCellID, fyne.CanvasObject) {}),
	}
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "ubuntu.iso", Status: model.StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50},
	})
	table := c.buildTable()
	cellObj := newTorrentCell()
	cell, ok := cellObj.(*torrentCell)
	if !ok {
		t.Fatalf("newTorrentCell = %T, want *torrentCell", cellObj)
	}
	table.UpdateCell(widget.TableCellID{Row: 0, Col: 0}, cellObj)
	if !cell.showIcon {
		t.Fatal("name cell should set showIcon")
	}
	if cell.icon.Text != "↓" {
		t.Fatalf("name icon = %q, want %q", cell.icon.Text, "↓")
	}
	if cell.text.Text != "ubuntu.iso" {
		t.Fatalf("name text = %q, want bare %q (no icon prefix)", cell.text.Text, "ubuntu.iso")
	}
	// Reusing the template for the next (status) column must clear it.
	table.UpdateCell(widget.TableCellID{Row: 0, Col: 1}, cellObj)
	if cell.showIcon {
		t.Fatal("status cell should clear showIcon")
	}
	if cell.icon.Text != "" {
		t.Fatalf("status icon = %q, want empty", cell.icon.Text)
	}
}

func TestNameColumnFirstAndSortable(t *testing.T) {
	// The name column is now first (the status icon is drawn inside
	// it, not in a separate column) and its header shows the normal
	// "Name" title, sortable via sortFieldForColumn.
	if _, ok := sortFieldForColumn(colIDName); !ok {
		t.Fatal("name should be sortable")
	}
	if allColumns[0].ID != colIDName {
		t.Fatalf("first column = %s, want name", allColumns[0].ID)
	}
	if allColumns[0].Width != 320 {
		t.Fatalf("name width = %v, want 320", allColumns[0].Width)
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
	if got := c.sidebarFilterButtons[model.FilterAll].text; got != "All (2)" {
		t.Fatalf("FilterAll button = %q, want %q", got, "All (2)")
	}
	if got := c.sidebarFilterButtons[model.FilterDownloading].text; got != "Downloading (1)" {
		t.Fatalf("Downloading button = %q, want %q", got, "Downloading (1)")
	}
	if got := c.sidebarFilterButtons[model.FilterStopped].text; got != "Stopped (1)" {
		t.Fatalf("Stopped button = %q, want %q", got, "Stopped (1)")
	}
	if !c.sidebarFilterButtons[model.FilterAll].selected {
		t.Fatal("selected filter row should be selected")
	}
	if c.sidebarFilterButtons[model.FilterDownloading].selected {
		t.Fatal("unselected filter row should not be selected")
	}
	// Location buttons: All + one dir. Helper text is "<dir> (count)"
	// with empty dir as Unknown.
	if got := sidebarLocationButtonText("/dl", 2, ""); got != "/dl (2)" {
		t.Fatalf("sidebarLocationButtonText(/dl,2) = %q, want /dl (2)", got)
	}
	if got := sidebarLocationButtonText("", 1, ""); got != "Unknown (1)" {
		t.Fatalf("sidebarLocationButtonText(empty,1) = %q, want Unknown (1)", got)
	}
	if got := c.sidebarLocationButtonTexts(); len(got) != 2 || got[0] != "All locations" || got[1] != "/dl (2)" {
		t.Fatalf("location buttons = %v, want [All locations /dl (2)]", got)
	}
	// Clicking a status row sets the filter.
	c.sidebarFilterButtons[model.FilterStopped].Tapped(&fyne.PointEvent{})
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

func TestSidebarFilterHeaderSearchAndSharedScroll(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	defer i18n.SetLanguage(i18n.LangEnglish)
	i18n.SetLanguage(i18n.LangEnglish)
	c := &controller{app: app, store: model.NewStore()}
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
	if c.sidebarSearchEntry() == nil || c.sidebarSearchEntry() != c.sidebarSearch {
		t.Fatal("sidebarSearchEntry should return the sidebar search entry")
	}
	// Top section: Filter header immediately followed by the search
	// entry. Border stores its centre first, so find the top
	// container by direct containment of the search entry.
	var top *fyne.Container
	for _, obj := range panel.(*fyne.Container).Objects {
		if cont, ok := obj.(*fyne.Container); ok {
			for _, child := range cont.Objects {
				if child == fyne.CanvasObject(c.sidebarSearch) {
					top = cont
				}
			}
		}
	}
	if top == nil {
		t.Fatal("no top container contains the sidebar search entry")
	}
	if len(top.Objects) != 2 {
		t.Fatalf("top section objects = %d, want 2 (Filter header + search)", len(top.Objects))
	}
	filterHeader, ok := top.Objects[0].(*sidebarSectionHeader)
	if !ok || filterHeader.text != "Filter:" {
		t.Fatalf("top section first object = %T (%+v), want Filter: section header", top.Objects[0], top.Objects[0])
	}
	if !filterHeader.textObj.TextStyle.Bold {
		t.Fatal("Filter header text should be bold")
	}
	if top.Objects[1] != fyne.CanvasObject(c.sidebarSearch) {
		t.Fatalf("top section second object = %T, want search entry immediately after Filter header", top.Objects[1])
	}
	// Status, Location and Group share one Scroll: the shared
	// content is [Status header, status body, Location header,
	// location box, Group header, group box].
	if c.sidebarLocationScroll == nil || c.sidebarScrollContent == nil {
		t.Fatal("shared sidebar scroll / content not built")
	}
	if c.sidebarLocationScroll.Content != fyne.CanvasObject(c.sidebarScrollContent) {
		t.Fatal("sidebarLocationScroll.Content should be the shared scroll content")
	}
	shared := c.sidebarScrollContent.Objects
	if len(shared) != 6 {
		t.Fatalf("shared scroll objects = %d, want 6 (3 headers + status/location/group boxes)", len(shared))
	}
	if h, ok := shared[0].(*sidebarSectionHeader); !ok || h.text != "Status:" {
		t.Fatalf("shared scroll first object = %T, want Status: section header", shared[0])
	}
	statusBody, ok := shared[1].(*fyne.Container)
	if !ok || len(statusBody.Objects) != len(sidebarFiltersOrder) {
		t.Fatalf("status body = %T with %d objects, want %d status rows", shared[1], len(statusBody.Objects), len(sidebarFiltersOrder))
	}
	for i, f := range sidebarFiltersOrder {
		row, ok := statusBody.Objects[i].(*sidebarStatusRow)
		if !ok || row != c.sidebarFilterButtons[f] {
			t.Fatalf("status body object %d = %T, want status row for %v", i, statusBody.Objects[i], f)
		}
	}
	if h, ok := shared[2].(*sidebarSectionHeader); !ok || h.text != "Location:" {
		t.Fatalf("shared scroll location header = %T, want Location: section header", shared[2])
	}
	if shared[3] != fyne.CanvasObject(c.sidebarLocationBox) {
		t.Fatalf("shared scroll location object = %T, want sidebarLocationBox", shared[3])
	}
	if h, ok := shared[4].(*sidebarSectionHeader); !ok || h.text != "Group:" {
		t.Fatalf("shared scroll group header = %T, want Group: section header", shared[4])
	}
	if shared[5] != fyne.CanvasObject(c.sidebarGroupBox) {
		t.Fatalf("shared scroll last object = %T, want sidebarGroupBox", shared[5])
	}
	// The location box still holds the location rows plus the spacer.
	if len(c.sidebarLocationBox.Objects) != 3 {
		t.Fatalf("sidebarLocationBox objects = %d, want 3 (2 rows + spacer)", len(c.sidebarLocationBox.Objects))
	}
}

func TestSidebarRowAndHeaderHeightFollowsRowHeight(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	cases := []struct {
		name       string
		rowHeight  int
		wantRow    float32
		wantHeader float32
	}{
		{name: "large", rowHeight: 48, wantRow: 48, wantHeader: 48},
		{name: "very compact clamps rows to 20 and headers to 24", rowHeight: 16, wantRow: 20, wantHeader: 24},
		{name: "unset defaults to 32", rowHeight: 0, wantRow: 32, wantHeader: 32},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &controller{app: app, store: model.NewStore(), rowHeight: tc.rowHeight}
			_ = c.buildFilterSidebar()
			if len(c.sidebarFilterButtons) == 0 || len(c.sidebarLocationButtons) == 0 {
				t.Fatal("expected status and location rows")
			}
			for _, f := range sidebarFiltersOrder {
				if got := c.sidebarFilterButtons[f].CreateRenderer().MinSize().Height; got != tc.wantRow {
					t.Fatalf("status row %v MinSize height = %v, want %v", f, got, tc.wantRow)
				}
			}
			if got := c.sidebarLocationButtons[0].CreateRenderer().MinSize().Height; got != tc.wantRow {
				t.Fatalf("location row MinSize height = %v, want %v", got, tc.wantRow)
			}
			header, ok := c.sidebarScrollContent.Objects[0].(*sidebarSectionHeader)
			if !ok {
				t.Fatalf("shared scroll first object = %T, want *sidebarSectionHeader", c.sidebarScrollContent.Objects[0])
			}
			if got := header.CreateRenderer().MinSize().Height; got != tc.wantHeader {
				t.Fatalf("section header MinSize height = %v, want %v", got, tc.wantHeader)
			}
		})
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
	// The delayed app.Quit() runs in a goroutine after 600ms; wait
	// briefly without panicking (the goroutine may still be pending).
	time.Sleep(150 * time.Millisecond)
}
