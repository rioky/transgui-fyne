package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestColumnDragHandleResize(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	var got int
	var ended int
	h := newColumnDragHandle(colIDSize, 1, func() int { return 110 },
		func(w int) { got = w },
		func(w int) { ended = w })
	h.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(50, 0)})
	if got != 160 {
		t.Fatalf("drag +50: got %d, want 160", got)
	}
	h.Dragged(fyneDragEvent(-20))
	// DragEnd persists the clamped total.
	h.DragEnd()
	if ended != 140 {
		t.Fatalf("DragEnd width = %d, want 140", ended)
	}
	// Clamp on large drag.
	h2 := newColumnDragHandle(colIDSize, 1, func() int { return 110 },
		func(w int) { got = w }, func(w int) {})
	h2.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(1000, 0)})
	if got != maxColumnWidth {
		t.Fatalf("clamped drag = %d, want %d", got, maxColumnWidth)
	}
	h2.DragEnd()
}

func fyneDragEvent(dx float32) *fyne.DragEvent {
	return &fyne.DragEvent{Dragged: fyne.NewDelta(dx, 0)}
}
