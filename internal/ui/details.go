package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

// Header lists are functions so they resolve via i18n at build time.
func peerHeaders() []string {
	return []string{
		i18n.T(i18n.KeyPeerAddress), i18n.T(i18n.KeyPeerPort),
		i18n.T(i18n.KeyPeerClient), i18n.T(i18n.KeyPeerProgress),
		i18n.T(i18n.KeyPeerDown), i18n.T(i18n.KeyPeerUp),
		i18n.T(i18n.KeyPeerFlags), i18n.T(i18n.KeyPeerDU),
	}
}
func trackerHeaders() []string {
	return []string{
		i18n.T(i18n.KeyTrackerAnnounce), i18n.T(i18n.KeyTrackerTier),
		i18n.T(i18n.KeyTrackerStatus), i18n.T(i18n.KeyTrackerSeeders),
		i18n.T(i18n.KeyTrackerLeechers), i18n.T(i18n.KeyTrackerLastResult),
		i18n.T(i18n.KeyTrackerNextAnnounce),
	}
}

// fixedHeightLayout sizes its single child to the full width and a fixed
// height, so the details pane keeps ~340px regardless of window size.
type fixedHeightLayout struct{ height float32 }

func (l fixedHeightLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, l.height)
}

func (l fixedHeightLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 1 {
		objects[0].Resize(fyne.NewSize(size.Width, l.height))
	}
}

func (c *controller) buildDetailsPane() fyne.CanvasObject {
	c.detailsStatus = widget.NewLabel(i18n.T(i18n.KeyLabelNoTorrentSelected))
	c.generalLabel = widget.NewLabel(i18n.T(i18n.KeyLabelNoTorrentSelected))
	c.prioritySelect = widget.NewSelect(priorityOptions(), c.onPriorityChanged)
	c.prioritySelect.SetSelected(i18n.T(i18n.KeyPriorityNormal))

	// General tab: scrollable info + priority control.
	generalContent := container.NewBorder(
		nil,
		container.NewHBox(widget.NewLabel(i18n.T(i18n.KeyLabelPriority)+":"), c.prioritySelect,
			widget.NewButton(i18n.T(i18n.KeyLabelOpenFolder), c.openSelectedDownloadDir)),
		nil, nil,
		container.NewVScroll(c.generalLabel),
	)

	// Peers tab.
	c.peerTable = widget.NewTable(
		func() (int, int) { return len(c.detailPeers), len(peerHeaders()) },
		func() fyne.CanvasObject { return newTruncatedLabel() },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok && id.Row >= 0 && id.Row < len(c.detailPeers) {
				label.SetText(peerCellText(c.detailPeers[id.Row], id.Col))
			}
		},
	)
	c.peerTable.CreateHeader = func() fyne.CanvasObject { return newTruncatedLabel() }
	c.peerTable.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		if label, ok := template.(*widget.Label); ok && id.Col >= 0 && id.Col < len(peerHeaders()) {
			label.SetText(peerHeaders()[id.Col])
		}
	}
	c.peerTable.SetColumnWidth(0, 180)
	c.peerTable.SetColumnWidth(1, 70)
	c.peerTable.SetColumnWidth(2, 220)
	c.peerTable.SetColumnWidth(3, 80)
	c.peerTable.SetColumnWidth(4, 90)
	c.peerTable.SetColumnWidth(5, 90)
	c.peerTable.SetColumnWidth(6, 100)
	c.peerTable.SetColumnWidth(7, 60)
	c.peerTable.SetRowHeight(-1, 28)

	// Files tab: expandable file table (see filetree.go), with a
	// wanted toggle for the selected file.
	c.fileTable = buildFileTable(nil, true, func(path string) {
		c.selectedFilePath = path
	})
	c.fileTreeHolder = container.NewMax(c.fileTable)
	filesContent := container.NewBorder(
		container.NewHBox(
			widget.NewLabel(i18n.T(i18n.KeyLabelFilesToggleHint)),
			widget.NewButton(i18n.T(i18n.KeyLabelFilesToggleButton), c.toggleSelectedFileWanted),
			widget.NewButton(i18n.T(i18n.KeyLabelOpenFile), c.openSelectedFile),
		),
		nil, nil, nil, c.fileTreeHolder,
	)

	// Trackers tab.
	c.trackerTable = widget.NewTable(
		func() (int, int) { return len(c.detailTrackers), len(trackerHeaders()) },
		func() fyne.CanvasObject { return newTruncatedLabel() },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok && id.Row >= 0 && id.Row < len(c.detailTrackers) {
				label.SetText(trackerCellText(c.detailTrackers[id.Row], id.Col))
			}
		},
	)
	c.trackerTable.CreateHeader = func() fyne.CanvasObject { return newTruncatedLabel() }
	c.trackerTable.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		if label, ok := template.(*widget.Label); ok && id.Col >= 0 && id.Col < len(trackerHeaders()) {
			label.SetText(trackerHeaders()[id.Col])
		}
	}
	c.trackerTable.SetColumnWidth(0, 420)
	c.trackerTable.SetColumnWidth(1, 60)
	c.trackerTable.SetColumnWidth(2, 120)
	c.trackerTable.SetColumnWidth(3, 80)
	c.trackerTable.SetColumnWidth(4, 80)
	c.trackerTable.SetColumnWidth(5, 150)
	c.trackerTable.SetColumnWidth(6, 160)
	c.trackerTable.SetRowHeight(-1, 28)

	tabs := container.NewAppTabs(
		container.NewTabItem(i18n.T(i18n.KeyTabGeneral), generalContent),
		container.NewTabItem(i18n.T(i18n.KeyTabPeers), c.peerTable),
		container.NewTabItem(i18n.T(i18n.KeyTabFiles), filesContent),
		container.NewTabItem(i18n.T(i18n.KeyTabTrackers), c.trackerTable),
	)
	header := container.NewHBox(
		widget.NewLabel(i18n.T(i18n.KeyLabelTorrentDetails)),
		c.detailsStatus,
		widget.NewButtonWithIcon(i18n.T(i18n.KeyLabelRefreshDetails), theme.ViewRefreshIcon(), func() {
			if c.hasSelection {
				c.loadDetails(c.selectedID)
			}
		}),
	)
	// Border, not VBox: tabs are the centre and expand to fill the
	// remaining pane height (header on top), instead of getting only
	// their minimum height (which showed one table row).
	details := container.NewBorder(header, nil, nil, nil, tabs)
	return fyne.NewContainerWithLayout(fixedHeightLayout{height: 340}, details)
}

