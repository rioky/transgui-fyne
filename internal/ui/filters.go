package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

// sidebarFiltersOrder is the desktop sidebar status-filter order:
// All, Downloading, Completed, Active, Stopped, Error, Waiting.
var sidebarFiltersOrder = []model.Filter{
	model.FilterAll,
	model.FilterDownloading,
	model.FilterCompleted,
	model.FilterActive,
	model.FilterStopped,
	model.FilterError,
	model.FilterWaiting,
}

// buildFilterSidebar builds the desktop left filter panel: status-filter
// buttons with counts, a scrollable location button list and a search
// entry at the bottom. It replaces the old top filtersPanel
// (filterSelect/locationSelect dropdowns) on desktop; mobile keeps its
// dropdown filtersPanel. The sidebar is resizable via the main HSplit
// (see build), so no fixed-width layout is applied here.
func (c *controller) buildFilterSidebar() fyne.CanvasObject {
	c.sidebarFilterButtons = make(map[model.Filter]*sidebarStatusRow)
	statusRows := make([]fyne.CanvasObject, 0, len(sidebarFiltersOrder)+1)
	statusRows = append(statusRows, widget.NewLabel(i18n.T(i18n.KeyLabelFilter)+":"))
	for _, f := range sidebarFiltersOrder {
		row := newSidebarStatusRow(c, f, filterStatusIcon(f))
		c.sidebarFilterButtons[f] = row
		statusRows = append(statusRows, row)
	}
	statusSection := container.NewVBox(statusRows...)

	c.sidebarLocationBox = container.NewVBox()
	// Single ScrollBoth container: the wheel scrolls vertically.
	// A spacer at the end of the box keeps the content just
	// taller than the viewport (see sidebarSpacer), so Scroll's
	// height-fits swap to horizontal scrolling never triggers,
	// but the scroll stops at the last row instead of running a
	// whole viewport past it. Horizontal scrolling is via the
	// horizontal scrollbar / Shift+wheel.
	c.sidebarLocationScroll = container.NewScroll(c.sidebarLocationBox)
	locationSection := container.NewBorder(
		widget.NewLabel(i18n.T(i18n.KeyLabelLocation)+":"),
		nil, nil, nil, c.sidebarLocationScroll,
	)
	c.rebuildSidebarLocations()

	search := widget.NewEntry()
	search.SetPlaceHolder(i18n.T(i18n.KeyLabelSearchPlaceholder))
	search.OnChanged = func(s string) {
		c.store.SetQuery(s)
		c.clearMultiSelection()
		c.resetTableScroll()
		if c.table != nil {
			c.table.Refresh()
		}
	}
	c.sidebarSearch = search

	sidebar := container.NewBorder(
		statusSection,
		search,
		nil, nil,
		locationSection,
	)
	return sidebar
}

// shortenLocationDisplay shortens dir for sidebar display relative to
// the server's default download directory: the default directory itself
// is shown as its base name, and a directory under it is shown as the
// remainder after the default prefix. Unrelated directories (and any
// directory when defaultDir is "") are returned unchanged. Trailing
// "/" characters are ignored on both sides.
func shortenLocationDisplay(dir, defaultDir string) string {
	if dir == "" {
		return ""
	}
	if defaultDir == "" {
		return dir
	}
	trimmedDir := strings.TrimRight(dir, "/")
	if trimmedDir != "" {
		dir = trimmedDir
	}
	trimmedDefault := strings.TrimRight(defaultDir, "/")
	if trimmedDefault != "" {
		defaultDir = trimmedDefault
	}
	if dir == defaultDir {
		if idx := strings.LastIndex(dir, "/"); idx >= 0 {
			return dir[idx+1:]
		}
		return dir
	}
	if strings.HasPrefix(dir, defaultDir+"/") {
		return dir[len(defaultDir)+1:]
	}
	return dir
}

// sidebarLocationButtonText returns the display text for a location
// entry: "<dir> (<count>)", with the empty dir shown as the localized
// Unknown label. Non-empty dirs are shortened relative to defaultDir
// (see shortenLocationDisplay).
func sidebarLocationButtonText(dir string, count int, defaultDir string) string {
	if dir == "" {
		return fmt.Sprintf("%s (%d)", i18n.T(i18n.KeyLabelUnknownLocation), count)
	}
	return fmt.Sprintf("%s (%d)", shortenLocationDisplay(dir, defaultDir), count)
}

