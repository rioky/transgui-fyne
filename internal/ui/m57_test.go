package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// TestM57DetailsDividerDragsOneToOne checks the details-pane divider
// follows the mouse exactly in both directions: a 1px move changes
// the leading height by exactly 1px (up or down), with no
// accumulation drift and no jump at the start of the drag. Events
// are fed GL-style: Position stays at the grab offset (the driver
// compensates for the divider's own movement) and AbsolutePosition
// carries the true mouse position.
func TestM57DetailsDividerDragsOneToOne(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.rowHeight = 32

	leading := container.NewVScroll(widget.NewLabel("leading"))
	trailing := container.NewVScroll(widget.NewLabel("trailing"))
	split := newDetailsSplit(leading, trailing)
	split.SetOffset(0.54)
	w.SetContent(split.Container())
	w.Resize(fyne.NewSize(1200, 800))

	if got := leading.Size().Height; got != 424.98 && got != 425.02 {
		t.Fatalf("initial leading height = %v, want ~424.98 (0.54 of 787)", got)
	}
	divider := split.divider

	dragTo := func(mouseY float32, dy float32) {
		divider.Dragged(&fyne.DragEvent{
			PointEvent: fyne.PointEvent{
				Position:         fyne.NewPos(0, 2), // grab offset, as GL reports it
				AbsolutePosition: fyne.NewPos(0, mouseY),
			},
			Dragged: fyne.Delta{DX: 0, DY: dy},
		})
	}
	// Grab 2px into the divider at its current position. The test
	// window offsets its content by a few px, so AbsolutePosition
	// (canvas-root relative) must include the split's own position.
	splitPosY := split.Position().Y
	startMouseY := splitPosY + leading.Size().Height + 2

	// Drag up 30px in 1px steps: leading shrinks by exactly 1px each.
	prev := leading.Size().Height
	for i := float32(1); i <= 30; i++ {
		dragTo(startMouseY-i, -1)
		if got := leading.Size().Height; got != prev-1 {
			t.Errorf("up step %v: leading height %v -> %v (want -1)", i, prev, got)
		}
		prev = leading.Size().Height
	}
	divider.DragEnd()

	// Drag down 60px: back through the start position and 30px
	// further, growing by exactly 1px each step.
	for i := float32(1); i <= 60; i++ {
		dragTo(startMouseY-30+i, 1)
		if got := leading.Size().Height; got != prev+1 {
			t.Errorf("down step %v: leading height %v -> %v (want +1)", i, prev, got)
		}
		prev = leading.Size().Height
	}
	divider.DragEnd()

	// Hiding the trailing pane gives the leading object the full
	// height (no-selection state).
	trailing.Hide()
	split.Refresh()
	if got := leading.Size().Height; got != split.Size().Height {
		t.Errorf("hidden trailing: leading height = %v, want full %v", got, split.Size().Height)
	}
	trailing.Show()
	split.Refresh()
	if got := leading.Size().Height; got >= split.Size().Height {
		t.Errorf("shown trailing: leading height = %v, want less than full %v", got, split.Size().Height)
	}
}
