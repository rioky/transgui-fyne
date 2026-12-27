package ui

import (
	"image/color"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
)

// tableOverlayLayout lays out the table full-size and the transparent
// context-menu overlay below the header (starting at y = header height).
type tableOverlayLayout struct {
	headerHeight float32
}

func (l tableOverlayLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var min fyne.Size
	for _, o := range objects {
		if ms := o.MinSize(); ms.Width > min.Width || ms.Height > min.Height {
			if ms.Width > min.Width {
				min.Width = ms.Width
			}
			if ms.Height > min.Height {
				min.Height = ms.Height
			}
		}
	}
	return min
}

func (l tableOverlayLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}
	// First object is the table, second (if present) is the overlay.
	objects[0].Resize(size)
	objects[0].Move(fyne.NewPos(0, 0))
	if len(objects) > 1 {
		overlay := objects[1]
		h := l.headerHeight
		if h < 0 {
			h = 0
		}
		if h > size.Height {
			h = size.Height
		}
		overlay.Resize(fyne.NewSize(size.Width, size.Height-h))
		overlay.Move(fyne.NewPos(0, h))
	}
}

// tableContextOverlay is a transparent overlay over the data rows of
// the main table. It forwards mouse events to the table (offsetting
// Position.Y by the header height) and, on a secondary (right) click,
// selects the row and shows a popup menu.
type tableContextOverlay struct {
	widget.BaseWidget

	ctrl             *controller
	table            *widget.Table
	headerHeight     float32
	pendingModifiers fyne.KeyModifier
	lastTapRow       int
	lastTapTime      time.Time
}

var (
	_ desktop.Mouseable = (*tableContextOverlay)(nil)
	_ desktop.Hoverable = (*tableContextOverlay)(nil)
	_ fyne.Tappable     = (*tableContextOverlay)(nil)
)

// zeroPaddingTheme delegates to the current app theme but reports
// SizeNamePadding as 0, so widget.Table (which uses the padding as
// the gap/separator between rows and columns) packs cells with no
// inter-row gap at all. Selection/Hover colours are transparent so
// the table's single-cell marker/hover rectangles do not overlay
// the whole-row background; everything else — colours, fonts,
// icons, other sizes — follows the live app theme, so Light/Dark
// switches still apply. Used only inside a ThemeOverride around
// the main table; the rest of the UI keeps the normal 4px padding.
type zeroPaddingTheme struct{ base fyne.Theme }

func (t zeroPaddingTheme) current() fyne.Theme {
	if fyne.CurrentApp() != nil {
		if th := fyne.CurrentApp().Settings().Theme(); th != nil {
			return th
		}
	}
	return t.base
}

func (t zeroPaddingTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	// widget.Table draws its own marker rectangle over the selected
	// cell and a hover rectangle over the hovered/focused cell, on
	// top of the whole-row background set by UpdateCell. Those
	// single-cell markers were brighter than the row, so make them
	// transparent: whole-row selection stays via selectedRowColor,
	// which reads the global app theme, not this override.
	if name == theme.ColorNameSelection || name == theme.ColorNameHover {
		return color.Transparent
	}
	return t.current().Color(name, variant)
}

func (t zeroPaddingTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.current().Font(style)
}

func (t zeroPaddingTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.current().Icon(name)
}

func (t zeroPaddingTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNamePadding {
		return 0
	}
	return t.current().Size(name)
}