// sidebarLocationTooltip returns the hover hint for a location row:
// the full downloadDir, unshortened (the row text itself is shortened
// relative to the server's default directory). "" when there is no
// path to show (All locations / unknown downloadDir).
func sidebarLocationTooltip(dir string) string {
	if strings.TrimSpace(dir) == "" {
		return ""
	}
	return dir
}

// filterStatusIcon returns the sidebar icon for a status filter. Only
// icons present in the Fyne v2.8.5 theme are used; CheckIcon does not
// exist there, so Completed uses ConfirmIcon (a check mark).
func filterStatusIcon(f model.Filter) fyne.Resource {
	switch f {
	case model.FilterAll:
		return theme.HomeIcon()
	case model.FilterDownloading:
		return theme.DownloadIcon()
	case model.FilterCompleted:
		return theme.ConfirmIcon()
	case model.FilterActive:
		return theme.MediaPlayIcon()
	case model.FilterStopped:
		return theme.MediaPauseIcon()
	case model.FilterError:
		return theme.ErrorIcon()
	case model.FilterWaiting:
		return theme.WarningIcon()
	default:
		return theme.InfoIcon()
	}
}

// sidebarStatusRow is a left-aligned, tappable status-filter row (32px
// high) replacing the centred widget.Button. A 20x20 icon is drawn at
// x=4 and the text is left-aligned at x=28, vertically centred; the
// selected row uses the theme selection colour as its background.
type sidebarStatusRow struct {
	widget.BaseWidget
	ctrl     *controller
	filter   model.Filter
	text     string
	selected bool
	bg       *canvas.Rectangle
	icon     *widget.Icon
	textObj  *canvas.Text
}

var _ fyne.Tappable = (*sidebarStatusRow)(nil)

func newSidebarStatusRow(ctrl *controller, f model.Filter, res fyne.Resource) *sidebarStatusRow {
	r := &sidebarStatusRow{ctrl: ctrl, filter: f, text: i18n.FilterName(int(f))}
	r.bg = canvas.NewRectangle(theme.Color(theme.ColorNameBackground))
	r.icon = widget.NewIcon(res)
	r.textObj = canvas.NewText(r.text, headerTextColor())
	r.textObj.TextSize = headerTextSize()
	r.textObj.Alignment = fyne.TextAlignLeading
	r.ExtendBaseWidget(r)
	return r
}

func (r *sidebarStatusRow) Tapped(*fyne.PointEvent) {
	if r.ctrl == nil || r.ctrl.store == nil {
		return
	}
	r.ctrl.store.SetFilter(r.filter)
	r.ctrl.clearMultiSelection()
	r.ctrl.resetTableScroll()
	if r.ctrl.table != nil {
		r.ctrl.table.Refresh()
	}
	r.ctrl.refreshSidebarStatusButtons()
}

func (r *sidebarStatusRow) CreateRenderer() fyne.WidgetRenderer {
	return &sidebarStatusRowRenderer{row: r}
}

type sidebarStatusRowRenderer struct {
	row *sidebarStatusRow
}

func (r *sidebarStatusRowRenderer) Layout(size fyne.Size) {
	r.row.bg.Resize(size)
	r.row.bg.Move(fyne.NewPos(0, 0))
	if r.row.icon != nil {
		const iconSize = float32(20)
		y := (size.Height - iconSize) / 2
		if y < 0 {
			y = 0
		}
		r.row.icon.Resize(fyne.NewSquareSize(iconSize))
		r.row.icon.Move(fyne.NewPos(4, y))
	}
	if r.row.textObj != nil {
		const textX = float32(28)
		textH := headerTextHeight(r.row.textObj)
		if textH > size.Height {
			textH = size.Height
		}
		if textH < 0 {
			textH = 0
		}
		width := size.Width - textX
		if width < 0 {
			width = 0
		}
		y := (size.Height - textH) / 2
		if y < 0 {
			y = 0
		}
		r.row.textObj.Resize(fyne.NewSize(width, textH))
		r.row.textObj.Move(fyne.NewPos(textX, y))
	}
}

func (r *sidebarStatusRowRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 32)
}

func (r *sidebarStatusRowRenderer) Paint(size fyne.Size) {}