// loadDetails fetches General, Peers, Files and Trackers for id in a
// goroutine. Stale responses (selection changed meanwhile) are discarded.
func (c *controller) loadDetails(id int64) {
	c.detailGen.Add(1)
	gen := c.detailGen.Load()
	fyne.Do(func() {
		c.detailsStatus.SetText(fmt.Sprintf("Loading details for torrent %d…", id))
	})
	go func() {
		client := c.currentClient()
		general, errGeneral := client.GetGeneralInfo(id)
		peers, errPeers := client.GetPeers(id)
		files, errFiles := client.GetFiles(id)
		trackers, errTrackers := client.GetTrackers(id)
		fyne.Do(func() {
			if gen != c.detailGen.Load() || !c.hasSelection || c.selectedID != id {
				return
			}
			if errGeneral == nil {
				c.detailGeneral = general
				c.generalLabel.SetText(generalInfoText(general))
				c.suppressPriority = true
				c.prioritySelect.SetSelected(priorityName(general.BandwidthPriority))
				c.suppressPriority = false
			}
			if errPeers == nil {
				c.detailPeers = peers
			}
			if errFiles == nil {
				c.detailFiles = files
			}
			if errTrackers == nil {
				c.detailTrackers = trackers
			}
			c.peerTable.Refresh()
			if errFiles == nil {
				c.refreshFileTree()
			}
			c.trackerTable.Refresh()
			switch {
			case errGeneral != nil:
				c.detailsStatus.SetText(fmt.Sprintf("Details error: %v", errGeneral))
			case errPeers != nil:
				c.detailsStatus.SetText(fmt.Sprintf("Peers error: %v", errPeers))
			case errFiles != nil:
				c.detailsStatus.SetText(fmt.Sprintf("Files error: %v", errFiles))
			case errTrackers != nil:
				c.detailsStatus.SetText(fmt.Sprintf("Trackers error: %v", errTrackers))
			default:
				c.detailsStatus.SetText(fmt.Sprintf("Loaded: %d peers, %d files, %d trackers",
					len(c.detailPeers), len(c.detailFiles.Files), len(c.detailTrackers)))
			}
		})
	}()
}

