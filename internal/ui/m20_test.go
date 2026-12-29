package ui

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func TestM20RenderedTextWidth(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	if got := renderedTextWidth("50.0%", true); got <= 0 {
		t.Fatalf("renderedTextWidth = %v, want > 0", got)
	}
	if got := renderedTextWidth("", true); got != 0 {
		t.Fatalf("renderedTextWidth empty = %v, want 0", got)
	}
	if renderedTextWidth("100.0%", true) <= renderedTextWidth("0.0%", true) {
		t.Fatal("rendered width should grow with label length")
	}
}

// TestM20ProgressStraddlingGlyphByCentre checks the glyph at the
// fill edge is coloured by which side its centre falls on (the
// original clips the glyph pixel-wise, Fyne canvas.Text has no
// clip): just left of the first glyph's centre the whole percent
// is track-coloured, just right of it the first glyph is already
// fill-coloured even though it still straddles the edge.
func TestM20ProgressStraddlingGlyphByCentre(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	const barWidth = float32(86) // 90px cell, 2px inset each side
	const inset = float32(2)
	fullW := renderedTextWidth("50.0%", true)
	if fullW <= 0 || fullW >= barWidth {
		t.Fatalf("fullW = %v, want measurable and < %v", fullW, barWidth)
	}
	firstGlyphCentre := inset + (barWidth-fullW)/2 + renderedTextWidth("5", true)/2
	for _, tc := range []struct {
		name     string
		fillEdge float32
		wantLeft string
	}{
		{"centre just right of edge", firstGlyphCentre - 0.01, ""},
		{"centre just left of edge", firstGlyphCentre + 0.01, "5"},
	} {
		progress := float64((tc.fillEdge - inset) / barWidth)
		sp := computeProgressSplit(barWidth, progress, "50.0%")
		var left string
		if sp.split {
			left = sp.leftText
		} else if sp.singleColor == progressFillTextColor() {
			left = "50.0%"
		}
		if left != tc.wantLeft {
			t.Fatalf("%s: left part = %q, want %q (split=%v singleColor=%v)",
				tc.name, left, tc.wantLeft, sp.split, sp.singleColor)
		}
	}
}

// layoutProgressCell builds a progress cell for text at the given
// fraction and lays it out in a 90x32 cell.
func layoutProgressCell(t *testing.T, progress float64) (*torrentCell, fyne.WidgetRenderer) {
	t.Helper()
	cell, ok := newTorrentCell().(*torrentCell)
	if !ok {
		t.Fatal("newTorrentCell should return *torrentCell")
	}
	cell.showProgress = true
	cell.progress = progress
	cell.progressFull = "50.0%"
	cell.text.Text = "50.0%"
	cell.text.TextStyle = fyne.TextStyle{Bold: true}
	renderer := cell.CreateRenderer()
	renderer.Refresh()
	renderer.Layout(fyne.NewSize(90, 32))
	return cell, renderer
}

func sameColor(a, b interface {
	RGBA() (uint32, uint32, uint32, uint32)
}) bool {
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}

