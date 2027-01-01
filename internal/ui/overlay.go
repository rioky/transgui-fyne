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

// scrollBarReserve returns the width/height of the table's
// scrollbars (theme SizeNameScrollBar, 12px in the built-in
// themes), falling back to 12 when no theme size is available.
func scrollBarReserve() float32 {
	if s := theme.Size(theme.SizeNameScrollBar); s > 0 {
		return s
	}
	return 12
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
		// Leave the rightmost and bottommost scrollbar strips
		// uncovered: the overlay sits on top of the table, so
		// without the reserve the scrollbars never saw MouseIn
		// and stayed at their small width until a drag started,
		// and then stuck large (MouseOut never fired while the
		// dragged object was captured). The exposed strips are
		// exactly the internal Scroll's bar areas.
		reserve := scrollBarReserve()
		w := size.Width - reserve
		if w < 0 {
			w = 0
		}
		oh := size.Height - h - reserve
		if oh < 0 {
			oh = 0
		}
		overlay.Resize(fyne.NewSize(w, oh))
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
	// Press state for the synthesized tap: the GLFW driver starts
	// a drag once the pointer moves 2px while pressed, and then
	// never fires Tapped on release. The overlay claims the drag
	// (being the topmost Draggable), and MouseUp synthesizes the
	// tap when the pointer stayed within half a row vertically
	// of the press: on a HiDPI screen a fixed few logical pixels
	// of wobble is nothing, but half a row still means the press
	// and release are on the same row.
	pressPos    fyne.Position
	pressAbs    fyne.Position
	pressButton desktop.MouseButton
	dragging    bool
	dragMaxY    float32
	// shiftHeld/ctrlHeld track the modifier keys via KeyDown/KeyUp:
	// fyne.KeyEvent carries no modifier, and Shift-only combos never
	// become a CustomShortcut (the driver keeps them as plain keys),
	// so without this a Shift+arrow range extension looked like a
	// plain arrow and the selection collapsed to one row.
	shiftHeld bool
	ctrlHeld  bool
}

var (
	_ desktop.Mouseable = (*tableContextOverlay)(nil)
	_ desktop.Hoverable = (*tableContextOverlay)(nil)
	_ fyne.Tappable     = (*tableContextOverlay)(nil)
	_ fyne.Focusable    = (*tableContextOverlay)(nil)
	_ fyne.Shortcutable = (*tableContextOverlay)(nil)
	_ fyne.Draggable    = (*tableContextOverlay)(nil)
	_ desktop.Keyable   = (*tableContextOverlay)(nil)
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
	row := o.ctrl.primaryRow()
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
	defer o.focusGrid()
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
	// Second click of a double-click on the already-selected row:
	// Table.Select early-returned, so do not UnselectAll + re-select
	// (that fired OnSelected again and reloaded the details for
	// every click); just open the torrent.
	if o.ctrl != nil && o.ctrl.hasSelection && prevRow == o.ctrl.primaryRow() &&
		!prevTime.IsZero() && time.Since(prevTime) < 400*time.Millisecond {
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
	o.pressPos = e.Position
	o.pressAbs = e.AbsolutePosition
	o.pressButton = e.Button
	o.dragging = false
	o.dragMaxY = 0
	if o.ctrl != nil {
		o.ctrl.lastHoverAt = time.Now()
	}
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
		// Activate the torrent under the cursor first, so the menu
		// acts on the row clicked (not the previously selected
		// one) and arrow keys move from it. contextClick keeps a
		// multi-selection intact when the row is already selected.
		if o.ctrl != nil {
			o.ctrl.contextClick = true
		}
		o.table.Tapped(&fyne.PointEvent{Position: fyne.NewPos(e.Position.X, e.Position.Y+o.headerHeight), AbsolutePosition: e.AbsolutePosition})
		if o.ctrl != nil {
			o.ctrl.contextClick = false // no OnSelected fired (same cell): set already held it
		}
		o.focusGrid()
		o.showContextMenu(e.AbsolutePosition)
	}
}

