package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

// sortFieldForColumn maps a column ID to a model.SortField, or false
// for non-sortable columns.
func sortFieldForColumn(id string) (model.SortField, bool) {
	switch id {
	case colIDName:
		return model.SortByName, true
	case colIDStatus:
		return model.SortByStatus, true
	case colIDProgress:
		return model.SortByProgress, true
	case colIDDown:
		return model.SortByDownSpeed, true
	case colIDUp:
		return model.SortByUpSpeed, true
	case colIDETA:
		return model.SortByETA, true
	case colIDSize:
		return model.SortBySize, true
	case colIDAdded:
		return model.SortByAddedDate, true
	case colIDDone:
		return model.SortByDoneDate, true
	case colIDLastActivity:
		return model.SortByActivityDate, true
	case colIDRatio:
		return model.SortByRatio, true
	case colIDDownloaded:
		return model.SortByDownloaded, true
	case colIDUploaded:
		return model.SortByUploaded, true
	case colIDQueue:
		return model.SortByQueue, true
	case colIDPriority:
		return model.SortByPriority, true
	default:
		return model.SortByName, false
	}
}

// headerHeightForRowHeight returns the header height for a row height:
// the header follows rowHeight, with a minimum of 20px so the label
// does not clip at 16/20px row heights.
func headerHeightForRowHeight(rowHeight int) int {
	if rowHeight < 20 {
		return 20
	}
	return rowHeight
}

// headerCell is a built-in Table header cell (CreateHeader template).
// It is a container of two sub-widgets: a sort button (Tappable,
// default cursor) occupying the cell except for the right edge,
// and a 16px grip (Draggable + Mouseable/Hoverable, HResize cursor)
// on the right edge. Only the grip drags; only the button sorts. The cell is pooled by
// widget.Table: UpdateHeader calls setHeader before each display, so
// the stored colID/colIndex/text always match the column currently
// shown by this instance.
type headerCell struct {
	widget.BaseWidget

	ctrl       *controller
	sortButton *headerSortButton
	grip       *headerGrip
	// suppressNextTap is set when a grip drag moved more than 4px, so
	// the tap that follows a drag does not also sort.
	suppressNextTap bool
}

var _ fyne.Widget = (*headerCell)(nil)

func newHeaderCell(ctrl *controller) *headerCell {
	h := &headerCell{ctrl: ctrl}
	h.sortButton = &headerSortButton{ctrl: ctrl, parent: h}
	h.sortButton.ExtendBaseWidget(h.sortButton)
	h.grip = &headerGrip{ctrl: ctrl, parent: h}
	h.grip.ExtendBaseWidget(h.grip)
	h.ExtendBaseWidget(h)
	return h
}

// setHeader configures the cell for the column shown in id. Called
// from Table.UpdateHeader.
func (h *headerCell) setHeader(colID string, colIndex int, text string, sortable bool) {
	h.suppressNextTap = false
	h.sortButton.set(colID, colIndex, text, sortable)
	if h.grip.colID != colID || h.grip.colIndex != colIndex {
		// Pooled header recycled for a different column: drop any
		// transient drag state left over from the previous column
		// so a stale in-progress drag does not bleed across.
		h.grip.dragging = false
		h.grip.mouseDragging = false
		h.grip.totalDelta = 0
		h.grip.dragAbs = 0
		h.grip.mouseStartAbs = 0
	}
	h.grip.colID = colID
	h.grip.colIndex = colIndex
	h.grip.Refresh()
}

func (h *headerCell) CreateRenderer() fyne.WidgetRenderer {
	return &headerCellRenderer{cell: h}
}

type headerCellRenderer struct {
	cell *headerCell
}

func (r *headerCellRenderer) Layout(size fyne.Size) {
	// Grip is exactly 16px: the HResize cursor zone and the drag zone
	// are the same 16px, with the 4px visible line centred in it.
	gripW := float32(16)
	if size.Width < gripW {
		gripW = size.Width
	}
	if r.cell.sortButton != nil {
		r.cell.sortButton.Resize(fyne.NewSize(size.Width-gripW, size.Height))
		r.cell.sortButton.Move(fyne.NewPos(0, 0))
	}
	if r.cell.grip != nil {
		r.cell.grip.Resize(fyne.NewSize(gripW, size.Height))
		r.cell.grip.Move(fyne.NewPos(size.Width-gripW, 0))
	}
}

