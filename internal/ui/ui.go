// Package ui holds the Fyne interface: desktop table and (later)
// mobile card list, dialogs, and tray. See SPEC.md section 6.
package ui

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

const (
	prefRPCURL      = "rpc.url"
	prefUsername    = "rpc.username"
	prefPassword    = "rpc.password"
	prefInterval    = "poll.intervalSeconds"
	defaultRPCURL   = "http://10.0.0.2:9091/transmission/rpc"
	defaultInterval = 5
)

var columnHeaders = []string{"Name", "Status", "Progress", "Down", "Up", "ETA", "Size", "Seeds/Peers"}

// Run creates the Fyne app and window and blocks until it quits.
func Run() {
	a := app.NewWithID("transgui-fyne")
	a.SetIcon(nil)
	w := a.NewWindow("Transmission Remote GUI (Fyne)")
	w.SetContent(newController(a, w).build())
	w.Resize(fyne.NewSize(1200, 800))
	w.ShowAndRun()
}

type controller struct {
	app    fyne.App
	window fyne.Window
	store  *model.Store

	mu       sync.Mutex
	client   *rpc.Client
	interval time.Duration

	trigger chan struct{}
	stop    chan struct{}
	gen     atomic.Int64 // generation counter; stale polls are discarded

	statusLabel *widget.Label
	table       *widget.Table

	// Selected torrent, tracked by id (Fyne Table selection is a
	// single row; multi-select is not available). selectedRow is
	// kept only as a fallback if the id lookup fails.
	selectedID   int64
	selectedRow  int
	hasSelection bool

	// M3 details pane (see details.go).
	detailGen        atomic.Int64 // generation; stale detail fetches are discarded
	detailsStatus    *widget.Label
	generalLabel     *widget.Label
	prioritySelect   *widget.Select
	suppressPriority bool
	peerTable        *widget.Table
	fileTable        *widget.Table
	trackerTable     *widget.Table
	detailPeers      []model.Peer
	detailFiles      *model.TorrentFiles
	detailTrackers   []model.Tracker
	detailGeneral    *model.GeneralInfo
	selectedFileRow  int
}

func newController(a fyne.App, w fyne.Window) *controller {
	c := &controller{
		app:     a,
		window:  w,
		store:   model.NewStore(),
		trigger: make(chan struct{}, 1),
		stop:    make(chan struct{}),
	}
	c.loadSettings()
	return c
}

func (c *controller) loadSettings() {
	p := c.app.Preferences()
	url := p.StringWithFallback(prefRPCURL, defaultRPCURL)
	user := p.StringWithFallback(prefUsername, "")
	pass := p.StringWithFallback(prefPassword, "")
	interval := p.IntWithFallback(prefInterval, defaultInterval)
	if interval < 1 {
		interval = defaultInterval
	}
	c.client = rpc.NewClient(url, user, pass)
	c.interval = time.Duration(interval) * time.Second
}

func (c *controller) saveSettings(url, user, pass string, interval int) {
	p := c.app.Preferences()
	p.SetString(prefRPCURL, url)
	p.SetString(prefUsername, user)
	p.SetString(prefPassword, pass)
	p.SetInt(prefInterval, interval)
	c.mu.Lock()
	c.client = rpc.NewClient(url, user, pass)
	if interval >= 1 {
		c.interval = time.Duration(interval) * time.Second
	}
	c.mu.Unlock()
	// Discard any poll in flight against the old connection.
	c.gen.Add(1)
	c.requestRefresh()
}