func (o *tableContextOverlay) MouseUp(e *desktop.MouseEvent) {
	if o.table != nil {
		adj := o.adjust(e)
		o.table.MouseUp(&adj)
	}
	// A drag started (pointer moved 2+px while pressed), so the
	// driver skipped Tapped on release. If the pointer stayed
	// within half a row vertically of the press, it was a
	// wobbly click: tap at the press position instead.
	threshold := float32(16)
	if o.ctrl != nil && o.ctrl.rowHeight > 0 {
		threshold = float32(o.ctrl.rowHeight) / 2
	}
	if threshold < 8 {
		threshold = 8
	}
	if o.dragging && e.Button == desktop.MouseButtonPrimary &&
		o.pressButton == desktop.MouseButtonPrimary && o.dragMaxY < threshold {
		o.Tapped(&fyne.PointEvent{Position: o.pressPos, AbsolutePosition: o.pressAbs})
	}
	o.dragging = false
	o.dragMaxY = 0
}

// Dragged tracks the vertical wobble from the press position. The
// overlay claims the drag so the Table's own Dragged (header
// resizing) never sees row presses.
func (o *tableContextOverlay) Dragged(e *fyne.DragEvent) {
	o.dragging = true
	if d := math.Abs(float64(e.Position.Y - o.pressPos.Y)); float32(d) > o.dragMaxY {
		o.dragMaxY = float32(d)
	}
}

func (o *tableContextOverlay) DragEnd() {}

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
	// Stamp before forwarding: Table.MouseIn fires OnHighlighted
	// for the row under the cursor, and without the stamp that
	// hover was mistaken for a keyboard arrow and selected the
	// first row entered from the sidebar — no click needed.
	if o.ctrl != nil {
		o.ctrl.lastHoverAt = time.Now()
	}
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

// FocusGained is a no-op: the overlay takes focus so its TypedKey
// can handle PageUp/PageDown/Home/End (stock Table.TypedKey only
// knows arrows and Space) and its TypedShortcut can handle Ctrl+A,
// delegating every other key to the table. The whole-row selection
// is the overlay/controller's own state, not Table's focus marker,
// so losing Table focus is free. FocusLost clears the tracked
// modifier keys, which may have been released while focus was away.
func (o *tableContextOverlay) FocusGained() {}
func (o *tableContextOverlay) FocusLost() {
	o.shiftHeld = false
	o.ctrlHeld = false
}

// KeyDown/KeyUp track Shift/Ctrl so TypedKey can tell a Shift+arrow
// range extension from a plain arrow (see shiftHeld above).
func (o *tableContextOverlay) KeyDown(ev *fyne.KeyEvent) {
	if ev == nil {
		return
	}
	switch ev.Name {
	case desktop.KeyShiftLeft, desktop.KeyShiftRight:
		o.shiftHeld = true
	case desktop.KeyControlLeft, desktop.KeyControlRight:
		o.ctrlHeld = true
	}
}

func (o *tableContextOverlay) KeyUp(ev *fyne.KeyEvent) {
	if ev == nil {
		return
	}
	switch ev.Name {
	case desktop.KeyShiftLeft, desktop.KeyShiftRight:
		o.shiftHeld = false
	case desktop.KeyControlLeft, desktop.KeyControlRight:
		o.ctrlHeld = false
	}
}

// heldModifiers returns the modifier bits currently held, for
// pendingModifiers before a table key is delegated.
func (o *tableContextOverlay) heldModifiers() fyne.KeyModifier {
	var m fyne.KeyModifier
	if o.shiftHeld {
		m |= fyne.KeyModifierShift
	}
	if o.ctrlHeld {
		m |= fyne.KeyModifierControl
	}
	return m
}

