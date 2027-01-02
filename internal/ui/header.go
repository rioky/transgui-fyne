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
	case colIDDownloadDir:
		return model.SortByDownloadDir, true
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
// and a 16px grip (Draggable, HResize cursor)
// on the right edge. The grip's visible line sits flush with the
// cell's right edge, i.e. on the column junction. Only the grip drags;
// only the button sorts. The cell is pooled by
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

var (
	_ fyne.Widget        = (*headerCell)(nil)
	_ desktop.Hoverable  = (*headerCell)(nil)
	_ desktop.Mouseable  = (*headerCell)(nil)
	_ desktop.Cursorable = (*headerCell)(nil)
)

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
		h.grip.totalDelta = 0
		h.grip.dragAbs = 0
		h.grip.colID = colID
		h.grip.colIndex = colIndex
		h.grip.Refresh()
	}
}

// MouseIn is a no-op: the header cell only needs hover delivery so
// MouseMoved can track a grip drag.
func (h *headerCell) MouseIn(*desktop.MouseEvent) {}

// MouseOut is a no-op: a grip drag ends on release (MouseUp /
// MouseMoved with no button), not when the pointer leaves the cell,
// so shrinking past the pointer keeps resizing.
func (h *headerCell) MouseOut() {}

// MouseMoved tracks a grip drag started on the grip. The drag state
// lives on the controller, so this also fires correctly when the
// pointer has moved onto a neighbouring header cell. A move with no
// button held ends the drag (release happened off this cell).
func (h *headerCell) MouseMoved(ev *desktop.MouseEvent) {
	if h.ctrl == nil || h.ctrl.headerDragCol == "" {
		return
	}
	if ev.Button == 0 {
		h.ctrl.endHeaderDrag(h)
		return
	}
	h.ctrl.moveHeaderDrag(ev.AbsolutePosition.X)
}

// MouseUp ends a grip drag released over this cell.
func (h *headerCell) MouseUp(*desktop.MouseEvent) {
	if h.ctrl != nil {
		h.ctrl.endHeaderDrag(h)
	}
}

// MouseDown is a no-op: grip presses start the drag on the grip
// itself; button presses sort via the tap that follows.
func (h *headerCell) MouseDown(*desktop.MouseEvent) {}

// Cursor reports the default arrow; the grip child reports HResize
// and is visited after this cell, so it wins over the grip zone.
func (h *headerCell) Cursor() desktop.Cursor {
	return desktop.DefaultCursor
}

func (h *headerCell) CreateRenderer() fyne.WidgetRenderer {
	return &headerCellRenderer{cell: h}
}

type headerCellRenderer struct {
	cell *headerCell
}

func (r *headerCellRenderer) Layout(size fyne.Size) {
	// Grip is exactly 16px: the HResize cursor zone and the drag zone
	// are the same 16px, and the 4px visible line is flush with the
	// cell's right edge (the column junction).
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
	_ desktop.Mouseable      = (*headerSortButton)(nil)
)

// MouseDown is a no-op: the tap that follows sorts. It is declared so
// the button (not the header cell) receives MouseUp and can end a
// grip drag released over the button area.
func (b *headerSortButton) MouseDown(*desktop.MouseEvent) {}

// MouseUp ends any grip drag released over the button area.
func (b *headerSortButton) MouseUp(*desktop.MouseEvent) {
	if b.parent != nil && b.parent.ctrl != nil {
		b.parent.ctrl.endHeaderDrag(b.parent)
	}
}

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
// Draggable only (plus an HResize cursor) and reports an HResize
// cursor. The visible 4px line is flush with the grip's right edge
// (the column junction), so cursor zone == drag zone.
//
// Deliberately no Mouseable/MouseMoved resizing: the driver starts
// a drag from the object under the *press* position, and a live
// MouseMoved resize moves the grip rightwards as the column grows,
// so the press point quickly ends up outside the grip and the drag
// never started — resizing stalled when widening (shrinking worked,
// because the grip moves left, over the press point). With a plain
// Draggable the grip stays put until the drag starts (2px
// threshold), the driver then owns the captured object, and
// Dragged deltas are per-event, independent of grip position.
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
}

var (
	_ fyne.Draggable     = (*headerGrip)(nil)
	_ desktop.Cursorable = (*headerGrip)(nil)
	_ desktop.Mouseable  = (*headerGrip)(nil)
)

