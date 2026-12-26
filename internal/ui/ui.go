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
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

const (
	prefRPCURL         = "rpc.url"
	prefUsername       = "rpc.username"
	prefPassword       = "rpc.password"
	prefInterval       = "poll.intervalSeconds"
	prefVisibleColumns = "ui.visibleColumns"
	prefThemeVariant   = "ui.themeVariant"
	defaultRPCURL      = "http://10.0.0.2:9091/transmission/rpc"
	defaultInterval    = 5 // desktop default poll interval (seconds)
	// mobileDefaultInterval is the first-run poll interval on mobile:
	// background polling is cheaper / less chatty than on desktop
	// (SPEC section 6: 15-30s in background). Users can still change it
	// via Connection settings.
	mobileDefaultInterval = 20
)

// isMobileDevice reports whether the app is running on a phone/tablet.
// Uses fyne.CurrentDevice().IsMobile() (present in Fyne v2.8). Guarded
// against a missing current app (e.g. in tests) via recover.
func isMobileDevice() (mobile bool) {
	defer func() { _ = recover() }()
	if fyne.CurrentDevice() == nil {
		return false
	}
	return fyne.CurrentDevice().IsMobile()
}

// defaultIntervalForDevice returns the first-run poll interval in seconds
// for the current platform (20s on mobile, 5s on desktop).
func defaultIntervalForDevice() int {
	if isMobileDevice() {
		return mobileDefaultInterval
	}
	return defaultInterval
}

// Run creates the Fyne app and window and blocks until it quits.
// Desktop gets the 1200x800 table UI (ui.go); mobile gets the full-screen
// card list (mobile.go) with no fixed size and no tray.
func Run() {
	a := app.NewWithID("transgui-fyne")
	a.SetIcon(fyne.NewStaticResource("transgui-fyne", appIcon))
	w := a.NewWindow("Transmission Remote GUI (Fyne)")
	c := newController(a, w)
	if c.isMobile {
		a.Lifecycle().SetOnExitedForeground(func() { c.setPaused(true) })
		a.Lifecycle().SetOnEnteredForeground(func() {
			c.setPaused(false)
			c.requestRefresh()
		})
		w.SetContent(c.buildMobile())
	} else {
		w.SetContent(c.build())
		w.Resize(fyne.NewSize(1200, 800))
	}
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

	isMobile bool

	// Poll pause for mobile lifecycle: when paused (app in background)
	// pollLoop waits for a resume signal instead of polling.
	paused atomic.Bool
	resume chan struct{}

	statusLabel *widget.Label
	table       *widget.Table
	tableHolder *fyne.Container // wraps c.table so it can be rebuilt on column change

	// M5: column visibility, filter/location selects, appearance.
	visibleColumns       []string
	themeVariant         string
	filterSelect         *widget.Select
	locationSelect       *widget.Select
	mobileFilterSelect   *widget.Select
	mobileLocationSelect *widget.Select
	pollCount            int
	wantFullFetch        atomic.Bool
	locationFetchFailed  bool

	// Mobile UI (see mobile.go).
	mobileList      *widget.List
	mobileRoot      fyne.CanvasObject // list view, restored by detail Back
	mobileCards     map[fyne.CanvasObject]*mobileCard
	mobileDetailGen atomic.Int64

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
		app:         a,
		window:      w,
		store:       model.NewStore(),
		trigger:     make(chan struct{}, 1),
		stop:        make(chan struct{}),
		resume:      make(chan struct{}, 1),
		isMobile:    isMobileDevice(),
		mobileCards: make(map[fyne.CanvasObject]*mobileCard),
	}
	c.loadSettings()
	return c
}

// setPaused pauses/resumes background polling. Resuming wakes pollLoop
// via the resume channel and triggers an immediate refresh.
func (c *controller) setPaused(p bool) {
	if c.paused.Swap(p) == p {
		return
	}
	if !p {
		select {
		case c.resume <- struct{}{}:
		default:
		}
	}
}

func (c *controller) isPaused() bool { return c.paused.Load() }

