package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// torrentCell is the main-table cell template: a background rectangle
// plus a canvas.Text (and, for the name column, a fixed-width icon
// slot in front of it, so names start at the same x for every
// status glyph). The background gives the whole row a highlight when
// selected and an alternating even/odd shade otherwise, so selection
// is visible across the entire row (Fyne Table selection is cell-only).
// The text is a canvas.Text (not widget.Label) so it can be vertically
// centred in the cell and does not clip at small row heights (16/20),
// where a Label's RichText inner padding pushed text down.
type torrentCell struct {
	widget.BaseWidget
	bg            *canvas.Rectangle
	text          *canvas.Text
	icon          *canvas.Text
	showIcon      bool
	showProgress  bool
	progress      float64
	progressFill  *canvas.Rectangle
	progressTrack *canvas.Rectangle
	// text2 is the right-hand part of a split progress percent:
	// the percent is centred, then cut at the fill edge so the
	// part over the fill and the part over the track can use
	// different colours (as in the original DrawProgressCell).
	text2 *canvas.Text
	// progressFull is the uncut percent string for the current
	// cell; Layout splits it into text (left) and text2 (right).
	progressFull string
}

func newTorrentCell() fyne.CanvasObject {
	c := &torrentCell{}
	c.bg = canvas.NewRectangle(color.Transparent)
	c.progressFill = canvas.NewRectangle(color.Transparent)
	c.progressTrack = canvas.NewRectangle(color.Transparent)
	c.text = canvas.NewText("", headerTextColor())
	c.text.TextSize = headerTextSize()
	c.text.Alignment = fyne.TextAlignLeading
	c.text2 = canvas.NewText("", headerTextColor())
	c.text2.TextSize = headerTextSize()
	c.text2.Alignment = fyne.TextAlignLeading
	c.icon = canvas.NewText("", headerTextColor())
	c.icon.TextSize = headerTextSize()
	c.icon.Alignment = fyne.TextAlignLeading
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
			barWidth := size.Width - 2*inset
			barHeight := size.Height - 2*inset
			if barWidth < 0 {
				barWidth = 0
			}
			if barHeight < 0 {
				barHeight = 0
			}
			// Track behind the fill (full bar width) so the
			// empty part reads as a bar, not as bare row zebra,
			// and the fill edge is always visible.
			if r.cell.progressTrack != nil {
				r.cell.progressTrack.Resize(fyne.NewSize(barWidth, barHeight))
				r.cell.progressTrack.Move(fyne.NewPos(inset, inset))
			}
			r.cell.progressFill.Resize(fyne.NewSize(progressFillWidth(barWidth, r.cell.progress), barHeight))
			r.cell.progressFill.Move(fyne.NewPos(inset, inset))
		} else {
			if r.cell.progressTrack != nil {
				r.cell.progressTrack.Resize(fyne.NewSize(0, 0))
			}
			r.cell.progressFill.Resize(fyne.NewSize(0, 0))
		}
	}
	if r.cell.text != nil {
		const pad = float32(4)
		const iconWidth = float32(20)
		// Icon slot: pad + fixed icon width + gap = 28px before text,
		// so the name starts at the same x regardless of glyph width.
		const iconTextX = pad + iconWidth + pad
		textH := headerTextHeight(r.cell.text)
		if textH > size.Height {
			textH = size.Height
		}
		if textH < 0 {
			textH = 0
		}
		y := (size.Height - textH) / 2
		if y < 0 {
			y = 0
		}
		if r.cell.showProgress {
			r.layoutProgressText(size.Width, textH, y)
		} else if r.cell.showIcon && r.cell.icon != nil {
			r.cell.text.Alignment = fyne.TextAlignLeading
			r.cell.icon.Resize(fyne.NewSize(iconWidth, textH))
			r.cell.icon.Move(fyne.NewPos(pad, y))
			width := size.Width - iconTextX
			if width < 0 {
				width = 0
			}
			r.cell.text.Resize(fyne.NewSize(width, textH))
			r.cell.text.Move(fyne.NewPos(iconTextX, y))
		} else {
			r.cell.text.Alignment = fyne.TextAlignLeading
			r.cell.text.Color = headerTextColor()
			if r.cell.icon != nil {
				r.cell.icon.Resize(fyne.NewSize(0, 0))
			}
			if r.cell.text2 != nil {
				r.cell.text2.Resize(fyne.NewSize(0, 0))
			}
			width := size.Width - pad
			if width < 0 {
				width = 0
			}
			r.cell.text.Resize(fyne.NewSize(width, textH))
			r.cell.text.Move(fyne.NewPos(pad, y))
		}
	}
}

