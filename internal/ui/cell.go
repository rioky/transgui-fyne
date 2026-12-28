package ui

import (
	"fmt"
	"image/color"
	"sync"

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

// layoutProgressBar sizes the track/fill rects for the cell's
// current size and progress. Layout calls it on resize, and
// applyProgressText calls it from UpdateCell: Fyne reuses pooled
// cells by row index and only re-lays them out when the size
// changes, so without the UpdateCell call a filter change left
// the fill from the previous torrent at that row index while the
// percent text was already new.
func (c *torrentCell) layoutProgressBar(size fyne.Size) {
	if c.progressFill == nil {
		return
	}
	if c.showProgress {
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
		if c.progressTrack != nil {
			c.progressTrack.Resize(fyne.NewSize(barWidth, barHeight))
			c.progressTrack.Move(fyne.NewPos(inset, inset))
		}
		c.progressFill.Resize(fyne.NewSize(progressFillWidth(barWidth, c.progress), barHeight))
		c.progressFill.Move(fyne.NewPos(inset, inset))
	} else {
		if c.progressTrack != nil {
			c.progressTrack.Resize(fyne.NewSize(0, 0))
		}
		c.progressFill.Resize(fyne.NewSize(0, 0))
	}
}

func (r *torrentCellRenderer) Layout(size fyne.Size) {
	r.cell.bg.Resize(size)
	r.cell.bg.Move(fyne.NewPos(0, 0))
	r.cell.layoutProgressBar(size)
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
			positionProgressText(r.cell.text, r.cell.text2, size.Width, textH, y, r.cell.progress, r.cell.progressFull)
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
			hideProgressText2(r.cell.text2)
			width := size.Width - pad
			if width < 0 {
				width = 0
			}
			r.cell.text.Resize(fyne.NewSize(width, textH))
			r.cell.text.Move(fyne.NewPos(pad, y))
		}
	}
}

// progressSplit is the layout of a centred percent cut at the
// fill edge: either a single text (split=false) in singleColor,
// or two contiguous parts, left over the fill and right over the
// track.
type progressSplit struct {
	split       bool
	startX      float32
	leftW       float32
	rightW      float32
	leftText    string
	rightText   string
	leftColor   color.Color
	rightColor  color.Color
	singleColor color.Color
	centered    bool
}

// computeProgressSplit computes the split of the full percent for
// a bar of barWidth, like the original DrawProgressCell: the part
// over the fill uses a colour contrasting the fill, the part
// over the track uses the foreground colour. When the whole
// percent lies on one side it is drawn as one leading text in
// that side's colour; when it cannot be measured (or is wider
// than the bar) it is one centred text coloured by which side
// of the fill edge the bar centre falls on. The glyph straddling
// the fill edge is coloured by which side its centre falls on,
// so it flips once half of it has crossed the edge rather than
// only once it has crossed whole — the closest whole-glyph
// analogue of the original's pixel-wise TextRect clipping (Fyne
// canvas.Text has no clip width).
func computeProgressSplit(barWidth float32, progress float64, source string) progressSplit {
	const inset = float32(2)
	if barWidth <= 0 {
		return progressSplit{centered: true, singleColor: headerTextColor()}
	}
	fullW := renderedTextWidth(source, true)
	if fullW <= 0 || fullW >= barWidth {
		if progressFillWidth(barWidth, progress) > barWidth/2 {
			return progressSplit{centered: true, singleColor: progressFillTextColor()}
		}
		return progressSplit{centered: true, singleColor: headerTextColor()}
	}
	startX := inset + (barWidth-fullW)/2
	fillEdge := inset + progressFillWidth(barWidth, progress)
	// Largest prefix whose glyph centres still fall left of the
	// fill edge; the next glyph belongs to the track side.
	runes := []rune(source)
	k, leftW := 0, float32(0)
	for k < len(runes) {
		if w := renderedTextWidth(string(runes[:k+1]), true); (leftW+w)/2 <= fillEdge-startX {
			leftW, k = w, k+1
		} else {
			break
		}
	}
	switch {
	case k == 0:
		return progressSplit{startX: startX, leftW: fullW, singleColor: headerTextColor()}
	case k == len(runes):
		return progressSplit{startX: startX, leftW: fullW, singleColor: progressFillTextColor()}
	default:
		return progressSplit{
			split: true, startX: startX, leftW: leftW, rightW: fullW - leftW,
			leftText: string(runes[:k]), rightText: string(runes[k:]),
			leftColor: progressFillTextColor(), rightColor: headerTextColor(),
		}
	}
}

// colorEq reports whether two colors have the same RGBA values.
func colorEq(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == b
	}
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}

// hideProgressText2 clears the split-progress second text. Resize
// alone does not hide a Leading canvas.Text (it draws at its
// MinSize), so clear the string and hide it, or the previous
// right part lingers at its old position over the full text.
func hideProgressText2(text2 *canvas.Text) {
	if text2 == nil {
		return
	}
	text2.Text = ""
	text2.Resize(fyne.NewSize(0, 0))
	text2.Move(fyne.NewPos(0, 0))
	text2.Hide()
	text2.Refresh()
}

