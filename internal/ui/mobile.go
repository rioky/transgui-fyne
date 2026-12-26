package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

// Mobile UI (SPEC section 6): a full-screen card list instead of the
// desktop widget.Table, with a pushed detail view. Polling, delta sync,
// actions and connection settings are shared with the desktop path via
// controller.pollLoop / runTorrentActionByID / showAddTorrent /
// showSettings. There is no tray on mobile.

// mobileCard is the reusable template for one card in the list. The
// List widget pools items, so UpdateItem looks the struct up by its
// root object via c.mobileCards.
type mobileCard struct {
	root   fyne.CanvasObject
	name   *widget.Label
	status *widget.Label
	bar    *widget.ProgressBar
	info   *widget.Label
}

// cardStatusText is the short status shown on a card.
func cardStatusText(t model.Torrent) string {
	if t.IsError() {
		return i18n.T(i18n.KeyStatusError)
	}
	return i18n.StatusName(int(t.Status))
}

// cardInfoText is the one-line speeds/ETA/size summary shown under a
// card's progress bar.
func cardInfoText(t model.Torrent) string {
	return fmt.Sprintf("↓ %s  ↑ %s  ETA %s  Size %s  %.1f%%",
		formatSpeed(t.SmoothedDownSpeed),
		formatSpeed(t.SmoothedUpSpeed),
		formatETA(t.ETA),
		formatBytes(t.TotalSize),
		t.Progress()*100)
}

// cardProgress returns the [0,1] progress for a card's progress bar.
func cardProgress(t model.Torrent) float64 {
	return t.Progress()
}

func (c *controller) buildMobile() fyne.CanvasObject {
	c.statusLabel = widget.NewLabel(i18n.T(i18n.KeyLabelStarting))

	toolbar := container.NewHBox(
		widget.NewButtonWithIcon(i18n.T(i18n.KeyAddTorrent), theme.ContentAddIcon(), c.showAddTorrent),
		widget.NewButtonWithIcon(i18n.T(i18n.KeyRefreshNow), theme.ViewRefreshIcon(), func() { c.requestRefresh() }),
		widget.NewButton(i18n.T(i18n.KeyAppearance), c.showAppearance),
		widget.NewButtonWithIcon(i18n.T(i18n.KeySettings), theme.SettingsIcon(), c.showSettings),
		widget.NewButtonWithIcon(i18n.T(i18n.KeyAbout), theme.InfoIcon(), c.showAbout),
	)

	c.mobileFilterSelect = widget.NewSelect(filterSelectOptions(), func(s string) {
		c.store.SetFilter(filterForOption(s))
		if c.mobileList != nil {
			c.mobileList.Refresh()
		}
	})
	c.mobileFilterSelect.SetSelected(i18n.T(i18n.KeyFilterAll))

	c.mobileLocationSelect = widget.NewSelect([]string{i18n.T(i18n.KeyLabelAllLocations)}, func(s string) {
		c.store.SetLocation(locationFromOption(s))
		if c.mobileList != nil {
			c.mobileList.Refresh()
		}
	})
	c.mobileLocationSelect.SetSelected(i18n.T(i18n.KeyLabelAllLocations))

	search := widget.NewEntry()
	search.SetPlaceHolder(i18n.T(i18n.KeyLabelSearchPlaceholder))
	search.OnChanged = func(s string) {
		c.store.SetQuery(s)
		if c.mobileList != nil {
			c.mobileList.Refresh()
		}
	}

	c.mobileList = widget.NewList(
		func() int { return c.store.ViewLen() },
		func() fyne.CanvasObject {
			card := &mobileCard{
				name:   widget.NewLabel(""),
				status: widget.NewLabel(""),
				bar:    widget.NewProgressBar(),
				info:   widget.NewLabel(""),
			}
			card.name.Truncation = fyne.TextTruncateEllipsis
			card.info.Truncation = fyne.TextTruncateEllipsis
			card.root = container.NewVBox(
				container.NewHBox(card.name, card.status),
				card.bar,
				card.info,
			)
			c.mobileCards[card.root] = card
			return card.root
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			card, ok := c.mobileCards[obj]
			if !ok {
				return
			}
			t, ok := c.store.TorrentAt(id)
			if !ok {
				card.name.SetText("")
				card.status.SetText("")
				card.bar.SetValue(0)
				card.info.SetText("")
				return
			}
			card.name.SetText(truncate(t.Name, 80))
			card.status.SetText(cardStatusText(t))
			card.bar.SetValue(cardProgress(t))
			card.info.SetText(cardInfoText(t))
		},
	)
	c.mobileList.OnSelected = func(id widget.ListItemID) {
		if t, ok := c.store.TorrentAt(id); ok {
			c.window.SetContent(c.buildMobileDetail(t))
		}
	}
	c.mobileList.HideSeparators = false

	// Search is a lone VBox child (its own row, no fixed Resize), so
	// it expands to full width and is not squeezed by the filter/
	// location HBoxes above it.
	controls := container.NewVBox(
		container.NewHBox(widget.NewLabel(i18n.T(i18n.KeyLabelFilter)+":"), c.mobileFilterSelect),
		container.NewHBox(widget.NewLabel(i18n.T(i18n.KeyLabelLocation)+":"), c.mobileLocationSelect),
		search,
	)
	// Border layout: toolbar + filter/search on top, status below,
	// card list as the expanding centre.
	content := container.NewBorder(
		container.NewVBox(toolbar, controls),
		c.statusLabel, nil, nil, c.mobileList)
	c.mobileRoot = content
	go c.pollLoop()
	return content
}

