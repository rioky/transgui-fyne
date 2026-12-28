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
// Mobile only: on desktop this overlay would also win MouseDown and
// Dragged, so the Entry never saw them and its text could not be
// placed or selected by the mouse (only focused via Tapped). Desktop
// uses desktopScrollEntryOverlay instead, which is Scrollable-only.
type scrollEntryOverlay struct {
	widget.BaseWidget

	entry    *widget.Entry
	scroll   *container.Scroll
	dragging bool
}

var (
	_ fyne.Draggable   = (*scrollEntryOverlay)(nil)
	_ fyne.Scrollable  = (*scrollEntryOverlay)(nil)
	_ fyne.Tappable    = (*scrollEntryOverlay)(nil)
	_ mobile.Touchable = (*scrollEntryOverlay)(nil)
)

func (o *scrollEntryOverlay) TouchDown(*mobile.TouchEvent) {
	// Defer focus: only a tap that did not turn into a drag should
	// open the keyboard, otherwise every scroll starting on a field
	// would pop the keyboard up.
}

func (o *scrollEntryOverlay) TouchUp(*mobile.TouchEvent) {
	if o.dragging || o.entry == nil {
		return
	}
	focusEntry(o.entry)
}

func (o *scrollEntryOverlay) TouchCancel(*mobile.TouchEvent) {}

func (o *scrollEntryOverlay) Tapped(*fyne.PointEvent) {
	focusEntry(o.entry)
}

func (o *scrollEntryOverlay) Scrolled(e *fyne.ScrollEvent) {
	forwardScroll(o.scroll, e)
}

func (o *scrollEntryOverlay) Dragged(e *fyne.DragEvent) {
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
