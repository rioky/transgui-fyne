// Package ui holds the Fyne interface: desktop table and (later)
// mobile card list, dialogs, and tray. See SPEC.md section 6.
package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

const (
	prefRPCURL                = "rpc.url"
	prefUsername              = "rpc.username"
	prefPassword              = "rpc.password"
	prefProfiles              = "rpc.profiles"
	prefActiveProfile         = "rpc.activeProfile"
	prefTimeoutSeconds        = "rpc.timeoutSeconds"
	prefPathMappings          = "pathMappings"
	prefInterval              = "poll.intervalSeconds"
	prefVisibleColumns        = "ui.visibleColumns"
	prefColumnWidths          = "ui.columnWidths"
	prefThemeVariant          = "ui.themeVariant"
	prefLanguage              = "ui.language"
	prefRowHeight             = "ui.rowHeight"
	prefShowFilters           = "ui.showFilters"
	prefFontScale             = "ui.fontScale"
	prefDetailsOffset         = "ui.detailsOffset"         // VSplit fraction for the details pane (1.0 = pane at min size)
	prefWindowWidth           = "ui.windowWidth"           // desktop window width in px, restored on startup
	prefWindowHeight          = "ui.windowHeight"          // desktop window height in px, restored on startup
	prefWindowX               = "ui.windowX"               // desktop window top-left X, restored on startup
	prefWindowY               = "ui.windowY"               // desktop window top-left Y, restored on startup
	prefWindowPosition        = "ui.windowPosition"        // a position was saved (X/Y are meaningful)
	prefWindowMaximized       = "ui.windowMaximized"       // restore maximized on startup
	prefNotifications         = "ui.notifications"         // desktop completion popups (default true)
	prefAutostart             = "ui.autostart"             // start hidden at login (default false)
	prefLocationsTree         = "ui.locationsTree"         // desktop sidebar locations as a collapsible tree (default false)
	prefLocationTreeCollapsed = "ui.locationTreeCollapsed" // JSON map of collapsed tree node paths
	prefSortField             = "ui.sortField"             // main-grid sort field (model.SortField), restored on startup
	prefSortDesc              = "ui.sortDesc"              // main-grid sort direction, restored on startup
	prefHotkeys               = "ui.hotkeys"               // JSON map of hotkey action id -> binding string
	defaultInterval           = 5                          // desktop default poll interval (seconds)
	// mobileDefaultInterval is the first-run poll interval on mobile:
	// background polling is cheaper / less chatty than on desktop
	// (SPEC section 6: 15-30s in background). Users can still change it
	// via Connection settings.
	mobileDefaultInterval = 20
)

// reconnectBackoffs ramps the wait between retries after failed polls,
// like the original Lazarus app (0, +5s, +10s, cap 60s): the first two
// failures keep the configured poll interval, then the wait grows
// 5, 10, 20, 30, 40, 50, 60s. A server restart takes a while to open
// its port, so retries must stay frequent at first instead of jumping
// straight to a long backoff.
var reconnectBackoffs = []time.Duration{
	0, 0, 5 * time.Second, 10 * time.Second, 20 * time.Second,
	30 * time.Second, 40 * time.Second, 50 * time.Second, 60 * time.Second,
}

