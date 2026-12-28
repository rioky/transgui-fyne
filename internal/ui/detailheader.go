package ui

import (
	"fmt"
	"image/color"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
)

// Detail-table headers (peer/tracker tables in the desktop details pane
// and the mobile detail view). Unlike the main table header (header.go)
// these are deliberately simple: no sort, no persistence, no
// controller. The only state is the per-table initial/current column
// widths, tracked in detailHeaderState because widget.Table has a
// SetColumnWidth but no width getter.

// detailHeaderMinWidth is the smallest a detail column may be dragged.
const detailHeaderMinWidth = 40

// detailHeaderGripWidth is the right-edge zone that starts a drag and
// reports an HResize cursor; the visible grip line is 4px wide and
// flush with the zone's right edge (the column junction).
const detailHeaderGripWidth = 16

// detailHeaderState is shared by every pooled header cell of one
// installed table.
type detailHeaderState struct {
	table          *widget.Table
	initialWidths  []float32
	currentWidths  []float32 // updated on every drag, indexed by column
	rowHeight      func() int
	dragCol        int // -1 = no drag in progress
	dragStartX     float32
	dragStartWidth float32
}

func clampDetailHeaderWidth(w float32) float32 {
	if w < detailHeaderMinWidth {
		return detailHeaderMinWidth
	}
	return w
}

// installDetailHeaders wires a draggable, non-sortable header onto
// table: CreateHeader/UpdateHeader produce detailHeaderCell widgets,
// ShowHeaderRow is enabled (the Fyne default is false, which hid the
// headers entirely) and ShowHeaderColumn is disabled. initialWidths
// are applied via SetColumnWidth and remembered as the starting width
// for each column's first drag. rowHeight, when non-nil, supplies the
// header MinSize height; a non-positive value falls back to 32.
func installDetailHeaders(table *widget.Table, headers func() []string, initialWidths []float32, rowHeight func() int) {
	if table == nil {
		return
	}
	state := &detailHeaderState{
		table:         table,
		initialWidths: append([]float32(nil), initialWidths...),
		currentWidths: append([]float32(nil), initialWidths...),
		rowHeight:     rowHeight,
		dragCol:       -1,
	}
	table.CreateHeader = func() fyne.CanvasObject {
		return newDetailHeaderCell(state)
	}
	table.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		cell, ok := template.(*detailHeaderCell)
		if !ok || id.Col < 0 {
			return
		}
		text := ""
		if headers != nil {
			if hs := headers(); id.Col < len(hs) {
				text = hs[id.Col]
			}
		}
		cell.set(id.Col, text)
	}
	table.ShowHeaderRow = true
	table.ShowHeaderColumn = false
	for i, w := range initialWidths {
		table.SetColumnWidth(i, w)
	}
}

// detailCell is the data-row template for peer/tracker tables: a
// truncated label whose MinSize height follows the row-height
// setting. Fyne sizes data rows from max(cell, header) MinSize, so
// a plain Label template (fixed ~35px MinSize) would pin rows at
// 35px for any setting up to 32; with this template rows track the
// setting from 16 to 48. Progress cells (peer Progress) draw the
// same split-centred percent bar as the main table (see cell.go).
type detailCell struct {
	widget.BaseWidget

	rowHeight     func() int
	text          string // stored plain text (progress cells use progressFull)
	textObj       *canvas.Text
	text2         *canvas.Text // right part of a split progress percent
	progressTrack *canvas.Rectangle
	progressFill  *canvas.Rectangle
	showProgress  bool
	progress      float64
	progressFull  string
}

func newDetailCell(rowHeight func() int) *detailCell {
	c := &detailCell{rowHeight: rowHeight}
	c.textObj = canvas.NewText("", headerTextColor())
	c.textObj.TextSize = headerTextSize()
	c.textObj.Alignment = fyne.TextAlignLeading
	c.text2 = canvas.NewText("", headerTextColor())
	c.text2.TextSize = headerTextSize()
	c.text2.Alignment = fyne.TextAlignLeading
	c.progressTrack = canvas.NewRectangle(color.Transparent)
	c.progressFill = canvas.NewRectangle(color.Transparent)
	c.ExtendBaseWidget(c)
	return c
}

