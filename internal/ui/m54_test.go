package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

// TestM54SidebarGroupRowsAndCollapse checks the Group section lists
// "All groups" plus each group with counts, tapping a row filters
// the store, and toggleSidebarSection hides/shows a section body.
func TestM54SidebarGroupRowsAndCollapse(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	defer i18n.SetLanguage(i18n.LangEnglish)
	i18n.SetLanguage(i18n.LangEnglish)
	c := &controller{app: app, store: model.NewStore()}
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "a", Status: model.StatusDownloading, Group: "movies"},
		{ID: 2, Name: "b", Status: model.StatusStopped, Group: "movies"},
		{ID: 3, Name: "c", Status: model.StatusStopped},
	})
	_ = c.buildFilterSidebar()
	if got := c.sidebarGroupButtonTexts(); len(got) != 3 || got[0] != "All groups" || got[1] != "No group (1)" || got[2] != "movies (2)" {
		t.Fatalf("group buttons = %v, want [All groups No group (1) movies (2)]", got)
	}
	c.sidebarGroupButtons[2].Tapped(&fyne.PointEvent{})
	if c.store.Group() != "movies" || c.store.ViewLen() != 2 {
		t.Fatalf("after movies tap group=%q len=%d, want movies/2", c.store.Group(), c.store.ViewLen())
	}
	c.sidebarGroupButtons[0].Tapped(&fyne.PointEvent{})
	if c.store.Group() != "" {
		t.Fatalf("after All tap group=%q, want empty", c.store.Group())
	}
	c.toggleSidebarSection(c.sidebarGroupBox)
	if c.sidebarGroupBox.Visible() {
		t.Fatal("toggleSidebarSection should hide the group box")
	}
	c.toggleSidebarSection(c.sidebarGroupBox)
	if !c.sidebarGroupBox.Visible() {
		t.Fatal("second toggleSidebarSection should show the group box")
	}
}

// TestM54GroupEditorPopulate checks the Groups editor prefills from
// a BandwidthGroup and that the desktop torrent grid uses two columns.
func TestM54GroupEditorPopulate(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app}
	editor := c.buildGeneralEditor()
	vbox, ok := editor.(*fyne.Container)
	if !ok || len(vbox.Objects) != 2 {
		t.Fatalf("editor = %T with %d objects, want header+panel", editor, len(vbox.Objects))
	}
	panel, ok := vbox.Objects[1].(*fyne.Container)
	if !ok {
		t.Fatalf("torrent panel = %T, want container", vbox.Objects[1])
	}
	if _, ok := panel.Layout.(cappedWidthLayout); !ok {
		t.Fatal("torrent panel layout is not cappedWidthLayout")
	}
	// The capped panel's child is the VBox whose first object is
	// the two-column field grid.
	child, ok := panel.Objects[0].(*fyne.Container)
	if !ok {
		t.Fatalf("capped panel child = %T, want container", panel.Objects[0])
	}
	grid, ok := child.Objects[0].(*fyne.Container)
	if !ok || grid.Layout == nil {
		t.Fatalf("first torrent panel object = %T, want grid container", child.Objects[0])
	}
	if len(child.Objects[0].(*fyne.Container).Objects) != 12 {
		t.Fatalf("torrent grid has %d cells, want 12 (speeds, limits, peer+group, modes)", len(child.Objects[0].(*fyne.Container).Objects))
	}
	if grid, ok := child.Objects[0].(*fyne.Container); ok && grid.Layout == nil {
		t.Fatal("torrent grid layout is nil")
	}
	// The groups editor now lives in the Server settings tab.
	groupsEditor := c.buildGroupEditor()
	gvbox, ok := groupsEditor.(*fyne.Container)
	if !ok || len(gvbox.Objects) != 2 {
		t.Fatalf("groups editor = %T with %d objects, want header+panel", groupsEditor, len(gvbox.Objects))
	}
	c.populateGroupEditor(&model.BandwidthGroup{
		Name: "movies", SpeedLimitDown: 100, SpeedLimitDownEnabled: true,
		SpeedLimitUp: 50, SpeedLimitUpEnabled: false, HonorsSessionLimits: true,
	})
	if c.groupDownEntry.Text != "100" || !c.groupDownEnabled.Checked || c.groupUpEntry.Text != "50" || c.groupUpEnabled.Checked || !c.groupHonors.Checked {
		t.Fatalf("group editor prefill wrong: down=%q %v up=%q %v honors=%v",
			c.groupDownEntry.Text, c.groupDownEnabled.Checked, c.groupUpEntry.Text, c.groupUpEnabled.Checked, c.groupHonors.Checked)
	}
	c.populateGroupEditor(nil)
	if c.groupDownEntry.Text != "" || c.groupDownEnabled.Checked || c.groupUpEntry.Text != "" {
		t.Fatal("populateGroupEditor(nil) should clear the fields")
	}
}

// TestM54WindowSizePersistence checks saveWindowSize writes the
// root content size to preferences and loadSettings restores it
// (falling back to 1200x800 when unset).
func TestM54WindowSizePersistence(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, windowWidth: 1200, windowHeight: 800}
	c.rootContent = widget.NewLabel("root")
	c.rootContent.Resize(fyne.NewSize(1024, 640))
	c.saveWindowSize()
	if got := app.Preferences().Int(prefWindowWidth); got != 1024 {
		t.Fatalf("saved width = %d, want 1024", got)
	}
	if got := app.Preferences().Int(prefWindowHeight); got != 640 {
		t.Fatalf("saved height = %d, want 640", got)
	}
	restored := &controller{app: app}
	restored.loadSettings()
	if restored.windowWidth != 1024 || restored.windowHeight != 640 {
		t.Fatalf("restored window = %dx%d, want 1024x640", restored.windowWidth, restored.windowHeight)
	}
	app2 := test.NewApp()
	defer app2.Quit()
	fresh := &controller{app: app2}
	fresh.loadSettings()
	if fresh.windowWidth != 1200 || fresh.windowHeight != 800 {
		t.Fatalf("fresh window = %dx%d, want 1200x800", fresh.windowWidth, fresh.windowHeight)
	}
}