// setPendingModifiers publishes the held modifiers to both the
// overlay (MouseDown parity) and the controller (read by
// OnUnselected/OnSelected). Arrow/page keys call it unconditionally
// so a stale Shift from a previous move never leaks into a plain
// arrow press.
func (o *tableContextOverlay) setPendingModifiers() {
	m := o.heldModifiers()
	o.pendingModifiers = m
	if o.ctrl != nil {
		o.ctrl.pendingModifiers = m
	}
}

func (o *tableContextOverlay) TypedRune(r rune) {
	if o.table != nil {
		o.table.TypedRune(r)
	}
}

// focusGrid gives the overlay the keyboard focus after a grid tap:
// Table.Tapped focuses the Table itself, which would swallow the
// page keys again. Guarded for tests with a bare controller.
func (o *tableContextOverlay) focusGrid() {
	if o.ctrl == nil || o.ctrl.window == nil {
		return
	}
	if canvas := o.ctrl.window.Canvas(); canvas != nil && canvas.Focused() != o {
		canvas.Focus(o)
	}
}

func (o *tableContextOverlay) TypedKey(ev *fyne.KeyEvent) {
	if ev == nil || o.table == nil {
		return
	}
	// Plain-key hotkeys (F3/F4/F5/Delete/Escape/…) take priority
	// over the table's own arrow/space handling.
	if o.ctrl != nil && o.ctrl.runHotkey(hotkeyBinding{Key: ev.Name}) {
		return
	}
	switch ev.Name {
	case fyne.KeyPageDown:
		o.setPendingModifiers()
		o.pageRow(1)
	case fyne.KeyPageUp:
		o.setPendingModifiers()
		o.pageRow(-1)
	case fyne.KeyHome:
		o.setPendingModifiers()
		o.gotoRow(0)
	case fyne.KeyEnd:
		if o.table.Length != nil {
			if rows, _ := o.table.Length(); rows > 0 {
				o.setPendingModifiers()
				o.gotoRow(rows - 1)
			}
		}
	case fyne.KeyUp, fyne.KeyDown, fyne.KeyLeft, fyne.KeyRight:
		// Shift/Ctrl+arrow: publish the held modifiers so
		// OnHighlighted's OnUnselected/OnSelected extend the
		// range instead of collapsing to one row.
		o.setPendingModifiers()
		o.table.TypedKey(ev)
	case fyne.KeyA:
		// Ctrl+A never reaches TypedKey: fyne.KeyEvent carries no
		// modifier, and the driver turns Ctrl+A into a
		// ShortcutSelectAll (see TypedShortcut) before TypedKey.
		// A plain 'a' just delegates to the Table.
		o.table.TypedKey(ev)
	default:
		o.table.TypedKey(ev)
	}
}

// TypedShortcut handles Ctrl+A, which the driver reports as a
// ShortcutSelectAll rather than a TypedKey (fyne.KeyEvent has no
// modifier). The widget.Table has no TypedShortcut, so other
// shortcuts are ignored.
func (o *tableContextOverlay) TypedShortcut(s fyne.Shortcut) {
	if o.ctrl != nil {
		if b, ok := shortcutToBinding(s); ok && o.ctrl.runHotkey(b) {
			return
		}
	}
	if cs, ok := s.(*desktop.CustomShortcut); ok {
		// Modifier+arrow (Ctrl/Alt/Shift combos the driver turns
		// into a CustomShortcut): move the highlight through the
		// table with the shortcut's modifiers published, so
		// OnHighlighted extends the selection the same way as a
		// mouse Shift/Ctrl-click. Plain Shift+arrows never reach
		// here (see KeyDown); they arrive as TypedKey.
		switch cs.KeyName {
		case fyne.KeyUp, fyne.KeyDown, fyne.KeyLeft, fyne.KeyRight:
			o.pendingModifiers = cs.Modifier
			if o.ctrl != nil {
				o.ctrl.pendingModifiers = cs.Modifier
			}
			o.table.TypedKey(&fyne.KeyEvent{Name: cs.KeyName})
			return
		}
	}
	if _, ok := s.(*fyne.ShortcutSelectAll); ok && o.ctrl != nil {
		o.ctrl.selectAllRows()
	}
}