// isMobileDevice reports whether the app is running on a phone/tablet.
// Uses fyne.CurrentDevice().IsMobile() (present in Fyne v2.8). Guarded
// against a missing current app (e.g. before app.NewWithID in Run, or
// in tests): CurrentDevice() dereferences CurrentApp(), so calling it
// first printed "Attempt to access current Fyne app when none is
// started" and recovered from a nil Driver. No app yet means desktop
// defaults.
func isMobileDevice() (mobile bool) {
	defer func() { _ = recover() }()
	if fyne.CurrentApp() == nil {
		return false
	}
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

// defaultShowFilters reports the first-run value for ui.showFilters:
// visible on desktop, hidden on mobile. A saved pref overrides it.
func defaultShowFilters(isMobile bool) bool {
	return !isMobile
}

// Run creates the Fyne app and window and blocks until it quits.
// Desktop gets the 1200x800 table UI (ui.go); mobile gets the full-screen
// card list (mobile.go) with no fixed size and no tray.
func init() {
	// Fyne's base.ru.json has no translation for "(Select one)" (used
	// by widget.Select), so register one here — init runs before
	// Run() and before tests using test.NewApp(), which never call
	// Run(). Harmless on non-Russian systems.
	_ = lang.AddTranslationsForLocale([]byte(`{"(Select one)": "(Выберите один)"}`), fyne.Locale("ru"))
}

func Run() {
	// Manual GC: the automatic collector is off (GOGC=-1) and
	// pollOnce forces runtime.GC() after every successful poll.
	// With the default GOGC=100 the heap target was 2x the live
	// set, so RSS crept up over a long session even though the
	// torrent set is constant. Between polls the only growth is
	// one transient snapshot (JSON decode + prevByID + view
	// copy), which the next poll's GC collects, so the heap
	// stays close to the live set instead of doubling. No hard
	// SetMemoryLimit: a huge Files tree would just make the
	// collector churn at the cap.
	debug.SetGCPercent(-1)
	// Create the app first: isMobileDevice() reads
	// fyne.CurrentDevice(), which needs the current app, and the
	// single-instance probe below is desktop-only. Creating the
	// app also makes CurrentApp().Icon() available when the window
	// is created (GLFW takes the window icon from the app).
	a := app.NewWithID("transgui-fyne")
	icon := fyne.NewStaticResource("transgui-fyne", appIcon)
	a.SetIcon(icon)
	// Desktop only: if an instance is already running, raise it and
	// exit instead of starting a second one (duplicate tray icon).
	// Mobile has no second-launch concept, so it skips this entirely.
	// An autostart launch starts hidden (collapsed to the tray); a
	// manual launch shows the window normally. The flag is only
	// passed by the autostart entry (see setAutostart).
	autostart := isAutostartLaunch()
	var singleLn singleInstanceListener
	if !isMobileDevice() {
		if ln := acquireSingleInstance(); ln != nil {
			singleLn = ln
		} else if pingSingleInstance() {
			return
		}
		// Race: the first instance was just starting when we probed,
		// or it exited meanwhile — fall through and start normally.
	}
	w := a.NewWindow("Transmission Remote GUI (Fyne)")
	// Explicit window icon (X11/Windows; on Wayland GLFW ignores it
	// and the compositor takes the icon from the .desktop entry
	// matching the app id above).
	w.SetIcon(icon)
	if singleLn != nil {
		defer singleLn.Close()
		go runSingleInstanceServer(singleLn, func() {
			fyne.Do(func() {
				// A second launch raises the window; an autostart
				// launch leaves it collapsed in the tray.
				if !autostart {
					w.Show()
					w.RequestFocus()
				}
			})
		})
	}
	c := newController(a, w)
	if !c.isMobile {
		// Desktop only: tray icon + hide-on-close. Mobile has no tray.
		c.setupTray()
	}
	if c.isMobile {
		a.Lifecycle().SetOnExitedForeground(func() { c.setPaused(true) })
		a.Lifecycle().SetOnEnteredForeground(func() {
			c.setPaused(false)
			c.requestRefresh()
		})
		w.SetContent(c.buildMobile())
	} else {
		w.SetContent(c.build())
		w.SetOnDropped(c.onFilesDropped) // drag&drop .torrent files into the window
		// Restore the last window size (saved on close); 1200x800
		// when nothing was saved yet.
		w.Resize(fyne.NewSize(float32(c.windowWidth), float32(c.windowHeight)))
		if c.windowPositionSet && !c.windowMaximized &&
			positionOnScreen(w, c.windowX, c.windowY, c.windowWidth, c.windowHeight) {
			// Position is meaningless while maximized; restore it
			// only for a normal window. RequestPosition defers
			// until the native window exists.
			setWindowPosition(w, c.windowX, c.windowY)
		}
		if c.windowMaximized || autostart {
			// The native viewport exists only after start, so
			// apply maximize / hide in OnStarted.
			a.Lifecycle().SetOnStarted(func() {
				if c.windowMaximized {
					setWindowMaximized(w, true)
				}
				if autostart {
					// Start collapsed: hide before the first
					// paint so a login launch never flashes
					// the window.
					w.Hide()
				}
			})
		}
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

	// Selection-action buttons.
	startBtn               *widget.Button
	stopBtn                *widget.Button
	verifyBtn              *widget.Button
	removeBtn              *widget.Button
	toolbarSep             *widget.Separator                  // shown only with a selection, between general and torrent actions
	rowHeight              int                                // M9: ui.rowHeight, default 32
	fontScale              float32                            // M19: ui.fontScale, default 14 (normal)
	showFilters            bool                               // M10: ui.showFilters, desktop default true, mobile false
	quitting               bool                               // M10: tray Quit set, so CloseIntercept does not re-hide
	filtersHolder          *fyne.Container                    // Max holder for the collapsible filters panel (mobile)
	filtersPanel           fyne.CanvasObject                  // VBox with filter row + search row (mobile)
	sidebarHolder          *fyne.Container                    // Max holder for the desktop filter sidebar (M12)
	sidebarPanel           fyne.CanvasObject                  // desktop filter sidebar (~240px)
	sidebarFilterButtons   map[model.Filter]*sidebarStatusRow // desktop sidebar status rows
	sidebarLocationBox     *fyne.Container                    // VBox of desktop sidebar location buttons (M13)
	sidebarScrollContent   *fyne.Container                    // Shared VBox in sidebarLocationScroll: Status section + Location section
	sidebarLocationScroll  *container.Scroll                  // Shared Scroll around the status+location sections (spacer sizing)
	sidebarLocationButtons []*sidebarLocationRow              // current desktop sidebar location rows
	sidebarLocationsSig    string                             // last rebuilt location list signature
	locationsTree          bool                               // sidebar locations shown as a tree (ui.locationsTree)
	locationTreeCollapsed  map[string]bool                    // collapsed tree node paths, normalized (ui.locationTreeCollapsed)
	sidebarGroupBox        *fyne.Container                    // VBox of desktop sidebar group rows
	sidebarGroupButtons    []*sidebarGroupRow                 // current desktop sidebar group rows
	sidebarGroupsSig       string                             // last rebuilt group list signature
	windowWidth            int                                // restored desktop window width (1200 default)
	windowHeight           int                                // restored desktop window height (800 default)
	windowX                int                                // restored desktop window top-left X
	windowY                int                                // restored desktop window top-left Y
	windowPositionSet      bool                               // a window position was saved
	windowMaximized        bool                               // restore maximized on startup
	rootContent            fyne.CanvasObject                  // desktop root content; Size() is the window size on save
	// Bandwidth groups (group-get cache, see generaledit.go).
	groups            []model.BandwidthGroup
	selectedGroup     string // group shown in the Groups editor ("" = none selected)
	suppressGroupEdit bool
	detailsTab        int                // active details tab: 0 General, 1 Settings, 2 Peers, 3 Files, 4 Trackers
	detailsTabs       *container.AppTabs // desktop details tabs (nil on mobile)
	detailsPane       fyne.CanvasObject  // desktop details pane (header + tabs); hidden with no selection
	detailsSplit      *detailsSplit      // custom vertical split above the details pane (draggable height)
	sidebarSearch     *widget.Entry      // desktop sidebar search entry
	mobileSearch      *widget.Entry      // mobile filters-panel search entry
	mainSplit         *container.Split   // M13: resizable sidebar/table HSplit
	freeSpaceLabel    *widget.Label      // M10: bottom status bar free-space label (desktop)
	serverDownloadDir string             // M19: last known server downloadDir, for shortening sidebar locations
	mobileConnected   bool               // mobile status bar: last poll succeeded
	mobileFreeSpace   string             // mobile status bar: formatted free space ("" when unknown)

	// M8: server profiles, timeout and path mappings.
	profiles       []ServerProfile
	activeProfile  string
	timeoutSeconds int
	pathMappings   []PathMapping

	// M5: column visibility, filter/location selects, appearance.
	visibleColumns []string
	columnWidths   map[string]int // M7: column ID -> width in px (ui.columnWidths)
	// Header grip drag, driven by MouseDown/MouseMoved/MouseUp on the
	// header cell (the Table's full-size dividerLayer clip always wins
	// the Draggable hit test, so a Draggable grip never fires). Empty
	// headerDragCol = no drag in progress.
	headerDragCol        string
	headerDragStartX     float32
	headerDragLastX      float32
	headerDragStartWidth int
	themeVariant         string
	language             string // M6: ui.language ("en"/"ru"), set in loadSettings
	filterSelect         *widget.Select
	locationSelect       *widget.Select
	mobileFilterSelect   *widget.Select
	mobileLocationSelect *widget.Select
	mobileGroupSelect    *widget.Select
	mobileSortSelect     *widget.Select // Android only: no column headers to sort by
	mobileSortDesc       *widget.Check  // Android only: descending toggle for mobileSortSelect
	pollCount            int
	// pollFailures counts consecutive failed polls (reset on success
	// and on profile switch). Atomic because pollOnce runs on the
	// pollLoop goroutine while applyProfile runs on the UI goroutine.
	pollFailures atomic.Int32
	// seenComplete holds ids already observed seeding/waiting-to-seed.
	// A completion notifies only the first time an id leaves the
	// un-seen state (see freshCompletions in notify.go); the set is
	// dropped on disconnect / profile switch, like the store.
	seenComplete        map[int64]bool
	wantFullFetch       atomic.Bool
	locationFetchFailed bool
	serverVersion       string
	serverRPCVersion    int

	// Mobile UI (see mobile.go).
	mobileList      *widget.List
	mobileRoot      fyne.CanvasObject // list view, restored by detail Back
	mobileCards     map[fyne.CanvasObject]*mobileCard
	mobileDetailGen atomic.Int64

	// Selected torrent, tracked by id (see selection.go): selectedIDs
	// is the multi-select set (Ctrl toggles, Shift selects a range
	// from anchorID in current view order); selectedID is the
	// primary (most recently clicked) torrent for details / context
	// menu, and selectedRow is its derived current view row.
	selectedID       int64
	selectedRow      int
	hasSelection     bool
	selectedIDs      map[int64]bool
	anchorID         int64
	pendingModifiers fyne.KeyModifier
	// contextClick marks the transient inside the overlay's secondary
	// (right) MouseDown: Table.Tapped fires OnUnselected/OnSelected
	// synchronously. When the clicked torrent is already part of a
	// multi-selection, the set is kept (only the primary moves) so
	// the context menu acts on the whole group.
	contextClick bool
	// hotkeys holds the current binding per hotkey action id,
	// defaulting to hotkeyDefaults when nothing is saved.
	hotkeys map[string]hotkeyBinding
	// deselectPending marks the transient inside Table.Select:
	// OnUnselected empties the set before OnSelected refills it, and
	// hiding the details pane for that instant would hand the table
	// the full height, letting its Scroll clamp the offset up by
	// roughly a viewport before OnSelected shows the pane again.
	// updateSelectionButtons leaves the pane alone while set.
	deselectPending bool
	// lastHoverAt is set by the overlay's MouseIn/MouseMoved/MouseDown. OnHighlighted
	// uses it to tell a mouse hover (just stamped, fires
	// OnHighlighted via Table.MouseMoved) from a keyboard arrow
	// (stale), so only arrows move the whole-row selection.
	lastHoverAt time.Time

	// M3 details pane (see details.go).
	detailGen        atomic.Int64 // generation; stale detail fetches are discarded
	generalLabel     *widget.Label
	generalHolder    *fyne.Container
	prioritySelect   *widget.Select
	suppressPriority bool
	// General-tab per-torrent editors (see generaledit.go); built once
	// in buildDetailsPane and prefilled on every details load.
	genDownloadLimitEntry   *widget.Entry
	genDownloadLimitEnabled *widget.Check
	genUploadLimitEntry     *widget.Entry
	genUploadLimitEnabled   *widget.Check
	genSeedRatioEntry       *widget.Entry
	genSeedRatioMode        *widget.Select
	genSeedIdleEntry        *widget.Entry
	genSeedIdleMode         *widget.Select
	genPeerLimitEntry       *widget.Entry
	genHonorsSessionLimits  *widget.Check
	genSequentialDownload   *widget.Check
	genGroupSelect          *widget.Select // torrent group: "(No group)" sentinel + known group names
	genLabelsEntry          *widget.Entry
	suppressGeneralEdit     bool
	generalEditControls     []fyne.CanvasObject
	// Groups editor (Settings tab, below the torrent editor).
	groupSelect       *widget.Select
	groupDownEntry    *widget.Entry
	groupDownEnabled  *widget.Check
	groupUpEntry      *widget.Entry
	groupUpEnabled    *widget.Check
	groupHonors       *widget.Check
	groupNewNameEntry *widget.Entry
	groupCreateBtn    *widget.Button
	peerTable         *widget.Table
	fileTable         *widget.Table
	fileTreeHolder    *fyne.Container // wraps fileTable so it can be rebuilt on file load
	trackerTable      *widget.Table
	detailPeers       []model.Peer
	detailFiles       *model.TorrentFiles
	detailTrackers    []model.Tracker
	detailGeneral     *model.GeneralInfo
	selectedFilePath  string    // full daemon-relative path of the selected file in the file tree
	addState          *addState // pending list of the open Add dialog (nil when closed)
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
		selectedIDs: make(map[int64]bool),
		selectedRow: -1,
		fontScale:   14,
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
	interval := p.IntWithFallback(prefInterval, defaultIntervalForDevice())
	if interval < 1 {
		interval = defaultIntervalForDevice()
	}
	c.interval = time.Duration(interval) * time.Second
	c.timeoutSeconds = p.IntWithFallback(prefTimeoutSeconds, 30)
	if c.timeoutSeconds < 1 {
		c.timeoutSeconds = 30
	}
	// M8 profiles: seed from legacy rpc.url on first run, otherwise
	// load rpc.profiles / rpc.activeProfile.
	c.profiles = parseProfiles(p.String(prefProfiles))
	if len(c.profiles) == 0 {
		if legacy := p.String(prefRPCURL); legacy != "" {
			c.profiles = []ServerProfile{profileFromLegacyURL(legacy)}
		} else {
			c.profiles = []ServerProfile{defaultProfile()}
		}
		p.SetString(prefProfiles, encodeProfiles(c.profiles))
	}
	c.activeProfile = p.StringWithFallback(prefActiveProfile, c.profiles[0].Name)
	if _, ok := findProfile(c.profiles, c.activeProfile); !ok {
		c.activeProfile = c.profiles[0].Name
		p.SetString(prefActiveProfile, c.activeProfile)
	}
	prof, ok := findProfile(c.profiles, c.activeProfile)
	if !ok {
		prof = defaultProfile()
	}
	c.client = rpc.NewClientWithOptions(profileURL(prof), prof.Username, prof.Password, time.Duration(c.timeoutSeconds)*time.Second, proxyURLForProfile(prof))
	c.pathMappings = parsePathMappings(p.String(prefPathMappings))
	c.language = i18n.Normalize(p.StringWithFallback(prefLanguage, i18n.LangEnglish))
	i18n.SetLanguage(c.language)
	// Restore saved font scale before applying the theme, so the
	// scaled theme is in effect from the first window content.
	switch fontScale := p.IntWithFallback(prefFontScale, 14); fontScale {
	case 12, 14, 16, 18:
		c.fontScale = float32(fontScale)
	default:
		c.fontScale = 14
	}
	// Restore saved theme before first window content, and saved
	// desktop column visibility (all columns when none saved).
	c.themeVariant = normalizeThemeVariant(p.StringWithFallback(prefThemeVariant, themeVariantDark))
	applyThemeScaled(c.app, c.themeVariant, c.fontScale)
	c.visibleColumns = parseVisibleColumns(p.String(prefVisibleColumns))
	c.columnWidths = parseColumnWidths(p.String(prefColumnWidths))
	c.rowHeight = p.IntWithFallback(prefRowHeight, 32)
	if !isAllowedRowHeight(c.rowHeight) {
		c.rowHeight = 32
	}
	c.showFilters = p.BoolWithFallback(prefShowFilters, defaultShowFilters(c.isMobile))
	// Restore the desktop window size; Fyne's Window has no size
	// getter, so the size is saved from the root content's Size()
	// on close (saveWindowSize). Implausible values fall back to
	// the default 1200x800.
	c.windowWidth = p.IntWithFallback(prefWindowWidth, 1200)
	if c.windowWidth < 400 {
		c.windowWidth = 1200
	}
	c.windowHeight = p.IntWithFallback(prefWindowHeight, 800)
	if c.windowHeight < 300 {
		c.windowHeight = 800
	}
	c.windowPositionSet = p.BoolWithFallback(prefWindowPosition, false)
	c.windowX = p.IntWithFallback(prefWindowX, 0)
	c.windowY = p.IntWithFallback(prefWindowY, 0)
	c.windowMaximized = p.BoolWithFallback(prefWindowMaximized, false)
	// Restore the main-grid sort (field + direction). Out-of-range
	// saved values fall back to the store default (name, ascending).
	if c.store != nil {
		if field := p.IntWithFallback(prefSortField, int(model.SortByName)); field >= int(model.SortByName) && field <= int(model.SortByDownloadDir) {
			c.store.SetSort(model.SortField(field), p.BoolWithFallback(prefSortDesc, false))
		}
	}
	c.hotkeys = loadHotkeys(p.String(prefHotkeys))
	c.locationsTree = p.BoolWithFallback(prefLocationsTree, false)
	c.locationTreeCollapsed = map[string]bool{}
	if raw := p.String(prefLocationTreeCollapsed); raw != "" {
		var collapsed map[string]bool
		if err := json.Unmarshal([]byte(raw), &collapsed); err == nil && collapsed != nil {
			for path := range collapsed {
				c.locationTreeCollapsed[model.NormalizeDirPath(path)] = true
			}
		}
	}
}

// setSort applies a main-grid sort and persists it, so the column
// and direction survive a restart. Every sort change (desktop header
// click, mobile filter block) goes through here.
func (c *controller) setSort(field model.SortField, desc bool) {
	c.store.SetSort(field, desc)
	if c.app != nil {
		c.app.Preferences().SetInt(prefSortField, int(field))
		c.app.Preferences().SetBool(prefSortDesc, desc)
	}
}

// clearDetailsPane drops the selected torrent's cached detail data
// (peers/files/trackers/general) and restores the "no torrent
// selected" placeholder. Callers clear the selection first; a no-op
// for any pane part not yet built.
func (c *controller) clearDetailsPane() {
	c.detailPeers = nil
	c.detailFiles = nil
	c.detailTrackers = nil
	c.detailGeneral = nil
	c.selectedFilePath = ""
	if c.generalLabel != nil {
		c.generalLabel.SetText(i18n.T(i18n.KeyLabelNoTorrentSelected))
	}
	if c.generalHolder != nil && c.generalLabel != nil {
		c.generalHolder.RemoveAll()
		c.generalHolder.Add(c.generalLabel)
		c.generalHolder.Refresh()
	}
	if c.prioritySelect != nil {
		c.suppressPriority = true
		c.prioritySelect.SetSelected(i18n.T(i18n.KeyPriorityNormal))
		c.suppressPriority = false
	}
	c.setGeneralEditorEnabled(false)
	if c.peerTable != nil {
		c.peerTable.Refresh()
	}
	if c.trackerTable != nil {
		c.trackerTable.Refresh()
	}
	// Rebuilds the file table from (now nil) detailFiles, clearing
	// the selected file too; a no-op before the details pane exists.
	c.refreshFileTree()
}

// applyProfile switches to prof: disconnect from the old server,
// clear every piece of old-server state (main grid, details pane,
// filters, search, status), and only then point the RPC client at
// the new profile and request a refresh. Bumping gen/detailGen
// first discards in-flight polls/details from the old server, so
// they cannot repopulate the cleared grids after the switch.
func (c *controller) applyProfile(prof ServerProfile) {
	prof = normalizeProfile(prof)
	c.activeProfile = prof.Name

	c.gen.Add(1)
	c.detailGen.Add(1)
	c.mobileDetailGen.Add(1)
	if c.store != nil {
		c.store.Reset()
	}
	c.clearMultiSelection()
	c.clearDetailsPane()
	if c.statusLabel != nil {
		if c.isMobile {
			c.statusLabel.SetText(mobileStatusLine(false, 0, 0, ""))
		} else {
			c.statusLabel.SetText(i18n.T(i18n.KeyLabelStarting))
		}
	}
	if c.freeSpaceLabel != nil {
		c.freeSpaceLabel.SetText(i18n.T(i18n.KeyLabelFreeSpaceUnavailable))
	}
	// Search entries: clearing them fires OnChanged, which re-sets
	// the (already reset) query and refreshes the grid. Guard on
	// non-empty so a fresh UI is not churned.
	if c.sidebarSearch != nil && c.sidebarSearch.Text != "" {
		c.sidebarSearch.SetText("")
	}
	if c.mobileSearch != nil && c.mobileSearch.Text != "" {
		c.mobileSearch.SetText("")
	}
	// Filter/location controls derive from the reset store: rebuild
	// them now (all-zero counts, "All") instead of waiting for the
	// first poll of the new server.
	if c.store != nil {
		c.refreshFilterSelects()
	}
	if c.table != nil {
		c.resetTableScroll()
		c.table.Refresh()
	}
	if c.mobileList != nil {
		c.mobileList.UnselectAll()
		c.mobileList.Refresh()
	}
	// Server-derived metadata from the old server.
	c.serverVersion = ""
	c.serverRPCVersion = 0
	c.serverDownloadDir = ""
	c.locationFetchFailed = false
	c.pollCount = 0
	c.pollFailures.Store(0)
	c.seenComplete = nil
	c.mobileConnected = false
	c.mobileFreeSpace = ""

	// Connect to the new profile last.
	c.mu.Lock()
	c.client = rpc.NewClientWithOptions(profileURL(prof), prof.Username, prof.Password, time.Duration(c.timeoutSeconds)*time.Second, proxyURLForProfile(prof))
	c.mu.Unlock()
	c.requestRefresh()
}

// saveProfileAndSettings persists prof (replacing a same-name profile or
// appending), sets it active, and reloads the client.
func (c *controller) saveProfileAndSettings(prof ServerProfile, interval, timeoutSeconds int) {
	prof = normalizeProfile(prof)
	if prof.Name == "" {
		prof.Name = defaultProfileName
	}
	found := false
	for i := range c.profiles {
		if c.profiles[i].Name == prof.Name {
			c.profiles[i] = prof
			found = true
			break
		}
	}
	if !found {
		c.profiles = append(c.profiles, prof)
	}
	p := c.app.Preferences()
	p.SetString(prefProfiles, encodeProfiles(c.profiles))
	p.SetString(prefActiveProfile, prof.Name)
	c.activeProfile = prof.Name
	if timeoutSeconds >= 1 {
		c.timeoutSeconds = timeoutSeconds
		p.SetInt(prefTimeoutSeconds, timeoutSeconds)
	}
	if interval >= 1 {
		p.SetInt(prefInterval, interval)
		c.mu.Lock()
		c.interval = time.Duration(interval) * time.Second
		c.mu.Unlock()
	}
	c.applyProfile(prof)
}

// savePathMappings persists the path mappings.
func (c *controller) savePathMappings(mappings []PathMapping) {
	c.pathMappings = mappings
	c.app.Preferences().SetString(prefPathMappings, encodePathMappings(mappings))
}

func (c *controller) build() fyne.CanvasObject {
	c.statusLabel = widget.NewLabel(i18n.T(i18n.KeyLabelStarting))
	c.statusLabel.Truncation = fyne.TextTruncateEllipsis

	// M9: split toolbar into selected-torrent actions and general
	// tasks, with a separator between the groups. Selection actions
	// are disabled until a torrent is selected. M13: Filters is the
	// leftmost hamburger button, there is no Refresh button (poll
	// loop only), and Connection/Server/Appearance/About are
	// replaced by a single Settings button (tabbed dialog).
	c.startBtn = widget.NewButtonWithIcon(i18n.T(i18n.KeyStart), theme.MediaPlayIcon(), c.startSelected)
	c.stopBtn = widget.NewButtonWithIcon(i18n.T(i18n.KeyStop), theme.MediaStopIcon(), c.stopSelected)
	c.verifyBtn = widget.NewButtonWithIcon(i18n.T(i18n.KeyVerify), theme.ViewRefreshIcon(), c.verifySelected)
	c.removeBtn = widget.NewButtonWithIcon(i18n.T(i18n.KeyRemove), theme.DeleteIcon(), c.removeSelected)
	c.toolbarSep = widget.NewSeparator()
	c.updateSelectionButtons()
	// Order: Filters, Add, Settings, then — only when a torrent is
	// selected — a separator and the torrent actions (Start, Stop,
	// Verify, Remove). The separator and actions are hidden until
	// a selection exists (see updateSelectionButtons).
	toolbar := container.NewHBox(
		widget.NewButtonWithIcon(i18n.T(i18n.KeyLabelFilters), theme.MenuIcon(), c.toggleShowFilters),
		widget.NewButtonWithIcon(i18n.T(i18n.KeyAddTorrent), theme.ContentAddIcon(), c.showAddTorrent),
		widget.NewButtonWithIcon(i18n.T(i18n.KeySettings), theme.SettingsIcon(), c.showSettings),
		c.toolbarSep,
		c.startBtn, c.stopBtn, c.verifyBtn, c.removeBtn,
	)
	toolbar.Resize(fyne.NewSize(0, 36))

	c.table = c.buildTable()            // build first: SetSelected below fires callbacks that use c.table
	detailsPane := c.buildDetailsPane() // before pollLoop: tables must exist for refreshPeersTrackers
	c.tableHolder = container.NewMax(makeTableWithOverlayForRowHeight(c, c.table))

	// M12/M13: desktop filter sidebar (status buttons + scrollable
	// location buttons + search) replaces the old top filtersPanel.
	// Mobile keeps its dropdown filtersPanel (buildMobile).
	// filterSelect/locationSelect are no longer created on desktop.
	c.sidebarPanel = c.buildFilterSidebar()
	c.sidebarHolder = container.NewMax()
	if c.showFilters {
		c.sidebarHolder.Add(c.sidebarPanel)
	}
	// M13: resizable sidebar via HSplit; offset 0.2 (~240px at the
	// 1200px window) when shown, 0 when hidden (empty holder).
	c.mainSplit = container.NewHSplit(c.sidebarHolder, c.tableHolder)
	if c.showFilters {
		c.mainSplit.Offset = 0.2
	} else {
		c.mainSplit.Offset = 0
	}

	c.freeSpaceLabel = widget.NewLabel(i18n.T(i18n.KeyLabelFreeSpaceUnavailable))
	// Bottom status bar: statusLabel as centre (expanding) and
	// freeSpaceLabel as right (fixed). statusLabel gets the
	// remaining width and truncates with ellipsis only when too long.
	statusBar := fyne.NewContainerWithLayout(fixedHeightLayout{height: 24},
		container.NewBorder(nil, nil, nil, c.freeSpaceLabel, c.statusLabel))

	// The details pane sits below the table in a VSplit: the divider
	// is draggable, so the whole details block can be made taller or
	// shorter (ui.detailsOffset, ~340px by default on the default
	// 800px window). With no torrent selected the pane is hidden
	// (updateSelectionButtons) and the table uses the full height.
	// The table is wrapped in a Max holder so rebuildTable can swap
	// in a new table. M9: the header is the Table's built-in sticky
	// header row, so no separate header bar above the table. The
	// sidebar is shown/hidden by toggleShowFilters via mainSplit.
	c.detailsSplit = newDetailsSplit(c.mainSplit, detailsPane)
	c.detailsSplit.SetOffset(c.detailsSplitOffset())
	detailsPane.Hide() // no selection yet; updateSelectionButtons shows it on select
	c.detailsSplit.Refresh()

	go c.pollLoop()
	c.rootContent = container.NewBorder(
		toolbar,
		statusBar, nil, nil,
		c.detailsSplit.Container())
	return c.rootContent
}

// saveWindowSize persists the current window size from the root
// content's Size() (Fyne's Window interface has no size getter),
// plus position and maximized state when the GLFW window is
// available. Called on window close / tray quit, like
// saveDetailsOffset.
func (c *controller) saveWindowSize() {
	if c.rootContent == nil || c.app == nil {
		return
	}
	maximized, _ := windowMaximized(c.window)
	if c.window != nil {
		if maximized {
			// Maximized: keep the last normal size/position so a
			// restore after un-maximizing lands on the real
			// window, not on the full-screen rect.
			c.app.Preferences().SetBool(prefWindowMaximized, true)
			return
		}
		c.app.Preferences().SetBool(prefWindowMaximized, false)
	}
	size := c.rootContent.Size()
	if size.Width >= 200 && size.Height >= 200 {
		c.app.Preferences().SetInt(prefWindowWidth, int(size.Width))
		c.app.Preferences().SetInt(prefWindowHeight, int(size.Height))
	}
	if c.window != nil {
		if minimized, ok := windowMinimized(c.window); ok && minimized {
			// Minimized: keep the last normal position instead
			// of saving the -32000/-32000 sentinel.
			return
		}
		if x, y, ok := windowPosition(c.window); ok &&
			positionOnScreen(c.window, x, y, int(size.Width), int(size.Height)) {
			c.app.Preferences().SetInt(prefWindowX, x)
			c.app.Preferences().SetInt(prefWindowY, y)
			c.app.Preferences().SetBool(prefWindowPosition, true)
		}
	}
}

// defaultDetailsOffset is the VSplit fraction for the details pane:
// 1.0 means the pane is at its minimum size, so 0.54 leaves ~46% of
// the centre area (~340px in the default 800px window) to the pane.
const defaultDetailsOffset = 0.54

// detailsSplitOffset returns the persisted details-pane split
// fraction, falling back to defaultDetailsOffset when unset or
// implausible.
func (c *controller) detailsSplitOffset() float64 {
	if c.app == nil {
		return defaultDetailsOffset
	}
	offset := c.app.Preferences().FloatWithFallback(prefDetailsOffset, defaultDetailsOffset)
	if offset < 0.2 || offset > 0.9 {
		return defaultDetailsOffset
	}
	return offset
}

// saveDetailsOffset persists the current details-pane split fraction
// (called on window close / tray quit; the divider drag itself has
// no release callback).
func (c *controller) saveDetailsOffset() {
	if c.detailsSplit != nil && c.app != nil {
		c.app.Preferences().SetFloat(prefDetailsOffset, c.detailsSplit.Offset)
	}
}

// toggleShowFilters toggles the filters panel, persisting
// ui.showFilters. Desktop toggles the left sidebar; mobile toggles
// the dropdown filtersPanel.
func (c *controller) toggleShowFilters() {
	c.showFilters = !c.showFilters
	c.app.Preferences().SetBool(prefShowFilters, c.showFilters)
	if c.isMobile {
		if c.filtersHolder == nil || c.filtersPanel == nil {
			return
		}
		c.filtersHolder.RemoveAll()
		if c.showFilters {
			c.filtersHolder.Add(c.filtersPanel)
		}
		c.filtersHolder.Refresh()
		return
	}
	if c.sidebarHolder == nil || c.sidebarPanel == nil {
		return
	}
	c.sidebarHolder.RemoveAll()
	if c.showFilters {
		c.sidebarHolder.Add(c.sidebarPanel)
	}
	c.sidebarHolder.Refresh()
	if c.mainSplit != nil {
		if c.showFilters {
			c.mainSplit.Offset = 0.2
		} else {
			c.mainSplit.Offset = 0
		}
		c.mainSplit.Refresh()
	}
}

// updateSelectionButtons shows the separator and the selected-torrent
// toolbar actions (Start/Stop/Verify/Remove) only when a torrent is
// selected; with no selection the toolbar is just Filters/Add/Settings.
func (c *controller) updateSelectionButtons() {
	for _, b := range []*widget.Button{c.startBtn, c.stopBtn, c.verifyBtn, c.removeBtn} {
		if b == nil {
			continue
		}
		if c.hasSelection {
			b.Show()
			b.Enable()
		} else {
			b.Hide()
		}
	}
	if c.toolbarSep != nil {
		if c.hasSelection {
			c.toolbarSep.Show()
		} else {
			c.toolbarSep.Hide()
		}
	}
	// The details pane is only meaningful with a selection: show it
	// on select, hide it (table takes the full height) on deselect.
	// A plain Select fires OnUnselected then OnSelected back to
	// back; hiding in between would resize the table and re-clamp
	// its scroll offset, so the hide is deferred until a real
	// deselect (clearMultiSelection) or the next OnSelected.
	if c.detailsPane != nil && !(c.deselectPending && !c.hasSelection) {
		if c.hasSelection {
			c.detailsPane.Show()
		} else {
			c.detailsPane.Hide()
		}
		if c.detailsSplit != nil {
			c.detailsSplit.Refresh()
		}
	}
}

// resetTableScroll scrolls the main table back to the top. Filter,
// location, search and sort changes replace the view, so a stale
// scroll offset could leave the grid looking empty (scrolled past
// the end of a now-shorter list).
func (c *controller) resetTableScroll() {
	if c.table != nil {
		c.table.ScrollToTop()
	}
}

func (c *controller) buildTable() *widget.Table {
	defs := columnDefsForVisible(c.visibleColumns)
	table := widget.NewTable(
		func() (int, int) { return c.store.ViewLen(), len(defs) },
		func() fyne.CanvasObject { return newTorrentCell() },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			cell, ok := obj.(*torrentCell)
			if !ok || id.Col < 0 || id.Col >= len(defs) {
				return
			}
			// Remember the previous state so Refresh is only
			// called for objects that actually changed: most
			// columns (name, status, progress) are static
			// between polls, and re-marking every text dirty
			// made the GL painter regenerate hundreds of
			// textures per poll, starving input.
			prevText, prevColor, prevStyle := cell.text.Text, cell.text.Color, cell.text.TextStyle
			prevIcon := ""
			if cell.icon != nil {
				prevIcon = cell.icon.Text
			}
			prevBG := cell.bg.FillColor
			t, ok := c.store.TorrentAt(id.Row)
			if !ok {
				cell.text.Text = ""
				cell.showProgress = false
				cell.progress = 0
				cell.progressFull = ""
				cell.showIcon = false
				if cell.icon != nil {
					cell.icon.Text = ""
				}
				cell.text.Color = headerTextColor()
				cell.text.TextStyle = fyne.TextStyle{}
				hideProgressText2(cell.text2)
				if cell.Size().Width > 0 {
					cell.layoutProgressBar(cell.Size())
				}
				if cell.text.Text != prevText || !colorEq(cell.text.Color, prevColor) || cell.text.TextStyle != prevStyle {
					cell.text.Refresh()
				}
				if cell.icon != nil && cell.icon.Text != prevIcon {
					cell.icon.Refresh()
				}
				cell.bg.FillColor = rowBackgroundColor(id.Row)
				if !colorEq(cell.bg.FillColor, prevBG) {
					cell.bg.Refresh()
				}
				return
			}
			if defs[id.Col].ID == colIDName {
				// Icon goes in the cell's fixed-width slot (x=4,
				// 20px) and the name starts at x=28, so reserve
				// 28px of the column width for truncation.
				cell.showIcon = true
				if cell.icon != nil {
					cell.icon.Text = statusIcon(t)
				}
				cell.text.Text = truncateToWidth(truncate(t.Name, 80), c.columnWidthFor(defs[id.Col])-28)
			} else {
				cell.showIcon = false
				if cell.icon != nil {
					cell.icon.Text = ""
				}
				cell.text.Text = truncateToWidth(defs[id.Col].cellText(t), c.columnWidthFor(defs[id.Col])-8)
			}
			if defs[id.Col].ID == colIDProgress {
				cell.showProgress = true
				cell.progress = t.Progress()
				cell.progressFull = cell.text.Text
				cell.text.Color = headerTextColor()
				cell.text.TextStyle = fyne.TextStyle{Bold: true}
				// Fyne lays cells out before updating them and
				// only re-lays them out on resize, so position
				// the split percent here, not only in Layout.
				cell.applyProgressText()
			} else {
				cell.showProgress = false
				cell.progress = 0
				cell.progressFull = ""
				cell.text.Color = headerTextColor()
				cell.text.TextStyle = fyne.TextStyle{}
				hideProgressText2(cell.text2)
			}
			if defs[id.Col].ID != colIDProgress &&
				(cell.text.Text != prevText || !colorEq(cell.text.Color, prevColor) || cell.text.TextStyle != prevStyle) {
				cell.text.Refresh()
			}
			if cell.icon != nil && cell.icon.Text != prevIcon {
				cell.icon.Refresh()
			}
			if c.selectedIDs[t.ID] {
				cell.bg.FillColor = selectedRowColor()
			} else {
				cell.bg.FillColor = rowBackgroundColor(id.Row)
			}
			if !colorEq(cell.bg.FillColor, prevBG) {
				cell.bg.Refresh()
			}
		},
	)
	// M9/M10: built-in sticky header row. Header cells are headerCell
	// containers: a sort button plus a 16px HResize grip for resizing.
	table.ShowHeaderRow = true
	table.ShowHeaderColumn = false
	table.CreateHeader = func() fyne.CanvasObject { return newHeaderCell(c) }
	table.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		hc, ok := template.(*headerCell)
		if !ok || id.Row != -1 || id.Col < 0 || id.Col >= len(defs) {
			return
		}
		def := defs[id.Col]
		text := def.Title()
		sortable := false
		if field, ok := sortFieldForColumn(def.ID); ok {
			sortable = true
			if c.store.SortField() == field {
				if c.store.SortDesc() {
					text += " ↓"
				} else {
					text += " ↑"
				}
			}
		}
		hc.setHeader(def.ID, id.Col, text, sortable)
	}
	for i, def := range defs {
		table.SetColumnWidth(i, c.columnWidthFor(def))
	}
	if c.rowHeight <= 0 {
		c.rowHeight = 32
	}
	table.SetRowHeight(-1, float32(c.rowHeight))
	// refreshRowCells repaints one row's cells in place: selection
	// only changes the background, so a full table.Refresh (every
	// visible cell re-truncated) is wasteful on every click and
	// arrow move. RefreshItem still sweeps the visible cells
	// (cheap Move/Resize early-returns) but only re-runs UpdateCell
	// for the one cell asked for.
	refreshRowCells := func(row int) {
		for col := 0; col < len(defs); col++ {
			table.RefreshItem(widget.TableCellID{Row: row, Col: col})
		}
	}
	table.OnSelected = func(id widget.TableCellID) {
		if c.selectedIDs == nil {
			c.selectedIDs = make(map[int64]bool)
		}
		modifiers := c.pendingModifiers
		c.pendingModifiers = 0
		keep := c.contextClick
		c.contextClick = false
		t, ok := c.store.TorrentAt(id.Row)
		if !ok {
			return
		}
		if keep && len(c.selectedIDs) > 1 && c.selectedIDs[t.ID] {
			// Right-click on a member of a multi-selection:
			// keep the group, only move the primary (details
			// and menu anchor) to the clicked torrent.
			c.selectedID = t.ID
			c.selectedRow = id.Row
			c.hasSelection = true
			c.deselectPending = false
			c.updateSelectionButtons()
			refreshRowCells(id.Row)
			c.loadDetails(t.ID)
			return
		}
		c.anchorID = applyMultiSelect(c.selectedIDs, c.anchorID, t.ID, c.viewIDs(), modifiers)
		c.selectedID = t.ID
		c.selectedRow = id.Row
		c.hasSelection = len(c.selectedIDs) > 0
		c.deselectPending = false
		c.updateSelectionButtons()
		refreshRowCells(id.Row)
		c.loadDetails(t.ID)
	}
	// Table.TypedKey moves currentHighlight by cell and fires
	// OnHighlighted; selection only happens on Space. Promote a
	// keyboard highlight to a whole-row selection (via OnSelected,
	// which loads details): a highlight fired straight after a
	// mouse hover is the hover itself, and Left/Right keep the
	// same row, so both are skipped. Select does not re-fire
	// OnHighlighted, so there is no recursion.
	// The selection is driven through OnUnselected/OnSelected
	// directly instead of table.Select: TypedKey already
	// ScrollTo'd the highlight into view, and Select would
	// ScrollTo again — two full cell sweeps per arrow press.
	// The selection background comes from c.selectedIDs, not
	// the Table's internal selectedCell, so skipping Select
	// only leaves that marker stale until the next tap. The
	// previous row is looked up by primary id: a poll may have
	// re-sorted the view since it was selected.
	table.OnHighlighted = func(id widget.TableCellID) {
		if id.Row < 0 {
			return
		}
		if time.Since(c.lastHoverAt) <= 50*time.Millisecond {
			return
		}
		prevRow := c.primaryRow()
		if prevRow >= 0 && id.Row == prevRow {
			return
		}
		if prevRow >= 0 {
			if f := table.OnUnselected; f != nil {
				f(widget.TableCellID{Row: prevRow, Col: 0})
			}
		}
		if f := table.OnSelected; f != nil {
			f(id)
		}
	}
	table.OnUnselected = func(id widget.TableCellID) {
		if c.contextClick {
			// Right-click transient: OnSelected keeps a
			// multi-selection intact, so do not delete the
			// previous torrent from the set here.
			return
		}
		// Table.Select fires OnUnselected(previous) before
		// OnSelected(new). With Ctrl/Shift, applyUnselected leaves
		// the set alone so OnSelected can toggle/add a range
		// without losing the previous torrent; only a plain click
		// deletes the torrent here (and clears details when empty).
		var empty bool
		if t, ok := c.store.TorrentAt(id.Row); ok {
			empty = applyUnselected(c.selectedIDs, t.ID, c.pendingModifiers)
		} else {
			empty = len(c.selectedIDs) <= 1
		}
		if !empty {
			return
		}
		c.hasSelection = false
		c.selectedRow = -1
		// A following OnSelected (plain Select) refills the set; the
		// pane hide is deferred to clearMultiSelection so the table
		// keeps its height and scroll offset between the two.
		c.deselectPending = true
		c.updateSelectionButtons()
		c.setGeneralEditorEnabled(false)
		c.detailGen.Add(1) // discard in-flight detail fetches
		c.detailPeers = nil
		c.detailFiles = nil
		c.detailTrackers = nil
		c.detailGeneral = nil
		c.generalLabel.SetText(i18n.T(i18n.KeyLabelNoTorrentSelected))
		// Only the visible tab re-lays out; the hidden tabs
		// refresh on tab switch (OnSelected). Every plain
		// Select fires this before OnSelected, so refreshing
		// all three tables here rebuilt the file tree on
		// every click and arrow press for nothing.
		switch c.detailsTab {
		case 2:
			if c.peerTable != nil {
				c.peerTable.Refresh()
			}
		case 3:
			c.refreshFileTree()
		case 4:
			if c.trackerTable != nil {
				c.trackerTable.Refresh()
			}
		}
		refreshRowCells(id.Row)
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
	c.syncSelectedRow()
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

// runTorrentAction runs fn for every selected torrent (in view
// order, via selectedTorrentIDs) in a goroutine, then reports
// the first error / the count and requests a refresh. With a single
// selection it delegates to runTorrentActionByID to keep the
// single-name status message.
func (c *controller) runTorrentAction(action string, fn func(*rpc.Client, int64) error) {
	ids := c.selectedTorrentIDs()
	if len(ids) == 0 {
		t, ok := c.selectedTorrent()
		if !ok {
			dialog.ShowError(fmt.Errorf("%s", i18n.T(i18n.KeyLabelNoTorrentSelectedError)), c.window)
			return
		}
		c.runTorrentActionByID(action, t.ID, t.Name, fn)
		return
	}
	if len(ids) == 1 {
		if t, ok := c.selectedTorrent(); ok {
			c.runTorrentActionByID(action, t.ID, t.Name, fn)
			return
		}
	}
	go func() {
		var firstErr error
		succeeded := 0
		for _, id := range ids {
			if err := fn(c.currentClient(), id); err != nil {
				if firstErr == nil {
					firstErr = err
				}
			} else {
				succeeded++
			}
		}
		fyne.Do(func() {
			if firstErr != nil {
				c.statusLabel.SetText(fmt.Sprintf("%s failed: %v", action, firstErr))
				dialog.ShowError(firstErr, c.window)
			} else {
				c.statusLabel.SetText(fmt.Sprintf("%s: %d torrents", action, succeeded))
			}
			c.requestRefresh()
		})
	}()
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
	c.runTorrentActionByID(i18n.T(i18n.KeyStart), id, name, func(client *rpc.Client, id int64) error {
		return client.TorrentStart([]int64{id})
	})
}

func (c *controller) stopByID(id int64, name string) {
	c.runTorrentActionByID(i18n.T(i18n.KeyStop), id, name, func(client *rpc.Client, id int64) error {
		return client.TorrentStop([]int64{id})
	})
}

func (c *controller) verifyByID(id int64, name string) {
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("%s %q?", i18n.T(i18n.KeyVerify), truncate(name, 80))),
		widget.NewLabel(i18n.T(i18n.KeyLabelVerifyConfirmText)),
	)
	d := dialog.NewCustomConfirm(i18n.T(i18n.KeyDialogVerifyConfirm), i18n.T(i18n.KeyVerify), i18n.T(i18n.KeyLabelCancel), content, func(confirmed bool) {
		if !confirmed {
			return
		}
		c.runTorrentActionByID(i18n.T(i18n.KeyVerify), id, name, func(client *rpc.Client, id int64) error {
			return client.TorrentVerify([]int64{id})
		})
	}, c.window)
	c.showDialog(d, fyne.NewSize(0, 0))
}

