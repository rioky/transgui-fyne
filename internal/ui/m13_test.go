package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

func TestMainSplitToggleShowFilters(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore(), isMobile: false}
	panel := widget.NewLabel("sidebar")
	c.sidebarPanel = panel
	c.sidebarHolder = container.NewMax()
	c.sidebarHolder.Add(panel)
	c.mainSplit = container.NewHSplit(c.sidebarHolder, widget.NewLabel("table"))
	c.mainSplit.Offset = 0.2
	if c.mainSplit.Offset != 0.2 {
		t.Fatalf("initial offset = %v, want 0.2", c.mainSplit.Offset)
	}
	// Toggle off: holder emptied, offset 0.
	c.showFilters = true
	c.toggleShowFilters()
	if c.showFilters {
		t.Fatal("toggle should hide filters")
	}
	if c.mainSplit.Offset != 0 {
		t.Fatalf("offset after hide = %v, want 0", c.mainSplit.Offset)
	}
	if len(c.sidebarHolder.Objects) != 0 {
		t.Fatalf("sidebarHolder objects after hide = %d, want 0", len(c.sidebarHolder.Objects))
	}
	// Toggle on: panel restored, offset 0.2.
	c.toggleShowFilters()
	if !c.showFilters {
		t.Fatal("toggle should show filters")
	}
	if c.mainSplit.Offset != 0.2 {
		t.Fatalf("offset after show = %v, want 0.2", c.mainSplit.Offset)
	}
	if len(c.sidebarHolder.Objects) != 1 {
		t.Fatalf("sidebarHolder objects after show = %d, want 1", len(c.sidebarHolder.Objects))
	}
}

func TestSidebarLongLocationButtonText(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore()}
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "a", Status: model.StatusStopped, SizeWhenDone: 100, LeftUntilDone: 100, DownloadDir: "/very/long/download/directory/path"},
	})
	c.store.UpdateDownloadDirs([]model.Torrent{{ID: 1, DownloadDir: "/very/long/download/directory/path"}})
	_ = c.buildFilterSidebar()
	texts := c.sidebarLocationButtonTexts()
	if len(texts) != 2 || texts[1] != "/very/long/download/directory/path (1)" {
		t.Fatalf("long location buttons = %v", texts)
	}
	// The location buttons live in a VBox inside HScroll/VScroll:
	// verify the box is non-empty (horizontal scroll is provided
	// by the wrapping scroll containers in buildFilterSidebar).
	if len(c.sidebarLocationBox.Objects) != 2 {
		t.Fatalf("sidebarLocationBox objects = %d, want 2", len(c.sidebarLocationBox.Objects))
	}
}

func TestSettingsTabBuildersDoNotPanic(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore(), client: rpc.NewClient("http://127.0.0.1:9/transmission/rpc", "", "")}
	// Connection tab: profile form with Save button, no dialog.
	if obj := c.buildConnectionSettings(); obj == nil {
		t.Fatal("buildConnectionSettings returned nil")
	}
	// Server tab: async SessionGet fails against the dummy client;
	// building must not panic.
	if obj := c.buildServerSettingsContent(); obj == nil {
		t.Fatal("buildServerSettingsContent returned nil")
	}
	// Appearance tab: theme + row-height only, no Columns button.
	if obj := c.buildAppearanceContent(); obj == nil {
		t.Fatal("buildAppearanceContent returned nil")
	}
	var _ fyne.CanvasObject
}