func (r *sidebarStatusRowRenderer) Destroy() {}

func (r *sidebarStatusRowRenderer) Refresh() {
	if r.row.selected {
		r.row.bg.FillColor = theme.Color(theme.ColorNameSelection)
	} else {
		r.row.bg.FillColor = theme.Color(theme.ColorNameBackground)
	}
	if r.row.textObj != nil {
		r.row.textObj.Text = r.row.text
		r.row.textObj.TextSize = headerTextSize()
		r.row.textObj.Color = headerTextColor()
		r.row.textObj.Refresh()
	}
	if r.row.icon != nil {
		r.row.icon.Refresh()
	}
	r.row.bg.Refresh()
}

func (r *sidebarStatusRowRenderer) Objects() []fyne.CanvasObject {
	if r.row.icon != nil {
		return []fyne.CanvasObject{r.row.bg, r.row.icon, r.row.textObj}
	}
	return []fyne.CanvasObject{r.row.bg, r.row.textObj}
}

// sidebarLocationButtonTexts returns the texts of the current location
// rows, in order ("All locations" first), for tests / inspection.
func (c *controller) sidebarLocationButtonTexts() []string {
	texts := make([]string, 0, len(c.sidebarLocationButtons))
	for _, row := range c.sidebarLocationButtons {
		texts = append(texts, row.text)
	}
	return texts
}

// sidebarLocationRow is a left-aligned, tappable location row (32px
// high) replacing the centred widget.Button. A 20x20 folder icon is
// drawn at x=4 and the text is drawn left-aligned at x=28; the
// selected row uses the theme selection colour as its background.
type sidebarLocationRow struct {
	widget.BaseWidget
	ctrl     *controller
	text     string
	loc      string
	tooltip  string // full downloadDir shown on hover; "" = no hint
	selected bool
	bg       *canvas.Rectangle
	icon     *widget.Icon
	textObj  *canvas.Text
	tipLabel *widget.Label
	tipPopup *widget.PopUp
}

var (
	_ fyne.Tappable     = (*sidebarLocationRow)(nil)
	_ desktop.Hoverable = (*sidebarLocationRow)(nil)
)

func newSidebarLocationRow(ctrl *controller, text, loc string, selected bool, tooltip string) *sidebarLocationRow {
	r := &sidebarLocationRow{ctrl: ctrl, text: text, loc: loc, selected: selected, tooltip: tooltip}
	r.bg = canvas.NewRectangle(theme.Color(theme.ColorNameBackground))
	r.icon = widget.NewIcon(theme.FolderIcon())
	r.textObj = canvas.NewText(text, headerTextColor())
	r.textObj.TextSize = headerTextSize()
	r.textObj.Alignment = fyne.TextAlignLeading
	r.ExtendBaseWidget(r)
	return r
}

// showTooltip pops up the full path below the row. Fyne 2.8.5 has no
// Tooltip widget, so a non-modal PopUp over the canvas is used; the
// label/popup are created once and reused across hovers.
func (r *sidebarLocationRow) showTooltip(_ *desktop.MouseEvent) {
	if r.tooltip == "" || fyne.CurrentApp() == nil {
		return
	}
	driver := fyne.CurrentApp().Driver()
	if driver == nil {
		return
	}
	canvas := driver.CanvasForObject(r)
	if canvas == nil {
		return
	}
	if r.tipLabel == nil {
		r.tipLabel = widget.NewLabel("")
		r.tipPopup = widget.NewPopUp(r.tipLabel, canvas)
	}
	r.tipLabel.SetText(r.tooltip)
	height := r.Size().Height
	if height <= 0 {
		height = 32
	}
	r.tipPopup.ShowAtPosition(driver.AbsolutePositionForObject(r).Add(fyne.NewPos(0, height)))
}

func (r *sidebarLocationRow) hideTooltip() {
	if r.tipPopup != nil {
		r.tipPopup.Hide()
	}
}

func (r *sidebarLocationRow) MouseIn(e *desktop.MouseEvent)  { r.showTooltip(e) }
func (r *sidebarLocationRow) MouseMoved(*desktop.MouseEvent) {}
func (r *sidebarLocationRow) MouseOut()                      { r.hideTooltip() }

