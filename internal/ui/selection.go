package ui

import (
	"sort"

	"fyne.io/fyne/v2"
)

// applyMultiSelect updates selectedRows for a click on clickedRow and
// returns the new anchor row. Plain click clears the set and selects
// only clickedRow, making it the new anchor. Ctrl toggles clickedRow
// and keeps the anchor unchanged. Shift selects the inclusive range
// from anchor to clickedRow (clearing first) and keeps the anchor
// unchanged; with no valid anchor (anchor < 0) it behaves like a
// plain click. selectedRows must be non-nil; a nil map is left
// untouched and the anchor is returned unchanged.
func applyMultiSelect(selectedRows map[int]bool, anchor, clickedRow int, modifiers fyne.KeyModifier) int {
	if selectedRows == nil {
		return anchor
	}
	if modifiers&fyne.KeyModifierControl != 0 {
		if selectedRows[clickedRow] {
			delete(selectedRows, clickedRow)
		} else {
			selectedRows[clickedRow] = true
		}
		return anchor
	}
	if modifiers&fyne.KeyModifierShift != 0 && anchor >= 0 {
		for k := range selectedRows {
			delete(selectedRows, k)
		}
		lo, hi := anchor, clickedRow
		if lo > hi {
			lo, hi = hi, lo
		}
		for r := lo; r <= hi; r++ {
			selectedRows[r] = true
		}
		return anchor
	}
	for k := range selectedRows {
		delete(selectedRows, k)
	}
	selectedRows[clickedRow] = true
	return clickedRow
}

// applyUnselected handles Table.OnUnselected for row. With Ctrl or
// Shift held, the following OnSelected applies the toggle/range via
// applyMultiSelect, so the set is left untouched and false is
// returned. Only a plain click deletes row and reports whether the
// set became empty, so the caller can clear the details pane.
// pendingModifiers is deliberately not cleared here: OnSelected
// reads (and clears) it after OnUnselected fires.
func applyUnselected(selectedRows map[int]bool, row int, modifiers fyne.KeyModifier) bool {
	if modifiers&(fyne.KeyModifierControl|fyne.KeyModifierShift) != 0 {
		return false
	}
	if selectedRows != nil {
		delete(selectedRows, row)
	}
	return len(selectedRows) == 0
}

// clearMultiSelection resets the multi-select state: no selected rows,
// no anchor, no primary selection. It does not touch the details pane;
// callers that need the pane cleared use the OnUnselected path.
func (c *controller) clearMultiSelection() {
	c.selectedRows = make(map[int]bool)
	c.anchorRow = -1
	c.hasSelection = false
	c.selectedID = 0
	c.selectedRow = -1
	c.pendingModifiers = 0
}

// selectAllRows selects every row in the current view (Ctrl+A in the
// torrent grid). The current primary selection is kept when it is
// still a valid view row, so its details are not reloaded; otherwise
// row 0 becomes the primary selection and its details are loaded.
// The anchor is kept when it is still a valid view row, so a
// following Shift+click ranges from it; with no valid anchor (none
// set, or a stale one past the end of the view) the anchor falls
// back to row 0.
func (c *controller) selectAllRows() {
	if c == nil || c.store == nil {
		return
	}
	n := c.store.ViewLen()
	if n == 0 {
		return
	}
	selected := make(map[int]bool, n)
	for r := 0; r < n; r++ {
		selected[r] = true
	}
	c.selectedRows = selected
	if c.anchorRow < 0 || c.anchorRow >= n {
		c.anchorRow = 0
	}
	if c.hasSelection && c.selectedRow >= 0 && c.selectedRow < n {
		c.hasSelection = true
		c.updateSelectionButtons()
		if c.table != nil {
			c.table.Refresh()
		}
		return
	}
	c.selectedRow = 0
	c.hasSelection = true
	t, ok := c.store.TorrentAt(0)
	if ok {
		c.selectedID = t.ID
	} else {
		c.selectedID = 0
	}
	c.updateSelectionButtons()
	if c.table != nil {
		c.table.Refresh()
	}
	if ok {
		c.loadDetails(t.ID)
	}
}

// sortedSelectedRows returns the selected view rows in ascending order.
func (c *controller) sortedSelectedRows() []int {
	rows := make([]int, 0, len(c.selectedRows))
	for r := range c.selectedRows {
		rows = append(rows, r)
	}
	sort.Ints(rows)
	return rows
}

// selectedTorrentIDs returns the ids of torrents at the selected view
// rows, in ascending row order, skipping out-of-range rows.
func (c *controller) selectedTorrentIDs() []int64 {
	var ids []int64
	for _, row := range c.sortedSelectedRows() {
		if t, ok := c.store.TorrentAt(row); ok {
			ids = append(ids, t.ID)
		}
	}
	return ids
}