func TestM20ProgressSplitAtFillEdge(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	// At 50% the centred percent straddles the fill edge: it must
	// be split, contiguous, centred, and coloured per side.
	cell, _ := layoutProgressCell(t, 0.5)
	if cell.text.Text+cell.text2.Text != "50.0%" {
		t.Fatalf("split parts = %q + %q, want 50.0%%", cell.text.Text, cell.text2.Text)
	}
	if cell.text2.Size().Width <= 0 {
		t.Fatalf("second part width = %v, want > 0 at 50%%", cell.text2.Size().Width)
	}
	if cell.text.Position().X+cell.text.Size().Width != cell.text2.Position().X {
		t.Fatalf("parts not contiguous: first ends %v, second starts %v",
			cell.text.Position().X+cell.text.Size().Width, cell.text2.Position().X)
	}
	if got := cell.text.Position().X + (cell.text.Size().Width+cell.text2.Size().Width)/2; got < 44.99 || got > 45.01 {
		t.Fatalf("percent centre = %v, want 45 (cell centre)", got)
	}
	if !sameColor(cell.text.Color, progressFillTextColor()) {
		t.Fatalf("left part colour = %v, want fill colour %v", cell.text.Color, progressFillTextColor())
	}
	if !sameColor(cell.text2.Color, headerTextColor()) {
		t.Fatalf("right part colour = %v, want foreground %v", cell.text2.Color, headerTextColor())
	}
	if cell.text.Position().Y != cell.text2.Position().Y {
		t.Fatalf("parts Y differ: %v vs %v", cell.text.Position().Y, cell.text2.Position().Y)
	}

	// At 0% the whole percent lies on the track: one foreground
	// text, centred, second part hidden.
	cell, _ = layoutProgressCell(t, 0)
	if cell.text.Text != "50.0%" || cell.text2.Size().Width != 0 {
		t.Fatalf("0%%: text=%q second width=%v, want full text and hidden second", cell.text.Text, cell.text2.Size().Width)
	}
	if !sameColor(cell.text.Color, headerTextColor()) {
		t.Fatalf("0%% text colour = %v, want foreground", cell.text.Color)
	}
	if got := cell.text.Position().X + cell.text.Size().Width/2; got < 44.99 || got > 45.01 {
		t.Fatalf("0%% percent centre = %v, want 45", got)
	}
	// At 100% the whole percent lies on the fill: one fill-coloured
	// text, centred, second part hidden.
	cell, _ = layoutProgressCell(t, 1)
	if cell.text.Text != "50.0%" || cell.text2.Size().Width != 0 {
		t.Fatalf("100%%: text=%q second width=%v, want full text and hidden second", cell.text.Text, cell.text2.Size().Width)
	}
	if !sameColor(cell.text.Color, progressFillTextColor()) {
		t.Fatalf("100%% text colour = %v, want fill colour %v", cell.text.Color, progressFillTextColor())
	}

	// Non-progress cells restore left alignment and hide the second
	// part.
	cell, renderer := layoutProgressCell(t, 0.5)
	cell.showProgress = false
	cell.progressFull = ""
	cell.text.Text = "50.0%"
	renderer.Layout(fyne.NewSize(90, 32))
	if cell.text2.Size().Width != 0 || cell.text.Alignment != fyne.TextAlignLeading || cell.text.Position().X != 4 {
		t.Fatalf("plain cell: second width=%v alignment=%v X=%v, want 0/Leading/4",
			cell.text2.Size().Width, cell.text.Alignment, cell.text.Position().X)
	}
}

// TestM20ProgressSplitSecondTextClearedOnRelayout checks that
// re-laying out a split percent into a single-sided one (what a
// column drag does, via SetColumnWidth -> Layout with the old
// progress) clears the second text instead of leaving its last
// string at its old position over the full text, and that going
// back to a split shows it again.
func TestM20ProgressSplitSecondTextClearedOnRelayout(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	cell, renderer := layoutProgressCell(t, 0.5)
	if !cell.text2.Visible() || cell.text2.Text == "" {
		t.Fatalf("50%%: second text visible=%v text=%q, want visible non-empty", cell.text2.Visible(), cell.text2.Text)
	}
	// Drag makes the fill cover the whole percent: re-layout only.
	cell.progress = 1
	renderer.Layout(fyne.NewSize(90, 32))
	if cell.text.Text != "50.0%" {
		t.Fatalf("100%% relayout: text = %q, want full 50.0%%", cell.text.Text)
	}
	if cell.text2.Visible() || cell.text2.Text != "" || cell.text2.Size().Width != 0 {
		t.Fatalf("100%% relayout: second visible=%v text=%q width=%v, want hidden/empty/0",
			cell.text2.Visible(), cell.text2.Text, cell.text2.Size().Width)
	}
	// Dragging back restores the split.
	cell.progress = 0.5
	renderer.Layout(fyne.NewSize(90, 32))
	if !cell.text2.Visible() || cell.text.Text+cell.text2.Text != "50.0%" {
		t.Fatalf("back to 50%%: second visible=%v parts=%q+%q, want visible split of 50.0%%",
			cell.text2.Visible(), cell.text.Text, cell.text2.Text)
	}
	// A plain cell also clears it.
	cell.showProgress = false
	cell.progressFull = ""
	cell.text.Text = "50.0%"
	renderer.Layout(fyne.NewSize(90, 32))
	if cell.text2.Visible() || cell.text2.Text != "" {
		t.Fatalf("plain relayout: second visible=%v text=%q, want hidden/empty",
			cell.text2.Visible(), cell.text2.Text)
	}
}