func (r *headerCellRenderer) MinSize() fyne.Size {
	h := 32
	if r.cell.ctrl != nil && r.cell.ctrl.rowHeight > 0 {
		h = headerHeightForRowHeight(r.cell.ctrl.rowHeight)
	}
	return fyne.NewSize(minColumnWidth, float32(h))
}

func (r *headerCellRenderer) Paint(size fyne.Size) {}

func (r *headerCellRenderer) Destroy() {}

func (r *headerCellRenderer) Refresh() {
	if r.cell.sortButton != nil {
		r.cell.sortButton.Refresh()
	}
	if r.cell.grip != nil {
		r.cell.grip.Refresh()
	}
}

func (r *headerCellRenderer) Objects() []fyne.CanvasObject {
	if r.cell.sortButton == nil || r.cell.grip == nil {
		return nil
	}
	return []fyne.CanvasObject{r.cell.sortButton, r.cell.grip}
}

// headerSortButton is the sortable part of a header cell. It is
// Tappable (sort on primary click) and SecondaryTappable (right-click
// opens the Columns dialog). Its cursor is explicitly the default
// arrow cursor, so the HResize cursor only appears over the 16px grip.
type headerSortButton struct {
	widget.BaseWidget

	ctrl     *controller
	parent   *headerCell
	colID    string
	colIndex int
	sortable bool
	text     string
}

var (
	_ fyne.Tappable          = (*headerSortButton)(nil)
	_ fyne.SecondaryTappable = (*headerSortButton)(nil)
	_ desktop.Cursorable     = (*headerSortButton)(nil)
)

func (b *headerSortButton) set(colID string, colIndex int, text string, sortable bool) {
	b.colID = colID
	b.colIndex = colIndex
	b.sortable = sortable
	if b.text != text {
		b.text = text
		b.Refresh()
	}
}

func (b *headerSortButton) Tapped(*fyne.PointEvent) {
	if b.parent != nil && b.parent.suppressNextTap {
		b.parent.suppressNextTap = false
		return
	}
	if b.sortable && b.ctrl != nil {
		b.ctrl.onHeaderClick(b.colID)
	}
}

func (b *headerSortButton) TappedSecondary(*fyne.PointEvent) {
	if b.ctrl != nil {
		b.ctrl.showColumnsDialog()
	}
}

func (b *headerSortButton) Cursor() desktop.Cursor {
	return desktop.DefaultCursor
}

// headerTextSize returns the theme text size for header labels,
// falling back to 14px when no app/theme is available.
func headerTextSize() float32 {
	if fyne.CurrentApp() != nil {
		if s := theme.Size(theme.SizeNameText); s > 0 {
			return s
		}
	}
	return 14
}

// headerTextColor returns the theme foreground colour, falling back
// to black when no app/theme is available.
func headerTextColor() color.Color {
	if fyne.CurrentApp() != nil {
		return fyne.CurrentApp().Settings().Theme().Color(
			theme.ColorNameForeground, fyne.CurrentApp().Settings().ThemeVariant())
	}
	return color.Black
}

// headerTextHeight returns the rendered height of t, falling back to
// its TextSize if measuring panics (e.g. no driver in tests).
func headerTextHeight(t *canvas.Text) (h float32) {
	defer func() {
		if recover() != nil {
			h = t.TextSize
		}
	}()
	return t.MinSize().Height
}

func (b *headerSortButton) CreateRenderer() fyne.WidgetRenderer {
	txt := canvas.NewText("", headerTextColor())
	txt.TextSize = headerTextSize()
	txt.TextStyle = fyne.TextStyle{Bold: true}
	txt.Alignment = fyne.TextAlignLeading
	return &headerSortButtonRenderer{btn: b, text: txt}
}

type headerSortButtonRenderer struct {
	btn  *headerSortButton
	text *canvas.Text
}

func (r *headerSortButtonRenderer) Layout(size fyne.Size) {
	if r.text == nil {
		return
	}
	const pad = float32(4)
	// Centre the text vertically exactly: canvas.Text draws from the
	// top of its bounds, so size the text to its rendered height and
	// offset it by (size.Height-textH)/2. Left-aligned with 4px
	// padding, width size.Width-4.
	textH := headerTextHeight(r.text)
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
	r.text.Resize(fyne.NewSize(width, textH))
	r.text.Move(fyne.NewPos(pad, y))
}

func (r *headerSortButtonRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 20)
}

func (r *headerSortButtonRenderer) Paint(size fyne.Size) {}

