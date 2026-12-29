package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// focusedScrollEntry builds a scrollableEntry stack over a tall VScroll
// (so the viewport can scroll) and returns the entry, its overlay and
// the scroll. The entry is left unfocused unless focusEntry is called.
func focusedScrollEntry(t *testing.T) (app fyne.App, entry *widget.Entry, overlay *scrollEntryOverlay, scroll *container.Scroll, cleanup func()) {
	t.Helper()
	app = test.NewApp()
	objects := make([]fyne.CanvasObject, 0, 30)
	for i := 0; i < 30; i++ {
		objects = append(objects, widget.NewLabel("a very tall settings line that must scroll"))
	}
	entry = widget.NewEntry()
	entry.SetText("hello world")
	objects = append(objects, entry)
	content := container.NewVBox(objects...)
	scroll = container.NewVScroll(content)
	installScrollEntryOverlays(content, scroll, true)
	scroll.Resize(fyne.NewSize(400, 200))
	w := test.NewWindow(scroll)
	cleanup = func() { w.Close(); app.Quit() }
	for _, obj := range content.Objects {
		if stack, ok := obj.(*fyne.Container); ok && len(stack.Objects) == 2 {
			if ov, ok := stack.Objects[1].(*scrollEntryOverlay); ok && stack.Objects[0] == entry {
				return app, entry, ov, scroll, cleanup
			}
		}
	}
	t.Fatal("entry overlay not found")
	return nil, nil, nil, nil, nil
}

func focusTestEntry(t *testing.T, entry *widget.Entry) {
	t.Helper()
	c := fyne.CurrentApp().Driver().CanvasForObject(entry)
	if c == nil {
		t.Fatal("no canvas for entry")
	}
	c.Focus(entry)
	if c.Focused() != fyne.Focusable(entry) {
		t.Fatal("entry did not take focus")
	}
}

func touchAt(x, y float32) *mobile.TouchEvent {
	return &mobile.TouchEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, y)}}
}

// A tap on an already focused field must place the cursor, not scroll
// or re-focus only. The driver unfocuses on press and turns a 4px
// wobble into a drag, so the overlay forwards TouchDown/TouchUp and
// synthesizes a TouchUp on DragEnd.
func TestM50FocusedTapPlacesCursor(t *testing.T) {
	_, entry, overlay, scroll, cleanup := focusedScrollEntry(t)
	defer cleanup()
	focusTestEntry(t, entry)
	entry.CursorColumn = len("hello world") // cursor at end

	overlay.TouchDown(touchAt(0, 10))
	overlay.TouchUp(touchAt(0, 10))
	if entry.CursorColumn != 0 {
		t.Fatalf("tap at x=0: CursorColumn = %d, want 0", entry.CursorColumn)
	}
	if scroll.Offset.Y != 0 {
		t.Fatalf("tap on focused field scrolled to Y=%v, want 0", scroll.Offset.Y)
	}
}

// A wobbled press on a focused field (Dragged + DragEnd, never
// TouchUp) must still place the cursor at the release position and
// must not scroll.
func TestM50FocusedWobblePlacesCursorOnDragEnd(t *testing.T) {
	_, entry, overlay, scroll, cleanup := focusedScrollEntry(t)
	defer cleanup()
	focusTestEntry(t, entry)
	entry.CursorColumn = 0 // cursor at start

	overlay.TouchDown(touchAt(0, 10))
	overlay.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(100000, 10)}, Dragged: fyne.NewDelta(100, 0)})
	overlay.DragEnd()
	if entry.CursorColumn != len("hello world") {
		t.Fatalf("wobble to far right: CursorColumn = %d, want %d", entry.CursorColumn, len("hello world"))
	}
	if scroll.Offset.Y != 0 {
		t.Fatalf("focused drag scrolled to Y=%v, want 0", scroll.Offset.Y)
	}
	if overlay.pressedFocused || overlay.dragMoved {
		t.Fatal("press state not cleared after DragEnd")
	}
}

// Unfocused fields still scroll on drag and focus on a stationary tap.
func TestM50UnfocusedDragScrollsAndTapFocuses(t *testing.T) {
	_, entry, overlay, scroll, cleanup := focusedScrollEntry(t)
	defer cleanup()

	overlay.TouchDown(touchAt(10, 10))
	overlay.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, -30)})
	if scroll.Offset.Y != 30 {
		t.Fatalf("unfocused drag: offset Y = %v, want 30", scroll.Offset.Y)
	}
	overlay.DragEnd()
	if overlay.pressedFocused {
		t.Fatal("unfocused drag marked pressedFocused")
	}

	overlay.TouchUp(touchAt(10, 10))
	c := fyne.CurrentApp().Driver().CanvasForObject(entry)
	if c == nil || c.Focused() != fyne.Focusable(entry) {
		t.Fatal("stationary tap on unfocused field should focus the entry")
	}
	// Once focused, arrow keys move the cursor via TypedKey.
	entry.CursorColumn = len("hello world")
	entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	if entry.CursorColumn != len("hello world")-1 {
		t.Fatalf("KeyLeft: CursorColumn = %d, want %d", entry.CursorColumn, len("hello world")-1)
	}
}
