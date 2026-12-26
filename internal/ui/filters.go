package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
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

// fixedWidthLayout sizes its single child to a fixed width and the
// full available height, so the desktop filter sidebar stays ~240px
// regardless of the window size.
type fixedWidthLayout struct{ width float32 }

func (l fixedWidthLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(l.width, 0)
}

func (l fixedWidthLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 1 {
		objects[0].Resize(fyne.NewSize(l.width, size.Height))
	}
}

// buildFilterSidebar builds the desktop left filter panel (~240px):
// status-filter buttons with counts, a scrollable location list and
// a search entry at the bottom. It replaces the old top filtersPanel
// (filterSelect/locationSelect dropdowns) on desktop; mobile keeps
// its dropdown filtersPanel.
func (c *controller) buildFilterSidebar() fyne.CanvasObject {
	c.sidebarFilterButtons = make(map[model.Filter]*widget.Button)
	statusButtons := make([]fyne.CanvasObject, 0, len(sidebarFiltersOrder)+1)
	statusButtons = append(statusButtons, widget.NewLabel(i18n.T(i18n.KeyLabelFilter)+":"))
	for _, f := range sidebarFiltersOrder {
		f := f
		btn := widget.NewButton("", func() {
			c.store.SetFilter(f)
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

	c.sidebarLocationList = widget.NewList(
		func() int { return c.sidebarLocationLength() },
		func() fyne.CanvasObject {
			l := widget.NewLabel("")
			l.Truncation = fyne.TextTruncateEllipsis
			return l
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok {
				label.SetText(c.sidebarLocationText(id))
			}
		},
	)
	c.sidebarLocationList.OnSelected = func(id widget.ListItemID) {
		if id == 0 {
			c.store.SetLocation("")
		} else if id-1 < widget.ListItemID(len(c.sidebarLocationCounts)) {
			dir := c.sidebarLocationCounts[id-1].Dir
			if dir == "" {
				c.store.SetLocation(model.LocationUnknown)
			} else {
				c.store.SetLocation(dir)
			}
		}
		if c.table != nil {
			c.table.Refresh()
		}
	}
	locationSection := container.NewBorder(
		widget.NewLabel(i18n.T(i18n.KeyLabelLocation)+":"),
		nil, nil, nil, c.sidebarLocationList,
	)

	search := widget.NewEntry()
	search.SetPlaceHolder(i18n.T(i18n.KeyLabelSearchPlaceholder))
	search.OnChanged = func(s string) {
		c.store.SetQuery(s)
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
	return fyne.NewContainerWithLayout(fixedWidthLayout{width: 240}, sidebar)
}

// sidebarLocationLength is the number of location entries: "All
// locations" plus one per distinct downloadDir. Before downloadDirs
// are known only "All locations" is offered, matching the old
// locationSelect behaviour.
func (c *controller) sidebarLocationLength() int {
	if c.store == nil || !c.store.DownloadDirsKnown() {
		return 1
	}
	return 1 + len(c.sidebarLocationCounts)
}

// sidebarLocationText returns the display text for location entry id:
// 0 is "All locations", others are "<dir> (<count>)", with the empty
// dir shown as the localized Unknown label.
func (c *controller) sidebarLocationText(id widget.ListItemID) string {
	if id == 0 {
		return i18n.T(i18n.KeyLabelAllLocations)
	}
	if id-1 >= widget.ListItemID(len(c.sidebarLocationCounts)) {
		return ""
	}
	lc := c.sidebarLocationCounts[id-1]
	if lc.Dir == "" {
		return fmt.Sprintf("%s (%d)", i18n.T(i18n.KeyLabelUnknownLocation), lc.Count)
	}
	return fmt.Sprintf("%s (%d)", lc.Dir, lc.Count)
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
// successful poll: status buttons and the location list, preserving
// the selected filter and location.
func (c *controller) refreshFilterSidebar() {
	if c.sidebarLocationList == nil {
		return
	}
	c.refreshSidebarStatusButtons()
	// Rebuild the location cache from the unfiltered set. Only
	// refresh the list when downloadDirs are known; before that the
	// list shows just "All locations".
	c.sidebarLocationCounts = c.store.LocationCounts()
	if c.store.DownloadDirsKnown() {
		current := c.store.Location()
		if current != "" {
			found := false
			for _, lc := range c.sidebarLocationCounts {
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
				// Select "All locations" (0); OnSelected sets ""
				// again (no-op) and refreshes the table.
				c.sidebarLocationList.Select(0)
				return
			}
		}
	}
	c.sidebarLocationList.Refresh()
}

// sidebarSearchEntry returns the sidebar search entry for tests /
// inspection; nil on mobile / before build.
func (c *controller) sidebarSearchEntry() *widget.Entry {
	return c.sidebarSearch
}