// layoutProgressText draws the percent strictly centred in the bar,
// split at the fill edge like the original DrawProgressCell: the
// part over the fill uses a colour contrasting the fill, the part
// over the track uses the foreground colour. When the whole
// percent lies on one side (or it cannot be measured), it is drawn
// as one text in the matching colour.
func (r *torrentCellRenderer) layoutProgressText(cellWidth, textH, y float32) {
	const inset = float32(2)
	barWidth := cellWidth - 2*inset
	if barWidth < 0 {
		barWidth = 0
	}
	hideSecond := func() {
		if r.cell.text2 != nil {
			r.cell.text2.Resize(fyne.NewSize(0, 0))
		}
	}
	source := r.cell.progressFull
	if source == "" {
		source = r.cell.text.Text
	}
	fullW := renderedTextWidth(source, true)
	if fullW <= 0 || fullW >= barWidth || barWidth <= 0 {
		// No measurement, or the percent is wider than the bar:
		// one centred text, coloured by which side of the fill
		// edge the bar centre falls on.
		r.cell.text.Text = source
		r.cell.text.Alignment = fyne.TextAlignCenter
		if progressFillWidth(barWidth, r.cell.progress) > barWidth/2 {
			r.cell.text.Color = progressFillTextColor()
		} else {
			r.cell.text.Color = headerTextColor()
		}
		r.cell.text.Resize(fyne.NewSize(barWidth, textH))
		r.cell.text.Move(fyne.NewPos(inset, y))
		hideSecond()
		return
	}
	startX := inset + (barWidth-fullW)/2
	fillEdge := inset + progressFillWidth(barWidth, r.cell.progress)
	// Largest prefix of the percent that still fits left of the
	// fill edge; the next glyph belongs to the track side.
	runes := []rune(source)
	k, leftW := 0, float32(0)
	for k < len(runes) {
		if w := renderedTextWidth(string(runes[:k+1]), true); w <= fillEdge-startX {
			leftW, k = w, k+1
		} else {
			break
		}
	}
	if k == 0 {
		r.cell.text.Text = source
		r.cell.text.Alignment = fyne.TextAlignLeading
		r.cell.text.Color = headerTextColor()
		r.cell.text.Resize(fyne.NewSize(fullW, textH))
		r.cell.text.Move(fyne.NewPos(startX, y))
		hideSecond()
		return
	}
	if k == len(runes) {
		r.cell.text.Text = source
		r.cell.text.Alignment = fyne.TextAlignLeading
		r.cell.text.Color = progressFillTextColor()
		r.cell.text.Resize(fyne.NewSize(fullW, textH))
		r.cell.text.Move(fyne.NewPos(startX, y))
		hideSecond()
		return
	}
	r.cell.text.Text = string(runes[:k])
	r.cell.text.Alignment = fyne.TextAlignLeading
	r.cell.text.Color = progressFillTextColor()
	r.cell.text.Resize(fyne.NewSize(leftW, textH))
	r.cell.text.Move(fyne.NewPos(startX, y))
	if r.cell.text2 != nil {
		right := string(runes[k:])
		r.cell.text2.Text = right
		r.cell.text2.Alignment = fyne.TextAlignLeading
		r.cell.text2.Color = headerTextColor()
		r.cell.text2.TextSize = headerTextSize()
		r.cell.text2.TextStyle = fyne.TextStyle{Bold: true}
		r.cell.text2.Resize(fyne.NewSize(renderedTextWidth(right, true), textH))
		r.cell.text2.Move(fyne.NewPos(startX+leftW, y))
		r.cell.text2.Refresh()
	}
}