func (c *detailCell) setText(text string) {
	// Most peer/tracker fields (address, port, client, flags) do
	// not change between polls; skip the renderer refresh when
	// the text and mode are unchanged (layoutPlain still guards
	// its own text Refresh on change).
	changed := text != c.text || c.showProgress
	c.text = text
	c.showProgress = false
	c.progress = 0
	c.progressFull = ""
	if changed {
		c.Refresh()
	}
	// Fyne lays cells out before updating them and only re-lays
	// them out on resize, so reposition immediately.
	if c.Size().Width > 0 {
		c.layoutPlain(c.Size())
	}
}

// setProgress shows the peer progress as a bar, like the main
// grid: centred percent split at the fill edge.
func (c *detailCell) setProgress(progress float64) {
	changed := !c.showProgress || c.progress != progress
	c.showProgress = true
	c.progress = progress
	c.progressFull = fmt.Sprintf("%.1f%%", clamp01(progress)*100)
	if changed {
		c.Refresh()
	}
	if c.Size().Width > 0 {
		c.layoutProgress(c.Size())
	}
}

// textHeight clamps the header text height to the cell height and
// returns the vertically centred y for it.
func (c *detailCell) textY(size fyne.Size) (textH, y float32) {
	textH = headerTextHeight(c.textObj)
	if textH > size.Height {
		textH = size.Height
	}
	if textH < 0 {
		textH = 0
	}
	y = (size.Height - textH) / 2
	if y < 0 {
		y = 0
	}
	return textH, y
}

func (c *detailCell) layoutPlain(size fyne.Size) {
	if c.progressTrack != nil {
		c.progressTrack.Resize(fyne.NewSize(0, 0))
	}
	if c.progressFill != nil {
		c.progressFill.Resize(fyne.NewSize(0, 0))
	}
	hideProgressText2(c.text2)
	if c.textObj == nil {
		return
	}
	const pad = float32(4)
	width := size.Width - 2*pad
	if width < 0 {
		width = 0
	}
	if truncated := truncateToWidth(c.text, width); truncated != c.textObj.Text {
		c.textObj.Text = truncated
		c.textObj.Refresh()
	}
	textH, y := c.textY(size)
	c.textObj.Alignment = fyne.TextAlignLeading
	c.textObj.Resize(fyne.NewSize(width, textH))
	c.textObj.Move(fyne.NewPos(pad, y))
}

func (c *detailCell) layoutProgress(size fyne.Size) {
	const inset = float32(2)
	barWidth := size.Width - 2*inset
	barHeight := size.Height - 2*inset
	if barWidth < 0 {
		barWidth = 0
	}
	if barHeight < 0 {
		barHeight = 0
	}
	if c.progressTrack != nil {
		c.progressTrack.Resize(fyne.NewSize(barWidth, barHeight))
		c.progressTrack.Move(fyne.NewPos(inset, inset))
	}
	if c.progressFill != nil {
		c.progressFill.Resize(fyne.NewSize(progressFillWidth(barWidth, c.progress), barHeight))
		c.progressFill.Move(fyne.NewPos(inset, inset))
	}
	if c.textObj == nil {
		return
	}
	textH, y := c.textY(size)
	positionProgressText(c.textObj, c.text2, size.Width, textH, y, c.progress, c.progressFull)
}

func (c *detailCell) CreateRenderer() fyne.WidgetRenderer {
	return &detailCellRenderer{cell: c}
}

type detailCellRenderer struct {
	cell *detailCell
}

func (r *detailCellRenderer) Layout(size fyne.Size) {
	if r.cell.showProgress {
		r.cell.layoutProgress(size)
	} else {
		r.cell.layoutPlain(size)
	}
}

func (r *detailCellRenderer) MinSize() fyne.Size {
	h := 32
	if r.cell.rowHeight != nil {
		if rh := r.cell.rowHeight(); rh > 0 {
			h = headerHeightForRowHeight(rh)
		}
	}
	return fyne.NewSize(0, float32(h))
}

func (r *detailCellRenderer) Paint(fyne.Size) {}
func (r *detailCellRenderer) Destroy()        {}

