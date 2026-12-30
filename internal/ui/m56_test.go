package ui

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

// TestM56ScrollStaysOnClick checks the grid's scroll offset does not
// jump up by a viewport when a visible row near the bottom is clicked
// or arrowed to: a plain Select fires OnUnselected then OnSelected,
// and hiding the details pane between them handed the table the
// full height, so its Scroll clamped the offset to the taller
// viewport's maximum before the pane was shown again.
func TestM56ScrollStaysOnClick(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.rowHeight = 32
	var torrents []model.Torrent
	for i := 0; i < 1745; i++ {
		torrents = append(torrents, model.Torrent{
			ID: int64(i + 1), Name: fmt.Sprintf("dl-%d", i), Status: model.StatusDownloading,
			SizeWhenDone: 1000, LeftUntilDone: 500,
		})
	}
	c.store.ApplySnapshot(torrents)
	table := c.buildTable()
	c.table = table
	detailsPane := c.buildDetailsPane()
	holder := container.NewMax(makeTableWithOverlayForRowHeight(c, table))
	split := newDetailsSplit(holder, detailsPane)
	split.SetOffset(0.54)
	c.detailsSplit = split
	c.detailsPane = detailsPane
	inner := holder.Objects[0].(*container.ThemeOverride).Content.(*fyne.Container)
	overlay := inner.Objects[1].(*tableContextOverlay)
	w.SetContent(container.NewBorder(nil, nil, nil, nil, split.Container()))
	w.Resize(fyne.NewSize(1200, 800))
	table.Refresh()

	// Select a row so the details pane shows, as in real use.
	table.Select(widget.TableCellID{Row: 0, Col: 0})
	table.ScrollTo(widget.TableCellID{Row: 1744, Col: 0})
	before := tableOffset(table)
	if before.Y <= 0 {
		t.Fatalf("scroll to last row did not move: offset=%v", before)
	}

	// Click near the bottom of the viewport (last visible rows).
	overlay.Tapped(&fyne.PointEvent{Position: fyne.NewPos(100, 380), AbsolutePosition: fyne.NewPos(100, 412)})
	if after := tableOffset(table); after != before {
		t.Errorf("offset jumped on click: %v -> %v", before, after)
	}
	if c.selectedRow != 1744 {
		t.Errorf("selectedRow = %d, want 1744", c.selectedRow)
	}

	// Arrowing down from the last row is a no-op; arrow up one row
	// must not move the offset either.
	overlay.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if after := tableOffset(table); after != before {
		t.Errorf("offset jumped on arrow: %v -> %v", before, after)
	}
	if c.selectedRow != 1743 {
		t.Errorf("selectedRow = %d, want 1743", c.selectedRow)
	}
}
