package ui

import (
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

func TestM20ProgressTextBgWidthCoversLabel(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	if got := progressTextBgWidth("50.0%"); got <= 0 {
		t.Fatalf("progressTextBgWidth = %v, want > 0", got)
	}
	if got := progressTextBgWidth(""); got != 0 {
		t.Fatalf("progressTextBgWidth empty = %v, want 0", got)
	}
	// A longer label needs a wider chip.
	if progressTextBgWidth("100.0%") <= progressTextBgWidth("0.0%") {
		t.Fatal("chip width should grow with label length")
	}
}

func TestM20ProgressTextChipBehindLabel(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	cell, ok := newTorrentCell().(*torrentCell)
	if !ok {
		t.Fatal("newTorrentCell should return *torrentCell")
	}
	cell.showProgress = true
	cell.progress = 0.5
	cell.text.Text = "50.0%"
	cell.text.TextStyle = fyne.TextStyle{Bold: true}
	renderer := cell.CreateRenderer()
	renderer.Refresh()
	renderer.Layout(fyne.NewSize(90, 32))
	chip := cell.progressTextBg
	if chip.Size().Width <= 0 || chip.Size().Height <= 0 {
		t.Fatalf("chip size = %v, want positive (covers text at 50%%)", chip.Size())
	}
	// Percent is strictly centred: the text rect spans the bar
	// (inset 2 on each side of the 90px cell) with centred
	// alignment, and the chip is centred on the same bar.
	if cell.text.Position().X != 2 || cell.text.Size().Width != 90-4 {
		t.Fatalf("text at %v x %v, want x=2 width 86 (bar)", cell.text.Position(), cell.text.Size())
	}
	if cell.text.Alignment != fyne.TextAlignCenter {
		t.Fatalf("text alignment = %v, want Center", cell.text.Alignment)
	}
	if got := chip.Position().X + chip.Size().Width/2; got < 44.99 || got > 45.01 {
		t.Fatalf("chip centre = %v, want 45 (cell centre)", got)
	}
	if chip.Position().Y != 2 {
		t.Fatalf("chip Y = %v, want 2 (bar inset)", chip.Position().Y)
	}
	// Chip must extend past the rendered glyphs on both sides so
	// no glyph straddles the fill edge.
	textSz, _ := fyne.CurrentApp().Driver().RenderedTextSize(
		cell.text.Text, headerTextSize(), fyne.TextStyle{Bold: true}, nil)
	textW := textSz.Width
	if textW <= 0 {
		t.Fatalf("rendered text width = %v, want > 0", textW)
	}
	glyphLeft := 45 - textW/2
	if chip.Position().X >= glyphLeft || chip.Position().X+chip.Size().Width <= glyphLeft+textW {
		t.Fatalf("chip %v..%v should cover glyphs %v..%v",
			chip.Position().X, chip.Position().X+chip.Size().Width, glyphLeft, glyphLeft+textW)
	}
	// Non-progress cells hide the chip and restore left alignment.
	cell.showProgress = false
	renderer.Layout(fyne.NewSize(90, 32))
	if chip.Size() != (fyne.NewSize(0, 0)) {
		t.Fatalf("chip size for plain cell = %v, want 0x0", chip.Size())
	}
	if cell.text.Alignment != fyne.TextAlignLeading || cell.text.Position().X != 4 {
		t.Fatalf("plain text alignment=%v X=%v, want Leading/4", cell.text.Alignment, cell.text.Position().X)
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
	ctrl := &controller{rowHeight: 32, hasSelection: false, selectedRow: -1, selectedRows: map[int]bool{}}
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
