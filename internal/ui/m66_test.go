package ui

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

func setupShiftArrowTest(t *testing.T, n int) (*controller, *widget.Table, *tableContextOverlay) {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)
	w := app.NewWindow("test")
	t.Cleanup(w.Close)
	c := newController(app, w)
	c.rowHeight = 32
	c.client = rpc.NewClient("http://127.0.0.1:1/transmission/rpc", "", "")
	var torrents []model.Torrent
	for i := 0; i < n; i++ {
		torrents = append(torrents, model.Torrent{
			ID: int64(i + 1), Name: fmt.Sprintf("torrent-%02d", i), Status: model.StatusDownloading,
			SizeWhenDone: 1000, LeftUntilDone: int64(1000 - i),
		})
	}
	c.store.ApplySnapshot(torrents)
	_ = c.buildDetailsPane()
	table := c.buildTable()
	c.table = table
	w.SetContent(makeTableWithOverlayForRowHeight(c, table))
	w.Resize(fyne.NewSize(1200, 800))
	table.Refresh()
	o := &tableContextOverlay{ctrl: c, table: table, headerHeight: float32(headerHeightForRowHeight(c.rowHeight)), lastTapRow: -1}
	o.ExtendBaseWidget(o)
	return c, table, o
}

func selectedIDSet(c *controller) map[int64]bool {
	out := make(map[int64]bool, len(c.selectedIDs))
	for id := range c.selectedIDs {
		out[id] = true
	}
	return out
}

func wantSelected(t *testing.T, c *controller, ids ...int64) {
	t.Helper()
	got := selectedIDSet(c)
	want := make(map[int64]bool, len(ids))
	for _, id := range ids {
		want[id] = true
	}
	if len(got) != len(want) {
		t.Fatalf("selectedIDs = %v, want %v", got, want)
	}
	for id := range want {
		if !got[id] {
			t.Fatalf("selectedIDs = %v, want %v", got, want)
		}
	}
}

// TestM66ShiftArrowExtendsSelection checks Shift+Down/Up extends the
// range from the anchor (fyne.KeyEvent has no modifier, so the
// overlay tracks Shift via KeyDown/KeyUp) and releasing Shift makes
// the next arrow a plain single selection again.
func TestM66ShiftArrowExtendsSelection(t *testing.T) {
	c, table, o := setupShiftArrowTest(t, 10)
	table.Select(widget.TableCellID{Row: 0, Col: 0})
	if c.anchorID != 1 || c.selectedRow != 0 {
		t.Fatalf("initial: anchor=%d selectedRow=%d, want anchor 1 row 0", c.anchorID, c.selectedRow)
	}
	o.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	o.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if c.selectedRow != 1 {
		t.Fatalf("Shift+Down: selectedRow=%d, want 1", c.selectedRow)
	}
	wantSelected(t, c, 1, 2)
	if c.anchorID != 1 {
		t.Fatalf("Shift+Down: anchor=%d, want 1 (unchanged)", c.anchorID)
	}
	o.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	wantSelected(t, c, 1, 2, 3)
	o.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	wantSelected(t, c, 1, 2)
	o.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	o.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	wantSelected(t, c, 3)
	if c.anchorID != 3 {
		t.Fatalf("plain Down after Shift release: anchor=%d, want 3", c.anchorID)
	}
}

// TestM66ShiftShortcutArrowExtendsSelection checks a
// CustomShortcut Shift+Down (modifier combos the driver reports
// as shortcuts) extends the range the same way.
func TestM66ShiftShortcutArrowExtendsSelection(t *testing.T) {
	c, table, o := setupShiftArrowTest(t, 10)
	table.Select(widget.TableCellID{Row: 0, Col: 0})
	o.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyDown, Modifier: fyne.KeyModifierShift})
	if c.selectedRow != 1 {
		t.Fatalf("Shift+Down shortcut: selectedRow=%d, want 1", c.selectedRow)
	}
	wantSelected(t, c, 1, 2)
	if c.anchorID != 1 {
		t.Fatalf("Shift+Down shortcut: anchor=%d, want 1", c.anchorID)
	}
	o.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyDown, Modifier: fyne.KeyModifierControl})
	wantSelected(t, c, 1, 2, 3)
}
