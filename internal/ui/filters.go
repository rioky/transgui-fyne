package ui

import (
	"fmt"
	"image/color"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

// sidebarFiltersOrder is the desktop sidebar status-filter order:
// All, Downloading, Completed, Active, Checking, the three separate
// wait queues, Stopped, Error.
var sidebarFiltersOrder = []model.Filter{
	model.FilterAll,
	model.FilterDownloading,
	model.FilterCompleted,
	model.FilterActive,
	model.FilterChecking,
	model.FilterCheckWait,
	model.FilterDownloadWait,
	model.FilterSeedingWait,
	model.FilterStopped,
	model.FilterError,
}

// buildFilterSidebar builds the desktop left filter panel: a Filter
// header immediately followed by the search entry, then a single
// scrollable block holding the Status section (status-filter buttons
// with counts) and the Location section (location button list). It
// replaces the old top filtersPanel (filterSelect/locationSelect
// dropdowns) on desktop; mobile keeps its dropdown filtersPanel.
// The sidebar is resizable via the main HSplit (see build), so no
// fixed-width layout is applied here.
func (c *controller) buildFilterSidebar() fyne.CanvasObject {
	// Top: Filter header, immediately followed by the search entry.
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
	topSection := container.NewVBox(
		newSidebarSectionHeader(c, i18n.T(i18n.KeyLabelFilter)+":"),
		search,
	)

	// Shared scroll content: Status, Location and Group sections
	// (header + rows). All sections scroll together, like the
	// original app, and each header collapses its rows on tap.
	c.sidebarFilterButtons = make(map[model.Filter]*sidebarStatusRow)
	statusBody := container.NewVBox()
	for _, f := range sidebarFiltersOrder {
		row := newSidebarStatusRow(c, f, filterStatusIcon(f))
		c.sidebarFilterButtons[f] = row
		statusBody.Add(row)
	}
	statusHeader := newSidebarSectionHeader(c, i18n.T(i18n.KeyLabelStatus)+":")
	statusHeader.onTap = func() { c.toggleSidebarSection(statusBody) }
	c.sidebarLocationBox = container.NewVBox()
	locationHeader := newSidebarSectionHeader(c, i18n.T(i18n.KeyLabelLocation)+":")
	locationHeader.onTap = func() { c.toggleSidebarSection(c.sidebarLocationBox) }
	c.sidebarGroupBox = container.NewVBox()
	groupHeader := newSidebarSectionHeader(c, i18n.T(i18n.KeyLabelGroup)+":")
	groupHeader.onTap = func() { c.toggleSidebarSection(c.sidebarGroupBox) }
	c.sidebarScrollContent = container.NewVBox(
		statusHeader, statusBody,
		locationHeader, c.sidebarLocationBox,
		groupHeader, c.sidebarGroupBox,
	)
	// Single ScrollBoth container: the wheel scrolls vertically.
	// A spacer at the end of the location box keeps the shared
	// content just taller than the viewport (see sidebarSpacer),
	// so Scroll's height-fits swap to horizontal scrolling never
	// triggers, but the scroll stops at the last row instead of
	// running a whole viewport past it. Horizontal scrolling is via
	// the horizontal scrollbar / Shift+wheel.
	c.sidebarLocationScroll = container.NewScroll(c.sidebarScrollContent)
	c.rebuildSidebarLocations()
	c.rebuildSidebarGroups()

	return container.NewBorder(
		topSection,
		nil, nil, nil,
		c.sidebarLocationScroll,
	)
}

// sidebarRowHeight returns the height for a sidebar status/location
// row: controller.rowHeight, defaulting to 32 when unset and clamped
// to a minimum of 20.
func sidebarRowHeight(ctrl *controller) float32 {
	if ctrl == nil || ctrl.rowHeight <= 0 {
		return 32
	}
	if ctrl.rowHeight < 20 {
		return 20
	}
	return float32(ctrl.rowHeight)
}

// sidebarSectionHeaderHeight returns the height for a sidebar section
// header: sidebarRowHeight, with a minimum of 24 so the bold label
// does not clip at very compact row heights.
func sidebarSectionHeaderHeight(ctrl *controller) float32 {
	if h := sidebarRowHeight(ctrl); h < 24 {
		return 24
	} else {
		return h
	}
}

// sidebarSectionHeaderTextColor returns the text colour drawn on a
// section header's primary background, falling back to white when no
// app/theme is available.
func sidebarSectionHeaderTextColor() color.Color {
	if fyne.CurrentApp() != nil {
		return theme.Color(theme.ColorNameForegroundOnPrimary)
	}
	return color.White
}

// sidebarSectionHeader is a highlighted section header for the
// desktop sidebar (Filter / Status / Location / Group): bold
// canvas.Text on a theme primary background rectangle, distinct
// from the background-coloured rows below it. Its height follows
// controller.rowHeight (minimum 24). When onTap is set the header
// is tappable and collapses/expands its section body.
type sidebarSectionHeader struct {
	widget.BaseWidget
	ctrl    *controller
	text    string
	bg      *canvas.Rectangle
	textObj *canvas.Text
	onTap   func()
}

var _ fyne.Tappable = (*sidebarSectionHeader)(nil)

func newSidebarSectionHeader(ctrl *controller, text string) *sidebarSectionHeader {
	h := &sidebarSectionHeader{ctrl: ctrl, text: text}
	h.bg = canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	h.textObj = canvas.NewText(text, sidebarSectionHeaderTextColor())
	h.textObj.TextSize = headerTextSize()
	h.textObj.TextStyle = fyne.TextStyle{Bold: true}
	h.textObj.Alignment = fyne.TextAlignLeading
	h.ExtendBaseWidget(h)
	return h
}

func (h *sidebarSectionHeader) Tapped(*fyne.PointEvent) {
	if h.onTap != nil {
		h.onTap()
	}
}

// toggleSidebarSection collapses or expands a sidebar section body
// (Status / Location / Group rows), then rebuilds the location
// list so the trailing spacer is sized against the new content
// height.
func (c *controller) toggleSidebarSection(body fyne.CanvasObject) {
	if body == nil {
		return
	}
	if !body.Visible() {
		body.Show()
	} else {
		body.Hide()
	}
	c.sidebarLocationsSig = ""
	c.rebuildSidebarLocations()
	if c.sidebarScrollContent != nil {
		c.sidebarScrollContent.Refresh()
	}
}

func (h *sidebarSectionHeader) CreateRenderer() fyne.WidgetRenderer {
	return &sidebarSectionHeaderRenderer{header: h}
}

type sidebarSectionHeaderRenderer struct {
	header *sidebarSectionHeader
}

func (r *sidebarSectionHeaderRenderer) Layout(size fyne.Size) {
	r.header.bg.Resize(size)
	r.header.bg.Move(fyne.NewPos(0, 0))
	if r.header.textObj != nil {
		const pad = float32(4)
		textH := headerTextHeight(r.header.textObj)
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
		r.header.textObj.Resize(fyne.NewSize(width, textH))
		r.header.textObj.Move(fyne.NewPos(pad, y))
	}
}

func (r *sidebarSectionHeaderRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, sidebarSectionHeaderHeight(r.header.ctrl))
}

