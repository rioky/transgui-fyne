package ui

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

// buildGeneralEditor builds the editable per-torrent controls shown
// in the details pane's Settings tab (separate from the read-only
// General info). The bandwidth-groups editor is server-wide, not
// per-torrent, so it lives in the Server settings tab instead
// (buildGroupEditor). On mobile the layout is a label-above-field
// VBox at full width (the makeForm pattern). On desktop the fields
// sit in a four-column grid, like the General tab's tables —
// speed limits and their enabled checks in one row, seeding
// limits, peer limit and group in the next, modes and the
// remaining checks in the next — spanning the full pane width,
// with each field's heading on the same line, to its left.
//
// Text entries apply on Enter (OnSubmitted); checks and selects apply
// immediately on change, like the priority select. Every change goes
// through applyGeneralFields, which sends one torrent-set and then
// reloads the details so the controls show the daemon's values.
func (c *controller) buildGeneralEditor() fyne.CanvasObject {
	header := newGeneralSectionHeader(i18n.T(i18n.KeyLabelGeneralSettings))

	// Download limit: entry (centre, expands) + enabled check on its
	// right, under a label above the row.
	c.genDownloadLimitEntry = widget.NewEntry()
	c.genDownloadLimitEntry.SetPlaceHolder("KiB/s")
	c.genDownloadLimitEntry.OnSubmitted = c.onDownloadLimitSubmitted
	c.genDownloadLimitEnabled = widget.NewCheck(i18n.T(i18n.KeyLabelDownloadLimitEnabled), c.onDownloadLimitEnabledChanged)
	downloadRow := container.NewBorder(nil, nil, nil, c.genDownloadLimitEnabled, c.genDownloadLimitEntry)

	c.genUploadLimitEntry = widget.NewEntry()
	c.genUploadLimitEntry.SetPlaceHolder("KiB/s")
	c.genUploadLimitEntry.OnSubmitted = c.onUploadLimitSubmitted
	c.genUploadLimitEnabled = widget.NewCheck(i18n.T(i18n.KeyLabelUploadLimitEnabled), c.onUploadLimitEnabledChanged)
	uploadRow := container.NewBorder(nil, nil, nil, c.genUploadLimitEnabled, c.genUploadLimitEntry)

	c.genSeedRatioEntry = widget.NewEntry()
	c.genSeedRatioEntry.SetPlaceHolder("-1 = unlimited")
	c.genSeedRatioEntry.OnSubmitted = c.onSeedRatioSubmitted
	c.genSeedRatioMode = widget.NewSelect(limitModeOptions(), func(name string) {
		c.applyGeneralFields(map[string]any{"seed-ratio-mode": limitModeForName(name)})
	})

	c.genSeedIdleEntry = widget.NewEntry()
	c.genSeedIdleEntry.SetPlaceHolder("minutes")
	c.genSeedIdleEntry.OnSubmitted = c.onSeedIdleSubmitted
	c.genSeedIdleMode = widget.NewSelect(limitModeOptions(), func(name string) {
		c.applyGeneralFields(map[string]any{"seed-idle-mode": limitModeForName(name)})
	})

	c.genPeerLimitEntry = widget.NewEntry()
	c.genPeerLimitEntry.SetPlaceHolder("-1 = session default")
	c.genPeerLimitEntry.OnSubmitted = c.onPeerLimitSubmitted

	c.genHonorsSessionLimits = widget.NewCheck(i18n.T(i18n.KeyLabelHonorsSessionLimits), func(checked bool) {
		c.applyGeneralFields(map[string]any{"honors-session-limits": checked})
	})
	c.genSequentialDownload = widget.NewCheck(i18n.T(i18n.KeyLabelSequentialDownload), func(checked bool) {
		c.applyGeneralFields(map[string]any{"sequential-download": checked})
	})

	// Torrent group: a Select over the known groups (group-get),
	// with the No-group sentinel clearing the field. The options
	// are refreshed by refreshGroups; until then only the sentinel
	// is offered.
	c.genGroupSelect = widget.NewSelect(c.torrentGroupOptions(""), c.onGroupSelectChanged)
	c.genGroupSelect.SetSelected(i18n.T(i18n.KeyLabelNoGroup))

	c.genLabelsEntry = widget.NewEntry()
	c.genLabelsEntry.SetPlaceHolder("comma-separated")
	c.genLabelsEntry.OnSubmitted = c.onLabelsSubmitted

	c.generalEditControls = []fyne.CanvasObject{
		c.genDownloadLimitEntry, c.genDownloadLimitEnabled,
		c.genUploadLimitEntry, c.genUploadLimitEnabled,
		c.genSeedRatioEntry, c.genSeedRatioMode,
		c.genSeedIdleEntry, c.genSeedIdleMode,
		c.genPeerLimitEntry, c.genHonorsSessionLimits,
		c.genSequentialDownload, c.genGroupSelect, c.genLabelsEntry,
	}

	// Label above each field; checks carry their own label text.
	// Grouping download/upload entry+check rows under their labels
	// keeps each pair together when the pane scrolls.
	if c.isMobile {
		panel := container.NewVBox(
			labeled(i18n.T(i18n.KeyLabelDownloadLimitKiB), downloadRow),
			labeled(i18n.T(i18n.KeyLabelUploadLimitKiB), uploadRow),
			labeled(i18n.T(i18n.KeyLabelSeedRatioLimitEdit), c.genSeedRatioEntry),
			labeled(i18n.T(i18n.KeyLabelSeedRatioMode), c.genSeedRatioMode),
			labeled(i18n.T(i18n.KeyLabelIdleSeedingLimit), c.genSeedIdleEntry),
			labeled(i18n.T(i18n.KeyLabelSeedIdleMode), c.genSeedIdleMode),
			labeled(i18n.T(i18n.KeyLabelPeerLimitEdit), c.genPeerLimitEntry),
			c.genHonorsSessionLimits,
			c.genSequentialDownload,
			labeled(i18n.T(i18n.KeyLabelGroup), c.genGroupSelect),
			labeled(i18n.T(i18n.KeyLabelLabelsEdit), c.genLabelsEntry),
		)
		return container.NewVBox(header, panel)
	}
	// Desktop: a four-column grid spanning the full pane width —
	// speed limits and their enabled checks, seeding limits, peer
	// limit and group, then modes and the remaining checks — with
	// labels full-width below. Each field's heading sits on the
	// same line, to the left of the field (labeledInline), so the
	// eye reads left to right. Checks carry their own label text,
	// so they are grid cells directly rather than labeled wrappers.
	desktopPanel := container.NewVBox(
		container.NewGridWithColumns(4,
			labeledInline(i18n.T(i18n.KeyLabelDownloadLimitShort), c.genDownloadLimitEntry),
			c.genDownloadLimitEnabled,
			labeledInline(i18n.T(i18n.KeyLabelUploadLimitShort), c.genUploadLimitEntry),
			c.genUploadLimitEnabled,
			labeledInline(i18n.T(i18n.KeyLabelSeedRatioLimit), c.genSeedRatioEntry),
			labeledInline(i18n.T(i18n.KeyLabelIdleSeedingShort), c.genSeedIdleEntry),
			labeledInline(i18n.T(i18n.KeyLabelPeerLimitShort), c.genPeerLimitEntry),
			labeledInline(i18n.T(i18n.KeyLabelGroup), c.genGroupSelect),
			labeledInline(i18n.T(i18n.KeyLabelSeedRatioMode), c.genSeedRatioMode),
			labeledInline(i18n.T(i18n.KeyLabelSeedIdleMode), c.genSeedIdleMode),
			c.genHonorsSessionLimits,
			c.genSequentialDownload,
		),
		labeledInline(i18n.T(i18n.KeyLabelLabelsShort), c.genLabelsEntry),
	)
	return container.NewVBox(header, desktopPanel)
}

