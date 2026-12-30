package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// detailsSplit is a vertical split between the main area (leading)
// and the details pane (trailing) with a draggable divider. It
// replaces container.NewVSplit: Fyne's divider accumulates Dragged
// deltas and compensates Position for the divider's own movement,
// which jitters when dragging up — the divider chases the mouse
// through the layout pass. This divider positions from the event's
// AbsolutePosition instead, so every event maps directly to a
// leading height and the drag is 1:1 in both directions.
//
// Offset is the fraction of the available height (total minus the
// divider thickness) given to the leading object, clamped to the
// children's MinSizes during layout. With no selection the
// trailing pane is hidden and the leading object takes the full
// height (see updateSelectionButtons).
type detailsSplit struct {
	// cont is the actual CanvasObject placed in the root layout.
	// The split state lives here, not in an embedded Container:
	// Fyne's object-tree walk recognises only *fyne.Container
	// (and fyne.Widget), so a struct embedding Container by
	// value would have no children painted at all.
	cont      *fyne.Container
	Offset    float64
	leading   fyne.CanvasObject
	trailing  fyne.CanvasObject
	divider   *detailsDivider
}

func newDetailsSplit(leading, trailing fyne.CanvasObject) *detailsSplit {
	s := &detailsSplit{leading: leading, trailing: trailing}
	s.divider = newDetailsDivider(s)
	s.cont = fyne.NewContainerWithLayout(detailsSplitLayout{split: s},
		leading, s.divider, trailing)
	return s
}

// Container returns the CanvasObject to place in a parent layout.
func (s *detailsSplit) Container() *fyne.Container { return s.cont }

// SetOffset sets the leading fraction and re-lays out. Values
// outside [0, 1] are clamped by the layout against the children's
// MinSizes.
func (s *detailsSplit) SetOffset(offset float64) {
	if s.Offset == offset {
		return
	}
	s.Offset = offset
	s.cont.Refresh()
}

func (s *detailsSplit) Size() fyne.Size      { return s.cont.Size() }
func (s *detailsSplit) Position() fyne.Position { return s.cont.Position() }
func (s *detailsSplit) Refresh()             { s.cont.Refresh() }

type detailsSplitLayout struct {
	split *detailsSplit
}

func (l detailsSplitLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	s := l.split
	if len(objects) < 3 {
		return
	}
	leading, divider, trailing := objects[0], objects[1], objects[2]
	if !leading.Visible() {
		divider.Hide()
		trailing.Move(fyne.NewPos(0, 0))
		trailing.Resize(size)
		return
	}
	if !trailing.Visible() {
		divider.Hide()
		leading.Move(fyne.NewPos(0, 0))
		leading.Resize(size)
		return
	}
	divider.Show()
	thickness := detailsDividerThickness()
	avail := size.Height - thickness
	if avail <= 0 {
		leading.Move(fyne.NewPos(0, 0))
		leading.Resize(fyne.NewSize(size.Width, 0))
		divider.Move(fyne.NewPos(0, 0))
		divider.Resize(fyne.NewSize(size.Width, thickness))
		trailing.Move(fyne.NewPos(0, thickness))
		trailing.Resize(fyne.NewSize(size.Width, 0))
		return
	}
	lh := float32(s.Offset * float64(avail))
	minL := leading.MinSize().Height
	minT := trailing.MinSize().Height
	if maxL := avail - minT; minL <= maxL {
		if lh < minL {
			lh = minL
		}
		if lh > maxL {
			lh = maxL
		}
	} else {
		// Both children want more than fits: share by MinSize.
		lh = avail * minL / (minL + minT)
	}
	leading.Move(fyne.NewPos(0, 0))
	leading.Resize(fyne.NewSize(size.Width, lh))
	divider.Move(fyne.NewPos(0, lh))
	divider.Resize(fyne.NewSize(size.Width, thickness))
	trailing.Move(fyne.NewPos(0, lh+thickness))
	trailing.Resize(fyne.NewSize(size.Width, avail-lh))
}

func (l detailsSplitLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) < 3 {
		return fyne.Size{}
	}
	leading, trailing := objects[0], objects[2]
	if !leading.Visible() {
		return trailing.MinSize()
	}
	if !trailing.Visible() {
		return leading.MinSize()
	}
	min := fyne.NewSize(
		fyne.Max(leading.MinSize().Width, trailing.MinSize().Width),
		leading.MinSize().Height+detailsDividerThickness()+trailing.MinSize().Height,
	)
	return min
}