func (c *controller) build() fyne.CanvasObject {
	c.statusLabel = widget.NewLabel("Starting…")

	toolbar := container.NewHBox(
		c.statusLabel,
		widget.NewSeparator(),
		widget.NewButton("Start", c.startSelected),
		widget.NewButton("Stop", c.stopSelected),
		widget.NewButton("Verify", c.verifySelected),
		widget.NewButton("Remove", c.removeSelected),
		widget.NewButton("Add Torrent…", c.showAddTorrent),
		widget.NewSeparator(),
		widget.NewButton("Refresh now", func() { c.requestRefresh() }),
		widget.NewButton("Connection settings…", c.showSettings),
	)
	toolbar.Resize(fyne.NewSize(0, 36))

	c.table = c.buildTable()            // build first: SetSelected below fires callbacks that use c.table
	detailsPane := c.buildDetailsPane() // before pollLoop: tables must exist for refreshPeersTrackers

	sortSelect := widget.NewSelect([]string{
		"Name", "ID", "Status", "Progress", "Down speed", "Up speed", "Size", "ETA",
	}, func(s string) {
		c.store.SetSort(sortFieldFor(s), false)
		c.table.Refresh()
	})
	sortSelect.SetSelected("Name")

	descCheck := widget.NewCheck("Descending", func(checked bool) {
		c.store.SetSort(c.store.SortField(), checked)
		c.table.Refresh()
	})

	filterSelect := widget.NewSelect([]string{
		"All", "Active", "Downloading", "Completed", "Stopped", "Error", "Waiting",
	}, func(s string) {
		c.store.SetFilter(filterFor(s))
		c.table.Refresh()
	})
	filterSelect.SetSelected("All")

	search := widget.NewEntry()
	search.SetPlaceHolder("Search by name…")
	search.OnChanged = func(s string) {
		c.store.SetQuery(s)
		c.table.Refresh()
	}
	search.Resize(fyne.NewSize(200, 0))

	controls := container.NewHBox(
		widget.NewLabel("Sort:"), sortSelect, descCheck,
		widget.NewLabel("Filter:"), filterSelect,
		search,
	)

	go c.pollLoop()
	// Table must be the Border centre so it expands to fill the window;
	// wrapping it in a VBox gave it only its minimum (single-row) height.
	// The details pane is the fixed-height (~260px) bottom.
	return container.NewBorder(
		container.NewVBox(toolbar, controls),
		detailsPane, nil, nil, c.table)
}

func (c *controller) buildTable() *widget.Table {
	table := widget.NewTable(
		func() (int, int) { return c.store.ViewLen(), len(columnHeaders) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label, ok := obj.(*widget.Label)
			if !ok {
				return
			}
			t, ok := c.store.TorrentAt(id.Row)
			if !ok {
				label.SetText("")
				return
			}
			label.SetText(cellText(t, id.Col))
		},
	)
	table.CreateHeader = func() fyne.CanvasObject { return widget.NewLabel("") }
	table.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		if label, ok := template.(*widget.Label); ok && id.Col >= 0 && id.Col < len(columnHeaders) {
			label.SetText(columnHeaders[id.Col])
		}
	}
	table.SetColumnWidth(0, 320)
	table.SetColumnWidth(1, 110)
	table.SetColumnWidth(2, 90)
	table.SetColumnWidth(3, 100)
	table.SetColumnWidth(4, 100)
	table.SetColumnWidth(5, 80)
	table.SetColumnWidth(6, 110)
	table.SetColumnWidth(7, 110)
	table.SetRowHeight(-1, 32)
	table.OnSelected = func(id widget.TableCellID) {
		c.selectedRow = id.Row
		if t, ok := c.store.TorrentAt(id.Row); ok {
			c.selectedID = t.ID
			c.hasSelection = true
			c.loadDetails(t.ID)
		}
	}
	table.OnUnselected = func(id widget.TableCellID) {
		if id.Row == c.selectedRow {
			c.hasSelection = false
			c.detailGen.Add(1) // discard in-flight detail fetches
			c.detailPeers = nil
			c.detailFiles = nil
			c.detailTrackers = nil
			c.detailGeneral = nil
			c.detailsStatus.SetText("No torrent selected.")
			c.generalLabel.SetText("No torrent selected.")
			c.peerTable.Refresh()
			c.fileTable.Refresh()
			c.trackerTable.Refresh()
		}
	}
	return table
}

// selectedTorrent returns the currently selected torrent, looked up
// by id in the current view so a re-sorted/refreshed view still finds
// the right torrent. Fyne Table selection is single-row only, so
// actions always apply to this one torrent.
func (c *controller) selectedTorrent() (model.Torrent, bool) {
	if c.hasSelection {
		for _, t := range c.store.View() {
			if t.ID == c.selectedID {
				return t, true
			}
		}
	}
	if c.selectedRow >= 0 {
		return c.store.TorrentAt(c.selectedRow)
	}
	return model.Torrent{}, false
}

func (c *controller) currentClient() *rpc.Client {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.client
}

