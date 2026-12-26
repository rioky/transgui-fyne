package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

var peerHeaders = []string{"Address", "Port", "Client", "Progress", "Down", "Up", "Flags", "D/U"}
var fileHeaders = []string{"Path", "Size", "Downloaded", "Priority", "Wanted"}
var trackerHeaders = []string{"Announce URL", "Tier", "Status", "Seeders", "Leechers", "Last result", "Next announce"}

// fixedHeightLayout sizes its single child to the full width and a fixed
// height, so the details pane keeps ~260px regardless of window size.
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
	c.detailsStatus = widget.NewLabel("No torrent selected.")
	c.generalLabel = widget.NewLabel("No torrent selected.")
	c.prioritySelect = widget.NewSelect([]string{"Normal", "High", "Low"}, c.onPriorityChanged)
	c.prioritySelect.SetSelected("Normal")

	// General tab: scrollable info + priority control.
	generalContent := container.NewBorder(
		nil,
		container.NewHBox(widget.NewLabel("Priority:"), c.prioritySelect),
		nil, nil,
		container.NewVScroll(c.generalLabel),
	)

	// Peers tab.
	c.peerTable = widget.NewTable(
		func() (int, int) { return len(c.detailPeers), len(peerHeaders) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok && id.Row >= 0 && id.Row < len(c.detailPeers) {
				label.SetText(peerCellText(c.detailPeers[id.Row], id.Col))
			}
		},
	)
	c.peerTable.CreateHeader = func() fyne.CanvasObject { return widget.NewLabel("") }
	c.peerTable.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		if label, ok := template.(*widget.Label); ok && id.Col >= 0 && id.Col < len(peerHeaders) {
			label.SetText(peerHeaders[id.Col])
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

	// Files tab: flat list, indented by path depth, with a wanted toggle.
	c.fileTable = widget.NewTable(
		func() (int, int) {
			if c.detailFiles == nil {
				return 0, len(fileHeaders)
			}
			return len(c.detailFiles.Files), len(fileHeaders)
		},
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok && c.detailFiles != nil && id.Row >= 0 && id.Row < len(c.detailFiles.Files) {
				label.SetText(fileCellText(c.detailFiles.Files[id.Row], id.Col))
			}
		},
	)
	c.fileTable.CreateHeader = func() fyne.CanvasObject { return widget.NewLabel("") }
	c.fileTable.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		if label, ok := template.(*widget.Label); ok && id.Col >= 0 && id.Col < len(fileHeaders) {
			label.SetText(fileHeaders[id.Col])
		}
	}
	c.fileTable.SetColumnWidth(0, 600)
	c.fileTable.SetColumnWidth(1, 110)
	c.fileTable.SetColumnWidth(2, 110)
	c.fileTable.SetColumnWidth(3, 90)
	c.fileTable.SetColumnWidth(4, 80)
	c.fileTable.SetRowHeight(-1, 28)
	c.fileTable.OnSelected = func(id widget.TableCellID) {
		c.selectedFileRow = id.Row
	}
	filesContent := container.NewBorder(
		container.NewHBox(
			widget.NewLabel("Select a file, then toggle its wanted flag:"),
			widget.NewButton("Toggle wanted (selected file)", c.toggleSelectedFileWanted),
		),
		nil, nil, nil, c.fileTable,
	)

	// Trackers tab.
	c.trackerTable = widget.NewTable(
		func() (int, int) { return len(c.detailTrackers), len(trackerHeaders) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok && id.Row >= 0 && id.Row < len(c.detailTrackers) {
				label.SetText(trackerCellText(c.detailTrackers[id.Row], id.Col))
			}
		},
	)
	c.trackerTable.CreateHeader = func() fyne.CanvasObject { return widget.NewLabel("") }
	c.trackerTable.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		if label, ok := template.(*widget.Label); ok && id.Col >= 0 && id.Col < len(trackerHeaders) {
			label.SetText(trackerHeaders[id.Col])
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
		container.NewTabItem("General", generalContent),
		container.NewTabItem("Peers", c.peerTable),
		container.NewTabItem("Files", filesContent),
		container.NewTabItem("Trackers", c.trackerTable),
	)
	header := container.NewHBox(
		widget.NewLabel("Torrent details"),
		c.detailsStatus,
		widget.NewButtonWithIcon("Refresh details", theme.ViewRefreshIcon(), func() {
			if c.hasSelection {
				c.loadDetails(c.selectedID)
			}
		}),
	)
	details := container.NewVBox(header, tabs)
	return fyne.NewContainerWithLayout(fixedHeightLayout{height: 260}, details)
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
			c.fileTable.Refresh()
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
	priority, ok := map[string]int{"Normal": 0, "High": 1, "Low": -1}[name]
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
	if c.detailFiles == nil || c.selectedFileRow < 0 || c.selectedFileRow >= len(c.detailFiles.Files) {
		dialog.ShowError(fmt.Errorf("select a file first"), c.window)
		return
	}
	file := c.detailFiles.Files[c.selectedFileRow]
	id := c.detailFiles.ID
	newWanted := !file.Wanted
	go func() {
		if err := c.currentClient().TorrentSetWanted(id, c.selectedFileRow, newWanted); err != nil {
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
			c.fileTable.Refresh()
			c.detailsStatus.SetText(fmt.Sprintf("File %d wanted set to %v", c.selectedFileRow, newWanted))
		})
	}()
}

func priorityName(p int) string {
	switch p {
	case 1:
		return "High"
	case -1:
		return "Low"
	default:
		return "Normal"
	}
}

func generalInfoText(g *model.GeneralInfo) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Name: %s\n", truncate(g.Name, 200))
	fmt.Fprintf(&b, "ID: %d  Status: %s\n", g.ID, g.Status)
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

func fileCellText(f model.FileInfo, col int) string {
	switch col {
	case 0:
		depth := strings.Count(f.Name, "/")
		return strings.Repeat("  ", depth) + truncate(f.Name, 200)
	case 1:
		return formatBytes(f.Length)
	case 2:
		return formatBytes(f.BytesCompleted)
	case 3:
		return priorityName(f.Priority)
	case 4:
		if f.Wanted {
			return "yes"
		}
		return "no"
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
