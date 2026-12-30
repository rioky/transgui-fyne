package ui

import (
	"fmt"
	"image/color"
	"net/url"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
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

// effectiveRowHeight returns c.rowHeight as a float32, defaulting
// to 32 when unset or non-positive (e.g. a zero-value controller).
func (c *controller) effectiveRowHeight() float32 {
	if c == nil || c.rowHeight <= 0 {
		return 32
	}
	return float32(c.rowHeight)
}

// applyRowHeight pushes the current rowHeight setting into the
// details-pane tables (Peers, Trackers and Files), which are built
// once and would otherwise keep the height from startup. The header
// heights follow automatically: installDetailHeaders reads the
// rowHeight live, and Refresh re-layouts the header row.
func (c *controller) applyRowHeight() {
	if c.peerTable != nil {
		c.peerTable.SetRowHeight(-1, c.effectiveRowHeight())
		c.peerTable.Refresh()
	}
	if c.trackerTable != nil {
		c.trackerTable.SetRowHeight(-1, c.effectiveRowHeight())
		c.trackerTable.Refresh()
	}
	if c.fileTable != nil {
		c.fileTable.SetRowHeight(-1, fileTableRowHeight(c.rowHeight, true))
		c.fileTable.Refresh()
	}
}

func (c *controller) buildDetailsPane() fyne.CanvasObject {
	c.detailsStatus = widget.NewLabel(i18n.T(i18n.KeyLabelNoTorrentSelected))
	c.generalLabel = widget.NewLabel(i18n.T(i18n.KeyLabelNoTorrentSelected))
	c.generalHolder = container.NewMax(c.generalLabel)
	c.prioritySelect = widget.NewSelect(priorityOptions(), c.onPriorityChanged)
	c.prioritySelect.SetSelected(i18n.T(i18n.KeyPriorityNormal))

	// General tab: read-only info only (the per-torrent editor lives
	// in its own Settings tab, see generaledit.go); the
	// priority/Open-folder HBox stays pinned at the bottom.
	generalContent := container.NewBorder(
		nil,
		container.NewHBox(widget.NewLabel(i18n.T(i18n.KeyLabelPriority)+":"), c.prioritySelect,
			widget.NewButton(i18n.T(i18n.KeyLabelOpenFolder), c.openSelectedDownloadDir)),
		nil, nil,
		c.scrollableVScroll(c.generalHolder),
	)
	// Settings tab: the editable per-torrent controls.
	settingsContent := c.scrollableVScroll(c.buildGeneralEditor())
	c.setGeneralEditorEnabled(false)

	// Peers tab.
	c.peerTable = widget.NewTable(
		func() (int, int) { return len(c.detailPeers), len(peerHeaders()) },
		func() fyne.CanvasObject {
			return newDetailCell(func() int { return int(c.effectiveRowHeight()) })
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			if cell, ok := obj.(*detailCell); ok && id.Row >= 0 && id.Row < len(c.detailPeers) {
				setPeerCell(cell, c.detailPeers[id.Row], id.Col)
			}
		},
	)
	installDetailHeaders(c.peerTable, peerHeaders, []float32{180, 70, 220, 100, 90, 90, 100, 60}, func() int {
		return int(c.effectiveRowHeight())
	})
	c.peerTable.SetRowHeight(-1, c.effectiveRowHeight())

	// Files tab: expandable file table (see filetree.go). Wanted and
	// priority are edited directly in the grid (Check / Select in
	// their columns); the only separate control is Open file.
	c.fileTable = buildFileTable(nil, func(path string) {
		c.selectedFilePath = path
	}, c.setFileWanted, c.setFilePriority, func() int { return c.rowHeight })
	c.fileTreeHolder = container.NewMax(c.fileTable)
	filesContent := container.NewBorder(
		container.NewHBox(
			widget.NewButton(i18n.T(i18n.KeyLabelOpenFile), c.openSelectedFile),
		),
		nil, nil, nil, c.fileTreeHolder,
	)

	// Trackers tab.
	c.trackerTable = widget.NewTable(
		func() (int, int) { return len(c.detailTrackers), len(trackerHeaders()) },
		func() fyne.CanvasObject {
			return newDetailCell(func() int { return int(c.effectiveRowHeight()) })
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			if cell, ok := obj.(*detailCell); ok && id.Row >= 0 && id.Row < len(c.detailTrackers) {
				cell.setText(trackerCellText(c.detailTrackers[id.Row], id.Col))
			}
		},
	)
	installDetailHeaders(c.trackerTable, trackerHeaders, []float32{300, 60, 120, 80, 80, 220, 160}, func() int {
		return int(c.effectiveRowHeight())
	})
	c.trackerTable.SetRowHeight(-1, c.effectiveRowHeight())

	tabs := container.NewAppTabs(
		container.NewTabItem(i18n.T(i18n.KeyTabGeneral), generalContent),
		container.NewTabItem(i18n.T(i18n.KeyTabSettings), settingsContent),
		container.NewTabItem(i18n.T(i18n.KeyTabPeers), c.peerTable),
		container.NewTabItem(i18n.T(i18n.KeyTabFiles), filesContent),
		container.NewTabItem(i18n.T(i18n.KeyTabTrackers), c.trackerTable),
	)
	c.detailsTabs = tabs
	// Track the visible tab so the poll refresh only re-lays out
	// the table the user is looking at (the other tab's data is
	// cached and re-laid out here on switch, not every poll).
	// Tab indices: 0 General, 1 Settings, 2 Peers, 3 Files, 4 Trackers.
	tabs.OnSelected = func(item *container.TabItem) {
		for i, it := range tabs.Items {
			if it == item {
				c.detailsTab = i
				switch i {
				case 1:
					// Groups may have changed on the daemon since
					// the pane was built; reload the list.
					c.refreshGroups()
				case 2:
					if c.peerTable != nil {
						c.peerTable.Refresh()
					}
				case 3:
					if c.detailFiles != nil {
						c.refreshFileTree()
					}
				case 4:
					if c.trackerTable != nil {
						c.trackerTable.Refresh()
					}
				}
				return
			}
		}
	}
	// No Refresh button: the poll loop refreshes peers/trackers
	// (and the status bar) on its interval; general/files load on
	// selection change.
	header := container.NewHBox(
		widget.NewLabel(i18n.T(i18n.KeyLabelTorrentDetails)),
		c.detailsStatus,
	)
	// Border, not VBox: tabs are the centre and expand to fill the
	// remaining pane height (header on top), instead of getting only
	// their minimum height (which showed one table row). The pane's
	// height is controlled by the VSplit in build() (draggable
	// divider, ui.detailsOffset), not a fixed layout here.
	details := container.NewBorder(header, nil, nil, nil, tabs)
	c.detailsPane = details
	return details
}

// loadDetails fetches General, Peers, Files and Trackers for id in a
// goroutine. Stale responses (selection changed meanwhile) are discarded.
func (c *controller) loadDetails(id int64) {
	c.detailGen.Add(1)
	gen := c.detailGen.Load()
	fyne.Do(func() {
		if gen == c.detailGen.Load() && c.detailsStatus != nil {
			c.detailsStatus.SetText(fmt.Sprintf("Loading details for torrent %d…", id))
		}
	})
	// Fetch all four in parallel and apply each result as soon as
	// it lands: waiting for all four before applying anything made
	// the visible tab wait for the slowest call (usually Files
	// for a torrent with many files), and a stale load for the
	// previous torrent still had to finish all four before it
	// could be discarded. Each fetch is guarded by gen, so a
	// click on the next torrent takes effect immediately and
	// the old answers drop one by one as they arrive.
	client := c.currentClient()
	var mu sync.Mutex
	var errGeneral, errPeers, errFiles, errTrackers error
	var wg sync.WaitGroup
	wg.Add(4)
	go func() {
		defer wg.Done()
		general, err := client.GetGeneralInfo(id)
		fyne.Do(func() {
			if gen != c.detailGen.Load() || !c.hasSelection || c.selectedID != id {
				return
			}
			mu.Lock()
			errGeneral = err
			mu.Unlock()
			if err != nil {
				return
			}
			c.detailGeneral = general
			if c.generalHolder != nil {
				c.generalHolder.RemoveAll()
				c.generalHolder.Add(buildGeneralView(c, general))
				c.generalHolder.Refresh()
			} else if c.generalLabel != nil {
				c.generalLabel.SetText(generalInfoText(general))
			}
			if c.prioritySelect != nil {
				c.suppressPriority = true
				c.prioritySelect.SetSelected(priorityName(general.BandwidthPriority))
				c.suppressPriority = false
			}
			c.populateGeneralEditor(general)
			c.setGeneralEditorEnabled(true)
		})
	}()
	go func() {
		defer wg.Done()
		peers, err := client.GetPeers(id)
		fyne.Do(func() {
			if gen != c.detailGen.Load() || !c.hasSelection || c.selectedID != id {
				return
			}
			mu.Lock()
			errPeers = err
			mu.Unlock()
			if err == nil {
				c.detailPeers = peers
				// Only the visible tab re-lays out; the other
				// tabs' data is cached and re-laid out on tab
				// switch (OnSelected).
				if c.detailsTab == 2 && c.peerTable != nil {
					c.peerTable.Refresh()
				}
			}
		})
	}()
	go func() {
		defer wg.Done()
		files, err := client.GetFiles(id)
		fyne.Do(func() {
			if gen != c.detailGen.Load() || !c.hasSelection || c.selectedID != id {
				return
			}
			mu.Lock()
			errFiles = err
			mu.Unlock()
			if err == nil {
				c.detailFiles = files
				if c.detailsTab == 3 {
					c.refreshFileTree()
				}
			}
		})
	}()
	go func() {
		defer wg.Done()
		trackers, err := client.GetTrackers(id)
		fyne.Do(func() {
			if gen != c.detailGen.Load() || !c.hasSelection || c.selectedID != id {
				return
			}
			mu.Lock()
			errTrackers = err
			mu.Unlock()
			if err == nil {
				c.detailTrackers = trackers
				if c.detailsTab == 4 && c.trackerTable != nil {
					c.trackerTable.Refresh()
				}
			}
		})
	}()
	// Final status only once all four have landed; the fyne.Do
	// queue is FIFO, so this runs after the fetch applies above.
	go func() {
		wg.Wait()
		fyne.Do(func() {
			if gen != c.detailGen.Load() || !c.hasSelection || c.selectedID != id {
				return
			}
			mu.Lock()
			defer mu.Unlock()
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
// refresh); files and general info are only fetched on selection change.
func (c *controller) refreshPeersTrackers() {
	if !c.hasSelection {
		return
	}
	id := c.selectedID
	gen := c.detailGen.Load()
	go func() {
		client := c.currentClient()
		// Fetch peers and trackers concurrently: a loaded torrent
		// has both lists long, and the visible tab's Refresh
		// waited for the slower of the two sequentially.
		type peerResult struct {
			peers []model.Peer
			err   error
		}
		type trackerResult struct {
			trackers []model.Tracker
			err      error
		}
		peerCh := make(chan peerResult, 1)
		trackerCh := make(chan trackerResult, 1)
		go func() {
			peers, err := client.GetPeers(id)
			peerCh <- peerResult{peers: peers, err: err}
		}()
		go func() {
			trackers, err := client.GetTrackers(id)
			trackerCh <- trackerResult{trackers: trackers, err: err}
		}()
		peerRes, trackerRes := <-peerCh, <-trackerCh
		peers, errPeers := peerRes.peers, peerRes.err
		trackers, errTrackers := trackerRes.trackers, trackerRes.err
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
			// Only the visible tab re-lays out each poll; the
			// other table refreshes on tab switch (OnSelected).
			switch c.detailsTab {
			case 2:
				if c.peerTable != nil {
					c.peerTable.Refresh()
				}
			case 4:
				if c.trackerTable != nil {
					c.trackerTable.Refresh()
				}
			}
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

// priorityForName maps a priority label (current language, with
// English fallbacks) to -1/0/1.
func priorityForName(name string) (int, bool) {
	p, ok := map[string]int{
		i18n.T(i18n.KeyPriorityNormal): 0, "Normal": 0,
		i18n.T(i18n.KeyPriorityHigh): 1, "High": 1,
		i18n.T(i18n.KeyPriorityLow): -1, "Low": -1,
	}[name]
	return p, ok
}

func (c *controller) onPriorityChanged(name string) {
	if c.suppressPriority || !c.hasSelection {
		return
	}
	priority, ok := priorityForName(name)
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

// setFileWanted toggles one file's wanted flag from the in-grid
// Check. The node (and the detailFiles copy) is updated optimistically
// and the table is refreshed in place, so expanded directories and
// the selection survive; on RPC error the flag is reverted.
func (c *controller) setFileWanted(n *fileNode, wanted bool) {
	if n == nil || n.File == nil || n.Index < 0 {
		return
	}
	id := c.selectedID
	if !c.hasSelection && c.detailFiles != nil {
		id = c.detailFiles.ID
	}
	if id <= 0 {
		return
	}
	old := n.File.Wanted
	n.File.Wanted = wanted
	if c.detailFiles != nil && n.Index < len(c.detailFiles.Files) {
		c.detailFiles.Files[n.Index].Wanted = wanted
	}
	if c.fileTable != nil {
		c.fileTable.Refresh()
	}
	go func() {
		if err := c.currentClient().TorrentSetWanted(id, n.Index, wanted); err != nil {
			fyne.Do(func() {
				n.File.Wanted = old
				if c.detailFiles != nil && n.Index < len(c.detailFiles.Files) {
					c.detailFiles.Files[n.Index].Wanted = old
				}
				if c.fileTable != nil {
					c.fileTable.Refresh()
				}
				c.detailsStatus.SetText(fmt.Sprintf("Set wanted failed: %v", err))
				dialog.ShowError(err, c.window)
			})
			return
		}
		fyne.Do(func() {
			c.detailsStatus.SetText(fmt.Sprintf("File %d wanted set to %v", n.Index, wanted))
		})
	}()
}

// setFilePriority changes one file's priority from the in-grid
// Select, with the same optimistic update / in-place refresh as
// setFileWanted.
func (c *controller) setFilePriority(n *fileNode, priority int) {
	if n == nil || n.File == nil || n.Index < 0 {
		return
	}
	id := c.selectedID
	if !c.hasSelection && c.detailFiles != nil {
		id = c.detailFiles.ID
	}
	if id <= 0 {
		return
	}
	old := n.File.Priority
	n.File.Priority = priority
	if c.detailFiles != nil && n.Index < len(c.detailFiles.Files) {
		c.detailFiles.Files[n.Index].Priority = priority
	}
	if c.fileTable != nil {
		c.fileTable.Refresh()
	}
	go func() {
		if err := c.currentClient().TorrentSetPriority(id, n.Index, priority); err != nil {
			fyne.Do(func() {
				n.File.Priority = old
				if c.detailFiles != nil && n.Index < len(c.detailFiles.Files) {
					c.detailFiles.Files[n.Index].Priority = old
				}
				if c.fileTable != nil {
					c.fileTable.Refresh()
				}
				c.detailsStatus.SetText(fmt.Sprintf("Set file priority failed: %v", err))
				dialog.ShowError(err, c.window)
			})
			return
		}
		fyne.Do(func() {
			c.detailsStatus.SetText(fmt.Sprintf("File %d priority set to %s", n.Index, priorityName(priority)))
		})
	}()
}

// openSelectedDownloadDir opens the selected torrent's downloadDir,
// mapped through pathMappings (or used as-is for a local server).
// Shows a dialog when no mapping matches a remote server.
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
	local, ok := c.resolveLocalPath(remoteDir)
	if !ok {
		dialog.ShowInformation(i18n.T(i18n.KeyDialogPathMappings), fmt.Sprintf(i18n.T(i18n.KeyLabelNoPathMapping), remoteDir), c.window)
		return
	}
	c.openLocalChecked(local, false)
}

// openSelectedFile opens the selected file in the file tree, mapped
// through pathMappings (or used as-is for a local server). A
// directory selection opens as a folder.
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
	local, ok := c.resolveLocalPath(remotePath)
	if !ok {
		dialog.ShowInformation(i18n.T(i18n.KeyDialogPathMappings), fmt.Sprintf(i18n.T(i18n.KeyLabelNoPathMapping), remotePath), c.window)
		return
	}
	c.openLocalChecked(local, isFile)
}

// openCurrentTorrent opens the selected torrent's main file or folder
// (double-click), fetched fresh via GetFiles. A single file opens
// itself; a video+subtitle pair opens the video; otherwise the
// common directory of all files (or the download dir) opens.
func (c *controller) openCurrentTorrent() {
	if !c.hasSelection {
		return
	}
	id := c.selectedID
	go func() {
		client := c.currentClient()
		var tf *model.TorrentFiles
		if client != nil {
			if fetched, err := client.GetFiles(id); err == nil {
				tf = fetched
			} else if c.detailFiles != nil && c.detailFiles.ID == id {
				tf = c.detailFiles
			}
		} else if c.detailFiles != nil && c.detailFiles.ID == id {
			tf = c.detailFiles
		}
		if tf == nil {
			return
		}
		fetchedDir := tf.DownloadDir
		files := tf.Files
		fyne.Do(func() {
			if !c.hasSelection || c.selectedID != id {
				return
			}
			relPath, isFile, ok := pickOpenTarget(files)
			if !ok {
				return
			}
			downloadDir := fetchedDir
			if downloadDir == "" && c.detailGeneral != nil {
				downloadDir = c.detailGeneral.DownloadDir
			}
			if downloadDir == "" {
				if t, ok := c.selectedTorrent(); ok {
					downloadDir = t.DownloadDir
				}
			}
			var remote string
			if relPath == "" {
				remote = downloadDir
			} else if downloadDir == "" {
				remote = relPath
			} else {
				remote = strings.TrimRight(downloadDir, "/") + "/" + relPath
			}
			if remote == "" {
				return
			}
			local, ok := c.resolveLocalPath(remote)
			if !ok {
				if c.window != nil {
					dialog.ShowInformation(i18n.T(i18n.KeyDialogPathMappings), fmt.Sprintf(i18n.T(i18n.KeyLabelNoPathMapping), remote), c.window)
				}
				return
			}
			if c.window != nil {
				c.openLocalChecked(local, isFile)
			}
		})
	}()
}

// fileExtension returns the lower-cased extension (including dot) of
// the final path segment of name, or "" when there is none.
func fileExtension(name string) string {
	base := name
	if idx := strings.LastIndex(base, "/"); idx >= 0 {
		base = base[idx+1:]
	}
	if idx := strings.LastIndex(base, "."); idx >= 0 {
		return strings.ToLower(base[idx:])
	}
	return ""
}

func isVideoFile(name string) bool {
	switch fileExtension(name) {
	case ".mp4", ".mkv", ".avi", ".mov", ".wmv", ".m4v", ".webm", ".ts",
		".mpg", ".mpeg", ".flv", ".rm", ".rmvb", ".3gp", ".ogv", ".divx",
		".vob", ".m2ts", ".mts":
		return true
	default:
		return false
	}
}

func isSubtitleFile(name string) bool {
	switch fileExtension(name) {
	case ".srt", ".sub", ".ass", ".ssa", ".vtt", ".idx", ".sup", ".ttml", ".smi":
		return true
	default:
		return false
	}
}

// parentDir returns the directory portion of a daemon-relative path
// (segments before the last "/"), or "" for root-level files.
func parentDir(name string) string {
	idx := strings.LastIndex(name, "/")
	if idx < 0 {
		return ""
	}
	return name[:idx]
}

// commonPathPrefix returns the longest common directory prefix of all
// file names (directory segments only), or "" when files share no
// directory segment (e.g. all at the root).
func commonPathPrefix(files []model.FileInfo) string {
	if len(files) == 0 {
		return ""
	}
	common := strings.Split(parentDir(files[0].Name), "/")
	if len(common) == 1 && common[0] == "" {
		return ""
	}
	for _, f := range files[1:] {
		parent := parentDir(f.Name)
		if parent == "" {
			return ""
		}
		segs := strings.Split(parent, "/")
		n := len(common)
		if len(segs) < n {
			n = len(segs)
		}
		i := 0
		for i < n && common[i] == segs[i] {
			i++
		}
		common = common[:i]
		if len(common) == 0 {
			return ""
		}
	}
	return strings.Join(common, "/")
}

// pickOpenTarget chooses what a double-click opens: a single file
// opens itself; exactly one video plus one subtitle opens the video;
// otherwise the common directory of all files opens ("" for the
// download-dir root). ok is false only when there are no files.
func pickOpenTarget(files []model.FileInfo) (relPath string, isFile bool, ok bool) {
	if len(files) == 0 {
		return "", false, false
	}
	if len(files) == 1 {
		return files[0].Name, true, true
	}
	if len(files) == 2 {
		if isVideoFile(files[0].Name) && isSubtitleFile(files[1].Name) {
			return files[0].Name, true, true
		}
		if isVideoFile(files[1].Name) && isSubtitleFile(files[0].Name) {
			return files[1].Name, true, true
		}
	}
	return commonPathPrefix(files), false, true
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
	if g == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s\n", i18n.T(i18n.KeyGenName), truncate(g.Name, 200))
	fmt.Fprintf(&b, "%s: %d  %s: %s\n", i18n.T(i18n.KeyGenID), g.ID, i18n.T(i18n.KeyGenStatus), i18n.StatusName(int(g.Status)))
	fmt.Fprintf(&b, "%s: %s  %s: %.1f%%\n", i18n.T(i18n.KeyGenSize), formatBytes(g.TotalSize), i18n.T(i18n.KeyGenProgress), g.Progress()*100)
	fmt.Fprintf(&b, "%s: %s  %s: %s  %s: %s  %s: %.2f\n",
		i18n.T(i18n.KeyGenDownSpeed), formatSpeed(g.RateDownload), i18n.T(i18n.KeyGenUpSpeed), formatSpeed(g.RateUpload), i18n.T(i18n.KeyGenETA), formatETA(g.ETA), i18n.T(i18n.KeyGenRatio), g.UploadRatio)
	fmt.Fprintf(&b, "%s: %s  %s: %s  %s: %s\n",
		i18n.T(i18n.KeyGenDownloadedEver), formatBytes(g.DownloadedEver), i18n.T(i18n.KeyGenUploadedEver), formatBytes(g.UploadedEver), i18n.T(i18n.KeyGenCorruptEver), formatBytes(g.CorruptEver))
	fmt.Fprintf(&b, "%s: %s  %s: %s  %s: %s\n",
		i18n.T(i18n.KeyGenAdded), formatTime(g.AddedDate), i18n.T(i18n.KeyGenDone), formatTime(g.DoneDate), i18n.T(i18n.KeyGenLastActivity), formatTime(g.ActivityDate))
	fmt.Fprintf(&b, "%s: %s\n", i18n.T(i18n.KeyGenDownloadDir), g.DownloadDir)
	fmt.Fprintf(&b, "%s: %d x %s  %s: %s\n",
		i18n.T(i18n.KeyGenPieces), g.PieceCount, formatBytes(g.PieceSize), i18n.T(i18n.KeyGenHaveValid), formatBytes(g.HaveValid))
	fmt.Fprintf(&b, "%s: %s  %s: %s  %s: %d\n",
		i18n.T(i18n.KeyGenDownloadLimit), limitText(g.DownloadLimit), i18n.T(i18n.KeyGenUploadLimit), limitText(g.UploadLimit), i18n.T(i18n.KeyGenMaxConnectedPeers), g.MaxConnectedPeers)
	fmt.Fprintf(&b, "%s: %d  %s: %d\n", i18n.T(i18n.KeyGenSecondsDownloading), g.SecondsDownloading, i18n.T(i18n.KeyGenSecondsSeeding), g.SecondsSeeding)
	fmt.Fprintf(&b, "%s: %d  %s: %d  %s: %d  %s: %d\n",
		i18n.T(i18n.KeyGenPeersSending), g.PeersSendingToUs, i18n.T(i18n.KeyGenPeersGetting), g.PeersGettingFromUs, i18n.T(i18n.KeyGenSeeders), g.Seeders, i18n.T(i18n.KeyGenLeechers), g.Leechers)
	private := i18n.T(i18n.KeyNo)
	if g.IsPrivate {
		private = i18n.T(i18n.KeyYes)
	}
	fmt.Fprintf(&b, "%s: %s  %s: %s\n", i18n.T(i18n.KeyGenNextAnnounce), formatTime(g.NextAnnounceTime), i18n.T(i18n.KeyGenPrivate), private)
	if len(g.Labels) > 0 {
		fmt.Fprintf(&b, "%s: %s\n", i18n.T(i18n.KeyGenLabels), strings.Join(g.Labels, ", "))
	}
	if g.ErrorString != "" {
		fmt.Fprintf(&b, "%s: %s\n", i18n.T(i18n.KeyGenError), g.ErrorString)
	}
	if g.AnnounceResponse != "" {
		fmt.Fprintf(&b, "%s: %s\n", i18n.T(i18n.KeyGenAnnounceResponse), truncate(g.AnnounceResponse, 200))
	}
	if comment := singleLineComment(g.Comment); comment != "" {
		fmt.Fprintf(&b, "%s: %s\n", i18n.T(i18n.KeyGenComment), truncate(comment, 200))
	}
	if g.PrimaryMimeType != "" {
		fmt.Fprintf(&b, "%s: %s\n", i18n.T(i18n.KeyGenPrimaryMimeType), g.PrimaryMimeType)
	}
	if g.ETAIdle != nil && *g.ETAIdle >= 0 {
		fmt.Fprintf(&b, "%s: %s\n", i18n.T(i18n.KeyGenETAIdle), formatETA(*g.ETAIdle))
	}
	return b.String()
}

func limitText(limit int64) string {
	if limit <= 0 {
		return i18n.T(i18n.KeyGenUnlimited)
	}
	return formatSpeed(limit)
}

// generalPair is one label/value entry in the General tab grids.
type generalPair struct {
	label string
	value string
}

// orDash returns s, or "-" when s is empty or only whitespace.
func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

// transferPairs returns the 15 base Transfer-section pairs (multiple
// of 3, for a GridWithColumns(6) = 3 pairs per row), plus an Idle ETA
// pair when ETAIdle is present and >= 0 (transmission-lt eta_idle;
// -1 = not applicable).
func transferPairs(g *model.GeneralInfo) []generalPair {
	if g == nil {
		return nil
	}
	pairs := []generalPair{
		{i18n.T(i18n.KeyGenStatus), i18n.StatusName(int(g.Status))},
		{i18n.T(i18n.KeyGenProgress), fmt.Sprintf("%.1f%%", g.Progress()*100)},
		{i18n.T(i18n.KeyGenDownSpeed), formatSpeed(g.RateDownload)},
		{i18n.T(i18n.KeyGenUpSpeed), formatSpeed(g.RateUpload)},
		{i18n.T(i18n.KeyGenETA), formatETA(g.ETA)},
		{i18n.T(i18n.KeyGenRatio), fmt.Sprintf("%.2f", g.UploadRatio)},
		{i18n.T(i18n.KeyGenDownloadLimit), limitText(g.DownloadLimit)},
		{i18n.T(i18n.KeyGenUploadLimit), limitText(g.UploadLimit)},
		{i18n.T(i18n.KeyGenPeersSending), fmt.Sprintf("%d", g.PeersSendingToUs)},
		{i18n.T(i18n.KeyGenPeersGetting), fmt.Sprintf("%d", g.PeersGettingFromUs)},
		{i18n.T(i18n.KeyGenSeeders), fmt.Sprintf("%d", g.Seeders)},
		{i18n.T(i18n.KeyGenLeechers), fmt.Sprintf("%d", g.Leechers)},
		{i18n.T(i18n.KeyGenNextAnnounce), formatTime(g.NextAnnounceTime)},
		{i18n.T(i18n.KeyGenSecondsDownloading), fmt.Sprintf("%d", g.SecondsDownloading)},
		{i18n.T(i18n.KeyGenSecondsSeeding), fmt.Sprintf("%d", g.SecondsSeeding)},
	}
	if g.ETAIdle != nil && *g.ETAIdle >= 0 {
		pairs = append(pairs, generalPair{i18n.T(i18n.KeyGenETAIdle), formatETA(*g.ETAIdle)})
	}
	return pairs
}

// torrentPairs returns the 20 base Torrent-section pairs (multiple of 2,
// for a GridWithColumns(4) = 2 pairs per row; also a multiple of 4),
// plus a Primary MIME type pair when one is reported (transmission-lt
// primary_mime_type; "" = unknown).
func torrentPairs(g *model.GeneralInfo) []generalPair {
	if g == nil {
		return nil
	}
	private := i18n.T(i18n.KeyNo)
	if g.IsPrivate {
		private = i18n.T(i18n.KeyYes)
	}
	labels := "-"
	if len(g.Labels) > 0 {
		labels = strings.Join(g.Labels, ", ")
	}
	pairs := []generalPair{
		{i18n.T(i18n.KeyGenName), orDash(truncate(g.Name, 200))},
		{i18n.T(i18n.KeyGenID), fmt.Sprintf("%d", g.ID)},
		{i18n.T(i18n.KeyGenSize), formatBytes(g.TotalSize)},
		{i18n.T(i18n.KeyGenSizeWhenDone), formatBytes(g.SizeWhenDone)},
		{i18n.T(i18n.KeyGenLeftUntilDone), formatBytes(g.LeftUntilDone)},
		{i18n.T(i18n.KeyGenDownloadDir), orDash(g.DownloadDir)},
		{i18n.T(i18n.KeyGenAdded), formatTime(g.AddedDate)},
		{i18n.T(i18n.KeyGenDone), formatTime(g.DoneDate)},
		{i18n.T(i18n.KeyGenLastActivity), formatTime(g.ActivityDate)},
		{i18n.T(i18n.KeyGenPieces), fmt.Sprintf("%d x %s", g.PieceCount, formatBytes(g.PieceSize))},
		{i18n.T(i18n.KeyGenHaveValid), formatBytes(g.HaveValid)},
		{i18n.T(i18n.KeyGenMaxConnectedPeers), fmt.Sprintf("%d", g.MaxConnectedPeers)},
		{i18n.T(i18n.KeyGenDownloadedEver), formatBytes(g.DownloadedEver)},
		{i18n.T(i18n.KeyGenUploadedEver), formatBytes(g.UploadedEver)},
		{i18n.T(i18n.KeyGenCorruptEver), formatBytes(g.CorruptEver)},
		{i18n.T(i18n.KeyGenError), orDash(g.ErrorString)},
		{i18n.T(i18n.KeyGenAnnounceResponse), orDash(truncate(g.AnnounceResponse, 200))},
		{i18n.T(i18n.KeyGenLabels), labels},
		{i18n.T(i18n.KeyGenPrivate), private},
		{i18n.T(i18n.KeyGenPriority), priorityName(g.BandwidthPriority)},
	}
	if g.PrimaryMimeType != "" {
		pairs = append(pairs, generalPair{i18n.T(i18n.KeyGenPrimaryMimeType), g.PrimaryMimeType})
	}
	return pairs
}

// generalCell is one General-tab grid entry (key or value): a
// truncated canvas.Text vertically centred in its cell. A
// widget.Label would pin every GridWithColumns row at the label's
// fixed ~35px MinSize (text plus inner padding) and sit at the top
// of the cell, so the row-height setting could neither shrink nor
// grow the rows. This cell reports MinSize height from the live
// row-height setting instead, and Layout truncates to the cell
// width and centres the text, as in the detail tables.
type generalCell struct {
	widget.BaseWidget

	rowHeight func() int
	text      string
}

func newGeneralCell(text string, rowHeight func() int) *generalCell {
	c := &generalCell{rowHeight: rowHeight, text: text}
	c.ExtendBaseWidget(c)
	return c
}

func (c *generalCell) CreateRenderer() fyne.WidgetRenderer {
	text := canvas.NewText(c.text, headerTextColor())
	text.TextSize = headerTextSize()
	text.Alignment = fyne.TextAlignLeading
	return &generalCellRenderer{cell: c, text: text}
}

type generalCellRenderer struct {
	cell *generalCell
	text *canvas.Text
}

func (r *generalCellRenderer) Layout(size fyne.Size) {
	if r.text == nil {
		return
	}
	const pad = float32(4)
	width := size.Width - 2*pad
	if width < 0 {
		width = 0
	}
	if truncated := truncateToWidth(r.cell.text, width); truncated != r.text.Text {
		r.text.Text = truncated
		r.text.Refresh()
	}
	textH := headerTextHeight(r.text)
	if textH > size.Height {
		textH = size.Height
	}
	if textH < 0 {
		textH = 0
	}
	y := (size.Height - textH) / 2
	if y < 0 {
		y = 0
	}
	r.text.Resize(fyne.NewSize(width, textH))
	r.text.Move(fyne.NewPos(pad, y))
}

func (r *generalCellRenderer) MinSize() fyne.Size {
	h := 32
	if r.cell.rowHeight != nil {
		if rh := r.cell.rowHeight(); rh > 0 {
			h = headerHeightForRowHeight(rh)
		}
	}
	return fyne.NewSize(0, float32(h))
}

func (r *generalCellRenderer) Paint(fyne.Size) {}
func (r *generalCellRenderer) Destroy()        {}

func (r *generalCellRenderer) Refresh() {
	if r.text != nil {
		r.text.TextSize = headerTextSize()
		r.text.Color = headerTextColor()
		r.text.TextStyle = fyne.TextStyle{}
		r.text.Refresh()
	}
}

func (r *generalCellRenderer) Objects() []fyne.CanvasObject {
	if r.text != nil {
		return []fyne.CanvasObject{r.text}
	}
	return nil
}

// addGeneralPairs appends label/value widget pairs to grid, in order.
func addGeneralPairs(grid *fyne.Container, pairs []generalPair, rowHeight func() int) {
	for _, p := range pairs {
		grid.Add(newGeneralCell(p.label, rowHeight))
		value := p.value
		if strings.TrimSpace(value) == "" {
			value = "-"
		}
		grid.Add(newGeneralCell(value, rowHeight))
	}
}

// singleLineLabel returns a non-wrapping label that clips with an
// ellipsis instead of growing to multiple lines.
func singleLineLabel(text string) *widget.Label {
	lbl := widget.NewLabel(text)
	lbl.Truncation = fyne.TextTruncateEllipsis
	return lbl
}

// singleLineComment collapses every whitespace run (including the
// embedded newlines a .torrent comment may carry) to a single space
// and trims the result. The comment is shown on one line, like the
// original app's single-line label: in practice it is a tracker URL
// (1874/1875 on the live daemon, none with line breaks), and a
// multi-line string needs no reserved textarea space.
func singleLineComment(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// isHTTPURL reports whether s, trimmed, starts with http:// or https://.
func isHTTPURL(s string) bool {
	t := strings.TrimSpace(s)
	return strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://")
}

// generalHeaderBackground returns a shade of the theme background
// clearly distinct from it (lightened on dark themes, darkened on
// light ones), so the section headers stand apart from the pane.
func generalHeaderBackground() color.Color {
	base := theme.BackgroundColor()
	if isDarkColor(base) {
		return lightenColor(base, 0.12)
	}
	return darkenColor(base, 0.88)
}

// generalSectionHeader is a bold, horizontally centred section header
// for the General tab, drawn on a background distinct from the pane
// background. The text is a canvas.Text (not a widget.Label) so it can
// be bold-only and vertically centred in the 32px bar.
type generalSectionHeader struct {
	widget.BaseWidget
	text    string
	bg      *canvas.Rectangle
	textObj *canvas.Text
}

func newGeneralSectionHeader(text string) *generalSectionHeader {
	h := &generalSectionHeader{text: text}
	h.bg = canvas.NewRectangle(generalHeaderBackground())
	h.textObj = canvas.NewText(text, headerTextColor())
	h.textObj.TextSize = headerTextSize()
	h.textObj.TextStyle = fyne.TextStyle{Bold: true}
	h.textObj.Alignment = fyne.TextAlignCenter
	h.ExtendBaseWidget(h)
	return h
}

func (h *generalSectionHeader) CreateRenderer() fyne.WidgetRenderer {
	return &generalSectionHeaderRenderer{header: h}
}

type generalSectionHeaderRenderer struct {
	header *generalSectionHeader
}

func (r *generalSectionHeaderRenderer) Layout(size fyne.Size) {
	r.header.bg.Resize(size)
	r.header.bg.Move(fyne.NewPos(0, 0))
	if r.header.textObj != nil {
		textH := headerTextHeight(r.header.textObj)
		if textH > size.Height {
			textH = size.Height
		}
		if textH < 0 {
			textH = 0
		}
		y := (size.Height - textH) / 2
		if y < 0 {
			y = 0
		}
		r.header.textObj.Resize(fyne.NewSize(size.Width, textH))
		r.header.textObj.Move(fyne.NewPos(0, y))
	}
}

func (r *generalSectionHeaderRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 32)
}

func (r *generalSectionHeaderRenderer) Paint(size fyne.Size) {}
func (r *generalSectionHeaderRenderer) Destroy()             {}

func (r *generalSectionHeaderRenderer) Refresh() {
	if r.header.bg != nil {
		r.header.bg.FillColor = generalHeaderBackground()
		r.header.bg.Refresh()
	}
	if r.header.textObj != nil {
		r.header.textObj.Text = r.header.text
		r.header.textObj.TextSize = headerTextSize()
		r.header.textObj.TextStyle = fyne.TextStyle{Bold: true}
		r.header.textObj.Alignment = fyne.TextAlignCenter
		r.header.textObj.Color = headerTextColor()
		r.header.textObj.Refresh()
	}
}

func (r *generalSectionHeaderRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.header.bg, r.header.textObj}
}

// buildGeneralView builds the General tab content: a Transfer grid
// (GridWithColumns(6)), a Torrent grid (GridWithColumns(4)) and a
// full-width comment row below them. Both section headers are bold,
// centred and on a background distinct from the pane.
func buildGeneralView(c *controller, g *model.GeneralInfo) fyne.CanvasObject {
	var rowHeight func() int
	if c != nil {
		rowHeight = func() int { return int(c.effectiveRowHeight()) }
	}
	transferHeader := newGeneralSectionHeader(i18n.T(i18n.KeyLabelGeneralTransfer))
	transferGrid := container.NewGridWithColumns(6)
	addGeneralPairs(transferGrid, transferPairs(g), rowHeight)

	torrentHeader := newGeneralSectionHeader(i18n.T(i18n.KeyLabelGeneralTorrent))
	torrentGrid := container.NewGridWithColumns(4)
	addGeneralPairs(torrentGrid, torrentPairs(g), rowHeight)

	// Comment: one line only, like the original app's single-line
	// label. Embedded newlines collapse to spaces and the text is
	// truncated; an empty comment reserves no row at all instead of
	// a "-" placeholder.
	comment := ""
	if g != nil {
		comment = singleLineComment(g.Comment)
	}
	if comment == "" {
		return container.NewVBox(transferHeader, transferGrid, torrentHeader, torrentGrid)
	}
	var commentValue fyne.CanvasObject
	if isHTTPURL(comment) {
		if parsed, err := url.Parse(comment); err == nil {
			commentValue = newCommentLink(comment, parsed, c)
		} else {
			commentValue = singleLineLabel(truncate(comment, 200))
		}
	} else {
		commentValue = singleLineLabel(truncate(comment, 200))
	}
	commentRow := container.NewVBox(widget.NewLabel(i18n.T(i18n.KeyGenComment)), commentValue)

	return container.NewVBox(transferHeader, transferGrid, torrentHeader, torrentGrid, commentRow)
}

// setPeerCell fills one peer-table cell: Progress (col 3) as a
// split-centred progress bar like the main grid, everything else
// as plain text.
func setPeerCell(cell *detailCell, p model.Peer, col int) {
	if col == 3 {
		cell.setProgress(p.Progress)
		return
	}
	cell.setText(peerCellText(p, col))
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
		// rateToPeer tracks the peer→us flow (it sums to the torrent's
		// rateDownload) and rateToClient the us→peer flow (sums to
		// rateUpload), so Down/Up follow the grid, not the field names.
		return formatSpeed(p.RateToPeer)
	case 5:
		return formatSpeed(p.RateToClient)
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
		// Full URL: the cell label truncates with an ellipsis at
		// the column edge (newTruncatedLabel).
		return t.AnnounceURL
	case 1:
		return fmt.Sprintf("%d", t.Tier)
	case 2:
		// tr_tracker_state: 0=inactive, 1=waiting, 2=queued, 3=active.
		switch t.AnnounceState {
		case 0:
			return "stopped"
		case 1:
			return "waiting"
		case 2:
			return "queued"
		case 3:
			return "communicating"
		default:
			return fmt.Sprintf("%d", t.AnnounceState)
		}
	case 3:
		// -1: the tracker never scraped (hasScraped false) — the
		// counts only come from a scrape, so show N/A (Н/д).
		if t.SeederCount < 0 {
			return i18n.T(i18n.KeyNA)
		}
		return fmt.Sprintf("%d", t.SeederCount)
	case 4:
		if t.LeecherCount < 0 {
			return i18n.T(i18n.KeyNA)
		}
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
