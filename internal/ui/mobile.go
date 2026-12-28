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

// cardStatusLine is the status label shown on a card: the status icon
// followed by the short status text, e.g. "↓ downloading".
func cardStatusLine(t model.Torrent) string {
	return statusIcon(t) + " " + cardStatusText(t)
}

// cardInfoText is the one-line speeds/ETA/size summary shown under a
// card's progress bar. The percent is omitted (the bar above shows
// it) and the size is bare, so the line fits a ~360px phone on its
// own row instead of being squeezed beside the status and truncated
// to an ellipsis.
func cardInfoText(t model.Torrent) string {
	return fmt.Sprintf("↓ %s ↑ %s · ETA %s · %s",
		formatSpeed(t.SmoothedDownSpeed),
		formatSpeed(t.SmoothedUpSpeed),
		formatETA(t.ETA),
		formatBytes(t.TotalSize))
}

// cardProgress returns the [0,1] progress for a card's progress bar.
func cardProgress(t model.Torrent) float64 {
	return t.Progress()
}

// mobileStatusLine formats the phone status bar in icons only: a
// connection dot (● connected / ○ disconnected), download/upload
// speeds by arrow and, when known, free space — no words, so it
// fits a ~360px screen. freeSpace is an already formatted value
// (e.g. "12.3 GB") or "" to omit the segment.
func mobileStatusLine(connected bool, down, up int64, freeSpace string) string {
	icon := "○"
	if connected {
		icon = "●"
	}
	line := fmt.Sprintf("%s ↓ %s ↑ %s", icon, formatSpeed(down), formatSpeed(up))
	if freeSpace != "" {
		line += " · " + freeSpace
	}
	return line
}

