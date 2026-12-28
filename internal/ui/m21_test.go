package ui

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

func TestM21SingleInstanceAcquirePingAndFocus(t *testing.T) {
	ln := acquireSingleInstance()
	if ln == nil {
		t.Fatal("first acquireSingleInstance should claim the pipe")
	}
	defer ln.Close()
	focused := make(chan struct{}, 1)
	go runSingleInstanceServer(ln, func() { focused <- struct{}{} })
	if !pingSingleInstance() {
		t.Fatal("pingSingleInstance should answer while the server accepts")
	}
	select {
	case <-focused:
	case <-time.After(2 * time.Second):
		t.Fatal("server should report the focus message")
	}
	// Let Accept create the next pipe instance before probing again.
	time.Sleep(100 * time.Millisecond)
	if second := acquireSingleInstance(); second != nil {
		second.Close()
		t.Fatal("second acquireSingleInstance should return nil while the first lives")
	}
}

func TestM21MobileSortOptionsCoverAllSortableColumns(t *testing.T) {
	opts := mobileSortOptions()
	want := 0
	for _, def := range allColumns {
		if _, ok := sortFieldForColumn(def.ID); ok {
			want++
		}
	}
	if len(opts) != want {
		t.Fatalf("mobileSortOptions = %v, want %d sortable fields", opts, want)
	}
	for _, field := range []model.SortField{
		model.SortByName, model.SortByStatus, model.SortByProgress,
		model.SortByDownSpeed, model.SortByUpSpeed, model.SortBySize,
		model.SortByETA, model.SortByAddedDate, model.SortByRatio,
		model.SortByQueue, model.SortByPriority,
	} {
		if !containsString(opts, sortFieldLabel(field)) {
			t.Fatalf("mobileSortOptions %v missing %q", opts, sortFieldLabel(field))
		}
	}
	// Every option must round-trip through sortFieldFor.
	for _, opt := range opts {
		if got := sortFieldLabel(sortFieldFor(opt)); got != opt {
			t.Fatalf("sortFieldFor(%q) round-trips to %q", opt, got)
		}
	}
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func TestM21MobileSortSelectDrivesStore(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.isMobile = true
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "small", TotalSize: 10},
		{ID: 2, Name: "large", TotalSize: 1000},
	})
	root := c.buildMobile()
	defer w.SetContent(root)
	if c.mobileSortSelect == nil || c.mobileSortDesc == nil {
		t.Fatal("buildMobile should create the sort select and descending check")
	}
	if c.mobileSortSelect.Selected != sortFieldLabel(model.SortByName) {
		t.Fatalf("initial sort select = %q, want Name", c.mobileSortSelect.Selected)
	}
	if c.mobileSortDesc.Checked {
		t.Fatal("descending should start unchecked (ascending Name)")
	}
	if got := c.store.View()[0].Name; got != "large" {
		t.Fatalf("initial view first = %q, want large (desc? no: Name ascending => large < small)", got)
	}

	c.mobileSortSelect.SetSelected(sortFieldLabel(model.SortBySize))
	if c.store.SortField() != model.SortBySize || c.store.SortDesc() {
		t.Fatalf("after size select: field=%v desc=%v, want Size ascending", c.store.SortField(), c.store.SortDesc())
	}
	if got := c.store.View()[0].Name; got != "small" {
		t.Fatalf("size ascending first = %q, want small", got)
	}
	c.mobileSortDesc.SetChecked(true)
	if !c.store.SortDesc() {
		t.Fatal("descending check should set store SortDesc")
	}
	if got := c.store.View()[0].Name; got != "large" {
		t.Fatalf("size descending first = %q, want large", got)
	}
}

