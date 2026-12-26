package ui

import (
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
// default/pointer cursor) occupying the cell except for the right edge,
// and a 10px grip (Draggable, HResize cursor) on the right edge. Only
// the grip drags; only the button sorts. The cell is pooled by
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
	gripW := float32(10)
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
// opens the Columns dialog). Its cursor is the default/pointer cursor
// (no Cursorable implementation, so Fyne uses the default).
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

func (b *headerSortButton) CreateRenderer() fyne.WidgetRenderer {
	label := widget.NewLabel("")
	label.Truncation = fyne.TextTruncateEllipsis
	label.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}
	return &headerSortButtonRenderer{btn: b, label: label}
}

type headerSortButtonRenderer struct {
	btn   *headerSortButton
	label *widget.Label
}

func (r *headerSortButtonRenderer) Layout(size fyne.Size) {
	// Center the label vertically in the cell, clamping its height to
	// the cell height so it does not clip at small row heights.
	labelH := r.label.MinSize().Height
	if labelH > size.Height {
		labelH = size.Height
	}
	if labelH < 0 {
		labelH = 0
	}
	r.label.Resize(fyne.NewSize(size.Width, labelH))
	r.label.Move(fyne.NewPos(0, (size.Height-labelH)/2))
}

func (r *headerSortButtonRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 20)
}

func (r *headerSortButtonRenderer) Paint(size fyne.Size) {}

func (r *headerSortButtonRenderer) Destroy() {}

func (r *headerSortButtonRenderer) Refresh() {
	if r.label.Text != r.btn.text {
		r.label.SetText(r.btn.text)
	}
	r.label.Refresh()
}

func (r *headerSortButtonRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.label}
}

// headerGrip is the 10px right-edge handle of a header cell. It is
// Draggable (resize on drag) and reports an HResize cursor.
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
)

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
	gripW := float32(2)
	if size.Width < gripW {
		gripW = size.Width
	}
	r.grip.Resize(fyne.NewSize(gripW, size.Height))
	r.grip.Move(fyne.NewPos((size.Width-gripW)/2, 0))
}

func (r *headerGripRenderer) MinSize() fyne.Size {
	return fyne.NewSize(10, 20)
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
