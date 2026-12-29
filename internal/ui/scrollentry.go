package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"
)

// scrollEntryOverlay is a transparent Draggable+Touchable layer stacked
// on top of a *widget.Entry inside a vertical Scroll. On Android the
// driver picks the deepest Draggable/Touchable under the press point,
// so a bare Entry wins over the Scroll and a swipe starting on the
// field drags the Entry (a no-op on mobile) instead of scrolling, and
// its TouchDown focuses the field immediately. The overlay, being
// stacked last, wins both hit tests: a drag forwards its delta to the
// Scroll, while a stationary tap focuses the Entry on TouchUp.
//
// When the Entry is already focused the touch belongs to the field,
// not the scroll: the driver unfocuses on press and turns any finger
// wobble (4px) into a drag, so a tap meant to move the cursor would
// scroll the screen instead. The overlay then forwards TouchDown and
// TouchUp to the Entry (which places the cursor), swallows Dragged,
// and synthesizes a TouchUp at the release position on DragEnd.
//
// Mobile only: on desktop this overlay would also win MouseDown and
// Dragged, so the Entry never saw them and its text could not be
// placed or selected by the mouse (only focused via Tapped). Desktop
// uses desktopScrollEntryOverlay instead, which is Scrollable-only.
type scrollEntryOverlay struct {
	widget.BaseWidget

	entry    *widget.Entry
	scroll   *container.Scroll
	dragging bool
	// pressedFocused marks a press that started on an already
	// focused Entry: touches belong to the field until release.
	pressedFocused bool
	dragMoved      bool
	lastDragPos    fyne.Position
}

var (
	_ fyne.Draggable   = (*scrollEntryOverlay)(nil)
	_ fyne.Scrollable  = (*scrollEntryOverlay)(nil)
	_ fyne.Tappable    = (*scrollEntryOverlay)(nil)
	_ mobile.Touchable = (*scrollEntryOverlay)(nil)
)

// entryFocused reports whether the Entry is the canvas's focused
// widget. The overlay and Entry share geometry in the Max stack, so
// touch positions relative to the overlay are relative to the Entry.
func (o *scrollEntryOverlay) entryFocused() bool {
	if o.entry == nil || fyne.CurrentApp() == nil {
		return false
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(o.entry)
	return c != nil && c.Focused() == fyne.Focusable(o.entry)
}

func (o *scrollEntryOverlay) TouchDown(ev *mobile.TouchEvent) {
	if o.entryFocused() && !o.entry.Disabled() {
		o.pressedFocused = true
		o.entry.TouchDown(ev)
		return
	}
	// Unfocused: defer focus to TouchUp so a scroll starting on a
	// field does not pop the keyboard up.
}

func (o *scrollEntryOverlay) TouchUp(ev *mobile.TouchEvent) {
	if o.entry == nil {
		return
	}
	if o.pressedFocused {
		o.pressedFocused = false
		o.dragMoved = false
		focusEntry(o.entry)
		o.entry.TouchUp(ev)
		return
	}
	if o.dragging {
		return
	}
	focusEntry(o.entry)
}

func (o *scrollEntryOverlay) TouchCancel(*mobile.TouchEvent) {
	o.pressedFocused = false
	o.dragMoved = false
}

func (o *scrollEntryOverlay) Tapped(*fyne.PointEvent) {
	focusEntry(o.entry)
}

func (o *scrollEntryOverlay) Scrolled(e *fyne.ScrollEvent) {
	forwardScroll(o.scroll, e)
}

func (o *scrollEntryOverlay) Dragged(e *fyne.DragEvent) {
	if o.pressedFocused {
		// A cursor move, not a scroll: remember where the finger
		// ended so DragEnd can synthesize a TouchUp there (a
		// wobbled tap never reaches TouchUp, only DragEnd).
		o.dragMoved = true
		o.lastDragPos = e.Position
		return
	}
	o.dragging = true
	if o.scroll == nil {
		return
	}
	// Vertical scroll only: ignore horizontal finger drift.
	ev := &fyne.DragEvent{Dragged: fyne.NewDelta(0, e.Dragged.DY)}
	if d, ok := interface{}(o.scroll).(fyne.Draggable); ok {
		d.Dragged(ev)
		return
	}
	o.scroll.Scrolled(&fyne.ScrollEvent{Scrolled: ev.Dragged})
}

func (o *scrollEntryOverlay) DragEnd() {
	if o.pressedFocused {
		o.pressedFocused = false
		if o.dragMoved {
			o.dragMoved = false
			focusEntry(o.entry)
			o.entry.TouchUp(&mobile.TouchEvent{
				PointEvent: fyne.PointEvent{Position: o.lastDragPos},
			})
		}
		return
	}
	o.dragging = false
	if o.scroll != nil {
		if d, ok := interface{}(o.scroll).(fyne.Draggable); ok {
			d.DragEnd()
		}
	}
}

func (o *scrollEntryOverlay) CreateRenderer() fyne.WidgetRenderer {
	return &scrollEntryOverlayRenderer{}
}

// desktopScrollEntryOverlay is a transparent Scrollable-only layer
// stacked on top of a *widget.Entry inside a vertical Scroll. It is
// deliberately NOT Draggable/Tappable/Mouseable: the desktop driver
// picks the deepest such object under the press, so any of those
// interfaces here would swallow MouseDown/Dragged/MouseUp (text
// selection, double-click word select, right-click menu) and leave
// only Tapped -> focus. With Scrollable alone, the Entry gets every
// mouse event and the wheel over a field still forwards to the
// enclosing Scroll instead of being lost.
type desktopScrollEntryOverlay struct {
	widget.BaseWidget

	scroll *container.Scroll
}

var _ fyne.Scrollable = (*desktopScrollEntryOverlay)(nil)

func (o *desktopScrollEntryOverlay) Scrolled(e *fyne.ScrollEvent) {
	forwardScroll(o.scroll, e)
}

func (o *desktopScrollEntryOverlay) CreateRenderer() fyne.WidgetRenderer {
	return &scrollEntryOverlayRenderer{}
}

// forwardScroll passes a wheel event on over a field to the enclosing
// Scroll, so a dialog scrolls instead of the Entry absorbing it.
func forwardScroll(scroll *container.Scroll, e *fyne.ScrollEvent) {
	if scroll == nil || e == nil {
		return
	}
	if s, ok := interface{}(scroll).(fyne.Scrollable); ok {
		s.Scrolled(e)
		return
	}
	if d, ok := interface{}(scroll).(fyne.Draggable); ok {
		// Vertical wheel only: ignore horizontal drift, like Dragged.
		d.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, e.Scrolled.DY)})
	}
}

