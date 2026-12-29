package ui

import (
	"fyne.io/fyne/v2"
)

// The selection is stored by torrent id, not by view row: a poll
// re-sorts the view (e.g. by progress), so a row number would drift
// onto a different torrent between polls. selectedRow is only a
// derived cache of the primary (most recently clicked) torrent's
// current row, refreshed by syncSelectedRow.

// viewIDs returns the ids of the current filtered view, in view order.
func (c *controller) viewIDs() []int64 {
	if c == nil || c.store == nil {
		return nil
	}
	view := c.store.View()
	ids := make([]int64, 0, len(view))
	for _, t := range view {
		ids = append(ids, t.ID)
	}
	return ids
}

// rowOfID returns the current view row for id, or -1 if the torrent
// is not in the view (filtered out, removed, or no store).
func (c *controller) rowOfID(id int64) int {
	if c == nil || c.store == nil {
		return -1
	}
	for i, t := range c.store.View() {
		if t.ID == id {
			return i
		}
	}
	return -1
}

// primaryRow returns the current view row of the primary selection
// (selectedID), or -1 with no selection.
func (c *controller) primaryRow() int {
	if c == nil || !c.hasSelection || c.selectedID == 0 {
		return -1
	}
	return c.rowOfID(c.selectedID)
}

// syncSelectedRow refreshes the selectedRow cache from selectedID
// after the view changed (poll, sort, filter).
func (c *controller) syncSelectedRow() {
	c.selectedRow = c.primaryRow()
}

// applyMultiSelect updates selectedIDs for a click on clickedID and
// returns the new anchor id. Plain click clears the set and selects
// only clickedID, making it the new anchor. Ctrl toggles clickedID
// and keeps the anchor unchanged. Shift selects the inclusive range
// from anchorID to clickedID in view order (clearing first) and
// keeps the anchor unchanged; with no valid anchor (anchorID == 0,
// or not in the view) it behaves like a plain click. selectedIDs
// must be non-nil; a nil map is left untouched and the anchor is
// returned unchanged.
func applyMultiSelect(selectedIDs map[int64]bool, anchorID int64, clickedID int64, viewIDs []int64, modifiers fyne.KeyModifier) int64 {
	if selectedIDs == nil {
		return anchorID
	}
	if modifiers&fyne.KeyModifierControl != 0 {
		if selectedIDs[clickedID] {
			delete(selectedIDs, clickedID)
		} else {
			selectedIDs[clickedID] = true
		}
		return anchorID
	}
	if modifiers&fyne.KeyModifierShift != 0 && anchorID != 0 {
		anchorRow, clickedRow := -1, -1
		for i, id := range viewIDs {
			if id == anchorID {
				anchorRow = i
			}
			if id == clickedID {
				clickedRow = i
			}
		}
		if anchorRow >= 0 && clickedRow >= 0 {
			for k := range selectedIDs {
				delete(selectedIDs, k)
			}
			lo, hi := anchorRow, clickedRow
			if lo > hi {
				lo, hi = hi, lo
			}
			for r := lo; r <= hi; r++ {
				selectedIDs[viewIDs[r]] = true
			}
			return anchorID
		}
	}
	for k := range selectedIDs {
		delete(selectedIDs, k)
	}
	selectedIDs[clickedID] = true
	return clickedID
}

// applyUnselected handles Table.OnUnselected for clickedID. With
// Ctrl or Shift held, the following OnSelected applies the
// toggle/range via applyMultiSelect, so the set is left untouched
// and false is returned. Only a plain click deletes clickedID and
// reports whether the set became empty, so the caller can clear the
// details pane. pendingModifiers is deliberately not cleared here:
// OnSelected reads (and clears) it after OnUnselected fires.
func applyUnselected(selectedIDs map[int64]bool, clickedID int64, modifiers fyne.KeyModifier) bool {
	if modifiers&(fyne.KeyModifierControl|fyne.KeyModifierShift) != 0 {
		return false
	}
	if selectedIDs != nil {
		delete(selectedIDs, clickedID)
	}
	return len(selectedIDs) == 0
}

// clearMultiSelection resets the multi-select state: no selected
// torrents, no anchor, no primary selection. It does not touch the
// details pane; callers that need the pane cleared use the
// OnUnselected path.
func (c *controller) clearMultiSelection() {
	c.selectedIDs = make(map[int64]bool)
	c.anchorID = 0
	c.hasSelection = false
	c.selectedID = 0
	c.selectedRow = -1
	c.pendingModifiers = 0
	// End any Select transient: a real deselect hides the details
	// pane here (the table takes the full height).
	c.deselectPending = false
	c.updateSelectionButtons()
}

// selectAllRows selects every torrent in the current view (Ctrl+A in
// the torrent grid). The current primary selection is kept when it
// is still in the view, so its details are not reloaded; otherwise
// the first view torrent becomes the primary selection and its
// details are loaded. The anchor is kept when it is still in the
// view; otherwise it falls back to the primary torrent.
func (c *controller) selectAllRows() {
	if c == nil || c.store == nil {
		return
	}
	view := c.store.View()
	if len(view) == 0 {
		return
	}
	selected := make(map[int64]bool, len(view))
	for _, t := range view {
		selected[t.ID] = true
	}
	c.selectedIDs = selected
	keepAnchor := c.anchorID != 0 && selected[c.anchorID]
	if c.hasSelection && c.selectedID != 0 && selected[c.selectedID] {
		if !keepAnchor {
			c.anchorID = c.selectedID
		}
		c.syncSelectedRow()
		c.updateSelectionButtons()
		if c.table != nil {
			c.table.Refresh()
		}
		return
	}
	c.selectedID = view[0].ID
	c.selectedRow = 0
	c.hasSelection = true
	if !keepAnchor {
		c.anchorID = view[0].ID
	}
	c.updateSelectionButtons()
	if c.table != nil {
		c.table.Refresh()
	}
	c.loadDetails(view[0].ID)
}

// selectedTorrentIDs returns the ids of the selected torrents, in
// current view order, skipping torrents no longer in the view.
func (c *controller) selectedTorrentIDs() []int64 {
	if c == nil || c.store == nil || len(c.selectedIDs) == 0 {
		return nil
	}
	var ids []int64
	for _, t := range c.store.View() {
		if c.selectedIDs[t.ID] {
			ids = append(ids, t.ID)
		}
	}
	return ids
}