// cappedWidthLayout sizes its single child to at most maxWidth,
// left-aligned, at the full height. Wider containers leave the
// remainder empty instead of stretching the child.
type cappedWidthLayout struct{ maxWidth float32 }

func (l cappedWidthLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) == 0 {
		return fyne.NewSize(0, 0)
	}
	min := objects[0].MinSize()
	if min.Width > l.maxWidth {
		min.Width = l.maxWidth
	}
	return min
}

func (l cappedWidthLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}
	width := size.Width
	if width > l.maxWidth {
		width = l.maxWidth
	}
	if width < 0 {
		width = 0
	}
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(width, size.Height))
}

// labeled stacks a wrapping label above a field (the mobile form
// pattern).
func labeled(label string, field fyne.CanvasObject) fyne.CanvasObject {
	l := widget.NewLabel(label)
	l.Wrapping = fyne.TextWrapWord
	return container.NewVBox(l, field)
}

// labeledInline puts a field's heading on the same line, to the
// left of the field, which expands to the remaining cell width
// (the desktop form pattern). The heading must report its full
// text width: a Truncation setting would shrink its MinSize to
// a single ellipsis glyph, leaving the heading at "..." and
// giving the field almost the whole cell. Callers use the short
// heading keys so the full text fits beside a small field.
func labeledInline(label string, field fyne.CanvasObject) fyne.CanvasObject {
	l := widget.NewLabel(label)
	return container.NewBorder(nil, nil, l, nil, field)
}