// TestM20ProgressCellSurvivesTableRefresh checks the split
// percent in a real Table: Fyne lays cells out before updating
// them and only re-lays them out on resize, so without
// applyProgressText in UpdateCell a poll Refresh left the text
// in its initial left/foreground layout. At 100% it must stay
// centred in the fill colour across Refresh calls.
func TestM20ProgressCellSurvivesTableRefresh(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	var lastCell *torrentCell
	table := widget.NewTable(
		func() (int, int) { return 1, 1 },
		func() fyne.CanvasObject { return newTorrentCell() },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			cell, ok := obj.(*torrentCell)
			if !ok {
				return
			}
			lastCell = cell
			cell.showProgress = true
			cell.progress = 1
			cell.progressFull = "100.0%"
			cell.text.Text = "100.0%"
			cell.text.TextStyle = fyne.TextStyle{Bold: true}
			cell.applyProgressText()
			cell.text.Refresh()
		},
	)
	table.ShowHeaderRow = false
	table.SetColumnWidth(0, 90)
	table.SetRowHeight(-1, 32)
	w.SetContent(table)
	w.Resize(fyne.NewSize(300, 200))
	for _, phase := range []string{"first display", "after Refresh"} {
		if lastCell == nil {
			t.Fatalf("%s: no cell laid out", phase)
		}
		if !sameColor(lastCell.text.Color, progressFillTextColor()) {
			t.Fatalf("%s: text colour = %v, want fill colour %v", phase, lastCell.text.Color, progressFillTextColor())
		}
		if got := lastCell.text.Position().X + lastCell.text.Size().Width/2; got < 44.99 || got > 45.01 {
			t.Fatalf("%s: text centre = %v, want 45", phase, got)
		}
		table.Refresh()
	}
}

// TestM20ProgressFillFollowsUpdateCell checks the fill rect tracks
// a progress change on a pooled cell whose size does not change:
// Resize early-returns, so Layout never runs, and only
// applyProgressText in UpdateCell can re-size the fill. Before the
// fix, a filter change left the fill from the previous torrent at
// the same row index while the percent text was already new.
func TestM20ProgressFillFollowsUpdateCell(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	progress := 0.25
	var lastCell *torrentCell
	table := widget.NewTable(
		func() (int, int) { return 1, 1 },
		func() fyne.CanvasObject { return newTorrentCell() },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			cell, ok := obj.(*torrentCell)
			if !ok {
				return
			}
			lastCell = cell
			cell.showProgress = true
			cell.progress = progress
			cell.progressFull = fmt.Sprintf("%.1f%%", progress*100)
			cell.text.Text = cell.progressFull
			cell.text.TextStyle = fyne.TextStyle{Bold: true}
			cell.applyProgressText()
			cell.text.Refresh()
		},
	)
	table.ShowHeaderRow = false
	table.SetColumnWidth(0, 90)
	table.SetRowHeight(-1, 32)
	w.SetContent(table)
	w.Resize(fyne.NewSize(300, 200))
	for _, want := range []float64{0.25, 0.9, 0.0} {
		progress = want
		table.Refresh()
		if lastCell == nil {
			t.Fatalf("progress %.2f: no cell laid out", want)
		}
		wantW := progressFillWidth(lastCell.Size().Width-4, want)
		if got := lastCell.progressFill.Size().Width; got != wantW {
			t.Fatalf("progress %.2f: fill width = %v, want %v (cell width %v)", want, got, wantW, lastCell.Size().Width)
		}
	}
}

func TestM20ProgressFillAndTrackColoursDiffer(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	fill := progressFillColor()
	track := progressTrackColor()
	fr, fg, fb, fa := fill.RGBA()
	tr, tg, tb, ta := track.RGBA()
	if fr == tr && fg == tg && fb == tb {
		t.Fatalf("fill %v and track %v should differ", fill, track)
	}
	if fa != 0xffff || ta != 0xffff {
		t.Fatalf("fill/track should be opaque: %v %v", fill, track)
	}
}

func TestM20SidebarSpacerMinSizeFitsViewport(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	scroll := container.NewScroll(widget.NewLabel("x"))
	scroll.Resize(fyne.NewSize(200, 400))
	padding := theme.Size(theme.SizeNamePadding)
	if padding <= 0 {
		padding = 4
	}
	// Items occupy 100px: spacer must make content exactly
	// viewport+1 (400-100-padding+1), not a fixed 600px.
	spacer := newSidebarSpacer(scroll, 100)
	if got := (&sidebarSpacerRenderer{spacer: spacer}).MinSize().Height; got != 400-100-padding+1 {
		t.Fatalf("spacer MinSize height = %v, want %v", got, 400-100-padding+1)
	}
	// Items already fill the viewport: no spacer needed.
	spacer = newSidebarSpacer(scroll, 500)
	if got := (&sidebarSpacerRenderer{spacer: spacer}).MinSize().Height; got != 0 {
		t.Fatalf("spacer with tall items = %v, want 0", got)
	}
	// Before first layout the scroll size is unknown.
	spacer = newSidebarSpacer(container.NewScroll(widget.NewLabel("x")), 0)
	if got := (&sidebarSpacerRenderer{spacer: spacer}).MinSize().Height; got != 600 {
		t.Fatalf("pre-layout spacer = %v, want 600 fallback", got)
	}
}