type scrollEntryOverlayRenderer struct{}

func (r *scrollEntryOverlayRenderer) Layout(fyne.Size) {}
func (r *scrollEntryOverlayRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 0)
}
func (r *scrollEntryOverlayRenderer) Paint(fyne.Size) {}
func (r *scrollEntryOverlayRenderer) Destroy()        {}
func (r *scrollEntryOverlayRenderer) Refresh()        {}
func (r *scrollEntryOverlayRenderer) Objects() []fyne.CanvasObject {
	return nil
}

func focusEntry(e *widget.Entry) {
	if e == nil || fyne.CurrentApp() == nil {
		return
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(e); c != nil {
		c.Focus(e)
	}
}

// scrollableEntry wraps entry in a Max stack with a transparent
// scroll overlay on top. The stack's MinSize is driven by the Entry
// (the overlay reports 0x0), and the overlay is last so it wins the
// driver's deepest-object hit tests (mobile drag/tap, desktop wheel).
func scrollableEntry(entry *widget.Entry, scroll *container.Scroll, isMobile bool) fyne.CanvasObject {
	var overlay fyne.CanvasObject
	if isMobile {
		o := &scrollEntryOverlay{entry: entry, scroll: scroll}
		o.ExtendBaseWidget(o)
		overlay = o
	} else {
		o := &desktopScrollEntryOverlay{scroll: scroll}
		o.ExtendBaseWidget(o)
		overlay = o
	}
	return container.NewMax(entry, overlay)
}

// installScrollEntryOverlays replaces every *widget.Entry in the
// content tree with a scrollableEntry stack bound to scroll. It
// recurses into containers and widget.Form items; other widgets are
// left alone. Call it after creating the Scroll, then Refresh it.
func installScrollEntryOverlays(content fyne.CanvasObject, scroll *container.Scroll, isMobile bool) {
	if content == nil || scroll == nil {
		return
	}
	switch obj := content.(type) {
	case *fyne.Container:
		// A stack already wrapped by scrollableEntry (entry + overlay)
		// must not be re-wrapped, so install is idempotent.
		if len(obj.Objects) == 2 {
			switch obj.Objects[1].(type) {
			case *scrollEntryOverlay, *desktopScrollEntryOverlay:
				return
			}
		}
		for i, child := range obj.Objects {
			if entry, ok := child.(*widget.Entry); ok {
				obj.Objects[i] = scrollableEntry(entry, scroll, isMobile)
				continue
			}
			installScrollEntryOverlays(child, scroll, isMobile)
		}
	case *widget.Form:
		for _, item := range obj.Items {
			if entry, ok := item.Widget.(*widget.Entry); ok {
				item.Widget = scrollableEntry(entry, scroll, isMobile)
			}
		}
	}
}

// scrollableVScroll wraps content in a VScroll, always installing
// scroll-entry overlays: on mobile so swipes starting on a field
// scroll instead of focusing it, and on desktop so a wheel scroll
// over a field scrolls the dialog instead of the Entry text.
func (c *controller) scrollableVScroll(content fyne.CanvasObject) *container.Scroll {
	scroll := container.NewVScroll(content)
	installScrollEntryOverlays(content, scroll, c != nil && c.isMobile)
	scroll.Refresh()
	return scroll
}
