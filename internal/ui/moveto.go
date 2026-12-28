package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
)

// showMoveToDialog opens a Move-to dialog for the current selection:
// a free text entry prefilled with the torrent's current downloadDir
// (the daemon usually runs on another PC, so no local folder dialog,
// matching the Add dialog's location entry), backed by the same
// recent-locations list as the Add dialog. Confirming moves the
// torrent(s) with torrent-set-location and refreshes.
func (c *controller) showMoveToDialog() {
	ids := c.selectedTorrentIDs()
	if len(ids) == 0 {
		if t, ok := c.selectedTorrent(); ok {
			ids = []int64{t.ID}
		}
	}
	if len(ids) == 0 {
		dialog.ShowError(fmt.Errorf("%s", i18n.T(i18n.KeyLabelNoTorrentSelectedError)), c.window)
		return
	}
	current := ""
	if c.hasSelection && c.detailGeneral != nil && c.detailGeneral.ID == c.selectedID {
		current = c.detailGeneral.DownloadDir
	} else if t, ok := c.selectedTorrent(); ok {
		current = t.DownloadDir
	}
	entry := widget.NewEntry()
	entry.SetText(current)
	hint := widget.NewLabel(i18n.T(i18n.KeyLabelMoveToHint))
	hint.Wrapping = fyne.TextWrapWord
	// Label above the entry (the mobile form pattern).
	location := container.NewVBox(
		widget.NewLabel(i18n.T(i18n.KeyLabelMoveToLocation)+":"),
		entry,
	)
	// Recent locations, as in the Add dialog: saved history first,
	// then the download folders already in use by the current
	// torrent set. Choosing an option fills the entry; Delete drops
	// it from the history (falling back to the entry text) and
	// refreshes the options. The entry keeps the current downloadDir
	// as its text regardless.
	historySelect := widget.NewSelect(nil, func(selected string) {
		if selected != "" {
			entry.SetText(selected)
		}
	})
	historySelect.PlaceHolder = i18n.T(i18n.KeyLabelAddHistory)
	// Folders dropped via Delete while this dialog is open: saved
	// history entries stay dropped after closing, existing folders
	// just hide until the next open (they still exist on the server).
	hiddenExisting := make(map[string]bool)
	refreshHistory := func() {
		options := mergeDownloadDirOptions(c.loadDownloadDirHistory(), c.existingDownloadDirs())
		if len(hiddenExisting) > 0 {
			kept := options[:0]
			for _, dir := range options {
				if !hiddenExisting[dir] {
					kept = append(kept, dir)
				}
			}
			options = kept
		}
		if len(options) == 0 {
			historySelect.SetOptions(nil)
			return
		}
		historySelect.SetOptions(options)
	}
	refreshHistory()
	deleteHistoryBtn := widget.NewButton(i18n.T(i18n.KeyLabelDeleteHistory), func() {
		dir := strings.TrimSpace(historySelect.Selected)
		if dir == "" {
			dir = strings.TrimSpace(entry.Text)
		}
		if dir == "" {
			return
		}
		c.removeDownloadDirHistory(dir)
		hiddenExisting[dir] = true
		refreshHistory()
	})
	historyRow := container.NewBorder(nil, nil, nil, deleteHistoryBtn, historySelect)
	if c.isMobile {
		historyRow = container.NewVBox(historySelect, deleteHistoryBtn)
	}
	content := container.NewVBox(hint, location, historyRow)
	d := dialog.NewCustomConfirm(i18n.T(i18n.KeyDialogMoveTo), i18n.T(i18n.KeyLabelMove), i18n.T(i18n.KeyLabelCancel), content, func(confirmed bool) {
		if !confirmed {
			return
		}
		location := strings.TrimSpace(entry.Text)
		if location == "" {
			return
		}
		// History is just recents: record on every confirm, even if
		// the RPC later errors (as Add records on close too).
		c.recordDownloadDirHistory(location)
		go func() {
			err := c.currentClient().TorrentSetLocation(ids, location)
			fyne.Do(func() {
				if err != nil {
					if c.statusLabel != nil {
						c.statusLabel.SetText(fmt.Sprintf("%s failed: %v", i18n.T(i18n.KeyMoveTo), err))
					}
					dialog.ShowError(err, c.window)
				} else if c.statusLabel != nil {
					c.statusLabel.SetText(fmt.Sprintf("%s: %d torrents", i18n.T(i18n.KeyMoveTo), len(ids)))
				}
				c.requestRefresh()
				if len(ids) == 1 && c.hasSelection && c.selectedID == ids[0] {
					c.loadDetails(ids[0])
				}
			})
		}()
	}, c.window)
	c.showDialog(d, fyne.NewSize(480, 320))
}
