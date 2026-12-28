package ui

import (
	"net/url"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

func TestDetailHeaderInstall(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	defer i18n.SetLanguage(i18n.LangEnglish)
	i18n.SetLanguage(i18n.LangEnglish)

	table := widget.NewTable(
		func() (int, int) { return 0, len(trackerHeaders()) },
		func() fyne.CanvasObject { return newTruncatedLabel() },
		func(widget.TableCellID, fyne.CanvasObject) {},
	)
	installDetailHeaders(table, trackerHeaders, []float32{300, 60, 120, 80, 80, 220, 160}, func() int { return 32 })
	if !table.ShowHeaderRow {
		t.Fatal("ShowHeaderRow = false, want true")
	}
	if table.ShowHeaderColumn {
		t.Fatal("ShowHeaderColumn = true, want false")
	}
	if table.CreateHeader == nil || table.UpdateHeader == nil {
		t.Fatal("CreateHeader/UpdateHeader not set")
	}
	for col, want := range []float32{300, 60, 120, 80, 80, 220, 160} {
		if got, ok := tableColumnWidthForTest(table, col); !ok || got != want {
			t.Fatalf("initial column %d width = %v (ok=%v), want %v", col, got, ok, want)
		}
	}
	// UpdateHeader populates the pooled cell's text.
	cellObj := table.CreateHeader()
	table.UpdateHeader(widget.TableCellID{Row: -1, Col: 0}, cellObj)
	cell, ok := cellObj.(*detailHeaderCell)
	if !ok {
		t.Fatalf("CreateHeader = %T, want *detailHeaderCell", cellObj)
	}
	if cell.text != i18n.T(i18n.KeyTrackerAnnounce) {
		t.Fatalf("header text = %q, want %q", cell.text, i18n.T(i18n.KeyTrackerAnnounce))
	}
	if cell.lastWidth != 300 {
		t.Fatalf("header lastWidth = %v, want 300", cell.lastWidth)
	}
}

// TestDetailHeaderGripFlush checks the visible grip line sits
// flush with the cell's right edge (the column junction), as in
// the main table, not centred 6px inside the 16px grip zone.
func TestDetailHeaderGripFlush(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	table := widget.NewTable(
		func() (int, int) { return 0, len(trackerHeaders()) },
		func() fyne.CanvasObject { return newTruncatedLabel() },
		func(widget.TableCellID, fyne.CanvasObject) {},
	)
	installDetailHeaders(table, trackerHeaders, []float32{300, 60, 120, 80, 80, 220, 160}, func() int { return 32 })
	cell, ok := table.CreateHeader().(*detailHeaderCell)
	if !ok {
		t.Fatalf("CreateHeader = %T, want *detailHeaderCell", table.CreateHeader())
	}
	r, ok := cell.CreateRenderer().(*detailHeaderRenderer)
	if !ok || r.grip == nil {
		t.Fatalf("detail header renderer = %T, want *detailHeaderRenderer with grip", cell.CreateRenderer())
	}
	r.Layout(fyne.NewSize(300, 32))
	if got := r.grip.Position().X + r.grip.Size().Width; got != 300 {
		t.Fatalf("grip right edge = %v, want 300 (flush with cell right edge)", got)
	}
	if r.grip.Size().Width != 4 {
		t.Fatalf("grip width = %v, want 4", r.grip.Size().Width)
	}
}

func TestDetailHeaderGripDrag(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	table := widget.NewTable(
		func() (int, int) { return 0, len(peerHeaders()) },
		func() fyne.CanvasObject { return newTruncatedLabel() },
		func(widget.TableCellID, fyne.CanvasObject) {},
	)
	installDetailHeaders(table, peerHeaders, []float32{180, 70, 220, 80, 90, 90, 100, 60}, func() int { return 32 })

	cellObj := table.CreateHeader()
	table.UpdateHeader(widget.TableCellID{Row: -1, Col: 0}, cellObj)
	cell, ok := cellObj.(*detailHeaderCell)
	if !ok {
		t.Fatalf("CreateHeader = %T, want *detailHeaderCell", cellObj)
	}
	cell.Resize(fyne.NewSize(180, 32))
	if cell.Cursor() != desktop.DefaultCursor {
		t.Fatalf("Cursor before grip hover = %v, want DefaultCursor", cell.Cursor())
	}

	// Press in the 16px grip zone (x=172 of 180), drag +50.
	cell.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(172, 10), AbsolutePosition: fyne.NewPos(172, 10)},
		Button:     desktop.MouseButtonPrimary,
	})
	if cell.Cursor() != desktop.HResizeCursor {
		t.Fatalf("Cursor while dragging = %v, want HResizeCursor", cell.Cursor())
	}
	cell.MouseMoved(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(172, 10), AbsolutePosition: fyne.NewPos(222, 10)},
		Button:     desktop.MouseButtonPrimary,
	})
	if got, ok := tableColumnWidthForTest(table, 0); !ok || got != 230 {
		t.Fatalf("column 0 width after +50 drag = %v (ok=%v), want 230", got, ok)
	}
	cell.MouseUp(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(172, 10), AbsolutePosition: fyne.NewPos(222, 10)},
		Button:     desktop.MouseButtonPrimary,
	})

	// A second drag starts from the updated width and clamps at 40.
	cell.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(172, 10), AbsolutePosition: fyne.NewPos(222, 10)},
		Button:     desktop.MouseButtonPrimary,
	})
	cell.MouseMoved(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(172, 10), AbsolutePosition: fyne.NewPos(22, 10)},
		Button:     desktop.MouseButtonPrimary,
	})
	if got, ok := tableColumnWidthForTest(table, 0); !ok || got != detailHeaderMinWidth {
		t.Fatalf("column 0 width after -200 drag = %v (ok=%v), want %v", got, ok, detailHeaderMinWidth)
	}
}

func TestTrackerCellTextAnnounceState(t *testing.T) {
	cases := []struct {
		state int
		want  string
	}{
		{0, "stopped"},
		{1, "waiting"},
		{2, "queued"},
		{3, "communicating"},
		{9, "9"},
	}
	for _, tc := range cases {
		if got := trackerCellText(model.Tracker{AnnounceState: tc.state}, 2); got != tc.want {
			t.Fatalf("AnnounceState %d = %q, want %q", tc.state, got, tc.want)
		}
	}
	longURL := "https://tracker.example.com/announce?passkey=0123456789abcdef0123456789abcdef&x=1"
	if got := trackerCellText(model.Tracker{AnnounceURL: longURL}, 0); got != longURL {
		t.Fatalf("announce URL = %q, want full %q", got, longURL)
	}
}

func TestCommentLinkRendererDrawsOwnText(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	raw := "https://example.com/comment"
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("url.Parse(%q): %v", raw, err)
	}
	link := newCommentLink(raw, parsed, nil)

	var _ fyne.Tappable = link
	var _ fyne.SecondaryTappable = link

	r := link.CreateRenderer()
	r.Refresh()
	// Wide layout so truncateToWidth leaves the short URL intact;
	// also exercises the Layout path (driver is available via
	// test.NewApp).
	r.Layout(fyne.NewSize(4096, 32))

	objects := r.Objects()
	if len(objects) != 1 {
		t.Fatalf("commentLink renderer Objects() = %v, want exactly one object", objects)
	}
	text, ok := objects[0].(*canvas.Text)
	if !ok {
		t.Fatalf("commentLink renderer object = %T, want *canvas.Text", objects[0])
	}
	if text.Text != raw {
		t.Fatalf("commentLink text = %q, want raw URL %q", text.Text, raw)
	}
}