func (r *sidebarSectionHeaderRenderer) Paint(size fyne.Size) {}
func (r *sidebarSectionHeaderRenderer) Destroy()             {}

func (r *sidebarSectionHeaderRenderer) Refresh() {
	if fyne.CurrentApp() != nil {
		r.header.bg.FillColor = theme.Color(theme.ColorNamePrimary)
	}
	if r.header.textObj != nil {
		r.header.textObj.Text = r.header.text
		r.header.textObj.TextSize = headerTextSize()
		r.header.textObj.TextStyle = fyne.TextStyle{Bold: true}
		r.header.textObj.Color = sidebarSectionHeaderTextColor()
		r.header.textObj.Refresh()
	}
	r.header.bg.Refresh()
}

func (r *sidebarSectionHeaderRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.header.bg, r.header.textObj}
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
	case model.FilterChecking:
		return theme.ViewRefreshIcon()
	// Wait queues are not errors: a clock for the check queue and
	// queue arrows for download/seeding, not the exclamation mark.
	case model.FilterCheckWait:
		return theme.HistoryIcon()
	case model.FilterDownloadWait:
		return theme.MoveDownIcon()
	case model.FilterSeedingWait:
		return theme.MoveUpIcon()
	case model.FilterStopped:
		return theme.MediaPauseIcon()
	case model.FilterError:
		return theme.ErrorIcon()
	default:
		return theme.InfoIcon()
	}
}

