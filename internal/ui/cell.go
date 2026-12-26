package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// torrentCell is the main-table cell template: a background rectangle
// plus a label. The background gives the whole row a highlight when
// selected and an alternating even/odd shade otherwise, so selection
// is visible across the entire row (Fyne Table selection is cell-only).
type torrentCell struct {
	widget.BaseWidget
	label *widget.Label
	bg    *canvas.Rectangle
}

func newTorrentCell() fyne.CanvasObject {
	c := &torrentCell{}
	c.label = widget.NewLabel("")
	c.label.Truncation = fyne.TextTruncateEllipsis
	c.bg = canvas.NewRectangle(color.Transparent)
	c.ExtendBaseWidget(c)
	return c
}

func (c *torrentCell) CreateRenderer() fyne.WidgetRenderer {
	return &torrentCellRenderer{cell: c}
}

type torrentCellRenderer struct {
	cell *torrentCell
}

func (r *torrentCellRenderer) Layout(size fyne.Size) {
	r.cell.bg.Resize(size)
	r.cell.bg.Move(fyne.NewPos(0, 0))
	r.cell.label.Resize(size)
	r.cell.label.Move(fyne.NewPos(0, 0))
}

func (r *torrentCellRenderer) MinSize() fyne.Size {
	return fyne.NewSize(10, 10)
}

func (r *torrentCellRenderer) Paint(size fyne.Size) {}

func (r *torrentCellRenderer) Destroy() {}

func (r *torrentCellRenderer) Refresh() {
	// Background colour is set by UpdateCell; just refresh children.
	r.cell.bg.Refresh()
	r.cell.label.Refresh()
}

func (r *torrentCellRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.cell.bg, r.cell.label}
}

// darkenColor multiplies RGB by factor (0..1), preserving alpha.
func darkenColor(c color.Color, factor float64) color.RGBA {
	r, g, b, a := c.RGBA()
	// RGBA() returns 16-bit values; scale back to 8-bit range.
	return color.RGBA{
		R: uint8(float64(r>>8) * factor),
		G: uint8(float64(g>>8) * factor),
		B: uint64ToUint8(float64(b>>8) * factor),
		A: uint8(a >> 8),
	}
}

func uint64ToUint8(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// rowBackgroundColor returns the background for a data row: theme
// background for odd rows, darkened by ~8% for even rows. Selected
// rows use the theme selection colour instead (handled by caller).
func rowBackgroundColor(row int) color.Color {
	base := theme.BackgroundColor()
	if row%2 == 0 {
		return darkenColor(base, 0.92)
	}
	return base
}

// selectedRowColor returns the highlight colour for a selected row.
func selectedRowColor() color.Color {
	return theme.Color(theme.ColorNameSelection)
}
