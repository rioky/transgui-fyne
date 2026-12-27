package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/rpc"
)

const (
	prefAddHistory = "add.downloadDirHistory"
	prefAddPaused  = "add.paused"
	maxAddHistory  = 10
)

// pendingAdd is one torrent waiting in the Add dialog: either a
// .torrent file's bytes or a magnet URI. All pending torrents share
// the dialog's download-location / paused choices (Deluge-style).
type pendingAdd struct {
	Name   string // display name: file name or magnet URI
	Data   []byte // .torrent contents (files only)
	Magnet string // magnet URI (magnets only)
}

func (p pendingAdd) isMagnet() bool { return p.Magnet != "" }

// addState is the live pending list of the open Add dialog. It is
// stored on the controller so a drag&drop while the dialog is open
// appends to it instead of opening a second dialog.
type addState struct {
	items   []pendingAdd
	refresh func()
}

func (c *controller) showAddTorrent() {
	c.showAddTorrentWith(nil)
}

// showAddTorrentWith opens the Add dialog preloaded with initial
// (drag&drop) items. The dialog collects .torrent files (browse or
// drag&drop, any number) and magnet URIs into one pending list, then
// adds them all with a common download location and paused/start
// choice. The location is remembered in a deletable history.
func (c *controller) showAddTorrentWith(initial []pendingAdd) {
	state := &addState{items: append([]pendingAdd(nil), initial...)}
	c.addState = state

	magnetEntry := widget.NewEntry()
	magnetEntry.SetPlaceHolder(i18n.T(i18n.KeyLabelAddMagnetPlaceholder))
	addMagnetBtn := widget.NewButton(i18n.T(i18n.KeyLabelAddMagnetButton), func() {
		magnet := strings.TrimSpace(magnetEntry.Text)
		if !strings.HasPrefix(magnet, "magnet:") {
			dialog.ShowError(fmt.Errorf("%s", i18n.T(i18n.KeyLabelAddMagnetPlaceholder)), c.window)
			return
		}
		state.items = appendPendingAdd(state.items, pendingAdd{Name: magnet, Magnet: magnet})
		magnetEntry.SetText("")
		state.refresh()
	})

	browseBtn := widget.NewButton(i18n.T(i18n.KeyLabelChooseTorrentFile), func() {
		d := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil || reader == nil {
				if err != nil {
					dialog.ShowError(err, c.window)
				}
				return
			}
			defer reader.Close()
			data, readErr := io.ReadAll(reader)
			if readErr != nil {
				dialog.ShowError(readErr, c.window)
				return
			}
			state.items = appendPendingAdd(state.items, pendingAdd{Name: reader.URI().Name(), Data: data})
			state.refresh()
		}, c.window)
		d.SetFilter(storage.NewExtensionFileFilter([]string{".torrent"}))
		d.Show()
	})

	// Pending list: fixed-height scroll area so a dozen files do not
	// stretch the dialog; each row has its own remove button.
	listBox := container.NewVBox()
	rebuildList := func() {
		listBox.RemoveAll()
		if len(state.items) == 0 {
			empty := widget.NewLabel(i18n.T(i18n.KeyLabelAddEmpty))
			empty.Wrapping = fyne.TextWrapWord
			listBox.Add(empty)
			return
		}
		for i := range state.items {
			item := state.items[i]
			idx := i
			desc := item.Name
			if !item.isMagnet() {
				desc = fmt.Sprintf("%s (%s)", item.Name, formatBytes(int64(len(item.Data))))
			}
			lbl := widget.NewLabel(desc)
			lbl.Truncation = fyne.TextTruncateEllipsis
			removeBtn := widget.NewButton(i18n.T(i18n.KeyLabelDeleteHistory), func() {
				state.items = append(state.items[:idx], state.items[idx+1:]...)
				state.refresh()
			})
			listBox.Add(container.NewBorder(nil, nil, nil, removeBtn, lbl))
		}
	}
	state.refresh = rebuildList
	rebuildList()
	pendingArea := fyne.NewContainerWithLayout(fixedHeightLayout{height: 180},
		container.NewVScroll(listBox))

	// Download location: free entry + folder browse + recent history
	// select (choosing fills the entry; Delete drops that entry).
	// Empty = the server's default download-dir.
	locationEntry := widget.NewEntry()
	locationEntry.SetPlaceHolder(i18n.T(i18n.KeyLabelAddServerDefault))
	browseFolderBtn := widget.NewButton(i18n.T(i18n.KeyLabelBrowseFolder), func() {
		d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				if err != nil {
					dialog.ShowError(err, c.window)
				}
				return
			}
			locationEntry.SetText(uri.Path())
		}, c.window)
		d.Show()
	})
	historySelect := widget.NewSelect(nil, func(selected string) {
		if selected != "" {
			locationEntry.SetText(selected)
		}
	})
	historySelect.PlaceHolder = i18n.T(i18n.KeyLabelAddHistory)
	refreshHistory := func() {
		history := c.loadDownloadDirHistory()
		if len(history) == 0 {
			historySelect.SetOptions(nil)
			return
		}
		historySelect.SetOptions(history)
	}
	refreshHistory()
	deleteHistoryBtn := widget.NewButton(i18n.T(i18n.KeyLabelDeleteHistory), func() {
		dir := strings.TrimSpace(historySelect.Selected)
		if dir == "" {
			dir = strings.TrimSpace(locationEntry.Text)
		}
		if dir == "" {
			return
		}
		c.removeDownloadDirHistory(dir)
		refreshHistory()
	})
	// Prefill the location with the most recent history entry only
	// when the user has used one before; otherwise leave it empty
	// (server default). Remembered paused state is restored too.
	if history := c.loadDownloadDirHistory(); len(history) > 0 {
		locationEntry.SetText(history[0])
	}
	pausedCheck := widget.NewCheck(i18n.T(i18n.KeyLabelAddPaused), nil)
	if c.app.Preferences().BoolWithFallback(prefAddPaused, false) {
		pausedCheck.SetChecked(true)
	}

	hint := widget.NewLabel(i18n.T(i18n.KeyLabelAddDragDropHint))
	hint.Wrapping = fyne.TextWrapWord
	pendingHeader := widget.NewLabel(i18n.T(i18n.KeyLabelAddPending) + ":")
	locationHeader := widget.NewLabel(i18n.T(i18n.KeyLabelDownloadLocation) + ":")

	var magnetRow fyne.CanvasObject
	if c.isMobile {
		magnetRow = container.NewVBox(magnetEntry, addMagnetBtn)
	} else {
		magnetRow = container.NewHBox(magnetEntry, addMagnetBtn)
	}
	locationRow := container.NewBorder(nil, nil, nil, browseFolderBtn, locationEntry)
	historyRow := container.NewBorder(nil, nil, nil, deleteHistoryBtn, historySelect)
	if c.isMobile {
		locationRow = container.NewVBox(locationEntry, browseFolderBtn)
		historyRow = container.NewVBox(historySelect, deleteHistoryBtn)
	}

	content := container.NewVBox(
		hint,
		magnetRow,
		browseBtn,
		pendingHeader,
		pendingArea,
		locationHeader,
		locationRow,
		historyRow,
		pausedCheck,
	)
	d := dialog.NewCustomConfirm(i18n.T(i18n.KeyDialogAddTorrent), i18n.T(i18n.KeyLabelOK), i18n.T(i18n.KeyLabelCancel), content, func(confirmed bool) {
		c.addState = nil
		if !confirmed || len(state.items) == 0 {
			return
		}
		downloadDir := strings.TrimSpace(locationEntry.Text)
		paused := pausedCheck.Checked
		c.app.Preferences().SetBool(prefAddPaused, paused)
		opts := &rpc.AddOptions{DownloadDir: downloadDir, Paused: paused}
		items := append([]pendingAdd(nil), state.items...)
		go func() {
			client := c.currentClient()
			added := 0
			for _, item := range items {
				var err error
				if item.isMagnet() {
					_, err = client.TorrentAddMagnet(item.Magnet, opts)
				} else {
					_, err = client.TorrentAddMetainfo(item.Data, opts)
				}
				if err == nil {
					added++
				}
			}
			fyne.Do(func() {
				if downloadDir != "" && added > 0 {
					c.recordDownloadDirHistory(downloadDir)
				}
				if c.statusLabel != nil {
					c.statusLabel.SetText(fmt.Sprintf(i18n.T(i18n.KeyLabelAddSummary), added, len(items)))
				}
				c.requestRefresh()
			})
		}()
	}, c.window)
	if !c.isMobile {
		d.Resize(fyne.NewSize(680, 720))
	} else {
		d.Resize(c.dialogSize())
	}
	d.Show()
}

