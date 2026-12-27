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
// matching the Add dialog's location entry). Confirming moves the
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
	content := container.NewVBox(hint, location)
	d := dialog.NewCustomConfirm(i18n.T(i18n.KeyDialogMoveTo), i18n.T(i18n.KeyLabelMove), i18n.T(i18n.KeyLabelCancel), content, func(confirmed bool) {
		if !confirmed {
			return
		}
		location := strings.TrimSpace(entry.Text)
		if location == "" {
			return
		}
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
	if !c.isMobile {
		d.Resize(fyne.NewSize(480, 220))
	} else {
		d.Resize(c.dialogSize())
	}
	d.Show()
}