// runTorrentAction runs fn for the selected torrent in a goroutine,
// then reports the result and requests a refresh.
func (c *controller) runTorrentAction(action string, fn func(*rpc.Client, int64) error) {
	t, ok := c.selectedTorrent()
	if !ok {
		dialog.ShowError(fmt.Errorf("no torrent selected"), c.window)
		return
	}
	id := t.ID
	go func() {
		err := fn(c.currentClient(), id)
		fyne.Do(func() {
			if err != nil {
				c.statusLabel.SetText(fmt.Sprintf("%s failed: %v", action, err))
				dialog.ShowError(err, c.window)
			} else {
				c.statusLabel.SetText(fmt.Sprintf("%s: %s", action, t.Name))
			}
			c.requestRefresh()
		})
	}()
}

func (c *controller) startSelected() {
	c.runTorrentAction("Start", func(client *rpc.Client, id int64) error {
		return client.TorrentStart([]int64{id})
	})
}

func (c *controller) stopSelected() {
	c.runTorrentAction("Stop", func(client *rpc.Client, id int64) error {
		return client.TorrentStop([]int64{id})
	})
}

func (c *controller) verifySelected() {
	c.runTorrentAction("Verify", func(client *rpc.Client, id int64) error {
		return client.TorrentVerify([]int64{id})
	})
}

func (c *controller) removeSelected() {
	t, ok := c.selectedTorrent()
	if !ok {
		dialog.ShowError(fmt.Errorf("no torrent selected"), c.window)
		return
	}
	deleteCheck := widget.NewCheck("Delete local data", nil)
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("Remove %q?", truncate(t.Name, 80))),
		widget.NewLabel("This removes the torrent from the daemon. Uncheck to keep the local files."),
		deleteCheck,
	)
	dialog.NewCustomConfirm("Remove torrent", "Remove", "Cancel", content, func(confirmed bool) {
		if !confirmed {
			return
		}
		deleteLocal := deleteCheck.Checked
		id := t.ID
		go func() {
			err := c.currentClient().TorrentRemove([]int64{id}, deleteLocal)
			fyne.Do(func() {
				if err != nil {
					c.statusLabel.SetText(fmt.Sprintf("Remove failed: %v", err))
					dialog.ShowError(err, c.window)
				} else {
					c.statusLabel.SetText(fmt.Sprintf("Removed: %s", t.Name))
				}
				c.requestRefresh()
			})
		}()
	}, c.window).Show()
}

func (c *controller) showAddTorrent() {
	magnetEntry := widget.NewEntry()
	magnetEntry.SetPlaceHolder("magnet:?xt=urn:btih:…")
	var fileData []byte
	fileLabel := widget.NewLabel("No .torrent file selected.")
	browseBtn := widget.NewButton("Choose .torrent file…", func() {
		d := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, c.window)
				return
			}
			if reader == nil {
				return
			}
			defer reader.Close()
			data, readErr := io.ReadAll(reader)
			if readErr != nil {
				dialog.ShowError(readErr, c.window)
				return
			}
			fileData = data
			fileLabel.SetText(fmt.Sprintf("Selected file: %s (%d bytes)", reader.URI().Name(), len(data)))
		}, c.window)
		d.SetFilter(storage.NewExtensionFileFilter([]string{".torrent"}))
		d.Show()
	})
	content := container.NewVBox(
		widget.NewLabel("Add by magnet URL or by .torrent file (magnet takes precedence if both are set)."),
		magnetEntry,
		browseBtn,
		fileLabel,
	)
	dialog.NewCustomConfirm("Add Torrent", "Add", "Cancel", content, func(confirmed bool) {
		if !confirmed {
			return
		}
		magnet := strings.TrimSpace(magnetEntry.Text)
		if magnet == "" && len(fileData) == 0 {
			dialog.ShowError(fmt.Errorf("enter a magnet URL or choose a .torrent file"), c.window)
			return
		}
		if magnet != "" {
			go func() {
				id, err := c.currentClient().TorrentAddMagnet(magnet)
				fyne.Do(func() {
					if err != nil {
						c.statusLabel.SetText(fmt.Sprintf("Add failed: %v", err))
						dialog.ShowError(err, c.window)
					} else {
						c.statusLabel.SetText(fmt.Sprintf("Added torrent id %d", id))
					}
					c.requestRefresh()
				})
			}()
			return
		}
		go func() {
			id, err := c.currentClient().TorrentAddMetainfo(fileData, nil)
			fyne.Do(func() {
				if err != nil {
					c.statusLabel.SetText(fmt.Sprintf("Add failed: %v", err))
					dialog.ShowError(err, c.window)
				} else {
					c.statusLabel.SetText(fmt.Sprintf("Added torrent id %d", id))
				}
				c.requestRefresh()
			})
		}()
	}, c.window).Show()
}

