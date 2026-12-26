package ui

import (
	"fmt"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

// Column IDs for the desktop table. Name is always visible.
const (
	colIDName       = "name"
	colIDStatus     = "status"
	colIDProgress   = "progress"
	colIDDown       = "down"
	colIDUp         = "up"
	colIDETA        = "eta"
	colIDSize       = "size"
	colIDSeedsPeers = "seedsPeers"
)

// columnDef describes one desktop table column.
type columnDef struct {
	ID       string
	TitleKey string // i18n key; resolved via Title() at use time
	Width    float32
	cellText func(model.Torrent) string
}

// Title returns the localized column title for the current language.
func (d columnDef) Title() string { return i18n.T(d.TitleKey) }

var allColumns = []columnDef{
	{ID: colIDName, TitleKey: i18n.KeyColName, Width: 320, cellText: func(t model.Torrent) string {
		return truncate(t.Name, 80)
	}},
	{ID: colIDStatus, TitleKey: i18n.KeyColStatus, Width: 110, cellText: func(t model.Torrent) string {
		if t.IsError() {
			return i18n.T(i18n.KeyStatusError)
		}
		return i18n.StatusName(int(t.Status))
	}},
	{ID: colIDProgress, TitleKey: i18n.KeyColProgress, Width: 90, cellText: func(t model.Torrent) string {
		return fmt.Sprintf("%.1f%%", t.Progress()*100)
	}},
	{ID: colIDDown, TitleKey: i18n.KeyColDown, Width: 100, cellText: func(t model.Torrent) string {
		return formatSpeed(t.SmoothedDownSpeed)
	}},
	{ID: colIDUp, TitleKey: i18n.KeyColUp, Width: 100, cellText: func(t model.Torrent) string {
		return formatSpeed(t.SmoothedUpSpeed)
	}},
	{ID: colIDETA, TitleKey: i18n.KeyColETA, Width: 80, cellText: func(t model.Torrent) string {
		return formatETA(t.ETA)
	}},
	{ID: colIDSize, TitleKey: i18n.KeyColSize, Width: 110, cellText: func(t model.Torrent) string {
		return formatBytes(t.TotalSize)
	}},
	{ID: colIDSeedsPeers, TitleKey: i18n.KeyColSeedsPeers, Width: 110, cellText: func(t model.Torrent) string {
		return fmt.Sprintf("%d/%d", t.Seeders, t.Leechers)
	}},
}

func isKnownColumn(id string) bool {
	for _, def := range allColumns {
		if def.ID == id {
			return true
		}
	}
	return false
}

// parseVisibleColumns parses a comma-separated preference value into the
// visible column IDs in canonical order. An empty value means all columns.
// Unknown IDs are dropped and Name is always included.
func parseVisibleColumns(s string) []string {
	if strings.TrimSpace(s) == "" {
		ids := make([]string, 0, len(allColumns))
		for _, def := range allColumns {
			ids = append(ids, def.ID)
		}
		return ids
	}
	set := make(map[string]bool)
	for _, part := range strings.Split(s, ",") {
		id := strings.TrimSpace(part)
		if id != "" && isKnownColumn(id) {
			set[id] = true
		}
	}
	set[colIDName] = true
	ids := make([]string, 0, len(allColumns))
	for _, def := range allColumns {
		if set[def.ID] {
			ids = append(ids, def.ID)
		}
	}
	return ids
}

// encodeVisibleColumns canonicalises a set of column IDs (in canonical
// order, deduplicated, Name always included, unknown IDs dropped) and
// returns the comma-separated preference value.
func encodeVisibleColumns(ids []string) string {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		if isKnownColumn(id) {
			set[id] = true
		}
	}
	set[colIDName] = true
	out := make([]string, 0, len(allColumns))
	for _, def := range allColumns {
		if set[def.ID] {
			out = append(out, def.ID)
		}
	}
	return strings.Join(out, ",")
}

// columnDefsForVisible returns the column definitions for the given visible
// IDs, in canonical order. Name is always included.
func columnDefsForVisible(ids []string) []columnDef {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	set[colIDName] = true
	out := make([]columnDef, 0, len(allColumns))
	for _, def := range allColumns {
		if set[def.ID] {
			out = append(out, def)
		}
	}
	return out
}

// showColumnsDialog lets the user toggle desktop table columns. Name is
// disabled (always visible). On OK the visibility is persisted and the
// table is rebuilt.
func (c *controller) showColumnsDialog() {
	checks := make([]*widget.Check, len(allColumns))
	items := make([]fyne.CanvasObject, 0, len(allColumns))
	for i, def := range allColumns {
		checked := slices.Contains(c.visibleColumns, def.ID)
		ch := widget.NewCheck(def.Title(), nil)
		ch.SetChecked(checked)
		if def.ID == colIDName {
			ch.Disable()
		}
		checks[i] = ch
		items = append(items, ch)
	}
	dialog.NewCustomConfirm(i18n.T(i18n.KeyDialogColumns), i18n.T(i18n.KeyLabelOK), i18n.T(i18n.KeyLabelCancel), container.NewVBox(items...), func(confirmed bool) {
		if !confirmed {
			return
		}
		var ids []string
		for i, def := range allColumns {
			if checks[i].Checked {
				ids = append(ids, def.ID)
			}
		}
		encoded := encodeVisibleColumns(ids)
		c.visibleColumns = parseVisibleColumns(encoded)
		c.app.Preferences().SetString(prefVisibleColumns, encoded)
		c.rebuildTable()
		c.requestRefresh()
	}, c.window).Show()
}

// rebuildTable recreates the desktop table with the current column
// visibility and swaps it into the holder, preserving sort/filter/search
// (held in the store) and, if possible, the selected torrent.
func (c *controller) rebuildTable() {
	if c.isMobile || c.tableHolder == nil {
		return
	}
	newTable := c.buildTable()
	c.table = newTable
	c.tableHolder.RemoveAll()
	c.tableHolder.Add(newTable)
	c.tableHolder.Refresh()
	if c.hasSelection {
		for row, t := range c.store.View() {
			if t.ID == c.selectedID {
				newTable.Select(widget.TableCellID{Row: row, Col: 0})
				break
			}
		}
	}
}