// limitModeOptions returns the Session/Global/Per-torrent mode labels
// shared by the seed-ratio and seed-idle mode selects.
func limitModeOptions() []string {
	return []string{
		i18n.T(i18n.KeyLabelLimitModeSession),
		i18n.T(i18n.KeyLabelLimitModeGlobal),
		i18n.T(i18n.KeyLabelLimitModePerTorrent),
	}
}

// limitModeForName maps a mode label (current language, with English
// fallbacks) to 0 (session), 1 (global) or 2 (per-torrent); unknown
// labels fall back to 0.
func limitModeForName(name string) int {
	switch name {
	case i18n.T(i18n.KeyLabelLimitModeGlobal), "Global":
		return 1
	case i18n.T(i18n.KeyLabelLimitModePerTorrent), "Per-torrent":
		return 2
	default:
		return 0
	}
}

// limitModeName maps a mode value to its label, defaulting to Session.
func limitModeName(mode int) string {
	switch mode {
	case 1:
		return i18n.T(i18n.KeyLabelLimitModeGlobal)
	case 2:
		return i18n.T(i18n.KeyLabelLimitModePerTorrent)
	default:
		return i18n.T(i18n.KeyLabelLimitModeSession)
	}
}

// setGeneralEditorEnabled enables or disables every General-tab
// editor control (disabled with no torrent selected).
func (c *controller) setGeneralEditorEnabled(enabled bool) {
	for _, obj := range c.generalEditControls {
		switch w := obj.(type) {
		case *widget.Entry:
			if enabled {
				w.Enable()
			} else {
				w.Disable()
			}
		case *widget.Check:
			if enabled {
				w.Enable()
			} else {
				w.Disable()
			}
		case *widget.Select:
			if enabled {
				w.Enable()
			} else {
				w.Disable()
			}
		}
	}
}