// sidebarStatusRow is a left-aligned, tappable status-filter row
// (height follows controller.rowHeight, default 32) replacing the
// centred widget.Button. A 20x20 icon is drawn at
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
	return fyne.NewSize(0, sidebarRowHeight(r.row.ctrl))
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

// sidebarLocationRow is a left-aligned, tappable location row
// (height follows controller.rowHeight, default 32) replacing the
// centred widget.Button. A 20x20 folder icon is
// drawn at x=4 and the text is drawn left-aligned at x=28; the
// selected row uses the theme selection colour as its background.
type sidebarLocationRow struct {
	widget.BaseWidget
	ctrl     *controller
	text     string
	loc      string
	selected bool
	bg       *canvas.Rectangle
	icon     *widget.Icon
	arrow    *widget.Icon // expand/collapse arrow, tree mode only (hasChildren)
	textObj  *canvas.Text
	// Tree mode: depth indents the row; a tap on the arrow zone
	// (x < depth*16+16) toggles expansion, a tap elsewhere filters
	// by the node's path prefix (the whole subtree) when prefix
	// is set, exactly like a flat row otherwise.
	depth       int
	hasChildren bool
	collapsed   bool
	prefix      bool
	tree        bool // built by the locations tree (arrow zone always reserved)
	onToggle    func()
}

var _ fyne.Tappable = (*sidebarLocationRow)(nil)

func newSidebarLocationRow(ctrl *controller, text, loc string, selected bool) *sidebarLocationRow {
	r := &sidebarLocationRow{ctrl: ctrl, text: text, loc: loc, selected: selected}
	r.bg = canvas.NewRectangle(theme.Color(theme.ColorNameBackground))
	r.icon = widget.NewIcon(theme.FolderIcon())
	r.arrow = widget.NewIcon(theme.NavigateNextIcon())
	r.textObj = canvas.NewText(text, headerTextColor())
	r.textObj.TextSize = headerTextSize()
	r.textObj.Alignment = fyne.TextAlignLeading
	r.ExtendBaseWidget(r)
	return r
}