// onFilesDropped handles drag&drop of files onto the main window
// (desktop only, via Window.SetOnDropped). Only .torrent files are
// read; if the Add dialog is open they append to its pending list,
// otherwise the dialog opens preloaded with them.
func (c *controller) onFilesDropped(_ fyne.Position, uris []fyne.URI) {
	var items []pendingAdd
	for _, uri := range uris {
		if uri == nil || !isTorrentFileName(uri.Name()) {
			continue
		}
		reader, err := storage.Reader(uri)
		if err != nil || reader == nil {
			continue
		}
		data, readErr := io.ReadAll(reader)
		reader.Close()
		if readErr != nil {
			continue
		}
		items = append(items, pendingAdd{Name: uri.Name(), Data: data})
	}
	if len(items) == 0 {
		return
	}
	if c.addState != nil {
		c.addState.items = appendPendingAdd(c.addState.items, items...)
		if c.addState.refresh != nil {
			c.addState.refresh()
		}
		return
	}
	c.showAddTorrentWith(items)
}

// appendPendingAdd appends items, dropping exact duplicates (same
// magnet URI, or same file name already pending).
func appendPendingAdd(existing []pendingAdd, newItems ...pendingAdd) []pendingAdd {
	out := append([]pendingAdd(nil), existing...)
	for _, item := range newItems {
		duplicate := false
		for _, e := range out {
			if item.isMagnet() && e.isMagnet() && e.Magnet == item.Magnet {
				duplicate = true
				break
			}
			if !item.isMagnet() && !e.isMagnet() && e.Name == item.Name {
				duplicate = true
				break
			}
		}
		if !duplicate {
			out = append(out, item)
		}
	}
	return out
}