func (c *controller) startSelected() {
	c.runTorrentAction(i18n.T(i18n.KeyStart), func(client *rpc.Client, id int64) error {
		return client.TorrentStart([]int64{id})
	})
}

func (c *controller) stopSelected() {
	c.runTorrentAction(i18n.T(i18n.KeyStop), func(client *rpc.Client, id int64) error {
		return client.TorrentStop([]int64{id})
	})
}

func (c *controller) verifySelected() {
	ids := c.selectedTorrentIDs()
	if len(ids) == 1 {
		if t, ok := c.selectedTorrent(); ok {
			c.verifyByID(t.ID, t.Name)
			return
		}
	}
	if len(ids) > 1 {
		content := container.NewVBox(
			widget.NewLabel(fmt.Sprintf("%s %d torrents?", i18n.T(i18n.KeyVerify), len(ids))),
			widget.NewLabel(i18n.T(i18n.KeyLabelVerifyConfirmText)),
		)
		d := dialog.NewCustomConfirm(i18n.T(i18n.KeyDialogVerifyConfirm), i18n.T(i18n.KeyVerify), i18n.T(i18n.KeyLabelCancel), content, func(confirmed bool) {
			if !confirmed {
				return
			}
			c.runTorrentAction(i18n.T(i18n.KeyVerify), func(client *rpc.Client, id int64) error {
				return client.TorrentVerify([]int64{id})
			})
		}, c.window)
		c.showDialog(d, fyne.NewSize(0, 0))
		return
	}
	c.runTorrentAction(i18n.T(i18n.KeyVerify), func(client *rpc.Client, id int64) error {
		return client.TorrentVerify([]int64{id})
	})
}