// MouseDown starts a grip drag. The drag is tracked via
// MouseMoved/MouseUp on the header cell (see headerCell), not via
// Dragged: the Table's full-size dividerLayer clip is also Draggable
// and is visited after the header, so it always wins the driver's
// Draggable hit test and the grip's Dragged never fires.
func (g *headerGrip) MouseDown(ev *desktop.MouseEvent) {
	if g.ctrl == nil || ev.Button != desktop.MouseButtonPrimary {
		return
	}
	g.ctrl.startHeaderDrag(g.colID, ev.AbsolutePosition.X)
}

// MouseUp ends a grip drag released over the grip.
func (g *headerGrip) MouseUp(*desktop.MouseEvent) {
	if g.ctrl != nil {
		g.ctrl.endHeaderDrag(g.parent)
	}
}

func (g *headerGrip) Dragged(e *fyne.DragEvent) {
	if g.ctrl == nil {
		return
	}
	if !g.dragging {
		g.dragging = true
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
	g.ctrl.onColumnDragged(g.colID, g.colIndex, newWidth)
}

func (g *headerGrip) DragEnd() {
	if !g.dragging || g.ctrl == nil {
		return
	}
	g.dragging = false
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
	// Flush with the grip's right edge, which is the column junction;
	// centring the line in the 16px zone left it visibly detached
	// from the junction.
	r.grip.Move(fyne.NewPos(size.Width-gripW, 0))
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

// startHeaderDrag begins a mouse-driven grip drag for colID at
// absolute x, remembering the column's current width.
func (c *controller) startHeaderDrag(colID string, absX float32) {
	if c.headerDragCol != "" {
		return
	}
	c.headerDragCol = colID
	c.headerDragStartX = absX
	c.headerDragLastX = absX
	c.headerDragStartWidth = c.columnWidthForID(colID)
}

// moveHeaderDrag resizes the dragged column by the pointer's
// absolute-x delta from the drag start, applying it live.
func (c *controller) moveHeaderDrag(absX float32) {
	if c.headerDragCol == "" {
		return
	}
	c.headerDragLastX = absX
	idx := -1
	for i, id := range c.visibleColumns {
		if id == c.headerDragCol {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	c.onColumnDragged(c.headerDragCol, idx, clampColumnWidth(c.headerDragStartWidth+int(absX-c.headerDragStartX)))
}

// endHeaderDrag finishes the active grip drag, persisting the final
// width (already applied live by moveHeaderDrag). The tap that
// follows a real drag is suppressed on h so it does not also sort.
func (c *controller) endHeaderDrag(h *headerCell) {
	if c.headerDragCol == "" {
		return
	}
	colID := c.headerDragCol
	delta := c.headerDragLastX - c.headerDragStartX
	c.headerDragCol = ""
	c.onColumnDragEnd(colID, clampColumnWidth(c.headerDragStartWidth+int(delta)))
	if h != nil && (delta > 4 || delta < -4) {
		h.suppressNextTap = true
	}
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
		c.setSort(field, !c.store.SortDesc())
	} else {
		c.setSort(field, false)
	}
	// Clear the Table's own selection first: UnselectAll fires
	// OnUnselected (deleting the row and clearing details) and
	// resets selectedCell, so clicking the same row index after
	// the re-sort is not a Table.Select early-return no-op.
	if c.table != nil {
		c.table.UnselectAll()
	}
	c.clearMultiSelection()
	c.resetTableScroll()
	if c.table != nil {
		c.table.Refresh()
	}
}

func (c *controller) persistColumnWidths() {
	if c.app == nil {
		return
	}
	c.app.Preferences().SetString(prefColumnWidths, encodeColumnWidths(c.columnWidths))
}

// onColumnDragged updates the column width live during a drag and
// persists it as it goes: DragEnd can be lost when the pointer is
// released off-window, and the live width alone would be forgotten
// on the next table rebuild / launch.
func (c *controller) onColumnDragged(colID string, colIndex int, newWidth int) {
	if c.columnWidths == nil {
		c.columnWidths = make(map[string]int)
	}
	c.columnWidths[colID] = clampColumnWidth(newWidth)
	c.persistColumnWidths()
	if c.table != nil {
		c.table.SetColumnWidth(colIndex, float32(newWidth))
	}
}

// onColumnDragEnd persists the final width.
func (c *controller) onColumnDragEnd(colID string, newWidth int) {
	if c.columnWidths == nil {
		c.columnWidths = make(map[string]int)
	}
	c.columnWidths[colID] = clampColumnWidth(newWidth)
	c.persistColumnWidths()
}