// populateGeneralEditor prefills the editor controls from g. The
// suppress flag keeps the OnChanged callbacks from re-sending what
// was just loaded.
func (c *controller) populateGeneralEditor(g *model.GeneralInfo) {
	if g == nil {
		return
	}
	c.suppressGeneralEdit = true
	defer func() { c.suppressGeneralEdit = false }()
	if c.genDownloadLimitEntry != nil {
		c.genDownloadLimitEntry.SetText(strconv.FormatInt(g.DownloadLimit, 10))
	}
	if c.genDownloadLimitEnabled != nil {
		c.genDownloadLimitEnabled.SetChecked(g.DownloadLimited)
	}
	if c.genUploadLimitEntry != nil {
		c.genUploadLimitEntry.SetText(strconv.FormatInt(g.UploadLimit, 10))
	}
	if c.genUploadLimitEnabled != nil {
		c.genUploadLimitEnabled.SetChecked(g.UploadLimited)
	}
	if c.genSeedRatioEntry != nil {
		c.genSeedRatioEntry.SetText(formatFloat(g.SeedRatioLimit))
	}
	if c.genSeedRatioMode != nil {
		c.genSeedRatioMode.SetSelected(limitModeName(g.SeedRatioMode))
	}
	if c.genSeedIdleEntry != nil {
		c.genSeedIdleEntry.SetText(strconv.FormatInt(g.SeedIdleLimit, 10))
	}
	if c.genSeedIdleMode != nil {
		c.genSeedIdleMode.SetSelected(limitModeName(g.SeedIdleMode))
	}
	if c.genPeerLimitEntry != nil {
		c.genPeerLimitEntry.SetText(strconv.Itoa(g.PeerLimit))
	}
	if c.genHonorsSessionLimits != nil {
		c.genHonorsSessionLimits.SetChecked(g.HonorsSessionLimits)
	}
	if c.genSequentialDownload != nil {
		c.genSequentialDownload.SetChecked(g.SequentialDownload)
	}
	if c.genGroupSelect != nil {
		c.refreshTorrentGroupOptions(g.Group)
	}
	if c.genLabelsEntry != nil {
		c.genLabelsEntry.SetText(strings.Join(g.Labels, ", "))
	}
}

// applyGeneralFields sends fields for the selected torrent in a
// goroutine, then reloads the details so the controls show the
// daemon's stored values. No-op while prefilled or with no selection.
func (c *controller) applyGeneralFields(fields map[string]any) {
	if c.suppressGeneralEdit || !c.hasSelection || len(fields) == 0 {
		return
	}
	id := c.selectedID
	go func() {
		err := c.currentClient().TorrentSetFields([]int64{id}, fields)
		fyne.Do(func() {
			if err != nil && c.detailsStatus != nil {
				c.detailsStatus.SetText(fmt.Sprintf("Set failed: %v", err))
				if c.window != nil {
					dialog.ShowError(err, c.window)
				}
			}
			if c.hasSelection && c.selectedID == id {
				c.loadDetails(id)
			}
		})
	}()
}

// onGeneralEntryError reports a bad entry value and reloads the
// details so the entry shows the stored value again.
func (c *controller) onGeneralEntryError(err error) {
	id := c.selectedID
	if c.detailsStatus != nil {
		c.detailsStatus.SetText(fmt.Sprintf("Set failed: %v", err))
	}
	if c.window != nil {
		dialog.ShowError(err, c.window)
	}
	if c.hasSelection && id > 0 {
		c.loadDetails(id)
	}
}

func (c *controller) onDownloadLimitSubmitted(text string) {
	if c.suppressGeneralEdit || !c.hasSelection {
		return
	}
	v, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil || v < 0 {
		c.onGeneralEntryError(fmt.Errorf("download-limit: %q", strings.TrimSpace(text)))
		return
	}
	c.applyGeneralFields(map[string]any{"download-limit": v})
}

func (c *controller) onDownloadLimitEnabledChanged(checked bool) {
	c.applyGeneralFields(map[string]any{"download-limit-enabled": checked})
}

func (c *controller) onUploadLimitSubmitted(text string) {
	if c.suppressGeneralEdit || !c.hasSelection {
		return
	}
	v, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil || v < 0 {
		c.onGeneralEntryError(fmt.Errorf("upload-limit: %q", strings.TrimSpace(text)))
		return
	}
	c.applyGeneralFields(map[string]any{"upload-limit": v})
}

func (c *controller) onUploadLimitEnabledChanged(checked bool) {
	c.applyGeneralFields(map[string]any{"upload-limit-enabled": checked})
}

func (c *controller) onSeedRatioSubmitted(text string) {
	if c.suppressGeneralEdit || !c.hasSelection {
		return
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		c.onGeneralEntryError(fmt.Errorf("seed-ratio-limit: %q", strings.TrimSpace(text)))
		return
	}
	c.applyGeneralFields(map[string]any{"seed-ratio-limit": v})
}