func (c *controller) removeSelected() {
	ids := c.selectedTorrentIDs()
	if len(ids) == 0 {
		t, ok := c.selectedTorrent()
		if !ok {
			dialog.ShowError(fmt.Errorf("%s", i18n.T(i18n.KeyLabelNoTorrentSelectedError)), c.window)
			return
		}
		c.removeByID(t.ID, t.Name)
		return
	}
	if len(ids) == 1 {
		if t, ok := c.selectedTorrent(); ok {
			c.removeByID(t.ID, t.Name)
			return
		}
	}
	c.removeByIDs(ids, false)
}

// removeSelectedWithData removes the selected torrents with their
// local data (Ctrl+Delete by default).
func (c *controller) removeSelectedWithData() {
	ids := c.selectedTorrentIDs()
	if len(ids) == 0 {
		c.removeSelected()
		return
	}
	if len(ids) == 1 {
		c.removeSelected()
		return
	}
	c.removeByIDs(ids, true)
}

// startAllTorrents / stopAllTorrents act on every torrent in the
// current (filtered) view.
func (c *controller) startAllTorrents() {
	c.runViewIDsAction(i18n.T(i18n.KeyLabelHotkeyStartAll), func(client *rpc.Client, ids []int64) error {
		return client.TorrentStart(ids)
	})
}