func (c *controller) buildMobile() fyne.CanvasObject {
	c.statusLabel = widget.NewLabel(i18n.T(i18n.KeyLabelStarting))
	c.statusLabel.Truncation = fyne.TextTruncateEllipsis

	// Icon-only: icon+text buttons overflow a ~360px phone toolbar.
	toolbar := container.NewHBox(
		widget.NewButtonWithIcon("", theme.MenuIcon(), c.toggleShowFilters),
		widget.NewButtonWithIcon("", theme.ContentAddIcon(), c.showAddTorrent),
		widget.NewButtonWithIcon("", theme.SettingsIcon(), c.showSettings),
	)

	c.mobileFilterSelect = widget.NewSelect(filterSelectOptions(), func(s string) {
		c.store.SetFilter(filterForOption(s))
		c.clearMultiSelection()
		c.refreshMobileListTop()
	})
	c.mobileFilterSelect.SetSelected(i18n.T(i18n.KeyFilterAll))

	c.mobileLocationSelect = widget.NewSelect([]string{i18n.T(i18n.KeyLabelAllLocations)}, func(s string) {
		c.store.SetLocation(locationFromOption(s))
		c.refreshMobileListTop()
	})
	c.mobileLocationSelect.SetSelected(i18n.T(i18n.KeyLabelAllLocations))

	// Android cards have no column headers, so sorting lives in the
	// filter block: a field select plus a Descending toggle. Handlers
	// are assigned after the initial values so SetSelected/SetChecked
	// do not fire a spurious re-sort.
	var applyMobileSort func()
	applyMobileSort = func() {
		if c.mobileSortSelect == nil || c.mobileSortSelect.Selected == "" || c.mobileSortDesc == nil {
			return
		}
		c.store.SetSort(sortFieldFor(c.mobileSortSelect.Selected), c.mobileSortDesc.Checked)
		c.refreshMobileListTop()
	}
	// Create the descending check first: SetSelected on the sort
	// select fires its handler, which reads the check's state.
	c.mobileSortDesc = widget.NewCheck(i18n.T(i18n.KeyLabelDescending), func(_ bool) { applyMobileSort() })
	c.mobileSortDesc.SetChecked(c.store.SortDesc())
	c.mobileSortSelect = widget.NewSelect(mobileSortOptions(), func(_ string) { applyMobileSort() })
	c.mobileSortSelect.SetSelected(sortFieldLabel(c.store.SortField()))

	search := widget.NewEntry()
	search.SetPlaceHolder(i18n.T(i18n.KeyLabelSearchPlaceholder))
	c.mobileSearch = search
	search.OnChanged = func(s string) {
		c.store.SetQuery(s)
		c.clearMultiSelection()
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
			card.status.Truncation = fyne.TextTruncateEllipsis
			card.info.Truncation = fyne.TextTruncateEllipsis
			// Name, status and info each get their own full-width row.
			// Sharing one row squeezed the info label beside the
			// status, so it always truncated to "…" on a phone even
			// though a tap anywhere on the card opens the details.
			// The ellipsis remains only as a fallback for extreme
			// values (e.g. two 12.3 MiB/s speeds plus a huge size).
			card.root = container.NewVBox(
				card.name,
				card.bar,
				card.status,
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
			card.name.SetText(t.Name)
			card.status.SetText(cardStatusLine(t))
			card.bar.SetValue(cardProgress(t))
			card.info.SetText(cardInfoText(t))
		},
	)
	c.mobileList.OnSelected = func(id widget.ListItemID) {
		if t, ok := c.store.TorrentAt(id); ok {
			c.window.SetContent(c.buildMobileDetail(t))
			// Clear the selection so tapping the same card again after
			// Back fires OnSelected again: List.Select early-returns
			// when the id is already selected.
			c.mobileList.UnselectAll()
		}
	}
	c.mobileList.HideSeparators = false

	// Label above select (VBox, not HBox): the selects get the full
	// width instead of being squeezed beside their labels. Search is
	// a lone VBox child (its own row, no fixed Resize), so it also
	// expands to full width.
	c.filtersPanel = container.NewVBox(
		container.NewVBox(widget.NewLabel(i18n.T(i18n.KeyLabelFilter)+":"), c.mobileFilterSelect),
		container.NewVBox(widget.NewLabel(i18n.T(i18n.KeyLabelLocation)+":"), c.mobileLocationSelect),
		container.NewVBox(widget.NewLabel(i18n.T(i18n.KeyLabelSort)+":"), c.mobileSortSelect),
		c.mobileSortDesc,
		search,
	)
	c.filtersHolder = container.NewMax()
	if c.showFilters {
		c.filtersHolder.Add(c.filtersPanel)
	}
	// Border layout: toolbar + collapsible filters on top, status
	// below, card list as the expanding centre. Mobile default is
	// hidden (ui.showFilters default false on mobile).
	content := container.NewBorder(
		container.NewVBox(toolbar, c.filtersHolder),
		c.statusLabel, nil, nil, c.mobileList)
	c.mobileRoot = content
	go c.pollLoop()
	return content
}

// refreshMobileListTop re-shows the card list from the first item:
// a filter/location/sort change reorders the view, so a stale scroll
// offset would otherwise hide the head of the list.
func (c *controller) refreshMobileListTop() {
	if c.mobileList == nil {
		return
	}
	// ScrollToTop touches the scroll renderer, which does not exist
	// until the list has been laid out (e.g. SetSelected during
	// buildMobile). The offset is still 0 then, so skipping is safe.
	if c.mobileList.Size().Width > 0 && c.mobileList.Size().Height > 0 {
		c.mobileList.ScrollToTop()
	}
	c.mobileList.Refresh()
}