// positionProgressText draws the centred percent (split at the
// fill edge) into text/text2 for a cell of cellWidth. It is
// called from Layout on resize and from UpdateCell, because
// Fyne lays cells out before updating them and only re-lays
// them out when the size changes.
func positionProgressText(text, text2 *canvas.Text, cellWidth, textH, y float32, progress float64, source string) {
	const inset = float32(2)
	barWidth := cellWidth - 2*inset
	if barWidth < 0 {
		barWidth = 0
	}
	if source == "" && text != nil {
		source = text.Text
	}
	sp := computeProgressSplit(barWidth, progress, source)
	if !sp.split {
		wantAlign := fyne.TextAlignLeading
		if sp.centered {
			wantAlign = fyne.TextAlignCenter
		}
		// Resize/Move early-return when unchanged, so only a
		// Text/Color/Alignment change needs a texture regen:
		// most polls leave the percent unchanged.
		changed := text.Text != source || !colorEq(text.Color, sp.singleColor) || text.Alignment != wantAlign
		text.Text = source
		text.Alignment = wantAlign
		text.Color = sp.singleColor
		if sp.centered {
			text.Resize(fyne.NewSize(barWidth, textH))
			text.Move(fyne.NewPos(inset, y))
		} else {
			text.Resize(fyne.NewSize(sp.leftW, textH))
			text.Move(fyne.NewPos(sp.startX, y))
		}
		hideProgressText2(text2)
		if changed {
			text.Refresh()
		}
		return
	}
	changed := text.Text != sp.leftText || !colorEq(text.Color, sp.leftColor) || text.Alignment != fyne.TextAlignLeading
	text.Text = sp.leftText
	text.Alignment = fyne.TextAlignLeading
	text.Color = sp.leftColor
	text.Resize(fyne.NewSize(sp.leftW, textH))
	text.Move(fyne.NewPos(sp.startX, y))
	if changed {
		text.Refresh()
	}
	if text2 != nil {
		changed2 := text2.Text != sp.rightText || !colorEq(text2.Color, sp.rightColor) ||
			text2.Alignment != fyne.TextAlignLeading || !text2.Visible()
		text2.Show()
		text2.Text = sp.rightText
		text2.Alignment = fyne.TextAlignLeading
		text2.Color = sp.rightColor
		text2.TextSize = headerTextSize()
		text2.TextStyle = fyne.TextStyle{Bold: true}
		text2.Resize(fyne.NewSize(sp.rightW, textH))
		text2.Move(fyne.NewPos(sp.startX+sp.leftW, y))
		if changed2 {
			text2.Refresh()
		}
	}
}

// applyProgressText repositions the percent for the cell's
// current size, called from UpdateCell so a poll refresh does
// not leave the split/colours from the previous layout.
func (c *torrentCell) applyProgressText() {
	if c.Size().Width <= 0 {
		return
	}
	// Resize only runs Layout when the size changes, so re-size
	// the fill/track here too, or a reused cell keeps the bar
	// from the previous torrent at this row index.
	c.layoutProgressBar(c.Size())
	textH := headerTextHeight(c.text)
	if textH > c.Size().Height {
		textH = c.Size().Height
	}
	if textH < 0 {
		textH = 0
	}
	y := (c.Size().Height - textH) / 2
	if y < 0 {
		y = 0
	}
	positionProgressText(c.text, c.text2, c.Size().Width, textH, y, c.progress, c.progressFull)
}

// renderedTextWidth measures text at the header text size, bold
// when bold is true; 0 when no app/driver is available. Results
// are cached: progress splits measure the full percent and every
// prefix on every refresh, and the set of possible percent
// strings (and their prefixes) is tiny, so a poll over a busy
// grid should not re-measure the same glyphs hundreds of times.
var textWidthCache struct {
	mu sync.Mutex
	m  map[string]float32
}

func renderedTextWidth(text string, bold bool) float32 {
	if text == "" || fyne.CurrentApp() == nil {
		return 0
	}
	key := fmt.Sprintf("%s|%v|%v", text, bold, headerTextSize())
	textWidthCache.mu.Lock()
	if w, ok := textWidthCache.m[key]; ok {
		textWidthCache.mu.Unlock()
		return w
	}
	textWidthCache.mu.Unlock()
	style := fyne.TextStyle{}
	if bold {
		style.Bold = true
	}
	sz, _ := fyne.CurrentApp().Driver().RenderedTextSize(text, headerTextSize(), style, nil)
	textWidthCache.mu.Lock()
	if textWidthCache.m == nil {
		textWidthCache.m = make(map[string]float32)
	}
	textWidthCache.m[key] = sz.Width
	textWidthCache.mu.Unlock()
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
		// Progress text colours are set in positionProgressText (the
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
// it already fits or when no app/driver is available (tests). Results
// are cached: UpdateCell re-truncates every visible cell on every
// full refresh (poll, click, filter change), and the same names and
// values recur, so a poll over a busy grid should not re-measure the
// same strings hundreds of times.
var truncateCache struct {
	mu sync.Mutex
	m  map[string]string
}

func truncateToWidth(text string, maxWidth float32) string {
	if text == "" || maxWidth <= 0 || fyne.CurrentApp() == nil {
		return text
	}
	key := fmt.Sprintf("%q|%v|%v", text, maxWidth, headerTextSize())
	truncateCache.mu.Lock()
	if cached, ok := truncateCache.m[key]; ok {
		truncateCache.mu.Unlock()
		return cached
	}
	truncateCache.mu.Unlock()
	result := truncateToWidthUncached(text, maxWidth)
	truncateCache.mu.Lock()
	if truncateCache.m == nil {
		truncateCache.m = make(map[string]string)
	} else if len(truncateCache.m) >= 4096 {
		// Bound growth across many distinct torrents: a reset is
		// cheap and the next refresh repopulates the hot entries.
		truncateCache.m = make(map[string]string)
	}
	truncateCache.m[key] = result
	truncateCache.mu.Unlock()
	return result
}

func truncateToWidthUncached(text string, maxWidth float32) string {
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