func (r *sidebarLocationRow) Tapped(*fyne.PointEvent) {
	r.hideTooltip()
	if r.ctrl == nil || r.ctrl.store == nil {
		return
	}
	r.ctrl.store.SetLocation(r.loc)
	r.ctrl.clearMultiSelection()
	r.ctrl.resetTableScroll()
	if r.ctrl.table != nil {
		r.ctrl.table.Refresh()
	}
	r.ctrl.rebuildSidebarLocations()
}

func (r *sidebarLocationRow) CreateRenderer() fyne.WidgetRenderer {
	return &sidebarLocationRowRenderer{row: r}
}

type sidebarLocationRowRenderer struct {
	row *sidebarLocationRow
}

func (r *sidebarLocationRowRenderer) Layout(size fyne.Size) {
	r.row.bg.Resize(size)
	r.row.bg.Move(fyne.NewPos(0, 0))
	if r.row.icon != nil {
		const iconSize = float32(20)
		y := (size.Height - iconSize) / 2
		if y < 0 {
			y = 0
		}
		r.row.icon.Resize(fyne.NewSquareSize(iconSize))
		r.row.icon.Move(fyne.NewPos(4, y))
	}
	const textX = float32(28)
	textH := headerTextHeight(r.row.textObj)
	if textH > size.Height {
		textH = size.Height
	}
	if textH < 0 {
		textH = 0
	}
	width := size.Width - textX
	if width < 0 {
		width = 0
	}
	y := (size.Height - textH) / 2
	if y < 0 {
		y = 0
	}
	r.row.textObj.Resize(fyne.NewSize(width, textH))
	r.row.textObj.Move(fyne.NewPos(textX, y))
}

func (r *sidebarLocationRowRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 32)
}

func (r *sidebarLocationRowRenderer) Paint(size fyne.Size) {}

func (r *sidebarLocationRowRenderer) Destroy() {}

func (r *sidebarLocationRowRenderer) Refresh() {
	if r.row.selected {
		if fyne.CurrentApp() != nil {
			r.row.bg.FillColor = theme.Color(theme.ColorNameSelection)
		}
	} else {
		r.row.bg.FillColor = theme.Color(theme.ColorNameBackground)
	}
	if r.row.textObj != nil {
		r.row.textObj.Text = r.row.text
		r.row.textObj.TextSize = headerTextSize()
		r.row.textObj.Color = headerTextColor()
		r.row.textObj.Refresh()
	}
	if r.row.icon != nil {
		r.row.icon.Refresh()
	}
	r.row.bg.Refresh()
}

func (r *sidebarLocationRowRenderer) Objects() []fyne.CanvasObject {
	if r.row.icon != nil {
		return []fyne.CanvasObject{r.row.bg, r.row.icon, r.row.textObj}
	}
	return []fyne.CanvasObject{r.row.bg, r.row.textObj}
}

// sidebarSpacer is an invisible object appended at the end of the
// location box. Its height is dynamic: just enough that the scroll
// content is one pixel taller than the viewport, so the wheel
// scrolls vertically (Fyne swaps to horizontal scrolling when the
// content fits the height) but the scroll stops at the last row
// instead of running a whole viewport past it (the old fixed 600px
// spacer let every row scroll out of view). itemsHeight is the
// MinSize of the location box without the spacer, captured on
// rebuild; the scroll's Size() is already set when its layout
// queries the spacer's MinSize.
type sidebarSpacer struct {
	widget.BaseWidget
	scroll      *container.Scroll
	itemsHeight float32
}

func newSidebarSpacer(scroll *container.Scroll, itemsHeight float32) *sidebarSpacer {
	s := &sidebarSpacer{scroll: scroll, itemsHeight: itemsHeight}
	s.ExtendBaseWidget(s)
	return s
}

func (s *sidebarSpacer) CreateRenderer() fyne.WidgetRenderer {
	return &sidebarSpacerRenderer{spacer: s}
}

type sidebarSpacerRenderer struct {
	spacer *sidebarSpacer
}