func TestM20TableOverlayLayoutLeavesScrollbarStrips(t *testing.T) {
	layout := tableOverlayLayout{headerHeight: 32}
	table := canvas.NewRectangle(color.Transparent)
	overlay := canvas.NewRectangle(color.Transparent)
	layout.Layout([]fyne.CanvasObject{table, overlay}, fyne.NewSize(800, 600))
	if table.Size() != (fyne.NewSize(800, 600)) || table.Position() != (fyne.NewPos(0, 0)) {
		t.Fatalf("table = %v at %v, want 800x600 at 0,0", table.Size(), table.Position())
	}
	reserve := scrollBarReserve()
	wantSize := fyne.NewSize(800-reserve, 600-32-reserve)
	if overlay.Size() != wantSize || overlay.Position() != (fyne.NewPos(0, 32)) {
		t.Fatalf("overlay = %v at %v, want %v at 0,32 (scrollbar strips exposed)", overlay.Size(), overlay.Position(), wantSize)
	}
}

func TestM20OverlayMouseInStampsHover(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{}
	o := &tableContextOverlay{ctrl: c, headerHeight: 32}
	o.ExtendBaseWidget(o)
	o.MouseIn(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(10, 10)}})
	if c.lastHoverAt.IsZero() || time.Since(c.lastHoverAt) > time.Second {
		t.Fatalf("MouseIn should stamp lastHoverAt, got %v", c.lastHoverAt)
	}
}

func TestM20OverlayDoubleClickDoesNotReselect(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	calls := 0
	ctrl := &controller{rowHeight: 32, hasSelection: false, selectedRow: -1, selectedIDs: map[int64]bool{}}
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
		ctrl.selectedRow = id.Row
		ctrl.hasSelection = true
	}
	o := &tableContextOverlay{table: table, headerHeight: 32, ctrl: ctrl, lastTapRow: -1}
	o.ExtendBaseWidget(o)

	o.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 1)})
	if calls != 1 {
		t.Fatalf("first tap: calls=%d, want 1", calls)
	}
	// Second tap (double-click): must open, not re-select / reload.
	o.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 1)})
	if calls != 1 {
		t.Fatalf("double-click second tap: calls=%d, want 1 (no re-selection)", calls)
	}
	// A later tap on the same row re-selects again.
	time.Sleep(450 * time.Millisecond)
	o.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 1)})
	if calls != 2 {
		t.Fatalf("later tap: calls=%d, want 2", calls)
	}
}

func TestM20ToolbarActionsShownOnlyWithSelection(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app}
	c.startBtn = widget.NewButton("Start", nil)
	c.stopBtn = widget.NewButton("Stop", nil)
	c.verifyBtn = widget.NewButton("Verify", nil)
	c.removeBtn = widget.NewButton("Remove", nil)
	c.toolbarSep = widget.NewSeparator()
	c.hasSelection = false
	c.updateSelectionButtons()
	for _, b := range []*widget.Button{c.startBtn, c.stopBtn, c.verifyBtn, c.removeBtn} {
		if !b.Hidden {
			t.Fatalf("button %q should be hidden without a selection", b.Text)
		}
	}
	if !c.toolbarSep.Hidden {
		t.Fatal("separator should be hidden without a selection")
	}
	c.hasSelection = true
	c.updateSelectionButtons()
	for _, b := range []*widget.Button{c.startBtn, c.stopBtn, c.verifyBtn, c.removeBtn} {
		if b.Hidden || b.Disabled() {
			t.Fatalf("button %q should be shown and enabled with a selection", b.Text)
		}
	}
	if c.toolbarSep.Hidden {
		t.Fatal("separator should be shown with a selection")
	}
}

func TestM20ResetTableScrollNilTable(t *testing.T) {
	c := &controller{}
	c.resetTableScroll() // must not panic
}
