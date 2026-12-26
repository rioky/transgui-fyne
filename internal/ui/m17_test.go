package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

// TestM17OverlayGapTapAndRetapSameRow uses the production cell/header
// templates (so row stride matches buildTable) and verifies that a
// gap tap selects the row above and that re-tapping the same row
// re-selects it, via the wrapped OnSelected fired flag.
func TestM17OverlayGapTapAndRetapSameRow(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	calls := 0
	lastRow := -1
	table := widget.NewTable(
		func() (int, int) { return 3, 1 },
		func() fyne.CanvasObject { return newTorrentCell() },
		func(id widget.TableCellID, obj fyne.CanvasObject) {},
	)
	table.ShowHeaderRow = true
	table.CreateHeader = func() fyne.CanvasObject { return newHeaderCell(&controller{rowHeight: 32}) }
	table.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		if hc, ok := template.(*headerCell); ok && id.Row == -1 {
			hc.setHeader("", id.Col, "", false)
		}
	}
	table.SetRowHeight(-1, 32)
	table.SetColumnWidth(0, 200)
	table.Resize(fyne.NewSize(300, 200))
	table.OnSelected = func(id widget.TableCellID) {
		calls++
		lastRow = id.Row
	}
	padding := theme.Size(theme.SizeNamePadding)
	if padding <= 0 {
		t.Fatalf("theme padding = %v, want > 0", padding)
	}
	o := &tableContextOverlay{table: table, headerHeight: 32, ctrl: &controller{rowHeight: 32}}
	o.ExtendBaseWidget(o)

	// Gap after row 0 (overlay coordinates) selects row 0.
	o.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 32+padding/2)})
	if calls != 1 || lastRow != 0 {
		t.Fatalf("gap tap: calls=%d lastRow=%d, want calls=1 row=0", calls, lastRow)
	}
	// Re-tap inside the same row: attempt 1 is a Table.Select
	// early-return, UnselectAll clears it, attempt 2 fires.
	o.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 1)})
	if calls != 2 || lastRow != 0 {
		t.Fatalf("re-tap same row: calls=%d lastRow=%d, want calls=2 row=0", calls, lastRow)
	}
	// Gap re-tap again also re-selects row 0.
	o.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 32+padding/2)})
	if calls != 3 || lastRow != 0 {
		t.Fatalf("gap re-tap: calls=%d lastRow=%d, want calls=3 row=0", calls, lastRow)
	}
}

func TestM17RowBackgroundEvenDiffersFromOdd(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	even := rowBackgroundColor(0)
	odd := rowBackgroundColor(1)
	er, eg, eb, ea := even.RGBA()
	or, og, ob, oa := odd.RGBA()
	if er == or && eg == og && eb == ob {
		t.Fatalf("even %v and odd %v should differ", even, odd)
	}
	if ea != 0xFFFF || oa != 0xFFFF {
		t.Fatalf("even alpha %d odd alpha %d, want opaque", ea, oa)
	}
	lum := func(c interface {
		RGBA() (uint32, uint32, uint32, uint32)
	}) float64 {
		r, g, b, _ := c.RGBA()
		return 0.299*float64(r>>8) + 0.587*float64(g>>8) + 0.114*float64(b>>8)
	}
	if isDarkColor(theme.BackgroundColor()) {
		if lum(even) <= lum(odd) {
			t.Fatalf("dark theme: even luminance %v should be brighter than odd %v", lum(even), lum(odd))
		}
	} else {
		if lum(even) >= lum(odd) {
			t.Fatalf("light theme: even luminance %v should be darker than odd %v", lum(even), lum(odd))
		}
	}
}

func TestM17HeaderGripAbsolutePosition(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, columnWidths: map[string]int{}}
	h := newHeaderCell(c)
	h.setHeader(colIDSize, 1, "Size", true)
	// Default size width is 110. Press at relative X=8 / absolute
	// 1000, then move with relative X still 8 but absolute 1050:
	// the width must grow by 50 (absolute delta), not stay put.
	h.grip.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary, PointEvent: fyne.PointEvent{Position: fyne.NewPos(8, 0), AbsolutePosition: fyne.NewPos(1000, 0)}})
	h.grip.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(8, 0), AbsolutePosition: fyne.NewPos(1050, 0)}})
	if got := c.columnWidths[colIDSize]; got != 160 {
		t.Fatalf("absolute MouseMoved resize = %d, want 160", got)
	}
	h.grip.MouseUp(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary, PointEvent: fyne.PointEvent{Position: fyne.NewPos(8, 0), AbsolutePosition: fyne.NewPos(1050, 0)}})
	if got := c.columnWidths[colIDSize]; got != 160 {
		t.Fatalf("absolute MouseUp persisted width = %d, want 160", got)
	}
}

func TestM17HeaderSetHeaderResetsGripStateForNewColumn(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, columnWidths: map[string]int{}}
	h := newHeaderCell(c)
	h.setHeader(colIDSize, 1, "Size", true)
	h.grip.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary, PointEvent: fyne.PointEvent{Position: fyne.NewPos(8, 0)}})
	if !h.grip.mouseDragging {
		t.Fatal("mouseDragging should be true after MouseDown")
	}
	// Re-setting the same column keeps the drag state.
	h.setHeader(colIDSize, 1, "Size", true)
	if !h.grip.mouseDragging {
		t.Fatal("same-column setHeader should keep mouseDragging")
	}
	// Recycling for a different column resets transient state.
	h.setHeader(colIDName, 0, "Name", true)
	if h.grip.mouseDragging || h.grip.dragging || h.grip.totalDelta != 0 || h.grip.dragAbs != 0 {
		t.Fatalf("different-column setHeader should reset grip state: %+v", h.grip)
	}
}

