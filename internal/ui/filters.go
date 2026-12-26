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
	// Both vertical and horizontal scrolling: the VBox of location
	// buttons expands to the widest button text, so a long path shows
	// a horizontal scrollbar when it is wider than the sidebar.
	locationScroll := container.NewVScroll(container.NewHScroll(c.sidebarLocationBox))
	locationSection := container.NewBorder(
		widget.NewLabel(i18n.T(i18n.KeyLabelLocation)+":"),
		nil, nil, nil, locationScroll,
	)
	c.rebuildSidebarLocations()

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
// buttons, in order ("All locations" first), for tests / inspection.
func (c *controller) sidebarLocationButtonTexts() []string {
	texts := make([]string, 0, len(c.sidebarLocationButtons))
	for _, btn := range c.sidebarLocationButtons {
		texts = append(texts, btn.Text)
	}
	return texts
}

// rebuildSidebarLocations clears the location button VBox and re-adds a
// button for "All locations" plus one per distinct downloadDir from
// store.LocationCounts(). Before downloadDirs are known only "All
// locations" is offered, matching the old locationSelect behaviour.
// The currently selected location is highlighted (HighImportance).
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
	addBtn := func(text, loc string) {
		btn := widget.NewButton(text, func() {
			c.store.SetLocation(loc)
			if c.table != nil {
				c.table.Refresh()
			}
			c.rebuildSidebarLocations()
		})
		btn.Importance = widget.LowImportance
		if loc == current {
			btn.Importance = widget.HighImportance
		}
		c.sidebarLocationButtons = append(c.sidebarLocationButtons, btn)
		c.sidebarLocationBox.Add(btn)
	}
	addBtn(i18n.T(i18n.KeyLabelAllLocations), "")
	if c.store != nil && c.store.DownloadDirsKnown() {
		for _, lc := range c.store.LocationCounts() {
			loc := lc.Dir
			if loc == "" {
				loc = model.LocationUnknown
			}
			addBtn(sidebarLocationButtonText(lc.Dir, lc.Count), loc)
		}
	}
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