// buildMobileDetail builds the pushed detail view for one torrent:
// General/Peers/Files/Trackers tabs (read-only collapsed file tree,
// unlike the desktop wanted-toggle) plus Start/Stop/Verify/Remove
// actions by id. Fetching reuses rpc.Client.GetGeneralInfo/GetPeers/
// GetFiles/GetTrackers and the shared peerCellText/
// trackerCellText/generalInfoText helpers from details.go.
func (c *controller) buildMobileDetail(t model.Torrent) fyne.CanvasObject {
	id := t.ID
	name := t.Name

	var (
		detailStatus   *widget.Label
		generalLabel   *widget.Label
		peerTable      *widget.Table
		fileTreeHolder *fyne.Container
		trackerTable   *widget.Table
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
				if fileTreeHolder != nil && errFiles == nil {
					var files []model.FileInfo
					if detailFiles != nil {
						files = detailFiles.Files
					}
					fileTreeHolder.RemoveAll()
					fileTreeHolder.Add(buildFileTable(files, nil, nil, nil, 0))
					fileTreeHolder.Refresh()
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
		func() fyne.CanvasObject { return newTruncatedLabel() },
		func(cellID widget.TableCellID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok && cellID.Row >= 0 && cellID.Row < len(detailPeers) {
				label.SetText(peerCellText(detailPeers[cellID.Row], cellID.Col))
			}
		},
	)
	peerTable.CreateHeader = func() fyne.CanvasObject { return newTruncatedLabel() }
	peerTable.UpdateHeader = func(cellID widget.TableCellID, template fyne.CanvasObject) {
		if label, ok := template.(*widget.Label); ok && cellID.Col >= 0 && cellID.Col < len(peerHeaders()) {
			label.SetText(peerHeaders()[cellID.Col])
		}
	}
	peerTable.SetColumnWidth(0, 140)
	peerTable.SetColumnWidth(1, 60)
	peerTable.SetColumnWidth(2, 160)
	peerTable.SetRowHeight(-1, 36)

	fileTreeHolder = container.NewMax(buildFileTable(nil, nil, nil, nil, 0))

	trackerTable = widget.NewTable(
		func() (int, int) { return len(detailTrackers), len(trackerHeaders()) },
		func() fyne.CanvasObject { return newTruncatedLabel() },
		func(cellID widget.TableCellID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok && cellID.Row >= 0 && cellID.Row < len(detailTrackers) {
				label.SetText(trackerCellText(detailTrackers[cellID.Row], cellID.Col))
			}
		},
	)
	trackerTable.CreateHeader = func() fyne.CanvasObject { return newTruncatedLabel() }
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
		container.NewTabItem(i18n.T(i18n.KeyTabFiles), fileTreeHolder),
		container.NewTabItem(i18n.T(i18n.KeyTabTrackers), trackerTable),
	)
	tabs.SetTabLocation(container.TabLocationTop)

	nameLabel := widget.NewLabel(truncate(name, 60))
	nameLabel.Truncation = fyne.TextTruncateEllipsis
	// Header: Back on the left, Refresh details (icon-only) on the
	// right, torrent name in the centre — one row, no wasted height.
	// Previously Refresh details was a fifth button in the actions
	// grid, and the name's truncation ellipsis looked like a dead
	// three-dot button.
	header := container.NewBorder(nil, nil,
		widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), loadDetails),
		widget.NewButtonWithIcon(i18n.T(i18n.KeyLabelBack), theme.NavigateBackIcon(), func() {
			c.mobileDetailGen.Add(1) // discard in-flight detail fetches
			if c.mobileRoot != nil {
				if c.mobileList != nil {
					c.mobileList.UnselectAll()
				}
				c.window.SetContent(c.mobileRoot)
			}
		}),
		nameLabel)
	// Two columns: Start/Stop, Verify/Remove — exactly two rows.
	actions := container.NewGridWithColumns(2,
		widget.NewButtonWithIcon(i18n.T(i18n.KeyStart), theme.MediaPlayIcon(), func() { c.startByID(id, name) }),
		widget.NewButtonWithIcon(i18n.T(i18n.KeyStop), theme.MediaStopIcon(), func() { c.stopByID(id, name) }),
		widget.NewButtonWithIcon(i18n.T(i18n.KeyVerify), theme.ViewRefreshIcon(), func() { c.verifyByID(id, name) }),
		widget.NewButtonWithIcon(i18n.T(i18n.KeyRemove), theme.DeleteIcon(), func() { c.removeByID(id, name) }),
	)
	content := container.NewBorder(
		container.NewVBox(header, actions, detailStatus),
		nil, nil, nil, tabs)
	loadDetails()
	return content
}