func (r *detailCellRenderer) Refresh() {
	if r.cell.textObj != nil {
		r.cell.textObj.TextSize = headerTextSize()
		// Progress text colours are set in positionProgressText (the
		// split at the fill edge); other cells use the foreground.
		if !r.cell.showProgress {
			r.cell.textObj.Color = headerTextColor()
		}
		if r.cell.showProgress {
			r.cell.textObj.TextStyle = fyne.TextStyle{Bold: true}
		} else {
			r.cell.textObj.TextStyle = fyne.TextStyle{}
		}
		r.cell.textObj.Refresh()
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
}

func (r *detailCellRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{}
	if r.cell.progressTrack != nil {
		objs = append(objs, r.cell.progressTrack, r.cell.progressFill)
	}
	if r.cell.textObj != nil {
		objs = append(objs, r.cell.textObj)
	}
	if r.cell.text2 != nil {
		objs = append(objs, r.cell.text2)
	}
	return objs
}

// detailHeaderCell is one detail-table header cell. Its renderer draws
// bold canvas.Text left-aligned with 4px padding, vertically centred,
// plus a 4px grip line flush with the right edge of the 16px
// right-edge zone. A press in the grip zone starts a drag; MouseMoved
// resizes from the absolute-X delta and MouseUp / a button-less
// MouseMoved ends it.
type detailHeaderCell struct {
	widget.BaseWidget

	state     *detailHeaderState
	col       int
	text      string
	lastWidth float32 // last known width of col, for the next drag
	hoverGrip bool
}

var (
	_ fyne.Widget        = (*detailHeaderCell)(nil)
	_ desktop.Hoverable  = (*detailHeaderCell)(nil)
	_ desktop.Mouseable  = (*detailHeaderCell)(nil)
	_ desktop.Cursorable = (*detailHeaderCell)(nil)
)

func newDetailHeaderCell(state *detailHeaderState) *detailHeaderCell {
	h := &detailHeaderCell{state: state, col: -1}
	h.ExtendBaseWidget(h)
	return h
}

// set configures the cell for the column shown in id. Called from
// Table.UpdateHeader; pooled cells are recycled for other columns, so
// the width is re-read from the shared state each time.
func (h *detailHeaderCell) set(col int, text string) {
	h.col = col
	h.text = text
	if h.state != nil && col >= 0 {
		if col < len(h.state.currentWidths) && h.state.currentWidths[col] > 0 {
			h.lastWidth = h.state.currentWidths[col]
		} else if col < len(h.state.initialWidths) && h.state.initialWidths[col] > 0 {
			h.lastWidth = h.state.initialWidths[col]
		}
	}
	h.Refresh()
}

func (h *detailHeaderCell) inGrip(pos fyne.Position) bool {
	if h.Size().Width <= 0 {
		return false
	}
	return pos.X >= h.Size().Width-detailHeaderGripWidth
}

// MouseIn only tracks whether the pointer is over the grip, for the
// cursor; the drag itself is driven by MouseDown/MouseMoved/MouseUp.
func (h *detailHeaderCell) MouseIn(ev *desktop.MouseEvent) {
	h.hoverGrip = h.inGrip(ev.Position)
}

// MouseOut does not end a drag: release (MouseUp, or a MouseMoved with
// no button) does, so shrinking past the pointer keeps resizing.
func (h *detailHeaderCell) MouseOut() {
	h.hoverGrip = false
}

func (h *detailHeaderCell) MouseDown(ev *desktop.MouseEvent) {
	if h.state == nil || ev.Button != desktop.MouseButtonPrimary || !h.inGrip(ev.Position) {
		return
	}
	startWidth := h.lastWidth
	if startWidth <= 0 {
		if h.col >= 0 && h.col < len(h.state.currentWidths) && h.state.currentWidths[h.col] > 0 {
			startWidth = h.state.currentWidths[h.col]
		} else if h.col >= 0 && h.col < len(h.state.initialWidths) {
			startWidth = h.state.initialWidths[h.col]
		}
	}
	h.lastWidth = startWidth
	h.state.dragCol = h.col
	h.state.dragStartX = ev.AbsolutePosition.X
	h.state.dragStartWidth = startWidth
}

func (h *detailHeaderCell) MouseMoved(ev *desktop.MouseEvent) {
	if h.state != nil && h.state.dragCol >= 0 {
		if ev.Button == 0 {
			h.state.dragCol = -1
			return
		}
		newWidth := clampDetailHeaderWidth(h.state.dragStartWidth + (ev.AbsolutePosition.X - h.state.dragStartX))
		if h.state.table != nil {
			h.state.table.SetColumnWidth(h.state.dragCol, newWidth)
		}
		if h.state.dragCol < len(h.state.currentWidths) {
			h.state.currentWidths[h.state.dragCol] = newWidth
		}
		if h.col == h.state.dragCol {
			h.lastWidth = newWidth
		}
		return
	}
	h.hoverGrip = h.inGrip(ev.Position)
}

func (h *detailHeaderCell) MouseUp(*desktop.MouseEvent) {
	if h.state != nil && h.state.dragCol == h.col {
		h.state.dragCol = -1
	}
}

func (h *detailHeaderCell) Cursor() desktop.Cursor {
	if h.hoverGrip || (h.state != nil && h.state.dragCol == h.col) {
		return desktop.HResizeCursor
	}
	return desktop.DefaultCursor
}

func (h *detailHeaderCell) CreateRenderer() fyne.WidgetRenderer {
	text := canvas.NewText("", headerTextColor())
	text.TextSize = headerTextSize()
	text.TextStyle = fyne.TextStyle{Bold: true}
	text.Alignment = fyne.TextAlignLeading
	grip := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	return &detailHeaderRenderer{cell: h, text: text, grip: grip}
}

type detailHeaderRenderer struct {
	cell *detailHeaderCell
	text *canvas.Text
	grip *canvas.Rectangle
}

func (r *detailHeaderRenderer) Layout(size fyne.Size) {
	if r.text != nil {
		const pad = float32(4)
		// Text area excludes the grip zone; centre vertically by
		// sizing the text to its rendered height and offsetting by
		// (size.Height-textH)/2, as in headerSortButtonRenderer.
		textH := headerTextHeight(r.text)
		if textH > size.Height {
			textH = size.Height
		}
		if textH < 0 {
			textH = 0
		}
		width := size.Width - detailHeaderGripWidth - pad
		if width < 0 {
			width = 0
		}
		y := (size.Height - textH) / 2
		if y < 0 {
			y = 0
		}
		r.text.Resize(fyne.NewSize(width, textH))
		r.text.Move(fyne.NewPos(pad, y))
	}
	if r.grip != nil {
		gripW := float32(4)
		if size.Width < gripW {
			gripW = size.Width
		}
		r.grip.Resize(fyne.NewSize(gripW, size.Height))
		// Flush with the cell's right edge, i.e. on the column
		// junction, as in the main table's headerGripRenderer;
		// centring the line in the 16px zone left it 6px detached.
		r.grip.Move(fyne.NewPos(size.Width-gripW, 0))
	}
}

func (r *detailHeaderRenderer) MinSize() fyne.Size {
	h := 32
	if r.cell.state != nil && r.cell.state.rowHeight != nil {
		if rh := r.cell.state.rowHeight(); rh > 0 {
			h = headerHeightForRowHeight(rh)
		}
	}
	return fyne.NewSize(detailHeaderMinWidth, float32(h))
}

func (r *detailHeaderRenderer) Paint(size fyne.Size) {}
func (r *detailHeaderRenderer) Destroy()             {}

func (r *detailHeaderRenderer) Refresh() {
	if r.text != nil {
		if r.text.Text != r.cell.text {
			r.text.Text = r.cell.text
		}
		r.text.TextSize = headerTextSize()
		r.text.TextStyle = fyne.TextStyle{Bold: true}
		r.text.Alignment = fyne.TextAlignLeading
		r.text.Color = headerTextColor()
		r.text.Refresh()
	}
	if r.grip != nil {
		if fyne.CurrentApp() != nil {
			r.grip.FillColor = fyne.CurrentApp().Settings().Theme().Color(
				theme.ColorNamePrimary, fyne.CurrentApp().Settings().ThemeVariant())
		}
		r.grip.Refresh()
	}
}

func (r *detailHeaderRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.text, r.grip}
}

