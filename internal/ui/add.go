package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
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
	prefAddHistory           = "add.downloadDirHistory"
	prefAddPaused            = "add.paused"
	prefAddLocation          = "add.location"
	prefAddDeleteTorrentFile = "add.deleteTorrentFile"
	maxAddHistory            = 10
)

// pendingAdd is one torrent waiting in the Add dialog: either a
// .torrent file's bytes or a magnet URI. All pending torrents share
// the dialog's download-location / paused choices (Deluge-style).
type pendingAdd struct {
	Name string // display name: torrent name (parsed from the
	// .torrent info dict, or the magnet dn= param), else file name
	FileName   string // original .torrent file name (files only)
	SourcePath string // local filesystem path of the .torrent file,
	// when it came from a local file (files only; "" for magnets
	// and non-file sources) — used to delete it after adding
	Data   []byte // .torrent contents (files only)
	Magnet string // magnet URI (magnets only)
}

// pendingListHeight returns the fixed height of the pending-torrent
// scroll area: room for ~8 rows on desktop (5-10 as requested) and
// ~3 rows on a phone, so the dialog never grows without bound.
func pendingListHeight(isMobile bool) float32 {
	if isMobile {
		return 120
	}
	return 288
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
		state.items = appendPendingAdd(state.items, pendingAdd{Name: magnetDisplayName(magnet), Magnet: magnet})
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
			state.items = appendPendingAdd(state.items, newFilePendingAdd(reader.URI().Name(), localPathFromURI(reader.URI()), data))
			state.refresh()
		}, c.window)
		d.SetFilter(storage.NewExtensionFileFilter([]string{".torrent"}))
		c.showDialog(d, fyne.NewSize(0, 0))
	})

	// Pending list: fixed-height scroll area so a dozen files do not
	// stretch the dialog; each row has its own remove button. The
	// header shows the total count.
	pendingHeader := widget.NewLabel(i18n.T(i18n.KeyLabelAddPending) + ":")
	listBox := container.NewVBox()
	rebuildList := func() {
		pendingHeader.SetText(fmt.Sprintf("%s (%d)", i18n.T(i18n.KeyLabelAddPending), len(state.items)))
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
	pendingArea := fyne.NewContainerWithLayout(fixedHeightLayout{height: pendingListHeight(c.isMobile)},
		container.NewVScroll(listBox))

	// Download location: a free text field (the daemon is usually on
	// another PC, so no local folder dialog) prefilled with the last
	// chosen location or, failing that, the server's default
	// download-dir; the user edits the full path by hand. A recent
	// locations select (choosing fills the entry; Delete drops it
	// from this dialog) backs it up: saved history first, then the
	// download folders already in use by the current torrent set
	// (the location filter's folders, full paths), so a folder a
	// torrent already uses is offered even if it was never picked
	// in this dialog before.
	locationEntry := widget.NewEntry()
	locationEntry.SetPlaceHolder(i18n.T(i18n.KeyLabelAddServerDefault))
	switch {
	case c.app.Preferences().String(prefAddLocation) != "":
		locationEntry.SetText(c.app.Preferences().String(prefAddLocation))
	case len(c.loadDownloadDirHistory()) > 0:
		locationEntry.SetText(c.loadDownloadDirHistory()[0])
	case c.serverDownloadDir != "":
		locationEntry.SetText(c.serverDownloadDir)
	}
	historySelect := widget.NewSelect(nil, func(selected string) {
		if selected != "" {
			locationEntry.SetText(selected)
		}
	})
	historySelect.PlaceHolder = i18n.T(i18n.KeyLabelAddHistory)
	// Folders dropped via Delete while this dialog is open: saved
	// history entries stay dropped after closing, existing folders
	// just hide until the next open (they still exist on the server).
	hiddenExisting := make(map[string]bool)
	refreshHistory := func() {
		options := mergeDownloadDirOptions(c.loadDownloadDirHistory(), c.existingDownloadDirs())
		if len(hiddenExisting) > 0 {
			kept := options[:0]
			for _, dir := range options {
				if !hiddenExisting[dir] {
					kept = append(kept, dir)
				}
			}
			options = kept
		}
		if len(options) == 0 {
			historySelect.SetOptions(nil)
			return
		}
		historySelect.SetOptions(options)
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
		hiddenExisting[dir] = true
		refreshHistory()
	})
	pausedCheck := widget.NewCheck(i18n.T(i18n.KeyLabelAddPaused), nil)
	if c.app.Preferences().BoolWithFallback(prefAddPaused, false) {
		pausedCheck.SetChecked(true)
	}

	hint := widget.NewLabel(i18n.T(i18n.KeyLabelAddDragDropHint))
	hint.Wrapping = fyne.TextWrapWord
	locationHeader := widget.NewLabel(i18n.T(i18n.KeyLabelDownloadLocation) + ":")

	var magnetRow fyne.CanvasObject
	if c.isMobile {
		magnetRow = container.NewVBox(magnetEntry, addMagnetBtn)
	} else {
		// Border, not HBox: the entry is the centre and expands to
		// the full remaining width instead of collapsing to its
		// minimum beside the button.
		magnetRow = container.NewBorder(nil, nil, nil, addMagnetBtn, magnetEntry)
	}
	locationRow := fyne.CanvasObject(locationEntry)
	historyRow := container.NewBorder(nil, nil, nil, deleteHistoryBtn, historySelect)
	if c.isMobile {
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
		// Remember the last chosen location and paused state on
		// every close (OK or Cancel) so future adds restore them.
		c.app.Preferences().SetString(prefAddLocation, strings.TrimSpace(locationEntry.Text))
		c.app.Preferences().SetBool(prefAddPaused, pausedCheck.Checked)
		if !confirmed || len(state.items) == 0 {
			return
		}
		downloadDir := strings.TrimSpace(locationEntry.Text)
		paused := pausedCheck.Checked
		deleteAfter := c.app.Preferences().BoolWithFallback(prefAddDeleteTorrentFile, false)
		opts := &rpc.AddOptions{DownloadDir: downloadDir, Paused: paused}
		items := append([]pendingAdd(nil), state.items...)
		go func() {
			client := c.currentClient()
			type duplicate struct {
				item pendingAdd
				id   int64
			}
			var duplicates []duplicate
			added := 0
			for _, item := range items {
				var res rpc.AddResult
				var err error
				if item.isMagnet() {
					res, err = client.TorrentAddMagnet(item.Magnet, opts)
				} else {
					res, err = client.TorrentAddMetainfo(item.Data, opts)
				}
				if err != nil {
					continue
				}
				added++
				if deleteAfter {
					deleteTorrentFileAfterAdd(item)
				}
				if res.Duplicate && res.ID > 0 {
					duplicates = append(duplicates, duplicate{item: item, id: res.ID})
				}
			}
			finish := func() {
				fyne.Do(func() {
					if downloadDir != "" && added > 0 {
						c.recordDownloadDirHistory(downloadDir)
					}
					if c.statusLabel != nil {
						c.statusLabel.SetText(fmt.Sprintf(i18n.T(i18n.KeyLabelAddSummary), added, len(items)))
					}
					c.requestRefresh()
				})
			}
			if len(duplicates) == 0 {
				finish()
				return
			}
			// One prompt for all duplicates (not one per torrent):
			// "update trackers?" — Yes merges each file's/magnet's
			// trackers into the existing torrent, No leaves them.
			names := make([]string, 0, len(duplicates))
			for _, d := range duplicates {
				names = append(names, d.item.Name)
			}
			fyne.Do(func() {
				question := widget.NewLabel(i18n.T(i18n.KeyLabelAddUpdateTrackers))
				question.Wrapping = fyne.TextWrapWord
				// Scrollable name list, same fixed-height treatment
				// as the Add dialog's pending list: a long duplicate
				// batch must not stretch the dialog past the screen
				// (buttons stay visible, the rest scrolls).
				listBox := container.NewVBox()
				for _, name := range names {
					lbl := widget.NewLabel(name)
					lbl.Truncation = fyne.TextTruncateEllipsis
					listBox.Add(lbl)
				}
				list := fyne.NewContainerWithLayout(fixedHeightLayout{height: pendingListHeight(c.isMobile)},
					container.NewVScroll(listBox))
				dupDialog := dialog.NewCustomConfirm(i18n.T(i18n.KeyDialogAddDuplicate),
					i18n.T(i18n.KeyLabelYes), i18n.T(i18n.KeyLabelNo),
					container.NewVBox(question, list), func(update bool) {
						if !update {
							finish()
							return
						}
						go func() {
							for _, d := range duplicates {
								incoming := trackersFromPendingAdd(d.item)
								if len(incoming) == 0 {
									continue
								}
								existing, err := client.TorrentTrackers(d.id)
								if err != nil {
									continue
								}
								if extra := diffTrackers(incoming, existing); len(extra) > 0 {
									_ = client.TorrentAddTrackers(d.id, extra)
								}
							}
							finish()
						}()
					}, c.window)
				c.showDialog(dupDialog, fyne.NewSize(0, 0))
			})
		}()
	}, c.window)
	c.showDialog(d, fyne.NewSize(680, 720))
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
		items = append(items, newFilePendingAdd(uri.Name(), localPathFromURI(uri), data))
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
// magnet URI, or same .torrent file already pending). Files dedup
// by FileName, not display Name: two different files can carry the
// same torrent name.
func appendPendingAdd(existing []pendingAdd, newItems ...pendingAdd) []pendingAdd {
	out := append([]pendingAdd(nil), existing...)
	for _, item := range newItems {
		duplicate := false
		for _, e := range out {
			if item.isMagnet() && e.isMagnet() && e.Magnet == item.Magnet {
				duplicate = true
				break
			}
			if !item.isMagnet() && !e.isMagnet() && fileKey(item) == fileKey(e) {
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

func fileKey(p pendingAdd) string {
	if p.FileName != "" {
		return p.FileName
	}
	return p.Name
}

// newFilePendingAdd builds a pending file entry, preferring the
// torrent name parsed from the .torrent info dict over the file
// name (Deluge-style), falling back to the file name when the
// metainfo cannot be parsed. sourcePath is the local file path
// ("" when unknown) kept for the delete-after-add option.
func newFilePendingAdd(fileName, sourcePath string, data []byte) pendingAdd {
	name := fileName
	if parsed := torrentNameFromMetainfo(data); parsed != "" {
		name = parsed
	}
	return pendingAdd{Name: name, FileName: fileName, SourcePath: sourcePath, Data: data}
}

// localPathFromURI converts a file URI to a local filesystem path,
// or "" for non-file URIs. Fyne's Path() keeps the RFC 3986 leading
// slash on Windows drives ("/C:/..."), which is stripped here.
func localPathFromURI(uri fyne.URI) string {
	if uri == nil || uri.Scheme() != "file" {
		return ""
	}
	p := uri.Path()
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return p
}

// deleteTorrentFileAfterAdd removes the local .torrent file behind
// a successfully added pending file. Magnets (no SourcePath) and
// files whose local path is unknown are untouched; a removal error
// is ignored — the torrent is already added.
func deleteTorrentFileAfterAdd(item pendingAdd) {
	if item.isMagnet() || item.SourcePath == "" || !isTorrentFileName(item.SourcePath) {
		return
	}
	_ = os.Remove(item.SourcePath)
}

// magnetDisplayName returns the dn= display name from a magnet URI,
// or the URI itself when there is no usable dn= parameter.
func magnetDisplayName(magnet string) string {
	u, err := url.Parse(magnet)
	if err != nil {
		return magnet
	}
	if dn := u.Query().Get("dn"); strings.TrimSpace(dn) != "" {
		return strings.TrimSpace(dn)
	}
	return magnet
}

// torrentNameFromMetainfo extracts info.name from raw bencode
// .torrent bytes, or "" when the metainfo is malformed or has no
// name. A minimal bencode parser: dictionaries are scanned for
// "info", then that dict for "name".
func torrentNameFromMetainfo(data []byte) string {
	p := &bencodeParser{data: data}
	v, err := p.parseValue()
	if err != nil {
		return ""
	}
	info, ok := v.(map[string]any)["info"].(map[string]any)
	if !ok {
		return ""
	}
	name, ok := info["name"].(string)
	if !ok {
		return ""
	}
	return strings.ToValidUTF8(strings.TrimSpace(name), "")
}

// trackersFromPendingAdd extracts the announce URLs a pending item
// carries: tr= params for a magnet, announce-list/announce for a
// .torrent file. De-duplicated, in source order.
func trackersFromPendingAdd(item pendingAdd) []string {
	if item.isMagnet() {
		return magnetTrackers(item.Magnet)
	}
	return extractTrackersFromMetainfo(item.Data)
}

// magnetTrackers returns the decoded tr= announce URLs of a magnet
// URI, de-duplicated. A bad URI yields nil.
func magnetTrackers(magnet string) []string {
	u, err := url.Parse(magnet)
	if err != nil {
		return nil
	}
	var out []string
	seen := make(map[string]bool)
	for _, tr := range u.Query()["tr"] {
		tr = strings.TrimSpace(tr)
		if tr == "" || seen[tr] {
			continue
		}
		seen[tr] = true
		out = append(out, tr)
	}
	return out
}

// extractTrackersFromMetainfo collects the announce URLs from a
// .torrent file: every string in announce-list (tiers are lists of
// strings; a flat list of strings is also accepted), falling back to
// the single announce string when there is no usable announce-list.
// De-duplicated, in source order; nil when the metainfo is malformed.
func extractTrackersFromMetainfo(data []byte) []string {
	p := &bencodeParser{data: data}
	v, err := p.parseValue()
	if err != nil {
		return nil
	}
	root, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	var out []string
	seen := make(map[string]bool)
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	if tiers, ok := root["announce-list"].([]any); ok {
		for _, tier := range tiers {
			switch t := tier.(type) {
			case []any:
				for _, entry := range t {
					if s, ok := entry.(string); ok {
						add(s)
					}
				}
			case string:
				add(t)
			}
		}
	}
	if len(out) == 0 {
		if s, ok := root["announce"].(string); ok {
			add(s)
		}
	}
	return out
}

// diffTrackers returns the incoming announce URLs not already present
// in existing, preserving incoming order (exact string match).
func diffTrackers(incoming, existing []string) []string {
	have := make(map[string]bool, len(existing))
	for _, s := range existing {
		have[s] = true
	}
	var out []string
	for _, s := range incoming {
		if !have[s] {
			out = append(out, s)
		}
	}
	return out
}

type bencodeParser struct {
	data []byte
	pos  int
}

func (p *bencodeParser) parseValue() (any, error) {
	if p.pos >= len(p.data) {
		return nil, fmt.Errorf("unexpected end of bencode")
	}
	switch c := p.data[p.pos]; {
	case c == 'i':
		p.pos++
		end := bytesIndexByte(p.data[p.pos:], 'e')
		if end < 0 {
			return nil, fmt.Errorf("unterminated integer")
		}
		var n int64
		if _, err := fmt.Sscanf(string(p.data[p.pos:p.pos+end]), "%d", &n); err != nil {
			return nil, err
		}
		p.pos += end + 1
		return n, nil
	case c == 'l':
		p.pos++
		var out []any
		for p.pos < len(p.data) && p.data[p.pos] != 'e' {
			v, err := p.parseValue()
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		if p.pos >= len(p.data) {
			return nil, fmt.Errorf("unterminated list")
		}
		p.pos++
		return out, nil
	case c == 'd':
		p.pos++
		out := make(map[string]any)
		for p.pos < len(p.data) && p.data[p.pos] != 'e' {
			k, err := p.parseString()
			if err != nil {
				return nil, err
			}
			v, err := p.parseValue()
			if err != nil {
				return nil, err
			}
			out[k] = v
		}
		if p.pos >= len(p.data) {
			return nil, fmt.Errorf("unterminated dict")
		}
		p.pos++
		return out, nil
	case c >= '0' && c <= '9':
		return p.parseString()
	default:
		return nil, fmt.Errorf("unexpected bencode byte %q", c)
	}
}

func (p *bencodeParser) parseString() (string, error) {
	colon := bytesIndexByte(p.data[p.pos:], ':')
	if colon < 0 {
		return "", fmt.Errorf("missing ':' in bencode string")
	}
	var length int
	if _, err := fmt.Sscanf(string(p.data[p.pos:p.pos+colon]), "%d", &length); err != nil || length < 0 {
		return "", fmt.Errorf("bad bencode string length")
	}
	start := p.pos + colon + 1
	if start+length > len(p.data) {
		return "", fmt.Errorf("bencode string overruns input")
	}
	s := string(p.data[start : start+length])
	p.pos = start + length
	return s, nil
}

func bytesIndexByte(b []byte, c byte) int {
	for i, v := range b {
		if v == c {
			return i
		}
	}
	return -1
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

// existingDownloadDirs returns the distinct, non-empty downloadDirs
// already in use by the current torrent set — the folders offered
// by the location filter — in LocationCounts order (alphabetical).
// Nil until a full-info fetch has populated downloadDirs, matching
// the filter's "not yet known" state.
func (c *controller) existingDownloadDirs() []string {
	if c.store == nil || !c.store.DownloadDirsKnown() {
		return nil
	}
	var out []string
	for _, lc := range c.store.LocationCounts() {
		if strings.TrimSpace(lc.Dir) != "" {
			out = append(out, lc.Dir)
		}
	}
	return out
}

// mergeDownloadDirOptions builds the Add dialog's recent-locations
// list: saved history (most recent first) followed by existing
// download folders not already in the history. Full paths only,
// trimmed and de-duplicated; nil when both inputs are empty.
func mergeDownloadDirOptions(history, existing []string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, dirs := range [][]string{history, existing} {
		for _, dir := range dirs {
			dir = strings.TrimSpace(dir)
			if dir == "" || seen[dir] {
				continue
			}
			seen[dir] = true
			out = append(out, dir)
		}
	}
	return out
}