// refreshPeersTrackers refreshes only Peers and Trackers (light poll
// refresh); files and general info are only fetched on selection change
// or manual Refresh.
func (c *controller) refreshPeersTrackers() {
	if !c.hasSelection {
		return
	}
	id := c.selectedID
	gen := c.detailGen.Load()
	go func() {
		client := c.currentClient()
		peers, errPeers := client.GetPeers(id)
		trackers, errTrackers := client.GetTrackers(id)
		fyne.Do(func() {
			if gen != c.detailGen.Load() || !c.hasSelection || c.selectedID != id {
				return
			}
			if errPeers == nil {
				c.detailPeers = peers
			}
			if errTrackers == nil {
				c.detailTrackers = trackers
			}
			c.peerTable.Refresh()
			c.trackerTable.Refresh()
			if errPeers != nil || errTrackers != nil {
				err := errPeers
				if err == nil {
					err = errTrackers
				}
				c.detailsStatus.SetText(fmt.Sprintf("Details refresh error: %v", err))
			}
		})
	}()
}

func (c *controller) onPriorityChanged(name string) {
	if c.suppressPriority || !c.hasSelection {
		return
	}
	priority, ok := map[string]int{
		i18n.T(i18n.KeyPriorityNormal): 0, "Normal": 0,
		i18n.T(i18n.KeyPriorityHigh): 1, "High": 1,
		i18n.T(i18n.KeyPriorityLow): -1, "Low": -1,
	}[name]
	if !ok {
		return
	}
	id := c.selectedID
	go func() {
		err := c.currentClient().TorrentSet([]int64{id}, priority)
		fyne.Do(func() {
			if err != nil {
				c.detailsStatus.SetText(fmt.Sprintf("Set priority failed: %v", err))
				dialog.ShowError(err, c.window)
				c.suppressPriority = true
				if c.detailGeneral != nil {
					c.prioritySelect.SetSelected(priorityName(c.detailGeneral.BandwidthPriority))
				}
				c.suppressPriority = false
			} else {
				c.detailsStatus.SetText(fmt.Sprintf("Priority set to %s", name))
				c.requestRefresh()
			}
		})
	}()
}

func (c *controller) toggleSelectedFileWanted() {
	// The tree selection is a full path; a directory has no entry in
	// detailFiles.Files, so a directory (or no selection) is an error.
	fileIndex := -1
	var file model.FileInfo
	if c.detailFiles != nil && c.selectedFilePath != "" {
		for i, f := range c.detailFiles.Files {
			if f.Name == c.selectedFilePath {
				fileIndex = i
				file = f
				break
			}
		}
	}
	if fileIndex < 0 {
		dialog.ShowError(fmt.Errorf("select a file first"), c.window)
		return
	}
	id := c.detailFiles.ID
	newWanted := !file.Wanted
	go func() {
		if err := c.currentClient().TorrentSetWanted(id, fileIndex, newWanted); err != nil {
			fyne.Do(func() {
				c.detailsStatus.SetText(fmt.Sprintf("Set wanted failed: %v", err))
				dialog.ShowError(err, c.window)
			})
			return
		}
		// Reload the file list so priority/wanted stay consistent.
		tf, err := c.currentClient().GetFiles(id)
		fyne.Do(func() {
			if err != nil {
				c.detailsStatus.SetText(fmt.Sprintf("Files reload failed: %v", err))
				return
			}
			c.detailFiles = tf
			c.refreshFileTree()
			c.detailsStatus.SetText(fmt.Sprintf("File %d wanted set to %v", fileIndex, newWanted))
		})
	}()
}