// makeTableWithOverlayForRowHeight builds the table+overlay container:
// it wires the overlay to the controller and uses
// headerHeightForRowHeight(rowHeight) for the overlay offset. The
// container is wrapped in a ThemeOverride with zeroPaddingTheme so
// the table has no inter-row (or inter-column) gap: every Y is inside
// a row, and zebra backgrounds touch instead of showing divider gaps.
func makeTableWithOverlayForRowHeight(ctrl *controller, table *widget.Table) fyne.CanvasObject {
	h := headerHeightForRowHeight(ctrl.rowHeight)
	overlay := &tableContextOverlay{ctrl: ctrl, table: table, headerHeight: float32(h), lastTapRow: -1}
	overlay.ExtendBaseWidget(overlay)
	inner := fyne.NewContainerWithLayout(tableOverlayLayout{headerHeight: float32(h)}, table, overlay)
	var base fyne.Theme
	if fyne.CurrentApp() != nil {
		base = fyne.CurrentApp().Settings().Theme()
	}
	return container.NewThemeOverride(inner, zeroPaddingTheme{base: base})
}

func (o *tableContextOverlay) adjust(e *desktop.MouseEvent) desktop.MouseEvent {
	// Event Position is relative to the overlay (which starts below the
	// header), so add the header height to get table-relative
	// coordinates.
	adj := *e
	adj.Position.Y += o.headerHeight
	return adj
}

// snapTableTapY maps a table-relative tap Y to 1px inside the row
// bucket containing it, so a tap in the padding gap between rows
// selects the row above instead of hitting Table.rowAt's -i gap
// sentinel and returning early. snapped is computed in
// overlay-relative coordinates (table Y minus headerHeight), so
// headerHeight is re-added when forwarding. Y above the header and
// a rowHeight <= 0 (default 32) are handled defensively.
func snapTableTapY(tableY, headerHeight float32, rowHeight int, padding float32) float32 {
	if rowHeight <= 0 {
		rowHeight = 32
	}
	stride := float32(rowHeight) + padding
	if stride <= 0 {
		return tableY
	}
	relativeY := tableY - headerHeight
	if relativeY < 0 {
		return tableY
	}
	snapped := float32(math.Floor(float64(relativeY)/float64(stride)))*stride + 1
	if snapped != relativeY {
		return headerHeight + snapped
	}
	return tableY
}

// Tapped forwards a tap to the table, converting the overlay-relative
// Y to table-relative (Position.Y += headerHeight) so Table.Tapped
// selects the row. Without this, the overlay covering the rows would
// swallow taps and selection would never fire. AbsolutePosition is
// left unchanged.
//
// The tap is retried until Table.OnSelected fires, which makes it
// scroll-independent: a tap in the padding gap between rows returns
// the -i sentinel from Table.rowAt (no selection), and a tap on the
// already-selected row early-returns from Table.Select. Attempt 1
// uses the original Y; if it did not fire, UnselectAll clears
// selectedCell so a same-row tap can fire, and attempt 2 retries
// the original Y; if that still did not fire (gap), Y is decremented
// 1..padding+2 px, selecting the row above the gap. snapTableTapY
// is kept for tests but no longer relied on here, since it snaps
// by viewport Y only and ignores the table's scroll offset.
// noteTap records a successful tap and opens the torrent when the
// same row was tapped again within 400ms (double-click). prevRow and
// prevTime are the values captured before the tap attempts.
func (o *tableContextOverlay) noteTap(prevRow int, prevTime time.Time) {
	if o.ctrl == nil || !o.ctrl.hasSelection {
		o.lastTapRow = -1
		o.lastTapTime = time.Time{}
		return
	}
	row := o.ctrl.selectedRow
	if !prevTime.IsZero() && row == prevRow && time.Since(prevTime) < 400*time.Millisecond {
		o.ctrl.openCurrentTorrent()
		o.lastTapRow = -1
		o.lastTapTime = time.Time{}
		return
	}
	o.lastTapRow = row
	o.lastTapTime = time.Now()
}