func (c *controller) onSeedIdleSubmitted(text string) {
	if c.suppressGeneralEdit || !c.hasSelection {
		return
	}
	v, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil || v < 0 {
		c.onGeneralEntryError(fmt.Errorf("seed-idle-limit: %q", strings.TrimSpace(text)))
		return
	}
	c.applyGeneralFields(map[string]any{"seed-idle-limit": v})
}

func (c *controller) onPeerLimitSubmitted(text string) {
	if c.suppressGeneralEdit || !c.hasSelection {
		return
	}
	v, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || v < -1 {
		c.onGeneralEntryError(fmt.Errorf("peer-limit: %q", strings.TrimSpace(text)))
		return
	}
	c.applyGeneralFields(map[string]any{"peer-limit": v})
}

func (c *controller) onGroupSelectChanged(name string) {
	if c.suppressGeneralEdit || !c.hasSelection {
		return
	}
	group := ""
	if name != i18n.T(i18n.KeyLabelNoGroup) && name != "No group" {
		group = name
	}
	c.applyGeneralFields(map[string]any{"group": group})
}

// torrentGroupOptions returns the group Select options: the
// No-group sentinel first, then every known group (c.groups),
// plus extra when it is a non-empty group not yet in the cache
// (so prefill never loses the torrent's current group).
func (c *controller) torrentGroupOptions(extra string) []string {
	opts := []string{i18n.T(i18n.KeyLabelNoGroup)}
	seen := map[string]bool{i18n.T(i18n.KeyLabelNoGroup): true}
	add := func(name string) {
		if name != "" && !seen[name] {
			seen[name] = true
			opts = append(opts, name)
		}
	}
	for _, g := range c.groups {
		add(g.Name)
	}
	add(extra)
	return opts
}

// refreshTorrentGroupOptions rebuilds the torrent group Select
// options from the cached groups, keeping the current selection
// (or extra, the torrent's group from a fresh details load).
func (c *controller) refreshTorrentGroupOptions(extra string) {
	if c.genGroupSelect == nil {
		return
	}
	current := c.genGroupSelect.Selected
	if extra != "" {
		current = extra
	}
	c.genGroupSelect.SetOptions(c.torrentGroupOptions(current))
	if current == "" || current == i18n.T(i18n.KeyLabelNoGroup) {
		c.genGroupSelect.SetSelected(i18n.T(i18n.KeyLabelNoGroup))
		return
	}
	c.genGroupSelect.SetSelected(current)
}

func (c *controller) onLabelsSubmitted(text string) {
	if c.suppressGeneralEdit || !c.hasSelection {
		return
	}
	var labels []string
	for _, part := range strings.Split(text, ",") {
		if part = strings.TrimSpace(part); part != "" {
			labels = append(labels, part)
		}
	}
	if labels == nil {
		labels = []string{}
	}
	c.applyGeneralFields(map[string]any{"labels": labels})
}