func (c *controller) stopAllTorrents() {
	c.runViewIDsAction(i18n.T(i18n.KeyLabelHotkeyStopAll), func(client *rpc.Client, ids []int64) error {
		return client.TorrentStop(ids)
	})
}

func (c *controller) runViewIDsAction(action string, fn func(*rpc.Client, []int64) error) {
	if c.store == nil {
		return
	}
	var ids []int64
	for _, t := range c.store.View() {
		ids = append(ids, t.ID)
	}
	if len(ids) == 0 {
		return
	}
	go func() {
		err := fn(c.currentClient(), ids)
		fyne.Do(func() {
			if c.statusLabel != nil {
				if err != nil {
					c.statusLabel.SetText(fmt.Sprintf("%s failed: %v", action, err))
				} else {
					c.statusLabel.SetText(fmt.Sprintf("%s: %d torrents", action, len(ids)))
				}
			}
			if err != nil {
				dialog.ShowError(err, c.window)
			}
			c.requestRefresh()
		})
	}()
}

// removeByIDs asks for confirmation, then removes all given torrents
// in a single RPC call. deleteLocal presets the delete-data check.
func (c *controller) removeByIDs(ids []int64, deleteLocal bool) {
	deleteCheck := widget.NewCheck(i18n.T(i18n.KeyLabelDeleteLocalData), nil)
	deleteCheck.SetChecked(deleteLocal)
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("%s %d torrents?", i18n.T(i18n.KeyRemove), len(ids))),
		widget.NewLabel(i18n.T(i18n.KeyLabelRemoveConfirmText)),
		deleteCheck,
	)
	d := dialog.NewCustomConfirm(i18n.T(i18n.KeyDialogRemoveConfirm), i18n.T(i18n.KeyRemove), i18n.T(i18n.KeyLabelCancel), content, func(confirmed bool) {
		if !confirmed {
			return
		}
		deleteLocal := deleteCheck.Checked
		go func() {
			err := c.currentClient().TorrentRemove(ids, deleteLocal)
			fyne.Do(func() {
				if err != nil {
					c.statusLabel.SetText(fmt.Sprintf("Remove failed: %v", err))
					dialog.ShowError(err, c.window)
				} else {
					c.statusLabel.SetText(fmt.Sprintf("Removed %d torrents", len(ids)))
				}
				c.requestRefresh()
			})
		}()
	}, c.window)
	c.showDialog(d, fyne.NewSize(0, 0))
}

