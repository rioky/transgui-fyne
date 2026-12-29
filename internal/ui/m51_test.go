package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

// TestM51DetailsPaneHiddenWithoutSelection checks the details pane
// shows only while a torrent is selected (updateSelectionButtons is
// the single place selection state changes are funneled through).
func TestM51DetailsPaneHiddenWithoutSelection(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	_ = c.buildDetailsPane()
	if c.detailsPane == nil {
		t.Fatal("buildDetailsPane did not store c.detailsPane")
	}

	c.hasSelection = false
	c.updateSelectionButtons()
	if c.detailsPane.Visible() {
		t.Fatal("details pane visible with no selection, want hidden")
	}
	c.hasSelection = true
	c.updateSelectionButtons()
	if !c.detailsPane.Visible() {
		t.Fatal("details pane hidden with a selection, want visible")
	}
	c.hasSelection = false
	c.updateSelectionButtons()
	if c.detailsPane.Visible() {
		t.Fatal("details pane still visible after deselect, want hidden")
	}
}

// TestM51DetailsSplitOffsetDefaultAndPersisted checks the split
// fraction falls back to the ~340px default and honors a saved value.
func TestM51DetailsSplitOffsetDefaultAndPersisted(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	if got := c.detailsSplitOffset(); got != defaultDetailsOffset {
		t.Fatalf("unset detailsSplitOffset = %v, want default %v", got, defaultDetailsOffset)
	}
	app.Preferences().SetFloat(prefDetailsOffset, 0.7)
	if got := c.detailsSplitOffset(); got != 0.7 {
		t.Fatalf("saved detailsSplitOffset = %v, want 0.7", got)
	}
	for _, bad := range []float64{-1, 0.1, 0.95, 2} {
		app.Preferences().SetFloat(prefDetailsOffset, bad)
		if got := c.detailsSplitOffset(); got != defaultDetailsOffset {
			t.Fatalf("implausible offset %v gave %v, want default %v", bad, got, defaultDetailsOffset)
		}
	}
	// saveDetailsOffset round-trips through the preferences.
	c.detailsSplit = nil
	c.saveDetailsOffset() // nil split: must not panic
}