func TestM21ScrollEntryOverlayWrapsAndScrolls(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	entry := widget.NewEntry()
	content := container.NewVBox(widget.NewLabel("Host"), entry)
	scroll := container.NewVScroll(content)
	installScrollEntryOverlays(content, scroll, true)

	stack, ok := content.Objects[1].(*fyne.Container)
	if !ok || len(stack.Objects) != 2 || stack.Objects[0] != entry {
		t.Fatalf("entry should be replaced by a 2-object Max stack, got %T %v", content.Objects[1], content.Objects)
	}
	overlay, ok := stack.Objects[1].(*scrollEntryOverlay)
	if !ok {
		t.Fatalf("stack second object = %T, want *scrollEntryOverlay", stack.Objects[1])
	}
	// Idempotent: a second install must not wrap the stack again.
	installScrollEntryOverlays(content, scroll, true)
	if got := content.Objects[1]; got != stack {
		t.Fatalf("second install rewrapped the entry: %T", got)
	}
	if _, ok := interface{}(overlay).(fyne.Scrollable); !ok {
		t.Fatal("scrollEntryOverlay should implement fyne.Scrollable")
	}
	if _, ok := interface{}(overlay).(fyne.Tappable); !ok {
		t.Fatal("scrollEntryOverlay should implement fyne.Tappable")
	}
	// A tap (TouchUp without a drag) must not panic; focusing needs a
	// real canvas, so only the no-drag state matters here.
	overlay.TouchUp(&mobile.TouchEvent{})
	overlay.Tapped(&fyne.PointEvent{})
	overlay.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, -5)})
	if !overlay.dragging {
		t.Fatal("Dragged should mark the overlay dragging")
	}
	overlay.DragEnd()
	if overlay.dragging {
		t.Fatal("DragEnd should clear dragging")
	}
}

func TestM21ScrollEntryDraggedMovesScrollOffset(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	// Tall content so the viewport can actually scroll.
	objects := make([]fyne.CanvasObject, 0, 30)
	for i := 0; i < 30; i++ {
		objects = append(objects, widget.NewLabel("a very tall settings line that must scroll"))
	}
	entry := widget.NewEntry()
	objects = append(objects, entry)
	content := container.NewVBox(objects...)
	scroll := container.NewVScroll(content)
	installScrollEntryOverlays(content, scroll, true)
	scroll.Resize(fyne.NewSize(200, 80))
	if scroll.Offset.Y != 0 {
		t.Fatalf("initial offset Y = %v, want 0", scroll.Offset.Y)
	}
	// Find the overlay for the entry.
	var overlay *scrollEntryOverlay
	for _, obj := range content.Objects {
		if stack, ok := obj.(*fyne.Container); ok && len(stack.Objects) == 2 {
			if ov, ok := stack.Objects[1].(*scrollEntryOverlay); ok && stack.Objects[0] == entry {
				overlay = ov
			}
		}
	}
	if overlay == nil {
		t.Fatal("entry overlay not found in tall content")
	}
	overlay.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, -30)})
	if scroll.Offset.Y != 30 {
		t.Fatalf("after finger up 30px, offset Y = %v, want 30", scroll.Offset.Y)
	}
	overlay.DragEnd()
}

func TestM21ScrollEntryScrolledMovesScrollOffset(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	// Tall content so the viewport can actually scroll.
	objects := make([]fyne.CanvasObject, 0, 30)
	for i := 0; i < 30; i++ {
		objects = append(objects, widget.NewLabel("a very tall settings line that must scroll"))
	}
	entry := widget.NewEntry()
	objects = append(objects, entry)
	content := container.NewVBox(objects...)
	scroll := container.NewVScroll(content)
	installScrollEntryOverlays(content, scroll, true)
	scroll.Resize(fyne.NewSize(200, 80))
	if scroll.Offset.Y != 0 {
		t.Fatalf("initial offset Y = %v, want 0", scroll.Offset.Y)
	}
	var overlay *scrollEntryOverlay
	for _, obj := range content.Objects {
		if stack, ok := obj.(*fyne.Container); ok && len(stack.Objects) == 2 {
			if ov, ok := stack.Objects[1].(*scrollEntryOverlay); ok && stack.Objects[0] == entry {
				overlay = ov
			}
		}
	}
	if overlay == nil {
		t.Fatal("entry overlay not found in tall content")
	}
	overlay.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -30)})
	if scroll.Offset.Y != 30 {
		t.Fatalf("after wheel up 30px, offset Y = %v, want 30", scroll.Offset.Y)
	}
}