func (c *controller) loadSettings() {
	p := c.app.Preferences()
	url := p.StringWithFallback(prefRPCURL, defaultRPCURL)
	user := p.StringWithFallback(prefUsername, "")
	pass := p.StringWithFallback(prefPassword, "")
	interval := p.IntWithFallback(prefInterval, defaultIntervalForDevice())
	if interval < 1 {
		interval = defaultIntervalForDevice()
	}
	c.client = rpc.NewClient(url, user, pass)
	c.interval = time.Duration(interval) * time.Second
	// Restore saved theme before first window content, and saved
	// desktop column visibility (all columns when none saved).
	c.themeVariant = normalizeThemeVariant(p.StringWithFallback(prefThemeVariant, themeVariantDark))
	applyThemeVariant(c.app, c.themeVariant)
	c.visibleColumns = parseVisibleColumns(p.String(prefVisibleColumns))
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
		widget.NewButtonWithIcon("Start", theme.MediaPlayIcon(), c.startSelected),
		widget.NewButtonWithIcon("Stop", theme.MediaStopIcon(), c.stopSelected),
		widget.NewButtonWithIcon("Verify", theme.ViewRefreshIcon(), c.verifySelected),
		widget.NewButtonWithIcon("Remove", theme.DeleteIcon(), c.removeSelected),
		widget.NewButtonWithIcon("Add Torrent…", theme.ContentAddIcon(), c.showAddTorrent),
		widget.NewSeparator(),
		widget.NewButtonWithIcon("Refresh now", theme.ViewRefreshIcon(), func() { c.requestRefresh() }),
		widget.NewButton("Columns…", c.showColumnsDialog),
		widget.NewButton("Appearance…", c.showAppearance),
		widget.NewButtonWithIcon("Connection settings…", theme.SettingsIcon(), c.showSettings),
	)
	toolbar.Resize(fyne.NewSize(0, 36))

	c.table = c.buildTable()            // build first: SetSelected below fires callbacks that use c.table
	detailsPane := c.buildDetailsPane() // before pollLoop: tables must exist for refreshPeersTrackers
	c.tableHolder = container.NewMax(c.table)

	sortSelect := widget.NewSelect([]string{
		"Name", "ID", "Status", "Progress", "Down speed", "Up speed", "Size", "ETA",
	}, func(s string) {
		c.store.SetSort(sortFieldFor(s), false)
		if c.table != nil {
			c.table.Refresh()
		}
	})
	sortSelect.SetSelected("Name")

	descCheck := widget.NewCheck("Descending", func(checked bool) {
		c.store.SetSort(c.store.SortField(), checked)
		if c.table != nil {
			c.table.Refresh()
		}
	})

	c.filterSelect = widget.NewSelect([]string{
		"All", "Active", "Downloading", "Completed", "Stopped", "Error", "Waiting",
	}, func(s string) {
		c.store.SetFilter(filterForOption(s))
		if c.table != nil {
			c.table.Refresh()
		}
	})
	c.filterSelect.SetSelected("All")

	c.locationSelect = widget.NewSelect([]string{"All locations"}, func(s string) {
		c.store.SetLocation(locationFromOption(s))
		if c.table != nil {
			c.table.Refresh()
		}
	})
	c.locationSelect.SetSelected("All locations")

	search := widget.NewEntry()
	search.SetPlaceHolder("Search by name…")
	search.OnChanged = func(s string) {
		c.store.SetQuery(s)
		if c.table != nil {
			c.table.Refresh()
		}
	}
	search.Resize(fyne.NewSize(200, 0))

	controls := container.NewHBox(
		widget.NewLabel("Sort:"), sortSelect, descCheck,
		widget.NewLabel("Filter:"), c.filterSelect,
		widget.NewLabel("Location:"), c.locationSelect,
		search,
	)

	go c.pollLoop()
	// Table must be the Border centre so it expands to fill the window;
	// wrapping it in a VBox gave it only its minimum (single-row) height.
	// The details pane is the fixed-height (~260px) bottom. The table is
	// wrapped in a Max holder so rebuildTable can swap in a new table.
	return container.NewBorder(
		container.NewVBox(toolbar, controls),
		detailsPane, nil, nil, c.tableHolder)
}

func (c *controller) buildTable() *widget.Table {
	defs := columnDefsForVisible(c.visibleColumns)
	table := widget.NewTable(
		func() (int, int) { return c.store.ViewLen(), len(defs) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label, ok := obj.(*widget.Label)
			if !ok || id.Col < 0 || id.Col >= len(defs) {
				return
			}
			t, ok := c.store.TorrentAt(id.Row)
			if !ok {
				label.SetText("")
				return
			}
			label.SetText(defs[id.Col].cellText(t))
		},
	)
	table.CreateHeader = func() fyne.CanvasObject { return widget.NewLabel("") }
	table.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		if label, ok := template.(*widget.Label); ok && id.Col >= 0 && id.Col < len(defs) {
			label.SetText(defs[id.Col].Title)
		}
	}
	for i, def := range defs {
		table.SetColumnWidth(i, def.Width)
	}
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
	c.runTorrentActionByID(action, t.ID, t.Name, fn)
}