// openSelectedDownloadDir opens the selected torrent's downloadDir,
// mapped through pathMappings. Shows a dialog when no mapping matches.
func (c *controller) openSelectedDownloadDir() {
	remoteDir := ""
	if c.detailGeneral != nil && c.detailGeneral.DownloadDir != "" {
		remoteDir = c.detailGeneral.DownloadDir
	} else if t, ok := c.selectedTorrent(); ok && t.DownloadDir != "" {
		remoteDir = t.DownloadDir
	}
	if remoteDir == "" {
		dialog.ShowError(fmt.Errorf("%s", i18n.T(i18n.KeyLabelNoTorrentSelectedError)), c.window)
		return
	}
	local := MapRemoteToLocal(remoteDir, c.pathMappings)
	if local == "" {
		dialog.ShowInformation(i18n.T(i18n.KeyDialogPathMappings), fmt.Sprintf(i18n.T(i18n.KeyLabelNoPathMapping), remoteDir), c.window)
		return
	}
	if err := openLocalPath(local, false); err != nil {
		dialog.ShowError(err, c.window)
	}
}

// openSelectedFile opens the selected file in the file tree, mapped
// through pathMappings. A directory selection opens as a folder.
func (c *controller) openSelectedFile() {
	if c.selectedFilePath == "" {
		dialog.ShowError(fmt.Errorf("select a file first"), c.window)
		return
	}
	remoteDir := ""
	if c.detailFiles != nil && c.detailFiles.DownloadDir != "" {
		remoteDir = c.detailFiles.DownloadDir
	} else if c.detailGeneral != nil {
		remoteDir = c.detailGeneral.DownloadDir
	}
	if remoteDir == "" {
		if t, ok := c.selectedTorrent(); ok {
			remoteDir = t.DownloadDir
		}
	}
	if remoteDir == "" {
		dialog.ShowError(fmt.Errorf("%s", i18n.T(i18n.KeyLabelNoTorrentSelectedError)), c.window)
		return
	}
	remotePath := strings.TrimRight(remoteDir, "/") + "/" + c.selectedFilePath
	isFile := true
	if c.detailFiles != nil {
		// If the path is not a known file it is a directory.
		found := false
		for _, f := range c.detailFiles.Files {
			if f.Name == c.selectedFilePath {
				found = true
				break
			}
		}
		if !found {
			isFile = false
		}
	}
	local := MapRemoteToLocal(remotePath, c.pathMappings)
	if local == "" {
		dialog.ShowInformation(i18n.T(i18n.KeyDialogPathMappings), fmt.Sprintf(i18n.T(i18n.KeyLabelNoPathMapping), remotePath), c.window)
		return
	}
	if err := openLocalPath(local, isFile); err != nil {
		dialog.ShowError(err, c.window)
	}
}

func priorityOptions() []string {
	return []string{
		i18n.T(i18n.KeyPriorityNormal), i18n.T(i18n.KeyPriorityHigh), i18n.T(i18n.KeyPriorityLow),
	}
}

func priorityName(p int) string {
	switch p {
	case 1:
		return i18n.T(i18n.KeyPriorityHigh)
	case -1:
		return i18n.T(i18n.KeyPriorityLow)
	default:
		return i18n.T(i18n.KeyPriorityNormal)
	}
}