func TestM21FileTableRowHeightFollowsSetting(t *testing.T) {
	cases := []struct {
		rowHeight  int
		hasControl bool
		want       float32
	}{
		{0, false, 28},   // mobile / read-only
		{48, false, 28},  // setting ignored without in-grid controls
		{0, true, 32},    // default 32
		{16, true, 20},  // 20px minimum, as in peer/tracker tables
		{24, true, 24},
		{32, true, 32},  // controls clamp to the cell height
		{40, true, 40},
		{48, true, 48},
	}
	for _, tc := range cases {
		if got := fileTableRowHeight(tc.rowHeight, tc.hasControl); got != tc.want {
			t.Fatalf("fileTableRowHeight(%d, %v) = %v, want %v", tc.rowHeight, tc.hasControl, got, tc.want)
		}
	}
}

func TestM21ScrollableVScrollWrapsFormEntriesOnAllPlatforms(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	entry := widget.NewEntry()
	form := widget.NewForm(widget.NewFormItem("Host", entry))
	scroll := (&controller{isMobile: true}).scrollableVScroll(form)
	if scroll == nil {
		t.Fatal("scrollableVScroll returned nil")
	}
	if _, ok := form.Items[0].Widget.(*fyne.Container); !ok {
		t.Fatalf("mobile form entry = %T, want wrapped Max stack", form.Items[0].Widget)
	}

	entry2 := widget.NewEntry()
	form2 := widget.NewForm(widget.NewFormItem("Host", entry2))
	(&controller{isMobile: false}).scrollableVScroll(form2)
	stack2, ok := form2.Items[0].Widget.(*fyne.Container)
	if !ok {
		t.Fatalf("desktop form entry = %T, want wrapped Max stack", form2.Items[0].Widget)
	}
	// Desktop overlay: Scrollable only, so the Entry keeps
	// MouseDown/Dragged (selection, double-click, context menu).
	// A Draggable/Tappable overlay wins those hit tests and the
	// text could only be focused, never selected by the mouse.
	dOverlay, ok := stack2.Objects[1].(*desktopScrollEntryOverlay)
	if !ok {
		t.Fatalf("desktop overlay = %T, want *desktopScrollEntryOverlay", stack2.Objects[1])
	}
	if _, ok := interface{}(dOverlay).(fyne.Scrollable); !ok {
		t.Fatal("desktop overlay should implement fyne.Scrollable")
	}
	if _, ok := interface{}(dOverlay).(fyne.Draggable); ok {
		t.Fatal("desktop overlay must not be Draggable (steals text selection)")
	}
	if _, ok := interface{}(dOverlay).(fyne.Tappable); ok {
		t.Fatal("desktop overlay must not be Tappable (steals MouseDown)")
	}
}

func TestM21DesktopScrollEntryScrolledMovesScrollOffset(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	objects := make([]fyne.CanvasObject, 0, 30)
	for i := 0; i < 30; i++ {
		objects = append(objects, widget.NewLabel("a very tall settings line that must scroll"))
	}
	entry := widget.NewEntry()
	objects = append(objects, entry)
	content := container.NewVBox(objects...)
	scroll := container.NewVScroll(content)
	installScrollEntryOverlays(content, scroll, false)
	scroll.Resize(fyne.NewSize(200, 80))
	var overlay *desktopScrollEntryOverlay
	for _, obj := range content.Objects {
		if stack, ok := obj.(*fyne.Container); ok && len(stack.Objects) == 2 {
			if ov, ok := stack.Objects[1].(*desktopScrollEntryOverlay); ok && stack.Objects[0] == entry {
				overlay = ov
			}
		}
	}
	if overlay == nil {
		t.Fatal("desktop entry overlay not found in tall content")
	}
	overlay.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -30)})
	if scroll.Offset.Y != 30 {
		t.Fatalf("after wheel up 30px, offset Y = %v, want 30", scroll.Offset.Y)
	}
}

func TestM21MobileSortOptionsAreNotDesktopVisibleOnly(t *testing.T) {
	// Ratio/Queue are hidden desktop columns by default, but must be
	// offered on Android where there are no columns to enable.
	if !containsString(mobileSortOptions(), sortFieldLabel(model.SortByRatio)) ||
		!containsString(mobileSortOptions(), sortFieldLabel(model.SortByQueue)) {
		t.Fatalf("mobileSortOptions %v should include hidden-by-default Ratio/Queue", mobileSortOptions())
	}
	if strings.Contains(sortFieldLabel(model.SortByRatio), "sort.") {
		t.Fatal("ratio label should resolve via i18n, not fall back to the key")
	}
}