// buildGroupEditor builds the bandwidth-groups editor for the
// Server settings tab (groups are server-wide, not per-torrent):
// a Select over the groups from group-get, the selected group's
// download/upload limits (entry + enabled check, KiB/s) and
// honors-session-limits, and a name + Create row for new groups.
// group-set is an upsert — there is no delete in the RPC. On
// desktop the limits and their enabled checks sit in one row of a
// four-column grid; mobile keeps the label-above-field VBox.
func (c *controller) buildGroupEditor() fyne.CanvasObject {
	header := newGeneralSectionHeader(i18n.T(i18n.KeyLabelGroups))

	c.groupSelect = widget.NewSelect(nil, func(name string) {
		if c.suppressGroupEdit {
			return
		}
		c.selectedGroup = name
		c.populateGroupEditor(c.findGroup(name))
	})
	c.groupDownEntry = widget.NewEntry()
	c.groupDownEntry.SetPlaceHolder("KiB/s, -1 = unset")
	c.groupDownEntry.OnSubmitted = c.onGroupDownSubmitted
	c.groupDownEnabled = widget.NewCheck(i18n.T(i18n.KeyLabelSpeedLimitDownEnabled), func(checked bool) {
		c.applyGroupFields(map[string]any{"speed-limit-down-enabled": checked})
	})
	downRow := container.NewBorder(nil, nil, nil, c.groupDownEnabled, c.groupDownEntry)
	c.groupUpEntry = widget.NewEntry()
	c.groupUpEntry.SetPlaceHolder("KiB/s, -1 = unset")
	c.groupUpEntry.OnSubmitted = c.onGroupUpSubmitted
	c.groupUpEnabled = widget.NewCheck(i18n.T(i18n.KeyLabelSpeedLimitUpEnabled), func(checked bool) {
		c.applyGroupFields(map[string]any{"speed-limit-up-enabled": checked})
	})
	upRow := container.NewBorder(nil, nil, nil, c.groupUpEnabled, c.groupUpEntry)
	c.groupHonors = widget.NewCheck(i18n.T(i18n.KeyLabelHonorsSessionLimits), func(checked bool) {
		c.applyGroupFields(map[string]any{"honors-session-limits": checked})
	})
	c.groupNewNameEntry = widget.NewEntry()
	c.groupNewNameEntry.SetPlaceHolder(i18n.T(i18n.KeyLabelGroupName))
	c.groupCreateBtn = widget.NewButton(i18n.T(i18n.KeyLabelCreate), c.createGroup)
	createRow := container.NewBorder(nil, nil, nil, c.groupCreateBtn, c.groupNewNameEntry)

	if c.isMobile {
		panel := container.NewVBox(
			labeled(i18n.T(i18n.KeyLabelGroups), c.groupSelect),
			labeled(i18n.T(i18n.KeyLabelGroupDownLimit), downRow),
			labeled(i18n.T(i18n.KeyLabelGroupUpLimit), upRow),
			c.groupHonors,
			labeled(i18n.T(i18n.KeyLabelGroupName), createRow),
		)
		c.refreshGroups()
		return container.NewVBox(header, panel)
	}
	// Desktop: limits and enabled checks in one four-column row
	// (checks carry their own label text), then honors and the
	// Create row. Headings sit on the same line, to the left of
	// their fields (labeledInline), and the panel spans the
	// dialog's full width.
	desktopPanel := container.NewVBox(
		labeledInline(i18n.T(i18n.KeyLabelGroups), c.groupSelect),
		container.NewGridWithColumns(4,
			labeledInline(i18n.T(i18n.KeyLabelGroupDownLimitShort), c.groupDownEntry),
			c.groupDownEnabled,
			labeledInline(i18n.T(i18n.KeyLabelGroupUpLimitShort), c.groupUpEntry),
			c.groupUpEnabled,
		),
		c.groupHonors,
		labeledInline(i18n.T(i18n.KeyLabelGroupName), createRow),
	)
	c.refreshGroups()
	return container.NewVBox(header, desktopPanel)
}

// findGroup returns the cached group with the given name, or nil.
func (c *controller) findGroup(name string) *model.BandwidthGroup {
	for i := range c.groups {
		if c.groups[i].Name == name {
			return &c.groups[i]
		}
	}
	return nil
}

// refreshGroups reloads the group list (group-get) and repopulates
// both the Groups editor and the torrent group Select, preserving
// the currently selected group. No-op before a client exists.
func (c *controller) refreshGroups() {
	client := c.currentClient()
	if client == nil || c.groupSelect == nil {
		return
	}
	go func() {
		groups, err := client.GroupGet()
		fyne.Do(func() {
			if err != nil {
				if c.detailsStatus != nil {
					c.detailsStatus.SetText(fmt.Sprintf("Groups: %v", err))
				}
				return
			}
			c.groups = groups
			// Drop a selection the daemon no longer reports.
			if c.selectedGroup != "" && c.findGroup(c.selectedGroup) == nil {
				c.selectedGroup = ""
			}
			c.groupSelect.SetOptions(groupNames(c.groups))
			if c.selectedGroup != "" {
				c.populateGroupEditor(c.findGroup(c.selectedGroup))
			} else {
				c.suppressGroupEdit = true
				c.groupSelect.ClearSelected()
				c.populateGroupEditor(nil)
				c.suppressGroupEdit = false
			}
			if c.genGroupSelect != nil {
				c.refreshTorrentGroupOptions("")
			}
		})
	}()
}

