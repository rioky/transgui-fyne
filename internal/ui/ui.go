// Package ui holds the Fyne interface: desktop table and (later)
// mobile card list, dialogs, and tray. See SPEC.md section 6.
package ui

import (
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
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

	mu      sync.Mutex
	client  *rpc.Client
	interval time.Duration

	trigger chan struct{}
	stop    chan struct{}
	gen     atomic.Int64 // generation counter; stale polls are discarded

	statusLabel *widget.Label
	detailsLabel *widget.Label
	table        *widget.Table
}

func newController(a fyne.App, w fyne.Window) *controller {
	c := &controller{
		app:    a,
		window: w,
		store:  model.NewStore(),
		trigger: make(chan struct{}, 1),
		stop:   make(chan struct{}),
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
	c.detailsLabel = widget.NewLabel("No torrent selected.")

	toolbar := container.NewHBox(
		c.statusLabel,
		widget.NewSeparator(),
		widget.NewButton("Refresh now", func() { c.requestRefresh() }),
		widget.NewButton("Connection settings…", c.showSettings),
	)
	toolbar.Resize(fyne.NewSize(0, 36))

	c.table = c.buildTable() // build first: SetSelected below fires callbacks that use c.table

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
	return container.NewBorder(
		container.NewVBox(toolbar, controls),
		c.detailsLabel, nil, nil, c.table)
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
		if t, ok := c.store.TorrentAt(id.Row); ok {
			c.detailsLabel.SetText(detailsText(t))
		}
	}
	return table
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

func detailsText(t model.Torrent) string {
	return fmt.Sprintf("%s (id %d) — %s, %s, down %s, up %s, ETA %s, ratio %.2f, added %s",
		truncate(t.Name, 60), t.ID, t.Status, formatBytes(t.TotalSize),
		formatSpeed(t.SmoothedDownSpeed), formatSpeed(t.SmoothedUpSpeed),
		formatETA(t.ETA), t.UploadRatio, formatTime(t.AddedDate))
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