// runTorrentActionByID runs fn for one torrent id (used by both desktop
// selection actions and mobile detail buttons).
func (c *controller) runTorrentActionByID(action string, id int64, name string, fn func(*rpc.Client, int64) error) {
	go func() {
		err := fn(c.currentClient(), id)
		fyne.Do(func() {
			if err != nil {
				c.statusLabel.SetText(fmt.Sprintf("%s failed: %v", action, err))
				dialog.ShowError(err, c.window)
			} else {
				c.statusLabel.SetText(fmt.Sprintf("%s: %s", action, name))
			}
			c.requestRefresh()
		})
	}()
}

func (c *controller) startByID(id int64, name string) {
	c.runTorrentActionByID("Start", id, name, func(client *rpc.Client, id int64) error {
		return client.TorrentStart([]int64{id})
	})
}

func (c *controller) stopByID(id int64, name string) {
	c.runTorrentActionByID("Stop", id, name, func(client *rpc.Client, id int64) error {
		return client.TorrentStop([]int64{id})
	})
}

func (c *controller) verifyByID(id int64, name string) {
	c.runTorrentActionByID("Verify", id, name, func(client *rpc.Client, id int64) error {
		return client.TorrentVerify([]int64{id})
	})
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
	c.removeByID(t.ID, t.Name)
}