// removeByID asks for confirmation, then removes one torrent.
func (c *controller) removeByID(id int64, name string) {
	deleteCheck := widget.NewCheck(i18n.T(i18n.KeyLabelDeleteLocalData), nil)
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("%s %q?", i18n.T(i18n.KeyRemove), truncate(name, 80))),
		widget.NewLabel(i18n.T(i18n.KeyLabelRemoveConfirmText)),
		deleteCheck,
	)
	d := dialog.NewCustomConfirm(i18n.T(i18n.KeyDialogRemoveConfirm), i18n.T(i18n.KeyRemove), i18n.T(i18n.KeyLabelCancel), content, func(confirmed bool) {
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
	}, c.window)
	c.showDialog(d, fyne.NewSize(0, 0))
}

// runIDsAction runs fn once with every selected torrent id (falling
// back to the primary selection), then reports and refreshes.
func (c *controller) runIDsAction(action string, fn func(*rpc.Client, []int64) error) {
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
	go func() {
		err := fn(c.currentClient(), ids)
		fyne.Do(func() {
			if c.statusLabel != nil {
				if err != nil {
					c.statusLabel.SetText(fmt.Sprintf("%s failed: %v", action, err))
				} else {
					c.statusLabel.SetText(fmt.Sprintf("%s: %d torrents", action, len(ids)))
				}
			}
			if err != nil {
				dialog.ShowError(err, c.window)
			}
			c.requestRefresh()
		})
	}()
}

func (c *controller) startNowSelected() {
	c.runIDsAction(i18n.T(i18n.KeyStartNow), func(client *rpc.Client, ids []int64) error {
		return client.TorrentStartNow(ids)
	})
}

func (c *controller) reannounceSelected() {
	c.runIDsAction(i18n.T(i18n.KeyReannounce), func(client *rpc.Client, ids []int64) error {
		return client.TorrentReannounce(ids)
	})
}

func (c *controller) queueMoveSelected(label, method string) {
	c.runIDsAction(label, func(client *rpc.Client, ids []int64) error {
		return client.QueueMove(method, ids)
	})
}

func (c *controller) requestRefresh() {
	// A manual refresh also refreshes downloadDir (full-info fetch).
	c.wantFullFetch.Store(true)
	select {
	case c.trigger <- struct{}{}:
	default:
	}
}