func (o *tableContextOverlay) Tapped(e *fyne.PointEvent) {
	if o.table == nil || e == nil {
		return
	}
	prevRow := o.lastTapRow
	prevTime := o.lastTapTime
	orig := o.table.OnSelected
	fired := false
	o.table.OnSelected = func(id widget.TableCellID) {
		fired = true
		if orig != nil {
			orig(id)
		}
	}
	defer func() { o.table.OnSelected = orig }()
	tapAt := func(delta float32) bool {
		fired = false
		adj := *e
		adj.Position.Y = e.Position.Y + o.headerHeight - delta
		o.table.Tapped(&adj)
		return fired
	}
	if tapAt(0) {
		o.noteTap(prevRow, prevTime)
		return
	}
	o.table.UnselectAll()
	if tapAt(0) {
		o.noteTap(prevRow, prevTime)
		return
	}
	padding := theme.Size(theme.SizeNamePadding)
	if padding < 4 {
		padding = 4
	}
	for d := float32(1); d <= padding+2; d++ {
		if tapAt(d) {
			o.noteTap(prevRow, prevTime)
			return
		}
	}
}

func (o *tableContextOverlay) MouseDown(e *desktop.MouseEvent) {
	if o.table == nil {
		return
	}
	// Capture modifiers before forwarding: Tapped (which fires
	// OnSelected) carries no modifier, so the selection handler
	// reads the value captured here via the controller.
	o.pendingModifiers = e.Modifier
	if o.ctrl != nil {
		o.ctrl.pendingModifiers = e.Modifier
	}
	adj := o.adjust(e)
	o.table.MouseDown(&adj)
	if e.Button == desktop.MouseButtonSecondary {
		o.showContextMenu(e.AbsolutePosition)
	}
}

func (o *tableContextOverlay) MouseUp(e *desktop.MouseEvent) {
	if o.table != nil {
		adj := o.adjust(e)
		o.table.MouseUp(&adj)
	}
}

func (o *tableContextOverlay) MouseMoved(e *desktop.MouseEvent) {
	if o.ctrl != nil {
		o.ctrl.lastHoverAt = time.Now()
	}
	if o.table != nil {
		adj := o.adjust(e)
		o.table.MouseMoved(&adj)
	}
}

func (o *tableContextOverlay) MouseIn(e *desktop.MouseEvent) {
	if o.table != nil {
		adj := o.adjust(e)
		o.table.MouseIn(&adj)
	}
}

func (o *tableContextOverlay) MouseOut() {
	if o.table != nil {
		o.table.MouseOut()
	}
}

func (o *tableContextOverlay) showContextMenu(pos fyne.Position) {
	if o.ctrl == nil || o.ctrl.window == nil {
		return
	}
	if _, ok := o.ctrl.selectedTorrent(); !ok {
		return
	}
	menu := fyne.NewMenu("",
		fyne.NewMenuItem(i18n.T(i18n.KeyStart), o.ctrl.startSelected),
		fyne.NewMenuItem(i18n.T(i18n.KeyStop), o.ctrl.stopSelected),
		fyne.NewMenuItem(i18n.T(i18n.KeyVerify), o.ctrl.verifySelected),
		fyne.NewMenuItem(i18n.T(i18n.KeyRemove), o.ctrl.removeSelected),
		fyne.NewMenuItem(i18n.T(i18n.KeyLabelOpenFolder), o.ctrl.openSelectedDownloadDir),
	)
	if canvas := o.ctrl.window.Canvas(); canvas != nil {
		widget.ShowPopUpMenuAtPosition(menu, canvas, pos)
	}
}

func (o *tableContextOverlay) CreateRenderer() fyne.WidgetRenderer {
	return &tableContextOverlayRenderer{overlay: o}
}

type tableContextOverlayRenderer struct {
	overlay *tableContextOverlay
}

func (r *tableContextOverlayRenderer) Layout(size fyne.Size) {}
func (r *tableContextOverlayRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 0)
}
func (r *tableContextOverlayRenderer) Paint(size fyne.Size) {}
func (r *tableContextOverlayRenderer) Destroy()             {}
func (r *tableContextOverlayRenderer) Refresh()             {}
func (r *tableContextOverlayRenderer) Objects() []fyne.CanvasObject {
	return nil
}