func generalInfoText(g *model.GeneralInfo) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Name: %s\n", truncate(g.Name, 200))
	fmt.Fprintf(&b, "ID: %d  Status: %s\n", g.ID, i18n.StatusName(int(g.Status)))
	fmt.Fprintf(&b, "Size: %s  Progress: %.1f%%\n", formatBytes(g.TotalSize), g.Progress()*100)
	fmt.Fprintf(&b, "Down: %s  Up: %s  ETA: %s  Ratio: %.2f\n",
		formatSpeed(g.RateDownload), formatSpeed(g.RateUpload), formatETA(g.ETA), g.UploadRatio)
	fmt.Fprintf(&b, "Downloaded ever: %s  Uploaded ever: %s  Corrupt: %s\n",
		formatBytes(g.DownloadedEver), formatBytes(g.UploadedEver), formatBytes(g.CorruptEver))
	fmt.Fprintf(&b, "Added: %s  Done: %s  Last activity: %s\n",
		formatTime(g.AddedDate), formatTime(g.DoneDate), formatTime(g.ActivityDate))
	fmt.Fprintf(&b, "Download dir: %s\n", g.DownloadDir)
	fmt.Fprintf(&b, "Pieces: %d x %s  Have valid: %s\n",
		g.PieceCount, formatBytes(g.PieceSize), formatBytes(g.HaveValid))
	fmt.Fprintf(&b, "Download limit: %s  Upload limit: %s  Max connected peers: %d\n",
		limitText(g.DownloadLimit), limitText(g.UploadLimit), g.MaxConnectedPeers)
	fmt.Fprintf(&b, "Seconds downloading: %d  Seconds seeding: %d\n", g.SecondsDownloading, g.SecondsSeeding)
	fmt.Fprintf(&b, "Peers sending to us: %d  Peers getting from us: %d  Seeders: %d  Leechers: %d\n",
		g.PeersSendingToUs, g.PeersGettingFromUs, g.Seeders, g.Leechers)
	fmt.Fprintf(&b, "Next announce: %s  Private: %v\n", formatTime(g.NextAnnounceTime), g.IsPrivate)
	if len(g.Labels) > 0 {
		fmt.Fprintf(&b, "Labels: %s\n", strings.Join(g.Labels, ", "))
	}
	if g.ErrorString != "" {
		fmt.Fprintf(&b, "Error: %s\n", g.ErrorString)
	}
	if g.AnnounceResponse != "" {
		fmt.Fprintf(&b, "Announce response: %s\n", truncate(g.AnnounceResponse, 200))
	}
	if g.Comment != "" {
		fmt.Fprintf(&b, "Comment: %s\n", truncate(g.Comment, 200))
	}
	return b.String()
}

func limitText(limit int64) string {
	if limit <= 0 {
		return "unlimited"
	}
	return formatSpeed(limit)
}

func peerCellText(p model.Peer, col int) string {
	switch col {
	case 0:
		return p.Address
	case 1:
		return fmt.Sprintf("%d", p.Port)
	case 2:
		return p.Client
	case 3:
		return fmt.Sprintf("%.1f%%", p.Progress*100)
	case 4:
		return formatSpeed(p.RateToClient)
	case 5:
		return formatSpeed(p.RateToPeer)
	case 6:
		return p.Flags
	case 7:
		d := ""
		if p.IsDownloading {
			d = "D"
		}
		if p.IsUploading {
			if d != "" {
				d += "/"
			}
			d += "U"
		}
		if d == "" {
			return "-"
		}
		return d
	default:
		return ""
	}
}

func trackerCellText(t model.Tracker, col int) string {
	switch col {
	case 0:
		return truncate(t.AnnounceURL, 120)
	case 1:
		return fmt.Sprintf("%d", t.Tier)
	case 2:
		switch t.AnnounceState {
		case 0:
			return "stopped"
		case 1:
			return "communicating"
		case 2:
			return "waiting"
		default:
			return fmt.Sprintf("%d", t.AnnounceState)
		}
	case 3:
		return fmt.Sprintf("%d", t.SeederCount)
	case 4:
		return fmt.Sprintf("%d", t.LeecherCount)
	case 5:
		if t.LastAnnounceResult != "" {
			return t.LastAnnounceResult
		}
		if t.LastAnnounceSucceeded {
			return "success"
		}
		return "failed"
	case 6:
		return formatTime(t.NextAnnounceTime)
	default:
		return ""
	}
}
