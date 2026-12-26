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

// headerCell is a built-in Table header cell (CreateHeader template).
// It is sticky with the table, so it scrolls horizontally with the
// columns and its width is exactly the column width set via
// SetColumnWidth. It implements Tappable (sort on click) and
// Draggable (resize on drag) and reports an HResize cursor.
//
// The cell is pooled by widget.Table: UpdateHeader calls setHeader
// before each display, so the stored colID/colIndex/text always match
// the column currently shown by this instance.
type headerCell struct {
	widget.BaseWidget

	ctrl     *controller
	colID    string
	colIndex int
	sortable bool
	text     string

	dragging    bool
	startWidth  int
	totalDelta  float32
}

var (
	_ fyne.Tappable   = (*headerCell)(nil)
	_ fyne.Draggable  = (*headerCell)(nil)
	_ desktop.Cursorable = (*headerCell)(nil)
)

func newHeaderCell(ctrl *controller) *headerCell {
	h := &headerCell{ctrl: ctrl}
	h.ExtendBaseWidget(h)
	return h
}

// setHeader configures the cell for the column shown in id. Called
// from Table.UpdateHeader.
func (h *headerCell) setHeader(colID string, colIndex int, text string, sortable bool) {
	h.colID = colID
	h.colIndex = colIndex
	h.sortable = sortable
	if h.text != text {
		h.text = text
		h.Refresh()
	}
}

func (h *headerCell) Tapped(*fyne.PointEvent) {
	if h.sortable && h.ctrl != nil {
		h.ctrl.onHeaderClick(h.colID)
	}
}

func (h *headerCell) Dragged(e *fyne.DragEvent) {
	if h.ctrl == nil {
		return
	}
	if !h.dragging {
		h.dragging = true
		h.startWidth = h.ctrl.columnWidthForID(h.colID)
		h.totalDelta = 0
	}
	h.totalDelta += e.Dragged.DX
	newWidth := clampColumnWidth(h.startWidth + int(h.totalDelta))
	h.ctrl.onColumnDragged(h.colID, h.colIndex, newWidth)
}

func (h *headerCell) DragEnd() {
	if !h.dragging || h.ctrl == nil {
		return
	}
	h.dragging = false
	h.ctrl.onColumnDragEnd(h.colID, clampColumnWidth(h.startWidth+int(h.totalDelta)))
	h.totalDelta = 0
}

func (h *headerCell) Cursor() desktop.Cursor {
	return desktop.HResizeCursor
}

type headerCellRenderer struct {
	cell  *headerCell
	label *widget.Label
	grip  *canvas.Rectangle
}

func (r *headerCellRenderer) Layout(size fyne.Size) {
	gripW := float32(10)
	if size.Width < gripW {
		gripW = size.Width
	}
	r.label.Resize(fyne.NewSize(size.Width-gripW, size.Height))
	r.label.Move(fyne.NewPos(0, 0))
	r.grip.Resize(fyne.NewSize(2, size.Height))
	r.grip.Move(fyne.NewPos(size.Width-gripW+ (gripW-2)/2, 0))
}

func (r *headerCellRenderer) MinSize() fyne.Size {
	return fyne.NewSize(minColumnWidth, 28)
}

func (r *headerCellRenderer) Paint(size fyne.Size) {}

func (r *headerCellRenderer) Destroy() {}

func (r *headerCellRenderer) Refresh() {
	if r.label.Text != r.cell.text {
		r.label.SetText(r.cell.text)
	}
	if fyne.CurrentApp() != nil {
		r.grip.FillColor = fyne.CurrentApp().Settings().Theme().Color(theme.ColorNamePrimary, fyne.CurrentApp().Settings().ThemeVariant())
	}
	r.grip.Refresh()
	r.label.Refresh()
}

func (r *headerCellRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.label, r.grip}
}

func (h *headerCell) CreateRenderer() fyne.WidgetRenderer {
	label := widget.NewLabel("")
	label.Truncation = fyne.TextTruncateEllipsis
	label.TextStyle = fyne.TextStyle{Bold: true}
	grip := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	return &headerCellRenderer{cell: h, label: label, grip: grip}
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
// second desc, third asc again. It updates the sort dropdown and
// descending check to match, then refreshes the table (which updates
// the built-in header text via UpdateHeader).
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
	c.syncSortControls()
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