// groupNames returns the cached group names in cache order.
func groupNames(groups []model.BandwidthGroup) []string {
	names := make([]string, 0, len(groups))
	for _, g := range groups {
		names = append(names, g.Name)
	}
	return names
}

// populateGroupEditor prefills the Groups editor from g (nil clears
// it), keeping the OnChanged callbacks quiet.
func (c *controller) populateGroupEditor(g *model.BandwidthGroup) {
	if c.groupDownEntry == nil {
		return
	}
	c.suppressGroupEdit = true
	defer func() { c.suppressGroupEdit = false }()
	if g == nil {
		c.groupDownEntry.SetText("")
		c.groupDownEnabled.SetChecked(false)
		c.groupUpEntry.SetText("")
		c.groupUpEnabled.SetChecked(false)
		c.groupHonors.SetChecked(false)
		return
	}
	c.groupDownEntry.SetText(strconv.FormatInt(g.SpeedLimitDown, 10))
	c.groupDownEnabled.SetChecked(g.SpeedLimitDownEnabled)
	c.groupUpEntry.SetText(strconv.FormatInt(g.SpeedLimitUp, 10))
	c.groupUpEnabled.SetChecked(g.SpeedLimitUpEnabled)
	c.groupHonors.SetChecked(g.HonorsSessionLimits)
}

// applyGroupFields sends one group-set for the selected group and
// reloads the group list so the editor shows the daemon's values.
func (c *controller) applyGroupFields(fields map[string]any) {
	if c.suppressGroupEdit || c.selectedGroup == "" || len(fields) == 0 {
		return
	}
	name := c.selectedGroup
	go func() {
		err := c.currentClient().GroupSet(name, fields)
		fyne.Do(func() {
			if err != nil {
				if c.detailsStatus != nil {
					c.detailsStatus.SetText(fmt.Sprintf("Group set failed: %v", err))
				}
				if c.window != nil {
					dialog.ShowError(err, c.window)
				}
				c.populateGroupEditor(c.findGroup(name))
				return
			}
			c.refreshGroups()
		})
	}()
}

func (c *controller) onGroupDownSubmitted(text string) {
	v, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil || v < -1 {
		if c.window != nil {
			dialog.ShowError(fmt.Errorf("speed-limit-down: %q", strings.TrimSpace(text)), c.window)
		}
		c.populateGroupEditor(c.findGroup(c.selectedGroup))
		return
	}
	c.applyGroupFields(map[string]any{"speed-limit-down": v})
}

func (c *controller) onGroupUpSubmitted(text string) {
	v, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil || v < -1 {
		if c.window != nil {
			dialog.ShowError(fmt.Errorf("speed-limit-up: %q", strings.TrimSpace(text)), c.window)
		}
		c.populateGroupEditor(c.findGroup(c.selectedGroup))
		return
	}
	c.applyGroupFields(map[string]any{"speed-limit-up": v})
}

// createGroup upserts the named group (a fresh group-set with no
// fields) and selects it once the list reloads.
func (c *controller) createGroup() {
	name := strings.TrimSpace(c.groupNewNameEntry.Text)
	if name == "" || c.groupNewNameEntry == nil {
		return
	}
	go func() {
		err := c.currentClient().GroupSet(name, nil)
		fyne.Do(func() {
			if err != nil {
				if c.detailsStatus != nil {
					c.detailsStatus.SetText(fmt.Sprintf("Group create failed: %v", err))
				}
				if c.window != nil {
					dialog.ShowError(err, c.window)
				}
				return
			}
			c.selectedGroup = name
			c.groupNewNameEntry.SetText("")
			c.refreshGroups()
		})
	}()
}