func cellText(t model.Torrent, col int) string {
	switch col {
	case 0:
		return truncate(t.Name, 80)
	case 1:
		if t.IsError() {
			return "error"
		}
		return t.Status.String()
	case 2:
		return fmt.Sprintf("%.1f%%", t.Progress()*100)
	case 3:
		return formatSpeed(t.SmoothedDownSpeed)
	case 4:
		return formatSpeed(t.SmoothedUpSpeed)
	case 5:
		return formatETA(t.ETA)
	case 6:
		return formatBytes(t.TotalSize)
	case 7:
		return fmt.Sprintf("%d/%d", t.Seeders, t.Leechers)
	default:
		return ""
	}
}

func (c *controller) requestRefresh() {
	select {
	case c.trigger <- struct{}{}:
	default:
	}
}

func (c *controller) pollLoop() {
	for {
		select {
		case <-c.stop:
			return
		default:
		}
		c.pollOnce()
		c.mu.Lock()
		interval := c.interval
		c.mu.Unlock()
		if interval <= 0 {
			interval = defaultInterval * time.Second
		}
		select {
		case <-c.stop:
			return
		case <-c.trigger:
		case <-time.After(interval):
		}
	}
}

func (c *controller) pollOnce() {
	c.mu.Lock()
	client := c.client
	c.mu.Unlock()
	gen := c.gen.Load()
	torrents, err := client.TorrentGet(false)
	if gen != c.gen.Load() {
		return // settings changed mid-poll; discard stale response
	}
	if err != nil {
		fyne.Do(func() {
			c.statusLabel.SetText(fmt.Sprintf("Disconnected: %v", err))
		})
		return
	}
	diff := c.store.ApplySnapshot(torrents)
	fyne.Do(func() {
		c.statusLabel.SetText(fmt.Sprintf("Connected — %d torrents (%d new, %d updated, %d removed)",
			c.store.Len(), diff.Added, diff.Updated, diff.Removed))
		c.table.Refresh()
		c.refreshPeersTrackers()
	})
}

func (c *controller) showSettings() {
	p := c.app.Preferences()
	urlEntry := widget.NewEntry()
	urlEntry.SetText(p.StringWithFallback(prefRPCURL, defaultRPCURL))
	userEntry := widget.NewEntry()
	userEntry.SetText(p.StringWithFallback(prefUsername, ""))
	passEntry := widget.NewPasswordEntry()
	passEntry.SetText(p.StringWithFallback(prefPassword, ""))
	intervalEntry := widget.NewEntry()
	intervalEntry.SetText(strconv.Itoa(p.IntWithFallback(prefInterval, defaultInterval)))

	form := []*widget.FormItem{
		widget.NewFormItem("RPC URL", urlEntry),
		widget.NewFormItem("Username", userEntry),
		widget.NewFormItem("Password", passEntry),
		widget.NewFormItem("Refresh interval (seconds)", intervalEntry),
	}
	dialog.ShowForm("Connection settings", "Save", "Cancel", form, func(ok bool) {
		if !ok {
			return
		}
		interval, err := strconv.Atoi(intervalEntry.Text)
		if err != nil || interval < 1 {
			interval = defaultInterval
		}
		c.saveSettings(urlEntry.Text, userEntry.Text, passEntry.Text, interval)
	}, c.window)
}

func sortFieldFor(s string) model.SortField {
	switch s {
	case "ID":
		return model.SortByID
	case "Status":
		return model.SortByStatus
	case "Progress":
		return model.SortByProgress
	case "Down speed":
		return model.SortByDownSpeed
	case "Up speed":
		return model.SortByUpSpeed
	case "Size":
		return model.SortBySize
	case "ETA":
		return model.SortByETA
	default:
		return model.SortByName
	}
}

func filterFor(s string) model.Filter {
	switch s {
	case "Active":
		return model.FilterActive
	case "Downloading":
		return model.FilterDownloading
	case "Completed":
		return model.FilterCompleted
	case "Stopped":
		return model.FilterStopped
	case "Error":
		return model.FilterError
	case "Waiting":
		return model.FilterWaiting
	default:
		return model.FilterAll
	}
}