// tablePageStep returns how many data rows a PageUp/PageDown jumps:
// the rows that fit in the table viewport below the header, at least
// one. Page keys move the highlight/selection by this many rows,
// exactly as pressing Down/Up that many times would.
func tablePageStep(viewportHeight float32, headerHeight, rowHeight int) int {
	if rowHeight <= 0 {
		rowHeight = 32
	}
	if headerHeight < 0 {
		headerHeight = 0
	}
	if viewportHeight <= float32(headerHeight) {
		return 1
	}
	visible := int((viewportHeight - float32(headerHeight)) / float32(rowHeight))
	if visible < 1 {
		return 1
	}
	return visible
}

// pageRow moves the selection one page in dir (+1 down, -1 up),
// clamped to the view. With no selection the implicit cursor is
// row 0, so PageDown lands on the first row of the next page.
func (o *tableContextOverlay) pageRow(dir int) {
	if dir == 0 || o.table.Length == nil {
		return
	}
	rows, _ := o.table.Length()
	if rows <= 0 {
		return
	}
	rowHeight := 32
	if o.ctrl != nil && o.ctrl.rowHeight > 0 {
		rowHeight = o.ctrl.rowHeight
	}
	step := tablePageStep(o.table.Size().Height, int(o.headerHeight), rowHeight)
	base := 0
	if o.ctrl != nil && o.ctrl.hasSelection {
		if row := o.ctrl.primaryRow(); row >= 0 {
			base = row
		}
	}
	target := base + dir*step
	if target < 0 {
		target = 0
	}
	if target > rows-1 {
		target = rows - 1
	}
	o.gotoRow(target)
}

// gotoRow highlights and selects row, scrolling it into view via
// Table.Highlight/Select. Highlight fires OnHighlighted (which may
// already select the row); the explicit Select makes the page/Home/
// End keys select even when a recent mouse hover would have made
// OnHighlighted skip promotion. Select is a no-op for the same cell.
func (o *tableContextOverlay) gotoRow(row int) {
	if o.table.Length == nil {
		return
	}
	rows, cols := o.table.Length()
	if rows <= 0 || cols <= 0 {
		return
	}
	if row < 0 {
		row = 0
	}
	if row > rows-1 {
		row = rows - 1
	}
	o.table.Highlight(widget.TableCellID{Row: row, Col: 0})
	if o.ctrl != nil {
		o.table.Select(widget.TableCellID{Row: row, Col: 0})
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
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem(i18n.T(i18n.KeyStartNow), o.ctrl.startNowSelected),
		fyne.NewMenuItem(i18n.T(i18n.KeyReannounce), o.ctrl.reannounceSelected),
		fyne.NewMenuItem(i18n.T(i18n.KeyMoveToTop), func() { o.ctrl.queueMoveSelected(i18n.T(i18n.KeyMoveToTop), "queue-move-top") }),
		fyne.NewMenuItem(i18n.T(i18n.KeyMoveUp), func() { o.ctrl.queueMoveSelected(i18n.T(i18n.KeyMoveUp), "queue-move-up") }),
		fyne.NewMenuItem(i18n.T(i18n.KeyMoveDown), func() { o.ctrl.queueMoveSelected(i18n.T(i18n.KeyMoveDown), "queue-move-down") }),
		fyne.NewMenuItem(i18n.T(i18n.KeyMoveToBottom), func() { o.ctrl.queueMoveSelected(i18n.T(i18n.KeyMoveToBottom), "queue-move-bottom") }),
		fyne.NewMenuItem(i18n.T(i18n.KeyMoveTo), o.ctrl.showMoveToDialog),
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
