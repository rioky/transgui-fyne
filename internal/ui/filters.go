package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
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
	c.sidebarFilterButtons = make(map[model.Filter]*widget.Button)
	statusButtons := make([]fyne.CanvasObject, 0, len(sidebarFiltersOrder)+1)
	statusButtons = append(statusButtons, widget.NewLabel(i18n.T(i18n.KeyLabelFilter)+":"))
	for _, f := range sidebarFiltersOrder {
		f := f
		btn := widget.NewButton("", func() {
			c.store.SetFilter(f)
			c.clearMultiSelection()
			if c.table != nil {
				c.table.Refresh()
			}
			c.refreshSidebarStatusButtons()
		})
		btn.Importance = widget.LowImportance
		c.sidebarFilterButtons[f] = btn
		statusButtons = append(statusButtons, btn)
	}
	statusSection := container.NewVBox(statusButtons...)

	c.sidebarLocationBox = container.NewVBox()
	// Single ScrollBoth container: the wheel scrolls vertically
	// (a 600px spacer at the end of the box keeps the content
	// taller than the viewport, so Scroll's height-fits swap to
	// horizontal scrolling never triggers). Horizontal scrolling
	// is via the horizontal scrollbar / Shift+wheel.
	locationScroll := container.NewScroll(c.sidebarLocationBox)
	locationSection := container.NewBorder(
		widget.NewLabel(i18n.T(i18n.KeyLabelLocation)+":"),
		nil, nil, nil, locationScroll,
	)
	c.rebuildSidebarLocations()

	search := widget.NewEntry()
	search.SetPlaceHolder(i18n.T(i18n.KeyLabelSearchPlaceholder))
	search.OnChanged = func(s string) {
		c.store.SetQuery(s)
		c.clearMultiSelection()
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

// sidebarLocationButtonText returns the display text for a location
// entry: "<dir> (<count>)", with the empty dir shown as the localized
// Unknown label.
func sidebarLocationButtonText(dir string, count int) string {
	if dir == "" {
		return fmt.Sprintf("%s (%d)", i18n.T(i18n.KeyLabelUnknownLocation), count)
	}
	return fmt.Sprintf("%s (%d)", dir, count)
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
// high) replacing the centred widget.Button. The text is drawn
// left-aligned with 4px padding; the selected row uses the theme
// selection colour as its background.
type sidebarLocationRow struct {
	widget.BaseWidget
	ctrl     *controller
	text     string
	loc      string
	selected bool
	bg       *canvas.Rectangle
	textObj  *canvas.Text
}

var _ fyne.Tappable = (*sidebarLocationRow)(nil)

func newSidebarLocationRow(ctrl *controller, text, loc string, selected bool) *sidebarLocationRow {
	r := &sidebarLocationRow{ctrl: ctrl, text: text, loc: loc, selected: selected}
	r.bg = canvas.NewRectangle(theme.Color(theme.ColorNameBackground))
	r.textObj = canvas.NewText(text, headerTextColor())
	r.textObj.TextSize = headerTextSize()
	r.textObj.Alignment = fyne.TextAlignLeading
	r.ExtendBaseWidget(r)
	return r
}

func (r *sidebarLocationRow) Tapped(*fyne.PointEvent) {
	if r.ctrl == nil || r.ctrl.store == nil {
		return
	}
	r.ctrl.store.SetLocation(r.loc)
	r.ctrl.clearMultiSelection()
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
	const pad = float32(4)
	textH := headerTextHeight(r.row.textObj)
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
	r.row.textObj.Resize(fyne.NewSize(width, textH))
	r.row.textObj.Move(fyne.NewPos(pad, y))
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
	r.row.bg.Refresh()
}

func (r *sidebarLocationRowRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.row.bg, r.row.textObj}
}

// sidebarSpacer is an invisible object with a fixed minimum height,
// appended at the end of the location box so the scroll content is
// always taller than the viewport (wheel scrolls vertically).
type sidebarSpacer struct {
	widget.BaseWidget
}

func newSidebarSpacer() *sidebarSpacer {
	s := &sidebarSpacer{}
	s.ExtendBaseWidget(s)
	return s
}

func (s *sidebarSpacer) CreateRenderer() fyne.WidgetRenderer {
	return &sidebarSpacerRenderer{}
}

type sidebarSpacerRenderer struct{}

func (r *sidebarSpacerRenderer) Layout(size fyne.Size) {}
func (r *sidebarSpacerRenderer) MinSize() fyne.Size {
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
// The currently selected location is highlighted. A spacer keeps the
// scroll content taller than the viewport so the wheel scrolls
// vertically.
func (c *controller) rebuildSidebarLocations() {
	if c.sidebarLocationBox == nil {
		return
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
		for _, lc := range c.store.LocationCounts() {
			loc := lc.Dir
			if loc == "" {
				loc = model.LocationUnknown
			}
			addRow(sidebarLocationButtonText(lc.Dir, lc.Count), loc)
		}
	}
	c.sidebarLocationBox.Add(newSidebarSpacer())
	c.sidebarLocationBox.Refresh()
}

// refreshSidebarStatusButtons updates the status buttons' texts
// ("<name> (<count>)" from unfiltered counts) and highlights the
// currently selected filter. It preserves the selected filter.
func (c *controller) refreshSidebarStatusButtons() {
	if len(c.sidebarFilterButtons) == 0 {
		return
	}
	counts := c.store.FilterCounts()
	current := c.store.Filter()
	for _, f := range sidebarFiltersOrder {
		btn, ok := c.sidebarFilterButtons[f]
		if !ok || btn == nil {
			continue
		}
		btn.SetText(fmt.Sprintf("%s (%d)", i18n.FilterName(int(f)), counts[f]))
		if f == current {
			btn.Importance = widget.HighImportance
		} else {
			btn.Importance = widget.LowImportance
		}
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