func (r *headerSortButtonRenderer) Destroy() {}

func (r *headerSortButtonRenderer) Refresh() {
	if r.text == nil {
		return
	}
	if r.text.Text != r.btn.text {
		r.text.Text = r.btn.text
	}
	r.text.TextSize = headerTextSize()
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.text.Color = headerTextColor()
	r.text.Refresh()
}

func (r *headerSortButtonRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.text}
}

// headerGrip is the 16px right-edge handle of a header cell. It is
// Draggable (resize on drag, handles movement beyond the grip) and
// Mouseable/Hoverable (immediate resize while pressed over the grip,
// so a drag starts on press without waiting for the Draggable
// threshold), and reports an HResize cursor. The visible 4px line
// is centred in the 16px grip, so cursor zone == drag zone.
type headerGrip struct {
	widget.BaseWidget

	ctrl     *controller
	parent   *headerCell
	colID    string
	colIndex int

	dragging   bool
	startWidth int
	totalDelta float32
	dragAbs    float32
	// Mouseable drag state.
	mouseDragging   bool
	mouseStartAbs   float32
	mouseStartWidth int
	mouseLastWidth  int
}

// gripAbsX returns the absolute X for a grip mouse event, falling
// back to the grip-relative Position.X when AbsolutePosition is
// unset (zero). Absolute X is stable while the grip moves as the
// column resizes; relative X shrinks/grows with the grip, so using
// it against a stale start would drift the width on every move.
func gripAbsX(e *desktop.MouseEvent) float32 {
	if e == nil {
		return 0
	}
	if e.AbsolutePosition.X != 0 {
		return e.AbsolutePosition.X
	}
	return e.Position.X
}

var (
	_ fyne.Draggable     = (*headerGrip)(nil)
	_ desktop.Cursorable = (*headerGrip)(nil)
	_ desktop.Mouseable  = (*headerGrip)(nil)
	_ desktop.Hoverable  = (*headerGrip)(nil)
)

func (g *headerGrip) MouseDown(e *desktop.MouseEvent) {
	if g.ctrl == nil || e.Button != desktop.MouseButtonPrimary {
		return
	}
	g.mouseDragging = true
	g.mouseStartAbs = gripAbsX(e)
	g.mouseStartWidth = g.ctrl.columnWidthForID(g.colID)
	g.mouseLastWidth = g.mouseStartWidth
}

func (g *headerGrip) MouseUp(e *desktop.MouseEvent) {
	if !g.mouseDragging {
		return
	}
	g.mouseDragging = false
	if !g.dragging && g.ctrl != nil {
		// No Draggable drag started: persist from the Mouseable
		// position. If a Draggable drag did start, DragEnd
		// persists instead.
		newWidth := clampColumnWidth(g.mouseStartWidth + int(gripAbsX(e)-g.mouseStartAbs))
		if newWidth != g.mouseLastWidth {
			g.ctrl.onColumnDragged(g.colID, g.colIndex, newWidth)
		}
		g.ctrl.onColumnDragEnd(g.colID, newWidth)
		if int(gripAbsX(e)-g.mouseStartAbs) > 4 || int(gripAbsX(e)-g.mouseStartAbs) < -4 {
			if g.parent != nil {
				g.parent.suppressNextTap = true
			}
		}
	}
}

func (g *headerGrip) MouseIn(*desktop.MouseEvent) {}

func (g *headerGrip) MouseOut() {
	// MouseUp only fires over a Mouseable object, so a release over
	// the (Tappable-only) sort button or outside the grip would
	// otherwise leave mouseDragging set and hovering would keep
	// resizing. Leaving the grip without a Draggable drag ends the
	// Mouseable press; while dragging, the driver suppresses
	// MouseOut for the dragged object, so a real drag is unaffected.
	if !g.dragging {
		g.mouseDragging = false
	}
}

func (g *headerGrip) MouseMoved(e *desktop.MouseEvent) {
	if !g.mouseDragging || g.ctrl == nil {
		return
	}
	newWidth := clampColumnWidth(g.mouseStartWidth + int(gripAbsX(e)-g.mouseStartAbs))
	g.mouseLastWidth = newWidth
	g.ctrl.onColumnDragged(g.colID, g.colIndex, newWidth)
}