// commentLink is the General-tab comment value when the comment is an
// http(s) URL: it draws its own text and handles both taps itself, so
// the secondary tap is not swallowed by an inner tappable child (the
// driver picks the innermost object at the position). A right-click
// shows an Open/Copy popup menu. Open uses the app's
// OpenURL (the fyne.Launch name in the spec does not exist in
// v2.8.5) and Copy uses the app clipboard (there is no
// Driver().PrimaryClipboard() in v2.8.5).
type commentLink struct {
	widget.BaseWidget

	raw    string
	parsed *url.URL
	canvas fyne.Canvas
}

var (
	_ fyne.Tappable          = (*commentLink)(nil)
	_ fyne.SecondaryTappable = (*commentLink)(nil)
)

func newCommentLink(raw string, parsed *url.URL, c *controller) *commentLink {
	l := &commentLink{raw: raw, parsed: parsed}
	if c != nil && c.window != nil {
		l.canvas = c.window.Canvas()
	}
	l.ExtendBaseWidget(l)
	return l
}

func (l *commentLink) open() {
	if l.parsed != nil && fyne.CurrentApp() != nil {
		_ = fyne.CurrentApp().OpenURL(l.parsed)
	}
}

func (l *commentLink) copyURL() {
	if fyne.CurrentApp() != nil && fyne.CurrentApp().Clipboard() != nil {
		fyne.CurrentApp().Clipboard().SetContent(l.raw)
	}
}

