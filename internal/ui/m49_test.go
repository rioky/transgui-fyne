package ui

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

// TestWobblyClickStillSelects guards the GLFW drag threshold: the
// driver starts a drag once the pointer moves 2px while pressed and
// then never fires Tapped. The overlay claims the drag and
// synthesizes the tap on release when the pointer stayed within
// clickWobble of the press.
func TestWobblyClickStillSelects(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.rowHeight = 32
	c.client = rpc.NewClient("http://127.0.0.1:1/transmission/rpc", "", "")
	var torrents []model.Torrent
	for i := 0; i < 1745; i++ {
		torrents = append(torrents, model.Torrent{
			ID: int64(i + 1), Name: fmt.Sprintf("torrent-%d", i), Status: model.StatusDownloading,
			SizeWhenDone: 1000, LeftUntilDone: int64(1000 - (i*137)%1000),
			DownSpeed: int64(i * 100), UpSpeed: int64(i * 50),
		})
	}
	c.store.ApplySnapshot(torrents)
	_ = c.buildDetailsPane()
	table := c.buildTable()
	c.table = table
	content := makeTableWithOverlayForRowHeight(c, table)
	w.SetContent(content)
	w.Resize(fyne.NewSize(1400, 900))
	table.Refresh()
	holder := content.(*container.ThemeOverride).Content
	overlay := holder.(*fyne.Container).Objects[1].(*tableContextOverlay)

	click := func(row int, dragBy float32) {
		pos := fyne.NewPos(10, float32(row*32+5))
		overlay.MouseDown(&desktop.MouseEvent{
			Button: desktop.MouseButtonPrimary,
			PointEvent: fyne.PointEvent{
				Position:         pos,
				AbsolutePosition: pos,
			},
		})
		overlay.Dragged(&fyne.DragEvent{
			PointEvent: fyne.PointEvent{
				Position:         fyne.NewPos(pos.X, pos.Y+dragBy),
				AbsolutePosition: fyne.NewPos(pos.X, pos.Y+dragBy),
			},
		})
		overlay.MouseUp(&desktop.MouseEvent{
			Button: desktop.MouseButtonPrimary,
			PointEvent: fyne.PointEvent{
				Position:         fyne.NewPos(pos.X, pos.Y+dragBy),
				AbsolutePosition: fyne.NewPos(pos.X, pos.Y+dragBy),
			},
		})
	}

	click(5, 3)
	if !c.hasSelection || c.selectedRow != 5 {
		t.Fatalf("wobbly click on row 5: selectedRow=%d hasSelection=%v, want row 5", c.selectedRow, c.hasSelection)
	}
	// Half a row (16px at the 32px row height) of vertical wobble
	// still counts as a click, even on a HiDPI screen.
	click(6, 10)
	if !c.hasSelection || c.selectedRow != 6 {
		t.Fatalf("10px wobble on row 6: selectedRow=%d, want row 6", c.selectedRow)
	}
	click(7, 20)
	if !c.hasSelection || c.selectedRow != 6 {
		t.Fatalf("20px drag on row 7: selectedRow=%d, want still row 6", c.selectedRow)
	}
}