// removeByID asks for confirmation, then removes one torrent.
func (c *controller) removeByID(id int64, name string) {
	deleteCheck := widget.NewCheck("Delete local data", nil)
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("Remove %q?", truncate(name, 80))),
		widget.NewLabel("This removes the torrent from the daemon. Uncheck to keep the local files."),
		deleteCheck,
	)
	dialog.NewCustomConfirm("Remove torrent", "Remove", "Cancel", content, func(confirmed bool) {
		if !confirmed {
			return
		}
		deleteLocal := deleteCheck.Checked
		go func() {
			err := c.currentClient().TorrentRemove([]int64{id}, deleteLocal)
			fyne.Do(func() {
				if err != nil {
					c.statusLabel.SetText(fmt.Sprintf("Remove failed: %v", err))
					dialog.ShowError(err, c.window)
				} else {
					c.statusLabel.SetText(fmt.Sprintf("Removed: %s", name))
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

func (c *controller) requestRefresh() {
	// A manual refresh also refreshes downloadDir (full-info fetch).
	c.wantFullFetch.Store(true)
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
		if !c.isPaused() {
			c.pollOnce()
		}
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
		// Background (paused) on mobile: hold off polling until the
		// app returns to the foreground. A trigger during the pause is
		// left for the next wait; the resume signal wakes us promptly.
		for c.isPaused() {
			select {
			case <-c.stop:
				return
			case <-c.resume:
			case <-time.After(200 * time.Millisecond):
			}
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
	c.pollCount++
	diff := c.store.ApplySnapshot(torrents)
	// Full-info fetch (includes downloadDir, not present in the
	// table-format poll): once at start, every 5th poll, or on a
	// manual Refresh now.
	if c.wantFullFetch.Load() || c.pollCount == 1 || c.pollCount%5 == 0 {
		c.wantFullFetch.Store(false)
		if full, ferr := client.TorrentGet(true); ferr != nil {
			c.locationFetchFailed = true
		} else {
			c.locationFetchFailed = false
			c.store.UpdateDownloadDirs(full)
		}
	}
	fyne.Do(func() {
		if c.statusLabel != nil {
			msg := fmt.Sprintf("Connected — %d torrents (%d new, %d updated, %d removed)",
				c.store.Len(), diff.Added, diff.Updated, diff.Removed)
			if c.locationFetchFailed {
				msg += " (location info unavailable)"
			}
			c.statusLabel.SetText(msg)
		}
		c.refreshFilterSelects()
		if c.mobileList != nil {
			c.mobileList.Refresh()
		} else if c.table != nil {
			c.table.Refresh()
			c.refreshPeersTrackers()
		}
	})
}

// refreshFilterSelects rebuilds the status-filter and location select
// options with current counts, preserving the current selection. It is
// called on each successful poll for both desktop and mobile selects.
func (c *controller) refreshFilterSelects() {
	counts := c.store.FilterCounts()
	opts := filterOptions(counts)
	if c.filterSelect != nil {
		c.filterSelect.SetOptions(opts)
		c.filterSelect.SetSelected(filterOptionFor(c.store.Filter(), counts))
	}
	if c.mobileFilterSelect != nil {
		c.mobileFilterSelect.SetOptions(opts)
		c.mobileFilterSelect.SetSelected(filterOptionFor(c.store.Filter(), counts))
	}
	locCounts := c.store.LocationCounts()
	locOpts := locationOptions(locCounts, c.store.DownloadDirsKnown())
	if c.locationSelect != nil {
		c.refreshLocationSelect(c.locationSelect, locOpts)
	}
	if c.mobileLocationSelect != nil {
		c.refreshLocationSelect(c.mobileLocationSelect, locOpts)
	}
}

// refreshLocationSelect sets location options, resetting to "All
// locations" if the current location is no longer present.
func (c *controller) refreshLocationSelect(sel *widget.Select, opts []string) {
	if sel == nil {
		return
	}
	current := c.store.Location()
	want := "All locations"
	if current != "" {
		for _, o := range opts {
			if locationFromOption(o) == current {
				want = o
				break
			}
		}
		if want == "All locations" && current != "" {
			c.store.SetLocation("")
		}
	}
	sel.SetOptions(opts)
	sel.SetSelected(want)
}

// filterOptions returns the status filter options with counts, in the
// fixed order All/Active/Downloading/Completed/Stopped/Error/Waiting.
func filterOptions(counts map[model.Filter]int) []string {
	order := []model.Filter{
		model.FilterAll, model.FilterActive, model.FilterDownloading,
		model.FilterCompleted, model.FilterStopped, model.FilterError, model.FilterWaiting,
	}
	opts := make([]string, 0, len(order))
	for _, f := range order {
		opts = append(opts, fmt.Sprintf("%s (%d)", f.String(), counts[f]))
	}
	return opts
}

// filterOptionFor returns the counted option for f.
func filterOptionFor(f model.Filter, counts map[model.Filter]int) string {
	return fmt.Sprintf("%s (%d)", f.String(), counts[f])
}

// filterForOption maps a counted (or plain) filter option back to a Filter.
func filterForOption(s string) model.Filter {
	base := s
	if i := strings.Index(s, " ("); i >= 0 {
		base = s[:i]
	}
	return filterFor(base)
}

// locationOptions returns "All locations" plus one option per distinct
// downloadDir with its count. When downloadDirs are not yet known only
// "All locations" is offered.
func locationOptions(counts []model.LocationCount, known bool) []string {
	if !known {
		return []string{"All locations"}
	}
	opts := []string{"All locations"}
	for _, lc := range counts {
		if lc.Dir == "" {
			opts = append(opts, fmt.Sprintf("Unknown (%d)", lc.Count))
		} else {
			opts = append(opts, fmt.Sprintf("%s (%d)", lc.Dir, lc.Count))
		}
	}
	return opts
}

// locationFromOption maps a location option back to a store location
// value: "" for all, model.LocationUnknown for Unknown, or the directory.
func locationFromOption(s string) string {
	if strings.HasPrefix(s, "All locations") {
		return ""
	}
	if strings.HasPrefix(s, "Unknown (") {
		return model.LocationUnknown
	}
	// Strip a trailing " (count)" suffix.
	if i := strings.LastIndex(s, " ("); i > 0 && strings.HasSuffix(s, ")") {
		return s[:i]
	}
	return s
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
	intervalEntry.SetText(strconv.Itoa(p.IntWithFallback(prefInterval, defaultIntervalForDevice())))

	form := []*widget.FormItem{
		widget.NewFormItem("RPC URL", urlEntry),
		widget.NewFormItem("Username", userEntry),
		widget.NewFormItem("Password", passEntry),
		widget.NewFormItem("Refresh interval (seconds)", intervalEntry),
	}
	d := dialog.NewForm("Connection settings", "Save", "Cancel", form, func(ok bool) {
		if !ok {
			return
		}
		interval, err := strconv.Atoi(intervalEntry.Text)
		if err != nil || interval < 1 {
			interval = defaultIntervalForDevice()
		}
		c.saveSettings(urlEntry.Text, userEntry.Text, passEntry.Text, interval)
	}, c.window)
	d.Resize(c.dialogSize())
	d.Show()
}

// formDialogSize returns the size for form dialogs: 480x320 on desktop,
// ~90% of the window on mobile.
func formDialogSize(isMobile bool, windowSize fyne.Size) fyne.Size {
	if isMobile && windowSize.Width > 0 && windowSize.Height > 0 {
		return fyne.NewSize(windowSize.Width*0.9, windowSize.Height*0.9)
	}
	return fyne.NewSize(480, 320)
}

func (c *controller) dialogSize() fyne.Size {
	var windowSize fyne.Size
	if c.window != nil && c.window.Canvas() != nil {
		windowSize = c.window.Canvas().Size()
	}
	return formDialogSize(c.isMobile, windowSize)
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
