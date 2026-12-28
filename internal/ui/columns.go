package ui

import (
	"fmt"
	"slices"
	"strconv"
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
	colIDName         = "name"
	colIDStatus       = "status"
	colIDProgress     = "progress"
	colIDDown         = "down"
	colIDUp           = "up"
	colIDETA          = "eta"
	colIDSize         = "size"
	colIDSeedsPeers   = "seedsPeers"
	colIDAdded        = "added"
	colIDDone         = "done"
	colIDLastActivity = "lastActivity"
	colIDRatio        = "ratio"
	colIDDownloaded   = "downloaded"
	colIDUploaded     = "uploaded"
	colIDQueue        = "queue"
	colIDPriority     = "priority"
	colIDPrivate      = "private"
	colIDLabels       = "labels"
	colIDDownloadDir  = "downloadDir"
	colIDPeers        = "peers"
	colIDError        = "error"
)

// defaultVisibleColumns are the columns shown when no visibility
// preference has been saved (M7: the extra columns are hidden by
// default and only appear when enabled in the Columns dialog).
var defaultVisibleColumns = []string{
	colIDName, colIDStatus, colIDProgress, colIDDown, colIDUp,
	colIDETA, colIDSize, colIDSeedsPeers,
}

func isDefaultVisibleColumn(id string) bool {
	return slices.Contains(defaultVisibleColumns, id)
}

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
	// Speeds are the daemon's instant rates for the latest poll: the
	// daemon already averages them, and an extra client-side average
	// over past polls only lagged behind (a burst seen in the details
	// pane showed 0 here and in the status bar).
	{ID: colIDDown, TitleKey: i18n.KeyColDown, Width: 100, cellText: func(t model.Torrent) string {
		return formatSpeed(t.DownSpeed)
	}},
	{ID: colIDUp, TitleKey: i18n.KeyColUp, Width: 100, cellText: func(t model.Torrent) string {
		return formatSpeed(t.UpSpeed)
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
	// M7 extra columns: hidden by default (not in
	// defaultVisibleColumns); shown only when enabled in the
	// Columns dialog. Fields are already fetched by the poll
	// (baseTorrentFields); downloadDir only on full-info fetches.
	{ID: colIDAdded, TitleKey: i18n.KeyColAdded, Width: 130, cellText: func(t model.Torrent) string {
		return formatTime(t.AddedDate)
	}},
	{ID: colIDDone, TitleKey: i18n.KeyColDone, Width: 130, cellText: func(t model.Torrent) string {
		if t.DoneDate == 0 {
			return "-"
		}
		return formatTime(t.DoneDate)
	}},
	{ID: colIDLastActivity, TitleKey: i18n.KeyColLastActivity, Width: 130, cellText: func(t model.Torrent) string {
		return formatTime(t.ActivityDate)
	}},
	{ID: colIDRatio, TitleKey: i18n.KeyColRatio, Width: 70, cellText: func(t model.Torrent) string {
		return fmt.Sprintf("%.2f", t.UploadRatio)
	}},
	{ID: colIDDownloaded, TitleKey: i18n.KeyColDownloaded, Width: 110, cellText: func(t model.Torrent) string {
		return formatBytes(t.DownloadedEver)
	}},
	{ID: colIDUploaded, TitleKey: i18n.KeyColUploaded, Width: 110, cellText: func(t model.Torrent) string {
		return formatBytes(t.UploadedEver)
	}},
	{ID: colIDQueue, TitleKey: i18n.KeyColQueue, Width: 70, cellText: func(t model.Torrent) string {
		return fmt.Sprintf("%d", t.QueuePosition)
	}},
	{ID: colIDPriority, TitleKey: i18n.KeyColPriority, Width: 90, cellText: func(t model.Torrent) string {
		return priorityName(t.BandwidthPriority)
	}},
	{ID: colIDPrivate, TitleKey: i18n.KeyColPrivate, Width: 70, cellText: func(t model.Torrent) string {
		if t.IsPrivate {
			return "yes"
		}
		return "no"
	}},
	{ID: colIDLabels, TitleKey: i18n.KeyColLabels, Width: 160, cellText: func(t model.Torrent) string {
		if len(t.Labels) == 0 {
			return "-"
		}
		return strings.Join(t.Labels, ", ")
	}},
	{ID: colIDDownloadDir, TitleKey: i18n.KeyColDownloadDir, Width: 200, cellText: func(t model.Torrent) string {
		if t.DownloadDir == "" {
			return "-"
		}
		return t.DownloadDir
	}},
	{ID: colIDPeers, TitleKey: i18n.KeyColPeers, Width: 100, cellText: func(t model.Torrent) string {
		return fmt.Sprintf("%d/%d", t.PeersSendingToUs, t.PeersGettingFromUs)
	}},
	{ID: colIDError, TitleKey: i18n.KeyColError, Width: 200, cellText: func(t model.Torrent) string {
		if t.ErrorString == "" {
			return "-"
		}
		return truncate(t.ErrorString, 100)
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
// visible column IDs in canonical order. An empty value means only the
// default-visible columns (the original eight; M7 extra columns are
// hidden by default). Unknown IDs are dropped and Name is always included.
func parseVisibleColumns(s string) []string {
	if strings.TrimSpace(s) == "" {
		return slices.Clone(defaultVisibleColumns)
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

// statusIcon returns the status symbol drawn in the fixed-width
// icon slot in front of a torrent's name in the name column
// (see torrentCell.showIcon).
func statusIcon(t model.Torrent) string {
	if t.IsError() {
		return "✗"
	}
	switch t.Status {
	case model.StatusDownloading:
		if t.Progress() >= 1.0 {
			return "✓"
		}
		return "↓"
	case model.StatusSeeding:
		if t.Progress() >= 1.0 {
			return "✓"
		}
		return "↑"
	case model.StatusSeedingWait:
		if t.Progress() >= 1.0 {
			return "✓"
		}
		return "…"
	case model.StatusStopped:
		return "⏸"
	default:
		// CheckWait, Checking, DownloadWait, SeedingWait (non-100%)
		return "…"
	}
}

const (
	minColumnWidth = 60
	maxColumnWidth = 600
)

// clampColumnWidth clamps a column width to [minColumnWidth, maxColumnWidth].
func clampColumnWidth(w int) int {
	if w < minColumnWidth {
		return minColumnWidth
	}
	if w > maxColumnWidth {
		return maxColumnWidth
	}
	return w
}

// parseColumnWidths parses a "id:width,..." preference value into a
// map of column ID to width. Unknown IDs and malformed entries are
// dropped; widths are clamped. An empty value returns an empty map
// (callers fall back to columnDef.Width).
func parseColumnWidths(s string) map[string]int {
	out := make(map[string]int)
	if strings.TrimSpace(s) == "" {
		return out
	}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, widthStr, ok := strings.Cut(part, ":")
		if !ok {
			continue
		}
		id = strings.TrimSpace(id)
		if !isKnownColumn(id) {
			continue
		}
		w, err := strconv.Atoi(strings.TrimSpace(widthStr))
		if err != nil {
			continue
		}
		out[id] = clampColumnWidth(w)
	}
	return out
}

// encodeColumnWidths returns the canonical "id:width,..." preference
// value for the given widths, in canonical column order, with widths
// clamped. Unknown IDs are dropped.
func encodeColumnWidths(widths map[string]int) string {
	out := make([]string, 0, len(widths))
	for _, def := range allColumns {
		if w, ok := widths[def.ID]; ok {
			out = append(out, fmt.Sprintf("%s:%d", def.ID, clampColumnWidth(w)))
		}
	}
	return strings.Join(out, ",")
}

// columnWidthFor returns the effective width for def: the saved
// override if present, otherwise the default from columnDef.Width.
func (c *controller) columnWidthFor(def columnDef) float32 {
	if c != nil && c.columnWidths != nil {
		if w, ok := c.columnWidths[def.ID]; ok {
			return float32(clampColumnWidth(w))
		}
	}
	return def.Width
}

// showColumnsDialog lets the user toggle desktop table columns.
// Name is disabled (always visible). Widths are changed only by
// dragging the header grip (M8), so the dialog has no width entries.
// On OK visibility is persisted and the table and header are rebuilt.
func (c *controller) showColumnsDialog() {
	checks := make([]*widget.Check, len(allColumns))
	rows := make([]fyne.CanvasObject, 0, len(allColumns)+1)
	hint := widget.NewLabel(i18n.T(i18n.KeyLabelColumnVisibilityHint))
	hint.Wrapping = fyne.TextWrapWord
	rows = append(rows, hint)
	for i, def := range allColumns {
		checked := slices.Contains(c.visibleColumns, def.ID)
		ch := widget.NewCheck(def.Title(), nil)
		ch.SetChecked(checked)
		if def.ID == colIDName {
			ch.Disable()
		}
		checks[i] = ch
		rows = append(rows, ch)
	}
	d := dialog.NewCustomConfirm(i18n.T(i18n.KeyDialogColumns), i18n.T(i18n.KeyLabelOK), i18n.T(i18n.KeyLabelCancel),
		container.NewVScroll(container.NewVBox(rows...)), func(confirmed bool) {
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
		}, c.window)
	// The dialog lists all 21 columns, so it needs more room than the
	// generic form-dialog size, and is scrollable so it is not cut off.
	c.showDialog(d, fyne.NewSize(560, 640))
}

// rebuildTable recreates the desktop table with the current column
// visibility and swaps it into the holder, preserving sort/filter/search
// (held in the store) and, if possible, the selected torrent.
func (c *controller) rebuildTable() {
	if c.isMobile || c.tableHolder == nil {
		return
	}
	// Selection rows refer to the old table's view order; drop them
	// before building the replacement so stale rows never highlight
	// a different torrent.
	c.clearMultiSelection()
	newTable := c.buildTable()
	c.table = newTable
	c.tableHolder.RemoveAll()
	c.tableHolder.Add(makeTableWithOverlayForRowHeight(c, newTable))
	c.tableHolder.Refresh()
	c.refreshSortOptions()
	c.updateSelectionButtons()
}