func detailsDividerThickness() float32 {
	if pad := theme.Size(theme.SizeNameSplitThickness); pad > 0 {
		return pad
	}
	return 5 // same fallback as container's splitDefaultThickness
}

// detailsDivider is the draggable handle between the main area and
// the details pane. Dragged positions from the event's
// AbsolutePosition (canvas-root relative) minus the split's own
// position, so the leading height follows the mouse exactly,
// without accumulating deltas or compensating for the divider's
// own movement.
type detailsDivider struct {
	widget.BaseWidget
	split   *detailsSplit
	hovered bool
	grabY   *float32 // offset of the press within the divider (first Dragged only)
}

func newDetailsDivider(s *detailsSplit) *detailsDivider {
	d := &detailsDivider{split: s}
	d.ExtendBaseWidget(d)
	return d
}

func (d *detailsDivider) CreateRenderer() fyne.WidgetRenderer {
	d.ExtendBaseWidget(d)
	th := d.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	background := canvas.NewRectangle(th.Color(theme.ColorNameShadow, v))
	foreground := canvas.NewRectangle(th.Color(theme.ColorNameForeground, v))
	return &detailsDividerRenderer{divider: d, background: background, foreground: foreground,
		objects: []fyne.CanvasObject{background, foreground}}
}

func (d *detailsDivider) Cursor() desktop.Cursor {
	return desktop.VResizeCursor
}

func (d *detailsDivider) Dragged(e *fyne.DragEvent) {
	s := d.split
	if s == nil {
		return
	}
	if d.grabY == nil {
		grab := e.Position.Y
		d.grabY = &grab
	}
	// AbsolutePosition is canvas-root relative; the split's
	// Position() is relative to the window content (which sits at
	// the root), so the difference is the mouse Y in split
	// coordinates. Subtract the grab offset to get the leading
	// height the user is pointing at.
	mouseY := e.AbsolutePosition.Y - s.Position().Y
	avail := s.Size().Height - detailsDividerThickness()
	if avail <= 0 {
		return
	}
	s.SetOffset(float64(mouseY-*d.grabY) / float64(avail))
}

func (d *detailsDivider) DragEnd() {
	d.grabY = nil
}

func (d *detailsDivider) MouseIn(*desktop.MouseEvent) {
	d.hovered = true
	d.Refresh()
}

func (d *detailsDivider) MouseMoved(*desktop.MouseEvent) {}

func (d *detailsDivider) MouseOut() {
	d.hovered = false
	d.Refresh()
}

type detailsDividerRenderer struct {
	divider    *detailsDivider
	background *canvas.Rectangle
	foreground *canvas.Rectangle
	objects    []fyne.CanvasObject
}

func (r *detailsDividerRenderer) Destroy() {}

func (r *detailsDividerRenderer) Layout(size fyne.Size) {
	r.background.Resize(size)
	// Grip handle: centred horizontally, handleThickness tall
	// inside the divider band (mirrors container's divider).
	handleLen := theme.Size(theme.SizeNamePadding) * 4
	handleTh := theme.Size(theme.SizeNameSeparatorThickness)
	if handleTh <= 0 {
		handleTh = 2
	}
	x := (size.Width - handleLen) / 2
	y := (size.Height - handleTh) / 2
	r.foreground.Move(fyne.NewPos(x, y))
	r.foreground.Resize(fyne.NewSize(handleLen, handleTh))
}

func (r *detailsDividerRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, detailsDividerThickness())
}

func (r *detailsDividerRenderer) Refresh() {
	th := r.divider.Theme()
	v := fyne.CurrentApp().Settings().ThemeVariant()
	if r.divider.hovered {
		r.background.FillColor = th.Color(theme.ColorNameHover, v)
	} else {
		r.background.FillColor = th.Color(theme.ColorNameShadow, v)
	}
	r.background.Refresh()
	r.foreground.FillColor = th.Color(theme.ColorNameForeground, v)
	r.foreground.Refresh()
	r.Layout(r.divider.Size())
}

func (r *detailsDividerRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}
