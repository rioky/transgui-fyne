package ui

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

// TestM59RightClickKeepsMultiSelection checks that right-clicking a
// member of a multi-selection keeps the whole group (so the context
// menu acts on all of them) and only moves the primary, while
// right-clicking an unselected row collapses to that one torrent.
func TestM59RightClickKeepsMultiSelection(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.rowHeight = 32
	var torrents []model.Torrent
	for i := 0; i < 5; i++ {
		torrents = append(torrents, model.Torrent{
			ID: int64(i + 1), Name: fmt.Sprintf("t-%d", i+1), Status: model.StatusDownloading,
			SizeWhenDone: 1000, LeftUntilDone: 500,
		})
	}
	c.store.ApplySnapshot(torrents)
	_ = c.buildDetailsPane()
	table := c.buildTable()
	c.table = table
	holder := container.NewMax(makeTableWithOverlayForRowHeight(c, table))
	inner := holder.Objects[0].(*container.ThemeOverride).Content.(*fyne.Container)
	overlay := inner.Objects[1].(*tableContextOverlay)
	w.SetContent(holder)
	w.Resize(fyne.NewSize(1200, 800))
	table.Refresh()

	// Ctrl+click rows 1 and 3 (ids 1 and 3).
	table.Select(widget.TableCellID{Row: 0, Col: 0})
	c.pendingModifiers = fyne.KeyModifierControl
	table.Select(widget.TableCellID{Row: 2, Col: 0})
	if len(c.selectedIDs) != 2 || !c.selectedIDs[1] || !c.selectedIDs[3] {
		t.Fatalf("setup selection = %v, want {1, 3}", c.selectedIDs)
	}

	// Right-click row 3 (index 2): group kept, primary moves to id 3.
	overlay.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{
			Position:         fyne.NewPos(100, 2*32+1),
			AbsolutePosition: fyne.NewPos(100, 2*32+1+32),
		},
		Button: desktop.MouseButtonSecondary,
	})
	if len(c.selectedIDs) != 2 || !c.selectedIDs[1] || !c.selectedIDs[3] {
		t.Errorf("right-click on selected row reset group: %v, want {1, 3}", c.selectedIDs)
	}
	if c.selectedID != 3 {
		t.Errorf("selectedID = %d, want 3", c.selectedID)
	}

	// Right-click row 5 (index 4): collapses to id 5 alone.
	overlay.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{
			Position:         fyne.NewPos(100, 4*32+1),
			AbsolutePosition: fyne.NewPos(100, 4*32+1+32),
		},
		Button: desktop.MouseButtonSecondary,
	})
	if len(c.selectedIDs) != 1 || !c.selectedIDs[5] {
		t.Errorf("right-click on unselected row = %v, want {5}", c.selectedIDs)
	}
}
