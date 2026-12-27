package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// torrentCell is the main-table cell template: a background rectangle
// plus a canvas.Text. The background gives the whole row a highlight when
// selected and an alternating even/odd shade otherwise, so selection
// is visible across the entire row (Fyne Table selection is cell-only).
// The text is a canvas.Text (not widget.Label) so it can be vertically
// centred in the cell and does not clip at small row heights (16/20),
// where a Label's RichText inner padding pushed text down.
type torrentCell struct {
	widget.BaseWidget
	bg           *canvas.Rectangle
	text         *canvas.Text
	showProgress bool
	progress     float64
	progressFill *canvas.Rectangle
}

func newTorrentCell() fyne.CanvasObject {
	c := &torrentCell{}
	c.bg = canvas.NewRectangle(color.Transparent)
	c.progressFill = canvas.NewRectangle(color.Transparent)
	c.text = canvas.NewText("", headerTextColor())
	c.text.TextSize = headerTextSize()
	c.text.Alignment = fyne.TextAlignLeading
	c.ExtendBaseWidget(c)
	return c
}

// clamp01 clamps v to [0, 1].
func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// progressFillWidth returns the width of a progress fill for a bar of
// the given width at the given progress fraction, clamping the
// fraction to [0, 1] so the fill never overflows or goes negative.
func progressFillWidth(width float32, progress float64) float32 {
	if width < 0 {
		width = 0
	}
	return width * float32(clamp01(progress))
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
	if r.cell.progressFill != nil {
		if r.cell.showProgress {
			const inset = float32(2)
			fillWidth := size.Width - 2*inset
			fillHeight := size.Height - 2*inset
			if fillWidth < 0 {
				fillWidth = 0
			}
			if fillHeight < 0 {
				fillHeight = 0
			}
			r.cell.progressFill.Resize(fyne.NewSize(progressFillWidth(fillWidth, r.cell.progress), fillHeight))
			r.cell.progressFill.Move(fyne.NewPos(inset, inset))
		} else {
			r.cell.progressFill.Resize(fyne.NewSize(0, 0))
		}
	}
	if r.cell.text != nil {
		const pad = float32(4)
		textH := headerTextHeight(r.cell.text)
		if textH > size.Height {
			textH = size.Height
		}
		if textH < 0 {
			textH = 0
		}
		width := size.Width - pad
		if width < 0 {
			width = 0
		}
		y := (size.Height - textH) / 2
		if y < 0 {
			y = 0
		}
		r.cell.text.Resize(fyne.NewSize(width, textH))
		r.cell.text.Move(fyne.NewPos(pad, y))
	}
}

func (r *torrentCellRenderer) MinSize() fyne.Size {
	return fyne.NewSize(10, 10)
}

func (r *torrentCellRenderer) Paint(size fyne.Size) {}

func (r *torrentCellRenderer) Destroy() {}

func (r *torrentCellRenderer) Refresh() {
	if r.cell.text != nil {
		r.cell.text.TextSize = headerTextSize()
		r.cell.text.Color = headerTextColor()
		r.cell.text.Refresh()
	}
	if r.cell.progressFill != nil {
		if fyne.CurrentApp() != nil {
			r.cell.progressFill.FillColor = theme.Color(theme.ColorNamePrimary)
		}
		r.cell.progressFill.Refresh()
	}
	r.cell.bg.Refresh()
}

func (r *torrentCellRenderer) Objects() []fyne.CanvasObject {
	if r.cell.progressFill != nil {
		return []fyne.CanvasObject{r.cell.bg, r.cell.progressFill, r.cell.text}
	}
	return []fyne.CanvasObject{r.cell.bg, r.cell.text}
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

// truncateToWidth truncates text to fit maxWidth (px) using the theme
// text size, appending "…" when truncated. Returns text unchanged if
// it already fits or when no app/driver is available (tests).
func truncateToWidth(text string, maxWidth float32) string {
	if text == "" || maxWidth <= 0 {
		return text
	}
	if fyne.CurrentApp() == nil {
		return text
	}
	size, _ := fyne.CurrentApp().Driver().RenderedTextSize(text, headerTextSize(), fyne.TextStyle{}, nil)
	if size.Width <= maxWidth {
		return text
	}
	ellipsis, _ := fyne.CurrentApp().Driver().RenderedTextSize("…", headerTextSize(), fyne.TextStyle{}, nil)
	if ellipsis.Width >= maxWidth {
		return ""
	}
	runes := []rune(text)
	fits := func(k int) bool {
		s, _ := fyne.CurrentApp().Driver().RenderedTextSize(string(runes[:k])+"…", headerTextSize(), fyne.TextStyle{}, nil)
		return s.Width <= maxWidth
	}
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if fits(mid) {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return string(runes[:lo]) + "…"
}

// isDarkColor reports whether c's luminance (0.299R+0.587G+0.114B
// on 8-bit components) is below the midpoint.
func isDarkColor(c color.Color) bool {
	r, g, b, _ := c.RGBA()
	lum := 0.299*float64(r>>8) + 0.587*float64(g>>8) + 0.114*float64(b>>8)
	return lum < 128
}

// lightenColor mixes c toward white by amount (0..1), preserving alpha.
func lightenColor(c color.Color, amount float64) color.RGBA {
	r, g, b, a := c.RGBA()
	mix := func(v uint32) uint8 {
		return uint64ToUint8(float64(v>>8)*(1-amount) + 255*amount)
	}
	return color.RGBA{R: mix(r), G: mix(g), B: mix(b), A: uint8(a >> 8)}
}

// rowBackgroundColor returns the background for a data row: theme
// background for odd rows, contrast-adjusted for even rows. On a
// dark theme even rows are lightened by 6% toward white (14% was
// too strong; darkening 8% is too subtle on dark backgrounds); on
// a light theme even rows are darkened by ~8%. Selected rows use
// the theme selection colour instead (handled by caller).
func rowBackgroundColor(row int) color.Color {
	base := theme.BackgroundColor()
	if row%2 == 0 {
		if isDarkColor(base) {
			return lightenColor(base, 0.06)
		}
		return darkenColor(base, 0.92)
	}
	return base
}

// selectedRowColor returns the highlight colour for a selected row.
func selectedRowColor() color.Color {
	return theme.Color(theme.ColorNameSelection)
}