// buildMobileDetail builds the pushed detail view for one torrent:
// General/Peers/Files/Trackers tabs (read-only file list, unlike the
// desktop wanted-toggle) plus Start/Stop/Verify/Remove actions by id.
// Fetching reuses rpc.Client.GetGeneralInfo/GetPeers/GetFiles/
// GetTrackers and the shared peerCellText/fileCellText/
// trackerCellText/generalInfoText helpers from details.go.
func (c *controller) buildMobileDetail(t model.Torrent) fyne.CanvasObject {
	id := t.ID
	name := t.Name

	var (
		detailStatus *widget.Label
		generalLabel *widget.Label
		peerTable    *widget.Table
		fileTable    *widget.Table
		trackerTable *widget.Table
	)
	var detailPeers []model.Peer
	var detailFiles *model.TorrentFiles
	var detailTrackers []model.Tracker

	loadDetails := func() {
		c.mobileDetailGen.Add(1)
		gen := c.mobileDetailGen.Load()
		detailStatus.SetText(fmt.Sprintf("Loading details for torrent %d…", id))
		go func() {
			client := c.currentClient()
			general, errGeneral := client.GetGeneralInfo(id)
			peers, errPeers := client.GetPeers(id)
			files, errFiles := client.GetFiles(id)
			trackers, errTrackers := client.GetTrackers(id)
			fyne.Do(func() {
				if gen != c.mobileDetailGen.Load() {
					return
				}
				if errGeneral == nil {
					generalLabel.SetText(generalInfoText(general))
				}
				if errPeers == nil {
					detailPeers = peers
				}
				if errFiles == nil {
					detailFiles = files
				}
				if errTrackers == nil {
					detailTrackers = trackers
				}
				if peerTable != nil {
					peerTable.Refresh()
				}
				if fileTable != nil {
					fileTable.Refresh()
				}
				if trackerTable != nil {
					trackerTable.Refresh()
				}
				switch {
				case errGeneral != nil:
					detailStatus.SetText(fmt.Sprintf("Details error: %v", errGeneral))
				case errPeers != nil:
					detailStatus.SetText(fmt.Sprintf("Peers error: %v", errPeers))
				case errFiles != nil:
					detailStatus.SetText(fmt.Sprintf("Files error: %v", errFiles))
				case errTrackers != nil:
					detailStatus.SetText(fmt.Sprintf("Trackers error: %v", errTrackers))
				default:
					detailStatus.SetText(fmt.Sprintf("Loaded: %d peers, %d files, %d trackers",
						len(detailPeers), len(detailFiles.Files), len(detailTrackers)))
				}
			})
		}()
	}

	generalLabel = widget.NewLabel("Loading…")
	generalLabel.Wrapping = fyne.TextWrapWord

	peerTable = widget.NewTable(
		func() (int, int) { return len(detailPeers), len(peerHeaders()) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(cellID widget.TableCellID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok && cellID.Row >= 0 && cellID.Row < len(detailPeers) {
				label.SetText(peerCellText(detailPeers[cellID.Row], cellID.Col))
			}
		},
	)
	peerTable.CreateHeader = func() fyne.CanvasObject { return widget.NewLabel("") }
	peerTable.UpdateHeader = func(cellID widget.TableCellID, template fyne.CanvasObject) {
		if label, ok := template.(*widget.Label); ok && cellID.Col >= 0 && cellID.Col < len(peerHeaders()) {
			label.SetText(peerHeaders()[cellID.Col])
		}
	}
	peerTable.SetColumnWidth(0, 140)
	peerTable.SetColumnWidth(1, 60)
	peerTable.SetColumnWidth(2, 160)
	peerTable.SetRowHeight(-1, 36)

	fileTable = widget.NewTable(
		func() (int, int) {
			if detailFiles == nil {
				return 0, len(fileHeaders())
			}
			return len(detailFiles.Files), len(fileHeaders())
		},
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(cellID widget.TableCellID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok && detailFiles != nil && cellID.Row >= 0 && cellID.Row < len(detailFiles.Files) {
				label.SetText(fileCellText(detailFiles.Files[cellID.Row], cellID.Col))
			}
		},
	)
	fileTable.CreateHeader = func() fyne.CanvasObject { return widget.NewLabel("") }
	fileTable.UpdateHeader = func(cellID widget.TableCellID, template fyne.CanvasObject) {
		if label, ok := template.(*widget.Label); ok && cellID.Col >= 0 && cellID.Col < len(fileHeaders()) {
			label.SetText(fileHeaders()[cellID.Col])
		}
	}
	fileTable.SetColumnWidth(0, 400)
	fileTable.SetColumnWidth(1, 100)
	fileTable.SetColumnWidth(2, 100)
	fileTable.SetRowHeight(-1, 36)

	trackerTable = widget.NewTable(
		func() (int, int) { return len(detailTrackers), len(trackerHeaders()) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(cellID widget.TableCellID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok && cellID.Row >= 0 && cellID.Row < len(detailTrackers) {
				label.SetText(trackerCellText(detailTrackers[cellID.Row], cellID.Col))
			}
		},
	)
	trackerTable.CreateHeader = func() fyne.CanvasObject { return widget.NewLabel("") }
	trackerTable.UpdateHeader = func(cellID widget.TableCellID, template fyne.CanvasObject) {
		if label, ok := template.(*widget.Label); ok && cellID.Col >= 0 && cellID.Col < len(trackerHeaders()) {
			label.SetText(trackerHeaders()[cellID.Col])
		}
	}
	trackerTable.SetColumnWidth(0, 300)
	trackerTable.SetColumnWidth(1, 50)
	trackerTable.SetColumnWidth(2, 100)
	trackerTable.SetRowHeight(-1, 36)

	detailStatus = widget.NewLabel("")
	tabs := container.NewAppTabs(
		container.NewTabItem(i18n.T(i18n.KeyTabGeneral), container.NewVScroll(generalLabel)),
		container.NewTabItem(i18n.T(i18n.KeyTabPeers), peerTable),
		container.NewTabItem(i18n.T(i18n.KeyTabFiles), fileTable),
		container.NewTabItem(i18n.T(i18n.KeyTabTrackers), trackerTable),
	)
	tabs.SetTabLocation(container.TabLocationTop)

	header := container.NewHBox(
		widget.NewButtonWithIcon(i18n.T(i18n.KeyLabelBack), theme.NavigateBackIcon(), func() {
			c.mobileDetailGen.Add(1) // discard in-flight detail fetches
			if c.mobileRoot != nil {
				c.window.SetContent(c.mobileRoot)
			}
		}),
		widget.NewLabel(truncate(name, 60)),
	)
	actions := container.NewHBox(
		widget.NewButtonWithIcon(i18n.T(i18n.KeyStart), theme.MediaPlayIcon(), func() { c.startByID(id, name) }),
		widget.NewButtonWithIcon(i18n.T(i18n.KeyStop), theme.MediaStopIcon(), func() { c.stopByID(id, name) }),
		widget.NewButtonWithIcon(i18n.T(i18n.KeyVerify), theme.ViewRefreshIcon(), func() { c.verifyByID(id, name) }),
		widget.NewButtonWithIcon(i18n.T(i18n.KeyRemove), theme.DeleteIcon(), func() { c.removeByID(id, name) }),
		widget.NewButtonWithIcon(i18n.T(i18n.KeyLabelRefreshDetails), theme.ViewRefreshIcon(), loadDetails),
	)
	content := container.NewBorder(
		container.NewVBox(header, actions, detailStatus),
		nil, nil, nil, tabs)
	loadDetails()
	return content
}
