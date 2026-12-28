package ui

import (
	"fmt"
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

func tableOffset(tbl *widget.Table) fyne.Position {
	v := reflect.ValueOf(tbl).Elem().FieldByName("offset")
	return fyne.NewPos(float32(v.FieldByName("X").Float()), float32(v.FieldByName("Y").Float()))
}

// TestFilterChangeRepaintsVisibleRows checks changing the filter
// from a scrolled-down grid repaints every visible row with the new
// view's data: the name text and, for the progress column, a fill
// width matching the new torrent's progress (pooled cells are
// reused by row index, so a stale fill from the previous torrent
// at that index is the failure mode). Progress values vary per
// torrent so a stale fill cannot accidentally match.
func TestFilterChangeRepaintsVisibleRows(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.rowHeight = 32
	var torrents []model.Torrent
	for i := 0; i < 1745; i++ {
		st := model.StatusDownloading
		if i%2 == 0 {
			st = model.StatusStopped
		}
		torrents = append(torrents, model.Torrent{
			ID: int64(i + 1), Name: fmt.Sprintf("dl-%d", i), Status: st,
			SizeWhenDone: 1000, LeftUntilDone: int64(1000 - (i*137)%1000),
		})
	}
	c.store.ApplySnapshot(torrents)
	table := c.buildTable()
	c.table = table
	defs := columnDefsForVisible(c.visibleColumns)
	nameCol, progressCol := -1, -1
	for i, def := range defs {
		switch def.ID {
		case colIDName:
			nameCol = i
		case colIDProgress:
			progressCol = i
		}
	}
	if nameCol < 0 || progressCol < 0 {
		t.Fatalf("nameCol=%d progressCol=%d, want both present", nameCol, progressCol)
	}
	orig := table.UpdateCell
	lastName := make(map[int]string)
	table.UpdateCell = func(id widget.TableCellID, obj fyne.CanvasObject) {
		orig(id, obj)
		cell, ok := obj.(*torrentCell)
		if !ok {
			return
		}
		if id.Col == nameCol {
			lastName[id.Row] = cell.text.Text
		}
		if id.Col == progressCol {
			if want := progressFillWidth(cell.Size().Width-4, cell.progress); cell.progressFill.Size().Width != want {
				t.Errorf("row %d: progress fill width = %v, want %v for progress %.3f (cell width %v)",
					id.Row, cell.progressFill.Size().Width, want, cell.progress, cell.Size().Width)
			}
		}
	}
	// Real layout: table inside overlay container, sidebar next to it.
	_ = c.buildFilterSidebar()
	content := makeTableWithOverlayForRowHeight(c, table)
	w.SetContent(content)
	w.Resize(fyne.NewSize(1400, 900))
	table.Refresh()
	table.ScrollToOffset(fyne.NewPos(0, 20000))
	table.Refresh()
	// Tap the Downloading sidebar row for real.
	row := c.sidebarFilterButtons[model.FilterDownloading]
	if row == nil {
		t.Fatal("no Downloading sidebar row")
	}
	row.Tapped(&fyne.PointEvent{})
	if got := tableOffset(table); got.Y != 0 {
		t.Fatalf("after filter tap offset = %v, want Y 0", got)
	}
	if c.store.ViewLen() != 872 {
		t.Fatalf("viewLen = %d, want 872 (odd-index downloading torrents)", c.store.ViewLen())
	}
	bad := 0
	for r := 0; r < 10; r++ {
		want, _ := c.store.TorrentAt(r)
		if lastName[r] != want.Name {
			t.Logf("  row %d cell=%q want=%q", r, lastName[r], want.Name)
			bad++
		}
	}
	if bad > 0 {
		t.Fatalf("%d of first 10 rows stale after filter change", bad)
	}
}

// TestSelectRepaintsRowBackground checks a plain Select repaints the
// old and new rows' backgrounds without a full table.Refresh: the
// OnSelected/OnUnselected handlers use per-column RefreshItem calls,
// so the new row must still show the selection colour and the old
// row the zebra shade.
func TestSelectRepaintsRowBackground(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.rowHeight = 32
	c.client = rpc.NewClient("http://127.0.0.1:1/transmission/rpc", "", "")
	var torrents []model.Torrent
	for i := 0; i < 20; i++ {
		torrents = append(torrents, model.Torrent{
			ID: int64(i + 1), Name: fmt.Sprintf("t-%d", i), Status: model.StatusDownloading,
			SizeWhenDone: 1000, LeftUntilDone: 500,
		})
	}
	c.store.ApplySnapshot(torrents)
	_ = c.buildDetailsPane()
	table := c.buildTable()
	c.table = table
	defs := columnDefsForVisible(c.visibleColumns)
	nameCol := -1
	for i, def := range defs {
		if def.ID == colIDName {
			nameCol = i
		}
	}
	if nameCol < 0 {
		t.Fatal("name column not visible")
	}
	orig := table.UpdateCell
	bg := make(map[int]colorRGBA)
	table.UpdateCell = func(id widget.TableCellID, obj fyne.CanvasObject) {
		orig(id, obj)
		if id.Col == nameCol {
			if cell, ok := obj.(*torrentCell); ok {
				r, g, b, a := cell.bg.FillColor.RGBA()
				bg[id.Row] = colorRGBA{r, g, b, a}
			}
		}
	}
	w.SetContent(table)
	w.Resize(fyne.NewSize(1400, 900))
	table.Refresh()
	table.Select(widget.TableCellID{Row: 0, Col: nameCol})
	if got, want := bg[0], colorOf(selectedRowColor()); got != want {
		t.Fatalf("after selecting row 0: bg = %v, want selection %v", got, want)
	}
	table.Select(widget.TableCellID{Row: 2, Col: nameCol})
	if got, want := bg[2], colorOf(selectedRowColor()); got != want {
		t.Fatalf("after selecting row 2: bg = %v, want selection %v", got, want)
	}
	if got, want := bg[0], colorOf(rowBackgroundColor(0)); got != want {
		t.Fatalf("after moving to row 2: row 0 bg = %v, want zebra %v", got, want)
	}
}

type colorRGBA struct{ r, g, b, a uint32 }

func colorOf(c interface {
	RGBA() (uint32, uint32, uint32, uint32)
}) colorRGBA {
	r, g, b, a := c.RGBA()
	return colorRGBA{r, g, b, a}
}