func isTorrentFileName(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".torrent")
}

// loadDownloadDirHistory returns the saved recent download locations,
// most recent first (empty list when none saved).
func (c *controller) loadDownloadDirHistory() []string {
	raw := c.app.Preferences().String(prefAddHistory)
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var history []string
	if err := json.Unmarshal([]byte(raw), &history); err != nil {
		return nil
	}
	out := history[:0]
	seen := make(map[string]bool)
	for _, dir := range history {
		dir = strings.TrimSpace(dir)
		if dir == "" || seen[dir] {
			continue
		}
		seen[dir] = true
		out = append(out, dir)
	}
	return out
}

func (c *controller) saveDownloadDirHistory(history []string) {
	if len(history) == 0 {
		c.app.Preferences().SetString(prefAddHistory, "[]")
		return
	}
	b, err := json.Marshal(history)
	if err != nil {
		return
	}
	c.app.Preferences().SetString(prefAddHistory, string(b))
}

// recordDownloadDirHistory moves dir to the front of the history
// (most-recent first), de-duplicated and capped at maxAddHistory.
func (c *controller) recordDownloadDirHistory(dir string) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return
	}
	history := c.loadDownloadDirHistory()
	out := []string{dir}
	for _, existing := range history {
		if existing != dir && len(out) < maxAddHistory {
			out = append(out, existing)
		}
	}
	c.saveDownloadDirHistory(out)
}

func (c *controller) removeDownloadDirHistory(dir string) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return
	}
	var out []string
	for _, existing := range c.loadDownloadDirHistory() {
		if existing != dir {
			out = append(out, existing)
		}
	}
	c.saveDownloadDirHistory(out)
}