func (r *sidebarLocationRow) Tapped(e *fyne.PointEvent) {
	if r.ctrl == nil || r.ctrl.store == nil {
		return
	}
	if r.hasChildren && e != nil && e.Position.X < float32(r.depth)*16+16 {
		if r.onToggle != nil {
			r.onToggle()
		}
		return
	}
	if r.prefix {
		r.ctrl.store.SetLocationPrefix(r.loc)
	} else {
		r.ctrl.store.SetLocation(r.loc)
	}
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
	// Tree mode indents by depth and reserves a 16px arrow zone
	// before the folder icon on every row (drawn only when the
	// node has children), so a child row shifts 16px right of
	// its parent instead of aligning with the parent's icon.
	// Flat rows (depth 0, no children) keep the historic x=4
	// icon / x=28 text layout.
	indent := float32(r.row.depth) * 16
	iconX := indent + 4
	if r.row.tree {
		if r.row.hasChildren && r.row.arrow != nil {
			const arrowSize = float32(16)
			y := (size.Height - arrowSize) / 2
			if y < 0 {
				y = 0
			}
			r.row.arrow.Show()
			r.row.arrow.Resize(fyne.NewSquareSize(arrowSize))
			r.row.arrow.Move(fyne.NewPos(indent, y))
		} else if r.row.arrow != nil {
			r.row.arrow.Hide()
		}
		iconX = indent + 16 + 4
	} else if r.row.arrow != nil {
		r.row.arrow.Hide()
	}
	if r.row.icon != nil {
		const iconSize = float32(20)
		y := (size.Height - iconSize) / 2
		if y < 0 {
			y = 0
		}
		r.row.icon.Resize(fyne.NewSquareSize(iconSize))
		r.row.icon.Move(fyne.NewPos(iconX, y))
	}
	textX := iconX + 24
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
	return fyne.NewSize(0, sidebarRowHeight(r.row.ctrl))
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
	if r.row.arrow != nil {
		if r.row.collapsed {
			r.row.arrow.SetResource(theme.NavigateNextIcon())
		} else {
			r.row.arrow.SetResource(theme.MenuDropDownIcon())
		}
		r.row.arrow.Refresh()
	}
	r.row.bg.Refresh()
}

func (r *sidebarLocationRowRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.row.bg}
	if r.row.arrow != nil {
		objs = append(objs, r.row.arrow)
	}
	if r.row.icon != nil {
		objs = append(objs, r.row.icon)
	}
	return append(objs, r.row.textObj)
}

// sidebarGroupRow is a left-aligned, tappable group-filter row,
// mirroring sidebarLocationRow: a 20x20 storage icon at x=4 and
// left-aligned text at x=28; the selected row uses the theme
// selection colour as its background.
type sidebarGroupRow struct {
	widget.BaseWidget
	ctrl     *controller
	text     string
	group    string // "" = all groups, model.GroupNone, or a group name
	selected bool
	bg       *canvas.Rectangle
	icon     *widget.Icon
	textObj  *canvas.Text
}

var _ fyne.Tappable = (*sidebarGroupRow)(nil)

func newSidebarGroupRow(ctrl *controller, text, group string, selected bool) *sidebarGroupRow {
	r := &sidebarGroupRow{ctrl: ctrl, text: text, group: group, selected: selected}
	r.bg = canvas.NewRectangle(theme.Color(theme.ColorNameBackground))
	r.icon = widget.NewIcon(theme.StorageIcon())
	r.textObj = canvas.NewText(text, headerTextColor())
	r.textObj.TextSize = headerTextSize()
	r.textObj.Alignment = fyne.TextAlignLeading
	r.ExtendBaseWidget(r)
	return r
}

func (r *sidebarGroupRow) Tapped(*fyne.PointEvent) {
	if r.ctrl == nil || r.ctrl.store == nil {
		return
	}
	r.ctrl.store.SetGroup(r.group)
	r.ctrl.clearMultiSelection()
	r.ctrl.resetTableScroll()
	if r.ctrl.table != nil {
		r.ctrl.table.Refresh()
	}
	r.ctrl.rebuildSidebarGroups()
}

func (r *sidebarGroupRow) CreateRenderer() fyne.WidgetRenderer {
	return &sidebarGroupRowRenderer{row: r}
}

type sidebarGroupRowRenderer struct {
	row *sidebarGroupRow
}

func (r *sidebarGroupRowRenderer) Layout(size fyne.Size) {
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

func (r *sidebarGroupRowRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, sidebarRowHeight(r.row.ctrl))
}
func (r *sidebarGroupRowRenderer) Paint(size fyne.Size) {}
func (r *sidebarGroupRowRenderer) Destroy()             {}