func TestM17FileTableDirToggleTwiceViaSelect(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	var selectedPaths []string
	table := buildFileTable([]model.FileInfo{
		{Name: "a/b/file.txt", Length: 100, BytesCompleted: 50},
		{Name: "top.txt", Length: 10},
	}, true, func(path string) { selectedPaths = append(selectedPaths, path) })
	table.Resize(fyne.NewSize(800, 400))
	// Initially visible: [a, top.txt].
	if rows, cols := table.Length(); rows != 2 || cols != 5 {
		t.Fatalf("initial Length = %d rows x %d cols, want 2 x 5", rows, cols)
	}
	// First Select on the directory expands it: [a, a/b, top.txt].
	table.Select(widget.TableCellID{Row: 0, Col: 0})
	if rows, _ := table.Length(); rows != 3 {
		t.Fatalf("after first dir Select Length = %d, want 3 (expanded)", rows)
	}
	// Second Select on the same row must fire again (OnSelected
	// UnselectAll'd) and collapse it back to 2 visible rows.
	table.Select(widget.TableCellID{Row: 0, Col: 0})
	if rows, _ := table.Length(); rows != 2 {
		t.Fatalf("after second dir Select Length = %d, want 2 (collapsed)", rows)
	}
	// Files do not UnselectAll: re-selecting the same file row is
	// a Table.Select early-return no-op.
	before := len(selectedPaths)
	table.Select(widget.TableCellID{Row: 1, Col: 0})
	if len(selectedPaths) != before+1 || selectedPaths[len(selectedPaths)-1] != "top.txt" {
		t.Fatalf("file Select paths = %v, want one new top.txt", selectedPaths)
	}
	table.Select(widget.TableCellID{Row: 1, Col: 0})
	if len(selectedPaths) != before+1 {
		t.Fatalf("file re-Select paths = %v, want no new entry", selectedPaths)
	}
}

func TestZeroPaddingThemeReportsZeroPadding(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	th := zeroPaddingTheme{base: fyne.CurrentApp().Settings().Theme()}
	if got := th.Size(theme.SizeNamePadding); got != 0 {
		t.Fatalf("zeroPadding SizeNamePadding = %v, want 0", got)
	}
	if got := th.Size(theme.SizeNameText); got <= 0 {
		t.Fatalf("zeroPadding SizeNameText = %v, want delegated > 0", got)
	}
	// The table's single-cell selection/hover markers are
	// transparent so the whole-row background shows instead; a
	// delegated colour (e.g. Foreground) still comes from the
	// base theme.
	for _, name := range []fyne.ThemeColorName{theme.ColorNameSelection, theme.ColorNameHover} {
		r, g, b, a := th.Color(name, theme.VariantDark).RGBA()
		if r != 0 || g != 0 || b != 0 || a != 0 {
			t.Fatalf("zeroPadding Color(%v) = %v, want color.Transparent", name, th.Color(name, theme.VariantDark))
		}
	}
	if got := th.Color(theme.ColorNameForeground, theme.VariantDark); got == color.Transparent {
		t.Fatal("zeroPadding ColorNameForeground should be delegated (non-transparent)")
	}
}

// TestMainTableHasNoInterRowGap wraps a production-template table via
// makeTableWithOverlayForRowHeight and taps at overlay Y=34 (header
// 32 + 2px, which used to be the padding gap after row 0 and selected
// row 0). With padding 0 there is no gap: row 0 is [32,64) and row 1
// is [64,96) in table coordinates, so Y=34 selects row 1.
func TestMainTableHasNoInterRowGap(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	lastRow := -1
	table := widget.NewTable(
		func() (int, int) { return 3, 1 },
		func() fyne.CanvasObject { return newTorrentCell() },
		func(id widget.TableCellID, obj fyne.CanvasObject) {},
	)
	table.ShowHeaderRow = true
	table.CreateHeader = func() fyne.CanvasObject { return newHeaderCell(&controller{rowHeight: 32}) }
	table.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		if hc, ok := template.(*headerCell); ok && id.Row == -1 {
			hc.setHeader("", id.Col, "", false)
		}
	}
	table.SetRowHeight(-1, 32)
	table.SetColumnWidth(0, 200)
	table.OnSelected = func(id widget.TableCellID) { lastRow = id.Row }
	wrapped := makeTableWithOverlayForRowHeight(&controller{rowHeight: 32}, table)
	wrapped.Resize(fyne.NewSize(300, 200))
	// Reach the overlay inside the wrapped container (ThemeOverride
	// holder -> tableOverlayLayout container -> [table, overlay]).
	holder := wrapped.(*container.ThemeOverride).Content
	inner := holder.(*fyne.Container)
	if len(inner.Objects) < 2 {
		t.Fatalf("wrapped inner objects = %d, want table+overlay", len(inner.Objects))
	}
	overlay, ok := inner.Objects[1].(*tableContextOverlay)
	if !ok {
		t.Fatalf("inner.Objects[1] = %T, want *tableContextOverlay", inner.Objects[1])
	}
	overlay.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 34)})
	if lastRow != 1 {
		t.Fatalf("tap at overlay Y=34 selected row %d, want 1 (no gap)", lastRow)
	}
}