// renderedTextWidth measures text at the header text size, bold
// when bold is true; 0 when no app/driver is available.
func renderedTextWidth(text string, bold bool) float32 {
	if text == "" || fyne.CurrentApp() == nil {
		return 0
	}
	style := fyne.TextStyle{}
	if bold {
		style.Bold = true
	}
	sz, _ := fyne.CurrentApp().Driver().RenderedTextSize(text, headerTextSize(), style, nil)
	return sz.Width
}

// progressFillTextColor is the percent colour over the fill: the
// side of black/white that contrasts with the (darkened) primary
// fill, the analogue of the original clHighlightText.
func progressFillTextColor() color.Color {
	if fyne.CurrentApp() == nil {
		return color.Black
	}
	if isDarkColor(progressFillColor()) {
		return color.White
	}
	return color.Black
}

func (r *torrentCellRenderer) MinSize() fyne.Size {
	return fyne.NewSize(10, 10)
}

func (r *torrentCellRenderer) Paint(size fyne.Size) {}

func (r *torrentCellRenderer) Destroy() {}



// progressFillColor returns the fill colour: the primary colour,
// darkened on light themes so the bar (and white text over it)
// stands out against the white background instead of washing out.
func progressFillColor() color.Color {
	if fyne.CurrentApp() == nil {
		return color.Transparent
	}
	primary := theme.Color(theme.ColorNamePrimary)
	if fyne.CurrentApp().Settings().ThemeVariant() == theme.VariantLight {
		return darkenColor(primary, 0.8)
	}
	return primary
}

// progressTrackColor returns a subtle track colour: the background
// lightened on dark themes and darkened on light themes, clearly
// distinct from the row zebra but not competing with the fill.
func progressTrackColor() color.Color {
	base := theme.BackgroundColor()
	if isDarkColor(base) {
		return lightenColor(base, 0.15)
	}
	return darkenColor(base, 0.88)
}

func (r *torrentCellRenderer) Refresh() {
	if r.cell.icon != nil {
		r.cell.icon.TextSize = headerTextSize()
		r.cell.icon.Color = headerTextColor()
		r.cell.icon.TextStyle = fyne.TextStyle{}
		r.cell.icon.Refresh()
	}
	if r.cell.text != nil {
		r.cell.text.TextSize = headerTextSize()
		// Progress text colours are set in layoutProgressText (the
		// split at the fill edge); other cells use the foreground.
		if !r.cell.showProgress {
			r.cell.text.Color = headerTextColor()
		}
		if r.cell.showProgress {
			r.cell.text.TextStyle = fyne.TextStyle{Bold: true}
		} else {
			r.cell.text.TextStyle = fyne.TextStyle{}
		}
		r.cell.text.Refresh()
	}
	if r.cell.text2 != nil {
		r.cell.text2.TextSize = headerTextSize()
		r.cell.text2.TextStyle = fyne.TextStyle{Bold: true}
		r.cell.text2.Refresh()
	}
	if r.cell.progressFill != nil {
		r.cell.progressFill.FillColor = progressFillColor()
		r.cell.progressFill.Refresh()
	}
	if r.cell.progressTrack != nil {
		r.cell.progressTrack.FillColor = progressTrackColor()
		r.cell.progressTrack.Refresh()
	}
	r.cell.bg.Refresh()
}

func (r *torrentCellRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.cell.bg}
	if r.cell.progressFill != nil {
		objs = append(objs, r.cell.progressTrack, r.cell.progressFill)
	}
	if r.cell.icon != nil {
		objs = append(objs, r.cell.icon)
	}
	if r.cell.text != nil {
		objs = append(objs, r.cell.text)
	}
	if r.cell.text2 != nil {
		objs = append(objs, r.cell.text2)
	}
	return objs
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