func (r *sidebarGroupRowRenderer) Refresh() {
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

func (r *sidebarGroupRowRenderer) Objects() []fyne.CanvasObject {
	if r.row.icon != nil {
		return []fyne.CanvasObject{r.row.bg, r.row.icon, r.row.textObj}
	}
	return []fyne.CanvasObject{r.row.bg, r.row.textObj}
}

// sidebarGroupButtonTexts returns the texts of the current group
// rows, in order ("All groups" first), for tests / inspection.
func (c *controller) sidebarGroupButtonTexts() []string {
	texts := make([]string, 0, len(c.sidebarGroupButtons))
	for _, row := range c.sidebarGroupButtons {
		texts = append(texts, row.text)
	}
	return texts
}

// sidebarGroupsSignature captures everything the group button list
// depends on: the current group filter (highlight) and the group
// counts. Rebuilding the list every poll tore down and recreated
// every row widget even when nothing changed, so refreshFilterSidebar
// skips the rebuild while the signature holds.
func (c *controller) sidebarGroupsSignature() string {
	if c.store == nil {
		return "nostore"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "group=%q", c.store.Group())
	for _, gc := range c.store.GroupCounts() {
		fmt.Fprintf(&b, "|%q:%d", gc.Name, gc.Count)
	}
	return b.String()
}

// rebuildSidebarGroups clears the group VBox and re-adds a row for
// "All groups" plus one per distinct group from store.GroupCounts()
// (empty group shown as No group). The currently selected group is
// highlighted.
func (c *controller) rebuildSidebarGroups() {
	if c.sidebarGroupBox == nil {
		return
	}
	if sig := c.sidebarGroupsSignature(); sig == c.sidebarGroupsSig {
		return
	} else {
		c.sidebarGroupsSig = sig
	}
	c.sidebarGroupBox.RemoveAll()
	c.sidebarGroupButtons = nil
	current := ""
	if c.store != nil {
		current = c.store.Group()
	}
	addRow := func(text, group string) {
		row := newSidebarGroupRow(c, text, group, group == current)
		c.sidebarGroupButtons = append(c.sidebarGroupButtons, row)
		c.sidebarGroupBox.Add(row)
	}
	addRow(i18n.T(i18n.KeyLabelAllGroups), "")
	if c.store != nil {
		for _, gc := range c.store.GroupCounts() {
			group := gc.Name
			if group == "" {
				addRow(fmt.Sprintf("%s (%d)", i18n.T(i18n.KeyLabelNoGroup), gc.Count), model.GroupNone)
			} else {
				addRow(fmt.Sprintf("%s (%d)", group, gc.Count), group)
			}
		}
	}
	c.sidebarGroupBox.Refresh()
}

// sidebarSpacer is an invisible object appended at the end of the
// location box. Its height is dynamic: just enough that the scroll
// content is one pixel taller than the viewport, so the wheel
// scrolls vertically (Fyne swaps to horizontal scrolling when the
// content fits the height) but the scroll stops at the last row
// instead of running a whole viewport past it (the old fixed 600px
// spacer let every row scroll out of view). itemsHeight is the
// MinSize of the shared scroll content (Status section + Location
// header + location box) without the spacer, captured on rebuild;
// the scroll's Size() is already set when its layout queries the
// spacer's MinSize.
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
// sidebarLocationsSignature captures everything the location
// button list depends on: whether download dirs are known, the
// server default dir (used to shorten display text), the current
// location (highlight) and the dir counts. Rebuilding the list
// every poll tore down and recreated every row widget even when
// nothing changed, so refreshFilterSidebar skips the rebuild
// while the signature holds.
func (c *controller) sidebarLocationsSignature() string {
	if c.store == nil {
		return "nostore"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "known=%v server=%q loc=%q tree=%v", c.store.DownloadDirsKnown(), c.serverDownloadDir, c.store.Location(), c.locationsTree)
	if c.locationsTree {
		// Collapsed state changes the visible rows without
		// changing counts, so it belongs in the signature too.
		for _, path := range sortedCollapsedPaths(c.locationTreeCollapsed) {
			fmt.Fprintf(&b, "|collapsed:%q", path)
		}
	}
	for _, lc := range c.store.LocationCounts() {
		fmt.Fprintf(&b, "|%q:%d", lc.Dir, lc.Count)
	}
	return b.String()
}

// sortedCollapsedPaths returns the collapsed node paths in sorted
// order for a stable signature.
func sortedCollapsedPaths(collapsed map[string]bool) []string {
	out := make([]string, 0, len(collapsed))
	for path := range collapsed {
		out = append(out, path)
	}
	sort.Strings(out)
	return out
}

func (c *controller) rebuildSidebarLocations() {
	if c.sidebarLocationBox == nil {
		return
	}
	if sig := c.sidebarLocationsSignature(); sig == c.sidebarLocationsSig {
		return
	} else {
		c.sidebarLocationsSig = sig
	}
	c.sidebarLocationBox.RemoveAll()
	c.sidebarLocationButtons = nil
	current := ""
	if c.store != nil {
		current = c.store.Location()
	}
	addRow := func(text, loc string) {
		row := newSidebarLocationRow(c, text, loc, loc == current)
		c.sidebarLocationButtons = append(c.sidebarLocationButtons, row)
		c.sidebarLocationBox.Add(row)
	}
	addRow(i18n.T(i18n.KeyLabelAllLocations), "")
	if c.store != nil && c.store.DownloadDirsKnown() {
		if c.locationsTree {
			// Tree mode: the unknown (empty) dir stays a flat
			// row above the forest; every real path becomes a
			// collapsible node, with multiple roots when
			// downloads live outside one top directory.
			for _, lc := range c.store.LocationCounts() {
				if lc.Dir == "" {
					addRow(sidebarLocationButtonText(lc.Dir, lc.Count, c.serverDownloadDir), model.LocationUnknown)
				}
			}
			c.addLocationTreeRows(buildLocationTree(c.store.LocationCounts()), 0)
		} else {
			for _, lc := range c.store.LocationCounts() {
				loc := lc.Dir
				if loc == "" {
					loc = model.LocationUnknown
				}
				addRow(sidebarLocationButtonText(lc.Dir, lc.Count, c.serverDownloadDir), loc)
			}
		}
	}
	// The spacer is sized against the whole shared scroll content
	// (status section + location header + location rows), not just
	// the location box, so the shared content ends up just taller
	// than the viewport. Fall back to the location box alone when
	// the shared content was not built yet.
	itemsHeight := c.sidebarLocationBox.MinSize().Height
	if c.sidebarScrollContent != nil {
		itemsHeight = c.sidebarScrollContent.MinSize().Height
	} else if c.sidebarLocationScroll != nil && c.sidebarLocationScroll.Content != nil {
		itemsHeight = c.sidebarLocationScroll.Content.MinSize().Height
	}
	c.sidebarLocationBox.Add(newSidebarSpacer(c.sidebarLocationScroll, itemsHeight))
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
				// Tree (prefix) selection: an intermediate
				// directory may have no torrents of its own,
				// so it is still present when a descendant
				// directory has torrents.
				if c.store.LocationPrefix() && model.PathWithinDir(lc.Dir, current) {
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
	// If the selected group is no longer present, reset to
	// "All groups" before rebuilding the buttons.
	if c.store != nil {
		if current := c.store.Group(); current != "" {
			found := current == model.GroupNone
			for _, gc := range c.store.GroupCounts() {
				if gc.Name == current {
					found = true
					break
				}
			}
			if !found {
				c.store.SetGroup("")
			}
		}
	}
	c.rebuildSidebarGroups()
}

// sidebarSearchEntry returns the sidebar search entry for tests /
// inspection; nil on mobile / before build.
func (c *controller) sidebarSearchEntry() *widget.Entry {
	return c.sidebarSearch
}
