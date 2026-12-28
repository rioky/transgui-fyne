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
	// progressTextBg is a chip behind the percent text, covering
	// the bar area under the text so the text never straddles the
	// fill edge (where half the glyphs sat on the fill and half on
	// the track, merging into the bar).
	progressTextBg *canvas.Rectangle
}

func newTorrentCell() fyne.CanvasObject {
	c := &torrentCell{}
	c.bg = canvas.NewRectangle(color.Transparent)
	c.progressFill = canvas.NewRectangle(color.Transparent)
	c.progressTrack = canvas.NewRectangle(color.Transparent)
	c.progressTextBg = canvas.NewRectangle(color.Transparent)
	c.text = canvas.NewText("", headerTextColor())
	c.text.TextSize = headerTextSize()
	c.text.Alignment = fyne.TextAlignLeading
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
			// Percent is strictly centred in the bar (not left
			// aligned): the text rect spans the bar width and
			// Alignment centres the glyphs in it.
			r.cell.text.Alignment = fyne.TextAlignCenter
			const inset = float32(2)
			width := size.Width - 2*inset
			if width < 0 {
				width = 0
			}
			r.cell.text.Resize(fyne.NewSize(width, textH))
			r.cell.text.Move(fyne.NewPos(inset, y))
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
			if r.cell.icon != nil {
				r.cell.icon.Resize(fyne.NewSize(0, 0))
			}
			width := size.Width - pad
			if width < 0 {
				width = 0
			}
			r.cell.text.Resize(fyne.NewSize(width, textH))
			r.cell.text.Move(fyne.NewPos(pad, y))
		}
		// Chip behind the percent text, spanning the bar area under
		// the text (same inset/height as the bar). The text stays
		// in the foreground colour at any progress, since the chip
		// — not the fill edge — defines its background.
		if r.cell.progressTextBg != nil {
			if r.cell.showProgress {
				const inset = float32(2)
				barWidth := size.Width - 2*inset
				if barWidth < 0 {
					barWidth = 0
				}
				barHeight := size.Height - 2*inset
				if barHeight < 0 {
					barHeight = 0
				}
				// Chip centred on the bar, like the percent text
				// (3px padding on each side of the glyphs).
				w := progressTextBgWidth(r.cell.text.Text)
				if w > barWidth {
					w = barWidth
				}
				if w <= 0 {
					r.cell.progressTextBg.Resize(fyne.NewSize(0, 0))
				} else {
					r.cell.progressTextBg.Resize(fyne.NewSize(w, barHeight))
					r.cell.progressTextBg.Move(fyne.NewPos(inset+(barWidth-w)/2, inset))
				}
			} else {
				r.cell.progressTextBg.Resize(fyne.NewSize(0, 0))
			}
		}
	}
}

func (r *torrentCellRenderer) MinSize() fyne.Size {
	return fyne.NewSize(10, 10)
}

func (r *torrentCellRenderer) Paint(size fyne.Size) {}

func (r *torrentCellRenderer) Destroy() {}

// progressTextBgWidth returns the chip width for a percent label:
// the measured text width plus 3px padding on each side. Without a
// driver the width falls back to 0 and the chip is hidden, leaving
// plain text over the bar.
func progressTextBgWidth(text string) float32 {
	if text == "" || fyne.CurrentApp() == nil {
		return 0
	}
	sz, _ := fyne.CurrentApp().Driver().RenderedTextSize(text, headerTextSize(), fyne.TextStyle{Bold: true}, nil)
	if sz.Width <= 0 {
		return 0
	}
	return sz.Width + 6
}

// progressTextBgColor returns the chip colour: the theme background
// at near-full opacity, so the percent text always sits on a
// background contrasting with the foreground text colour, whatever
// the fill does behind it.
func progressTextBgColor() color.Color {
	base := theme.BackgroundColor()
	r, g, b, _ := base.RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: 240}
}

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
		// Progress text keeps the foreground colour at any fraction:
		// the chip behind it, not the fill, defines its background.
		r.cell.text.Color = headerTextColor()
		if r.cell.showProgress {
			r.cell.text.TextStyle = fyne.TextStyle{Bold: true}
		} else {
			r.cell.text.TextStyle = fyne.TextStyle{}
		}
		r.cell.text.Refresh()
	}
	if r.cell.progressFill != nil {
		r.cell.progressFill.FillColor = progressFillColor()
		r.cell.progressFill.Refresh()
	}
	if r.cell.progressTrack != nil {
		r.cell.progressTrack.FillColor = progressTrackColor()
		r.cell.progressTrack.Refresh()
	}
	if r.cell.progressTextBg != nil {
		r.cell.progressTextBg.FillColor = progressTextBgColor()
		r.cell.progressTextBg.Refresh()
	}
	r.cell.bg.Refresh()
}

func (r *torrentCellRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.cell.bg}
	if r.cell.progressFill != nil {
		objs = append(objs, r.cell.progressTrack, r.cell.progressFill)
		if r.cell.progressTextBg != nil {
			objs = append(objs, r.cell.progressTextBg)
		}
	}
	if r.cell.icon != nil {
		objs = append(objs, r.cell.icon)
	}
	if r.cell.text != nil {
		objs = append(objs, r.cell.text)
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