// Tapped opens the URL.
func (l *commentLink) Tapped(*fyne.PointEvent) { l.open() }

func (l *commentLink) TappedSecondary(ev *fyne.PointEvent) {
	menu := fyne.NewMenu("",
		fyne.NewMenuItem(i18n.T(i18n.KeyLabelOpen), l.open),
		fyne.NewMenuItem(i18n.T(i18n.KeyLabelCopy), l.copyURL),
	)
	cnv := l.canvas
	if cnv == nil && fyne.CurrentApp() != nil && fyne.CurrentApp().Driver() != nil {
		cnv = fyne.CurrentApp().Driver().CanvasForObject(l)
	}
	widget.ShowPopUpMenuAtPosition(menu, cnv, ev.AbsolutePosition)
}

func (l *commentLink) CreateRenderer() fyne.WidgetRenderer {
	text := canvas.NewText("", headerTextColor())
	text.TextSize = headerTextSize()
	text.TextStyle = fyne.TextStyle{}
	text.Alignment = fyne.TextAlignLeading
	return &commentLinkRenderer{link: l, text: text}
}

type commentLinkRenderer struct {
	link *commentLink
	text *canvas.Text
}

func (r *commentLinkRenderer) Layout(size fyne.Size) {
	if r.text == nil || r.link == nil {
		return
	}
	// Truncate long URLs to the available width (with an ellipsis)
	// before measuring, so the text is sized to its rendered height
	// and vertically centred, as in headerSortButtonRenderer. The
	// text itself is not tappable, so both taps reach the wrapper.
	if truncated := truncateToWidth(r.link.raw, size.Width-8); truncated != r.text.Text {
		r.text.Text = truncated
		r.text.Refresh()
	}
	textH := headerTextHeight(r.text)
	if textH > size.Height {
		textH = size.Height
	}
	if textH < 0 {
		textH = 0
	}
	width := size.Width
	if width < 0 {
		width = 0
	}
	y := (size.Height - textH) / 2
	if y < 0 {
		y = 0
	}
	r.text.Resize(fyne.NewSize(width, textH))
	r.text.Move(fyne.NewPos(0, y))
}

func (r *commentLinkRenderer) MinSize() (size fyne.Size) {
	defer func() {
		if recover() != nil {
			size = fyne.NewSize(0, headerTextSize())
		}
	}()
	if r.text != nil {
		return r.text.MinSize()
	}
	return fyne.NewSize(0, headerTextSize())
}

func (r *commentLinkRenderer) Paint(size fyne.Size) {}
func (r *commentLinkRenderer) Destroy()             {}

func (r *commentLinkRenderer) Refresh() {
	if r.text == nil || r.link == nil {
		return
	}
	if r.text.Text != r.link.raw {
		r.text.Text = r.link.raw
	}
	r.text.TextSize = headerTextSize()
	r.text.TextStyle = fyne.TextStyle{}
	r.text.Alignment = fyne.TextAlignLeading
	if fyne.CurrentApp() != nil {
		r.text.Color = theme.Color(theme.ColorNamePrimary)
	} else {
		r.text.Color = headerTextColor()
	}
	r.text.Refresh()
}

func (r *commentLinkRenderer) Objects() []fyne.CanvasObject {
	if r.text == nil {
		return nil
	}
	return []fyne.CanvasObject{r.text}
}