// nextPollInterval returns how long pollLoop waits after a poll: the
// configured interval while polls succeed, or a ramping backoff
// (reconnectBackoffs) after consecutive failures. A successful poll
// resets pollFailures, so the configured interval resumes at once.
func (c *controller) nextPollInterval() time.Duration {
	c.mu.Lock()
	interval := c.interval
	c.mu.Unlock()
	if interval <= 0 {
		interval = defaultInterval * time.Second
	}
	failures := c.pollFailures.Load()
	if failures < 0 {
		failures = 0
	}
	if int(failures) >= len(reconnectBackoffs) {
		return reconnectBackoffs[len(reconnectBackoffs)-1]
	}
	if backoff := reconnectBackoffs[failures]; backoff > 0 {
		return backoff
	}
	return interval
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
		// The trigger/stop cases wake immediately regardless of the
		// wait length, so a manual refresh is never delayed by the
		// reconnect backoff.
		select {
		case <-c.stop:
			return
		case <-c.trigger:
		case <-time.After(c.nextPollInterval()):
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

// onPollError handles a failed poll: the connection dropped, so the
// cached torrents, selection, details and server metadata belong to a
// connection that is gone. Drop them instead of leaving stale data
// on screen; the next successful poll repopulates everything, and
// resetting pollCount forces a full-info fetch (downloadDirs,
// session/free space) on that first poll back. Idempotent: once
// everything is already clear, only the status label is refreshed,
// so repeated failed polls do no extra work.
func (c *controller) onPollError(err error) {
	c.mobileConnected = false
	c.seenComplete = nil
	fyne.Do(func() {
		if c.statusLabel != nil {
			if c.isMobile {
				c.statusLabel.SetText(mobileStatusLine(false, 0, 0, ""))
			} else {
				c.statusLabel.SetText(fmt.Sprintf(i18n.T(i18n.KeyStatusDisconnected), err))
			}
		}
		if c.store != nil && c.store.Len() == 0 && !c.hasSelection && c.selectedFilePath == "" &&
			c.detailPeers == nil && c.detailFiles == nil && c.detailTrackers == nil && c.detailGeneral == nil &&
			c.serverVersion == "" && c.serverRPCVersion == 0 && c.serverDownloadDir == "" &&
			!c.locationFetchFailed && c.mobileFreeSpace == "" && c.pollCount == 0 {
			return
		}
		// Drop the table's own selectedCell too: Refresh() alone
		// keeps it, so a click on the same row index after the
		// reconnect would be a Table.Select early-return no-op and
		// load no details (same fix as onHeaderClick). UnselectAll
		// fires OnUnselected, which clears the details pane too.
		if c.table != nil {
			c.table.UnselectAll()
		}
		// Discard in-flight detail fetches from the old connection.
		c.detailGen.Add(1)
		c.mobileDetailGen.Add(1)
		if c.store != nil {
			c.store.Reset()
		}
		c.clearMultiSelection()
		c.updateSelectionButtons()
		c.clearDetailsPane()
		// Store.Reset cleared the query too; keep the search entries
		// in sync (their OnChanged re-sets the already-cleared query).
		if c.sidebarSearch != nil && c.sidebarSearch.Text != "" {
			c.sidebarSearch.SetText("")
		}
		if c.mobileSearch != nil && c.mobileSearch.Text != "" {
			c.mobileSearch.SetText("")
		}
		if c.freeSpaceLabel != nil {
			c.freeSpaceLabel.SetText(i18n.T(i18n.KeyLabelFreeSpaceUnavailable))
		}
		c.serverVersion = ""
		c.serverRPCVersion = 0
		c.serverDownloadDir = ""
		c.locationFetchFailed = false
		c.mobileFreeSpace = ""
		c.pollCount = 0
		if c.store != nil {
			c.refreshFilterSelects()
		}
		if c.table != nil {
			c.resetTableScroll()
			c.table.Refresh()
		}
		if c.mobileList != nil {
			c.mobileList.UnselectAll()
			c.mobileList.Refresh()
			// The mobile detail view is pushed over the list: go
			// back to the (now empty) list instead of leaving a
			// stale torrent's detail on screen.
			if c.isMobile && c.window != nil && c.mobileRoot != nil && c.window.Content() != c.mobileRoot {
				c.window.SetContent(c.mobileRoot)
			}
		}
	})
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
		c.pollFailures.Add(1)
		c.onPollError(err)
		return
	}
	c.pollFailures.Store(0)
	c.mobileConnected = true
	c.pollCount++
	// Manual GC (Run() set GOGC=-1): collect the previous poll's
	// transient snapshot in the background. One GC per poll keeps
	// the heap near the live set without the 2x headroom of the
	// default collector.
	go runtime.GC()
	// With GOGC=-1 the arena keeps idle spans for reuse, so
	// HeapSys (and the working set) stayed at the high-water mark
	// of startup + first polls even though HeapAlloc was flat.
	// Returning idle pages every 12 polls (~1 minute at the
	// desktop interval) keeps the working set near the live heap
	// instead of creeping up for hours.
	if c.pollCount%12 == 0 {
		debug.FreeOSMemory()
	}
	if os.Getenv("TRANSGUI_DEBUG_MEM") != "" && c.pollCount%12 == 0 {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		fmt.Fprintf(os.Stderr, "mem poll=%d HeapAlloc=%d MiB HeapSys=%d MiB HeapIdle=%d MiB HeapReleased=%d MiB HeapInuse=%d MiB NumGC=%d\n",
			c.pollCount, m.HeapAlloc>>20, m.HeapSys>>20, m.HeapIdle>>20, m.HeapReleased>>20, m.HeapInuse>>20, m.NumGC)
	}
	// Capture previous state before ApplySnapshot overwrites it, so
	// completion transitions (downloading -> seeding) can notify.
	prevByID := make(map[int64]model.Torrent, len(torrents))
	for _, t := range torrents {
		if prev, ok := c.store.GetByID(t.ID); ok {
			prevByID[t.ID] = prev
		}
	}
	diff := c.store.ApplySnapshot(torrents)
	completed := completedTorrents(torrents, prevByID)
	completed, c.seenComplete = freshCompletions(completed, torrents, c.seenComplete)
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
		if gen != c.gen.Load() {
			return // profile switched mid-full-fetch; drop old metadata
		}
		// Cache server version/rpc-version for the status bar, and
		// use the same session-get for free space (desktop only).
		if info, serr := client.SessionGet(); serr == nil {
			if gen != c.gen.Load() {
				return // profile switched during session-get
			}
			c.serverVersion = info.Version
			c.serverRPCVersion = info.RPCVersion
			c.serverDownloadDir = info.DownloadDir
			if c.isMobile && info.DownloadDir != "" {
				// Mobile has no free-space label: keep only the
				// formatted value for the compact status bar.
				if free, ferr := client.FreeSpace(info.DownloadDir); ferr == nil {
					c.mobileFreeSpace = formatBytes(free)
				}
			}
			if c.freeSpaceLabel != nil && info.DownloadDir != "" {
				if free, ferr := client.FreeSpace(info.DownloadDir); ferr == nil {
					freeText := fmt.Sprintf("%s: %s", i18n.T(i18n.KeyLabelFreeSpace), formatBytes(free))
					fyne.Do(func() {
						c.freeSpaceLabel.SetText(freeText)
					})
				} else {
					fyne.Do(func() {
						c.freeSpaceLabel.SetText(i18n.T(i18n.KeyLabelFreeSpaceUnavailable))
					})
				}
			} else if c.freeSpaceLabel != nil {
				fyne.Do(func() {
					c.freeSpaceLabel.SetText(i18n.T(i18n.KeyLabelFreeSpaceUnavailable))
				})
			}
		} else if c.freeSpaceLabel != nil {
			fyne.Do(func() {
				c.freeSpaceLabel.SetText(i18n.T(i18n.KeyLabelFreeSpaceUnavailable))
			})
		}
	}
	// Total speeds from the latest poll's instant rates, matching
	// the grid columns and the details pane.
	var totalDown, totalUp int64
	for _, t := range torrents {
		totalDown += t.DownSpeed
		totalUp += t.UpSpeed
	}
	fyne.Do(func() {
		for _, t := range completed {
			c.notifyCompletion(t)
		}
		if c.statusLabel != nil {
			if c.isMobile {
				// Compact bar for a phone: connection dot, speeds
				// by icon and free space only — no words.
				c.statusLabel.SetText(mobileStatusLine(true, totalDown, totalUp, c.mobileFreeSpace))
			} else {
				var msg string
				if c.serverVersion != "" {
					msg = fmt.Sprintf(i18n.T(i18n.KeyStatusConnectedServer),
						displayServerVersion(c.serverVersion), c.serverRPCVersion, formatSpeed(totalDown), formatSpeed(totalUp))
				} else {
					msg = fmt.Sprintf(i18n.T(i18n.KeyStatusConnected),
						c.store.Len(), diff.Added, diff.Updated, diff.Removed)
				}
				if c.locationFetchFailed {
					msg += " (location info unavailable)"
				}
				c.statusLabel.SetText(msg)
			}
		}
		c.refreshFilterSelects()
		// The snapshot may have re-sorted the view (e.g. by
		// progress); the id-based selection follows its torrents,
		// so only the derived row cache needs refreshing.
		c.syncSelectedRow()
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
// called on each successful poll for mobile selects and for the desktop
// sidebar (M12). Desktop no longer has filterSelect/locationSelect.
func (c *controller) refreshFilterSelects() {
	counts := c.store.FilterCounts()
	opts := filterOptions(counts)
	if c.mobileFilterSelect != nil {
		c.mobileFilterSelect.SetOptions(opts)
		c.mobileFilterSelect.SetSelected(filterOptionFor(c.store.Filter(), counts))
	}
	locCounts := c.store.LocationCounts()
	locOpts := locationOptions(locCounts, c.store.DownloadDirsKnown())
	if c.mobileLocationSelect != nil {
		c.refreshLocationSelect(c.mobileLocationSelect, locOpts)
	}
	if c.mobileGroupSelect != nil {
		c.refreshGroupSelect(c.mobileGroupSelect, groupOptions(c.store.GroupCounts()))
	}
	if !c.isMobile {
		c.refreshFilterSidebar()
	}
}

// refreshLocationSelect sets location options, resetting to "All
// locations" if the current location is no longer present.
func (c *controller) refreshLocationSelect(sel *widget.Select, opts []string) {
	if sel == nil {
		return
	}
	current := c.store.Location()
	want := i18n.T(i18n.KeyLabelAllLocations)
	if current != "" {
		for _, o := range opts {
			if locationFromOption(o) == current {
				want = o
				break
			}
		}
		if want == i18n.T(i18n.KeyLabelAllLocations) && current != "" {
			c.store.SetLocation("")
		}
	}
	sel.SetOptions(opts)
	sel.SetSelected(want)
}

// filterSelectOptions returns the plain (uncounted) filter options for
// initial select construction, in the fixed order.
func filterSelectOptions() []string {
	return []string{
		i18n.T(i18n.KeyFilterAll), i18n.T(i18n.KeyFilterActive),
		i18n.T(i18n.KeyFilterChecking), i18n.T(i18n.KeyFilterDownloading),
		i18n.T(i18n.KeyFilterCompleted), i18n.T(i18n.KeyFilterStopped),
		i18n.T(i18n.KeyFilterError), i18n.T(i18n.KeyStatusCheckWait),
		i18n.T(i18n.KeyStatusDownloadWait), i18n.T(i18n.KeyStatusSeedingWait),
	}
}

// mobileSortOptions returns sort labels for every sortable column,
// regardless of desktop column visibility: Android cards have no
// headers, so the filter block offers the full set instead.
func mobileSortOptions() []string {
	ids := make([]string, 0, len(allColumns))
	for _, def := range allColumns {
		ids = append(ids, def.ID)
	}
	return sortOptionsForVisible(ids)
}

// sortOptions returns the localized sort-field labels for the
// visible sortable columns only (M9), in canonical column order.
func sortOptions() []string {
	return sortOptionsForVisible(nil)
}

// sortOptionsForVisible returns sort labels for visibleColumns if
// non-empty, otherwise for the controller's current visible columns.
// It is a method-free helper so it can be used from tests with an
// explicit visible set; the controller variant is sortOptionsFor.
func sortOptionsForVisible(visible []string) []string {
	if len(visible) == 0 {
		visible = defaultVisibleColumns
	}
	opts := make([]string, 0, len(visible))
	for _, def := range columnDefsForVisible(visible) {
		if field, ok := sortFieldForColumn(def.ID); ok {
			opts = append(opts, sortFieldLabel(field))
		}
	}
	return opts
}

func (c *controller) sortOptionsFor() []string {
	if len(c.visibleColumns) == 0 {
		return sortOptionsForVisible(nil)
	}
	return sortOptionsForVisible(c.visibleColumns)
}

func sortFieldLabel(field model.SortField) string {
	switch field {
	case model.SortByID:
		return i18n.T(i18n.KeySortID)
	case model.SortByStatus:
		return i18n.T(i18n.KeySortStatus)
	case model.SortByProgress:
		return i18n.T(i18n.KeySortProgress)
	case model.SortByDownSpeed:
		return i18n.T(i18n.KeySortDownSpeed)
	case model.SortByUpSpeed:
		return i18n.T(i18n.KeySortUpSpeed)
	case model.SortBySize:
		return i18n.T(i18n.KeySortSize)
	case model.SortByETA:
		return i18n.T(i18n.KeySortETA)
	case model.SortByAddedDate:
		return i18n.T(i18n.KeyColAdded)
	case model.SortByDoneDate:
		return i18n.T(i18n.KeyColDone)
	case model.SortByActivityDate:
		return i18n.T(i18n.KeyColLastActivity)
	case model.SortByRatio:
		return i18n.T(i18n.KeyColRatio)
	case model.SortByDownloaded:
		return i18n.T(i18n.KeyColDownloaded)
	case model.SortByUploaded:
		return i18n.T(i18n.KeyColUploaded)
	case model.SortByQueue:
		return i18n.T(i18n.KeyColQueue)
	case model.SortByPriority:
		return i18n.T(i18n.KeyColPriority)
	case model.SortByDownloadDir:
		return i18n.T(i18n.KeyColDownloadDir)
	default:
		return i18n.T(i18n.KeySortName)
	}
}

// refreshSortOptions is kept for rebuildTable: sort is now header-only
// (M9/M10), so there is nothing to re-sync; kept as a no-op for clarity.
func (c *controller) refreshSortOptions() {}

// filterOptions returns the status filter options with counts, in the
// fixed order All/Active/Checking/Downloading/Completed/Stopped/Error
// plus the three separate wait queues.
func filterOptions(counts map[model.Filter]int) []string {
	order := []model.Filter{
		model.FilterAll, model.FilterActive, model.FilterChecking,
		model.FilterDownloading, model.FilterCompleted, model.FilterStopped,
		model.FilterError, model.FilterCheckWait,
		model.FilterDownloadWait, model.FilterSeedingWait,
	}
	opts := make([]string, 0, len(order))
	for _, f := range order {
		opts = append(opts, fmt.Sprintf("%s (%d)", i18n.FilterName(int(f)), counts[f]))
	}
	return opts
}

// filterOptionFor returns the counted option for f.
func filterOptionFor(f model.Filter, counts map[model.Filter]int) string {
	return fmt.Sprintf("%s (%d)", i18n.FilterName(int(f)), counts[f])
}

// filterForOption maps a counted (or plain) filter option back to a Filter.
func filterForOption(s string) model.Filter {
	base := s
	if i := strings.Index(s, " ("); i >= 0 {
		base = s[:i]
	}
	return filterFor(base)
}

// groupOptions returns "All groups" plus one option per distinct
// group with its count; the empty group is shown as No group.
func groupOptions(counts []model.GroupCount) []string {
	opts := []string{i18n.T(i18n.KeyLabelAllGroups)}
	for _, gc := range counts {
		if gc.Name == "" {
			opts = append(opts, fmt.Sprintf("%s (%d)", i18n.T(i18n.KeyLabelNoGroup), gc.Count))
		} else {
			opts = append(opts, fmt.Sprintf("%s (%d)", gc.Name, gc.Count))
		}
	}
	return opts
}

// groupFromOption maps a group option back to a store group value:
// "" for all, model.GroupNone for No group, or the group name.
func groupFromOption(s string) string {
	if strings.HasPrefix(s, i18n.T(i18n.KeyLabelAllGroups)) || strings.HasPrefix(s, "All groups") {
		return ""
	}
	if strings.HasPrefix(s, i18n.T(i18n.KeyLabelNoGroup)+" (") || strings.HasPrefix(s, "No group (") {
		return model.GroupNone
	}
	if i := strings.LastIndex(s, " ("); i > 0 && strings.HasSuffix(s, ")") {
		return s[:i]
	}
	return s
}

// refreshGroupSelect sets group options, resetting to "All groups"
// if the current group is no longer present.
func (c *controller) refreshGroupSelect(sel *widget.Select, opts []string) {
	if sel == nil {
		return
	}
	current := c.store.Group()
	want := i18n.T(i18n.KeyLabelAllGroups)
	if current != "" {
		for _, o := range opts {
			if groupFromOption(o) == current {
				want = o
				break
			}
		}
		if want == i18n.T(i18n.KeyLabelAllGroups) && current != "" {
			c.store.SetGroup("")
		}
	}
	sel.SetOptions(opts)
	sel.SetSelected(want)
}

// locationOptions returns "All locations" plus one option per distinct
// downloadDir with its count. When downloadDirs are not yet known only
// "All locations" is offered.
func locationOptions(counts []model.LocationCount, known bool) []string {
	if !known {
		return []string{i18n.T(i18n.KeyLabelAllLocations)}
	}
	opts := []string{i18n.T(i18n.KeyLabelAllLocations)}
	for _, lc := range counts {
		if lc.Dir == "" {
			opts = append(opts, fmt.Sprintf("%s (%d)", i18n.T(i18n.KeyLabelUnknownLocation), lc.Count))
		} else {
			opts = append(opts, fmt.Sprintf("%s (%d)", lc.Dir, lc.Count))
		}
	}
	return opts
}

// locationFromOption maps a location option back to a store location
// value: "" for all, model.LocationUnknown for Unknown, or the directory.
func locationFromOption(s string) string {
	if strings.HasPrefix(s, i18n.T(i18n.KeyLabelAllLocations)) || strings.HasPrefix(s, "All locations") {
		return ""
	}
	if strings.HasPrefix(s, i18n.T(i18n.KeyLabelUnknownLocation)+" (") || strings.HasPrefix(s, "Unknown (") {
		return model.LocationUnknown
	}
	// Strip a trailing " (count)" suffix.
	if i := strings.LastIndex(s, " ("); i > 0 && strings.HasSuffix(s, ")") {
		return s[:i]
	}
	return s
}

func (c *controller) showSettings() {
	c.showSettingsTabbed()
}

// showAbout opens the unified Settings dialog (M13); the About tab
// shows the version. Kept as a wrapper for any old callers.
func (c *controller) showAbout() {
	c.showSettingsTabbed()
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
	case i18n.T(i18n.KeySortID), "ID":
		return model.SortByID
	case i18n.T(i18n.KeySortStatus), "Status":
		return model.SortByStatus
	case i18n.T(i18n.KeySortProgress), "Progress":
		return model.SortByProgress
	case i18n.T(i18n.KeySortDownSpeed), "Down speed":
		return model.SortByDownSpeed
	case i18n.T(i18n.KeySortUpSpeed), "Up speed":
		return model.SortByUpSpeed
	case i18n.T(i18n.KeySortSize), "Size":
		return model.SortBySize
	case i18n.T(i18n.KeySortETA), "ETA":
		return model.SortByETA
	case i18n.T(i18n.KeyColAdded), "Added":
		return model.SortByAddedDate
	case i18n.T(i18n.KeyColDone), "Done":
		return model.SortByDoneDate
	case i18n.T(i18n.KeyColLastActivity), "Last activity":
		return model.SortByActivityDate
	case i18n.T(i18n.KeyColRatio), "Ratio":
		return model.SortByRatio
	case i18n.T(i18n.KeyColDownloaded), "Downloaded":
		return model.SortByDownloaded
	case i18n.T(i18n.KeyColUploaded), "Uploaded":
		return model.SortByUploaded
	case i18n.T(i18n.KeyColQueue), "Queue":
		return model.SortByQueue
	case i18n.T(i18n.KeyColPriority), "Priority":
		return model.SortByPriority
	case i18n.T(i18n.KeyColDownloadDir), "Download dir":
		return model.SortByDownloadDir
	default:
		return model.SortByName
	}
}

func filterFor(s string) model.Filter {
	switch s {
	case i18n.T(i18n.KeyFilterActive), "Active":
		return model.FilterActive
	case i18n.T(i18n.KeyFilterChecking), "Checking":
		return model.FilterChecking
	case i18n.T(i18n.KeyFilterDownloading), "Downloading":
		return model.FilterDownloading
	case i18n.T(i18n.KeyFilterCompleted), "Completed":
		return model.FilterCompleted
	case i18n.T(i18n.KeyFilterStopped), "Stopped":
		return model.FilterStopped
	case i18n.T(i18n.KeyFilterError), "Error":
		return model.FilterError
	case i18n.T(i18n.KeyStatusCheckWait), "check_wait":
		return model.FilterCheckWait
	case i18n.T(i18n.KeyStatusDownloadWait), "download_wait":
		return model.FilterDownloadWait
	case i18n.T(i18n.KeyStatusSeedingWait), "seeding_wait":
		return model.FilterSeedingWait
	default:
		return model.FilterAll
	}
}
