package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

const headerHeight = 32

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

// headerLayout lays header cells side by side at their column widths,
// clipping overflow beyond the available width.
type headerLayout struct {
	widths []float32
}

func (l headerLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var total float32
	for _, w := range l.widths {
		total += w
	}
	return fyne.NewSize(total, headerHeight)
}

func (l headerLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	x := float32(0)
	for i, obj := range objects {
		w := float32(0)
		if i < len(l.widths) {
			w = l.widths[i]
		}
		obj.Move(fyne.NewPos(x, 0))
		obj.Resize(fyne.NewSize(w, size.Height))
		x += w
	}
}

// columnDragHandle is the grip at the right edge of a header cell. It
// implements fyne.Draggable: dragging resizes the column live, DragEnd
// persists ui.columnWidths.
type columnDragHandle struct {
	widget.BaseWidget
	colID    string
	colIndex int
	dragging bool
	startWidth int
	totalDelta float32
	// currentWidth returns the current effective width of the column.
	currentWidth func() int
	onChanged func(newWidth int)
	onEnded   func(newWidth int)
}

func newColumnDragHandle(colID string, colIndex int, currentWidth func() int, onChanged, onEnded func(int)) *columnDragHandle {
	h := &columnDragHandle{colID: colID, colIndex: colIndex, currentWidth: currentWidth, onChanged: onChanged, onEnded: onEnded}
	h.ExtendBaseWidget(h)
	return h
}

func (h *columnDragHandle) Dragged(e *fyne.DragEvent) {
	if !h.dragging {
		h.dragging = true
		h.startWidth = h.currentWidth()
		h.totalDelta = 0
	}
	h.totalDelta += e.Dragged.DX
	newWidth := clampColumnWidth(h.startWidth + int(h.totalDelta))
	if h.onChanged != nil {
		h.onChanged(newWidth)
	}
}

func (h *columnDragHandle) DragEnd() {
	if !h.dragging {
		return
	}
	h.dragging = false
	if h.onEnded != nil {
		h.onEnded(clampColumnWidth(h.startWidth + int(h.totalDelta)))
	}
}

type dragHandleRenderer struct {
	handle *columnDragHandle
	rect   *canvas.Rectangle
}

func (r *dragHandleRenderer) Layout(size fyne.Size) {
	// A thin vertical grip line centred in the handle.
	w := float32(2)
	if size.Width < 2 {
		w = size.Width
	}
	r.rect.Resize(fyne.NewSize(w, size.Height))
	r.rect.Move(fyne.NewPos((size.Width-w)/2, 0))
}

func (r *dragHandleRenderer) MinSize() fyne.Size { return fyne.NewSize(10, headerHeight) }

func (r *dragHandleRenderer) Paint(size fyne.Size) {}

func (r *dragHandleRenderer) Destroy() {}

func (r *dragHandleRenderer) Refresh() {
	if fyne.CurrentApp() != nil {
		r.rect.FillColor = fyne.CurrentApp().Settings().Theme().Color(theme.ColorNamePrimary, fyne.CurrentApp().Settings().ThemeVariant())
	}
	r.rect.Refresh()
}

func (r *dragHandleRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.rect} }

func (h *columnDragHandle) CreateRenderer() fyne.WidgetRenderer {
	rect := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	return &dragHandleRenderer{handle: h, rect: rect}
}

// buildHeaderBar builds the custom header bar for the current visible
// columns. It returns a container laid out by headerLayout.
func (c *controller) buildHeaderBar() fyne.CanvasObject {
	defs := columnDefsForVisible(c.visibleColumns)
	widths := make([]float32, len(defs))
	children := make([]fyne.CanvasObject, 0, len(defs))
	for i, def := range defs {
		w := int(c.columnWidthFor(def))
		widths[i] = float32(w)
		label := def.Title()
		if field, ok := sortFieldForColumn(def.ID); ok && c.store.SortField() == field {
			if c.store.SortDesc() {
				label += " ↓"
			} else {
				label += " ↑"
			}
		}
		var btn *widget.Button
		if _, ok := sortFieldForColumn(def.ID); ok {
			id := def.ID
			btn = widget.NewButton(label, func() { c.onHeaderClick(id) })
		} else {
			btn = widget.NewButton(label, nil)
		}
		// The button must not force the cell wider than its column;
		// the header layout resizes the cell container, and the
		// Border layout gives the button the remaining width.
		handle := newColumnDragHandle(def.ID, i,
			func() int { return int(c.columnWidthFor(def)) },
			func(newWidth int) { c.onColumnDragged(def.ID, i, newWidth) },
			func(newWidth int) { c.onColumnDragEnd(def.ID, newWidth) },
		)
		cell := container.NewBorder(nil, nil, handle, nil, btn)
		children = append(children, cell)
	}
	layout := headerLayout{widths: widths}
	bar := container.New(layout, children...)
	// Keep a reference so drag updates can relayout with new widths.
	c.headerLayout = &layout
	c.headerBar = bar
	return bar
}

// rebuildHeader rebuilds the header bar from current visible columns
// and sort state. It is a no-op before build() created the holder.
func (c *controller) rebuildHeader() {
	if c.headerHolder == nil {
		return
	}
	bar := c.buildHeaderBar()
	c.headerHolder.RemoveAll()
	c.headerHolder.Add(bar)
	c.headerHolder.Refresh()
}

// onHeaderClick toggles sort for a sortable column: first click asc,
// second desc, third asc again.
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
	c.rebuildHeader()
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
	// Relayout the header so subsequent cells shift.
	if c.headerLayout != nil && colIndex >= 0 && colIndex < len(c.headerLayout.widths) {
		c.headerLayout.widths[colIndex] = float32(newWidth)
		if c.headerBar != nil {
			c.headerBar.Refresh()
		}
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