func (r *sidebarSpacerRenderer) Layout(size fyne.Size) {}
func (r *sidebarSpacerRenderer) MinSize() fyne.Size {
	if r.spacer != nil && r.spacer.scroll != nil {
		if h := r.spacer.scroll.Size().Height; h > 0 {
			padding := theme.Size(theme.SizeNamePadding)
			if padding <= 0 {
				padding = 4
			}
			// +1: content must exceed the viewport height;
			// -padding: VBox padding between last row and spacer.
			need := h - r.spacer.itemsHeight - padding + 1
			if need < 0 {
				need = 0
			}
			return fyne.NewSize(0, need)
		}
	}
	// Before the first layout the scroll size is unknown; keep the
	// content tall so the wheel scrolls vertically. The next
	// layout recomputes the exact height.
	return fyne.NewSize(0, 600)
}
func (r *sidebarSpacerRenderer) Paint(size fyne.Size)         {}
func (r *sidebarSpacerRenderer) Destroy()                     {}
func (r *sidebarSpacerRenderer) Refresh()                     {}
func (r *sidebarSpacerRenderer) Objects() []fyne.CanvasObject { return nil }

// rebuildSidebarLocations clears the location VBox and re-adds a row
// for "All locations" plus one per distinct downloadDir from
// store.LocationCounts(). Before downloadDirs are known only "All
// locations" is offered, matching the old locationSelect behaviour.
// The currently selected location is highlighted. A dynamic spacer
// keeps the scroll content just taller than the viewport so the
// wheel scrolls vertically, without scrolling past the last row.
func (c *controller) rebuildSidebarLocations() {
	if c.sidebarLocationBox == nil {
		return
	}
	// Rows are recreated below; their PopUp hints live on the canvas
	// overlay, not in the box, so hide them before the old rows go.
	for _, row := range c.sidebarLocationButtons {
		row.hideTooltip()
	}
	c.sidebarLocationBox.RemoveAll()
	c.sidebarLocationButtons = nil
	current := ""
	if c.store != nil {
		current = c.store.Location()
	}
	addRow := func(text, loc, tooltip string) {
		row := newSidebarLocationRow(c, text, loc, loc == current, tooltip)
		c.sidebarLocationButtons = append(c.sidebarLocationButtons, row)
		c.sidebarLocationBox.Add(row)
	}
	addRow(i18n.T(i18n.KeyLabelAllLocations), "", "")
	if c.store != nil && c.store.DownloadDirsKnown() {
		for _, lc := range c.store.LocationCounts() {
			loc := lc.Dir
			if loc == "" {
				loc = model.LocationUnknown
			}
			addRow(sidebarLocationButtonText(lc.Dir, lc.Count, c.serverDownloadDir), loc, sidebarLocationTooltip(lc.Dir))
		}
	}
	c.sidebarLocationBox.Add(newSidebarSpacer(c.sidebarLocationScroll, c.sidebarLocationBox.MinSize().Height))
	c.sidebarLocationBox.Refresh()
}

// refreshSidebarStatusButtons updates the status buttons' texts
// ("<name> (<count>)" from unfiltered counts) and highlights the
// currently selected filter. It preserves the selected filter.
func (c *controller) refreshSidebarStatusButtons() {
	if len(c.sidebarFilterButtons) == 0 || c.store == nil {
		return
	}
	counts := c.store.FilterCounts()
	current := c.store.Filter()
	for _, f := range sidebarFiltersOrder {
		row, ok := c.sidebarFilterButtons[f]
		if !ok || row == nil {
			continue
		}
		row.text = fmt.Sprintf("%s (%d)", i18n.FilterName(int(f)), counts[f])
		row.selected = f == current
		row.Refresh()
	}
}

// refreshFilterSidebar refreshes the desktop sidebar counts on each
// successful poll: status buttons and the location button list,
// preserving the selected filter and location.
func (c *controller) refreshFilterSidebar() {
	if c.sidebarLocationBox == nil {
		return
	}
	c.refreshSidebarStatusButtons()
	// If the selected location is no longer present, reset to
	// "All locations" before rebuilding the buttons.
	if c.store != nil && c.store.DownloadDirsKnown() {
		if current := c.store.Location(); current != "" {
			found := false
			for _, lc := range c.store.LocationCounts() {
				want := lc.Dir
				if want == "" {
					want = model.LocationUnknown
				}
				if want == current {
					found = true
					break
				}
			}
			if !found {
				c.store.SetLocation("")
			}
		}
	}
	c.rebuildSidebarLocations()
}

// sidebarSearchEntry returns the sidebar search entry for tests /
// inspection; nil on mobile / before build.
func (c *controller) sidebarSearchEntry() *widget.Entry {
	return c.sidebarSearch
}