func (g *headerGrip) Dragged(e *fyne.DragEvent) {
	if g.ctrl == nil {
		return
	}
	if !g.dragging {
		g.dragging = true
		// The Draggable now owns the drag: MouseMoved stops firing
		// and MouseUp will skip the persist (dragging), so hand
		// over from the Mouseable press immediately.
		g.mouseDragging = false
		g.startWidth = g.ctrl.columnWidthForID(g.colID)
		g.totalDelta = 0
		g.dragAbs = 0
	}
	g.totalDelta += e.Dragged.DX
	if e.Dragged.DX < 0 {
		g.dragAbs += -e.Dragged.DX
	} else {
		g.dragAbs += e.Dragged.DX
	}
	newWidth := clampColumnWidth(g.startWidth + int(g.totalDelta))
	g.mouseLastWidth = newWidth
	g.ctrl.onColumnDragged(g.colID, g.colIndex, newWidth)
}

func (g *headerGrip) DragEnd() {
	if !g.dragging || g.ctrl == nil {
		return
	}
	g.dragging = false
	g.mouseDragging = false
	if g.dragAbs > 4 {
		if g.parent != nil {
			g.parent.suppressNextTap = true
		}
	}
	g.ctrl.onColumnDragEnd(g.colID, clampColumnWidth(g.startWidth+int(g.totalDelta)))
	g.totalDelta = 0
	g.dragAbs = 0
}

func (g *headerGrip) Cursor() desktop.Cursor {
	return desktop.HResizeCursor
}

func (g *headerGrip) CreateRenderer() fyne.WidgetRenderer {
	grip := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	return &headerGripRenderer{grip: grip}
}

type headerGripRenderer struct {
	grip *canvas.Rectangle
}

func (r *headerGripRenderer) Layout(size fyne.Size) {
	gripW := float32(4)
	if size.Width < gripW {
		gripW = size.Width
	}
	r.grip.Resize(fyne.NewSize(gripW, size.Height))
	r.grip.Move(fyne.NewPos((size.Width-gripW)/2, 0))
}

func (r *headerGripRenderer) MinSize() fyne.Size {
	return fyne.NewSize(16, 20)
}

func (r *headerGripRenderer) Paint(size fyne.Size) {}

func (r *headerGripRenderer) Destroy() {}

func (r *headerGripRenderer) Refresh() {
	if fyne.CurrentApp() != nil {
		r.grip.FillColor = fyne.CurrentApp().Settings().Theme().Color(theme.ColorNamePrimary, fyne.CurrentApp().Settings().ThemeVariant())
	}
	r.grip.Refresh()
}

func (r *headerGripRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.grip}
}

// columnWidthForID returns the effective width for a column ID: the
// saved override if present, otherwise the columnDef default.
func (c *controller) columnWidthForID(id string) int {
	if c != nil && c.columnWidths != nil {
		if w, ok := c.columnWidths[id]; ok {
			return clampColumnWidth(w)
		}
	}
	for _, def := range allColumns {
		if def.ID == id {
			return int(def.Width)
		}
	}
	return 100
}

// onHeaderClick toggles sort for a sortable column: first click asc,
// second desc, third asc again. It then refreshes the table (which
// updates the built-in header text via UpdateHeader).
func (c *controller) onHeaderClick(colID string) {
	field, ok := sortFieldForColumn(colID)
	if !ok {
		return
	}
	if c.store.SortField() == field {
		c.store.SetSort(field, !c.store.SortDesc())
	} else {
		c.store.SetSort(field, false)
	}
	// Clear the Table's own selection first: UnselectAll fires
	// OnUnselected (deleting the row and clearing details) and
	// resets selectedCell, so clicking the same row index after
	// the re-sort is not a Table.Select early-return no-op.
	if c.table != nil {
		c.table.UnselectAll()
	}
	c.clearMultiSelection()
	if c.table != nil {
		c.table.Refresh()
	}
}

// onColumnDragged updates the column width live during a drag.
func (c *controller) onColumnDragged(colID string, colIndex int, newWidth int) {
	if c.columnWidths == nil {
		c.columnWidths = make(map[string]int)
	}
	c.columnWidths[colID] = newWidth
	if c.table != nil {
		c.table.SetColumnWidth(colIndex, float32(newWidth))
	}
}

// onColumnDragEnd persists the new width.
func (c *controller) onColumnDragEnd(colID string, newWidth int) {
	if c.columnWidths == nil {
		c.columnWidths = make(map[string]int)
	}
	c.columnWidths[colID] = clampColumnWidth(newWidth)
	c.app.Preferences().SetString(prefColumnWidths, encodeColumnWidths(c.columnWidths))
}
