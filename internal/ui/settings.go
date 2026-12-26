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
)

// showConnectionSettings opens the unified Settings dialog (M13);
// the Connection tab holds the profile-based connection controls.
// Kept as a wrapper for any old callers.
func (c *controller) showConnectionSettings() {
	c.showSettingsTabbed()
}

// buildConnectionSettings builds the Connection tab content: profile
// dropdown, Add/Edit/Delete, host/port/username/password/scheme,
// timeout and interval, a Save button that persists via
// saveProfileAndSettings (and keeps the dialog open), plus a Path
// mappings button. It replaces the body of the old standalone
// showConnectionSettings dialog.
func (c *controller) buildConnectionSettings() fyne.CanvasObject {
	p := c.app.Preferences()
	if len(c.profiles) == 0 {
		c.profiles = []ServerProfile{defaultProfile()}
		c.activeProfile = c.profiles[0].Name
	}

	nameEntry := widget.NewEntry()
	hostEntry := widget.NewEntry()
	portEntry := widget.NewEntry()
	userEntry := widget.NewEntry()
	passEntry := widget.NewPasswordEntry()
	schemeSelect := widget.NewSelect([]string{"http", "https"}, nil)
	intervalEntry := widget.NewEntry()
	intervalEntry.SetText(strconv.Itoa(p.IntWithFallback(prefInterval, defaultIntervalForDevice())))
	timeoutEntry := widget.NewEntry()
	timeoutEntry.SetText(strconv.Itoa(c.timeoutSeconds))
	urlInfo := widget.NewLabel("")
	urlInfo.Wrapping = fyne.TextWrapWord

	langSelect := widget.NewSelect([]string{i18n.DisplayName(i18n.LangEnglish), i18n.DisplayName(i18n.LangRussian)}, nil)
	if c.language == i18n.LangRussian {
		langSelect.SetSelected(i18n.DisplayName(i18n.LangRussian))
	} else {
		langSelect.SetSelected(i18n.DisplayName(i18n.LangEnglish))
	}
	restartNote := widget.NewLabel(i18n.T(i18n.KeyLabelLanguageRestartNote))
	restartNote.Wrapping = fyne.TextWrapWord

	profileNames := make([]string, 0, len(c.profiles))
	for _, prof := range c.profiles {
		profileNames = append(profileNames, prof.Name)
	}
	var profileSelect *widget.Select
	var suppressSelect bool
	loadFields := func(prof ServerProfile) {
		nameEntry.SetText(prof.Name)
		hostEntry.SetText(prof.Host)
		portEntry.SetText(strconv.Itoa(prof.Port))
		userEntry.SetText(prof.Username)
		passEntry.SetText(prof.Password)
		schemeSelect.SetSelected(prof.Scheme)
		urlInfo.SetText(profileURL(prof))
	}
	refreshProfileOptions := func(selectName string) {
		names := make([]string, 0, len(c.profiles))
		for _, prof := range c.profiles {
			names = append(names, prof.Name)
		}
		suppressSelect = true
		profileSelect.SetOptions(names)
		if selectName != "" {
			profileSelect.SetSelected(selectName)
		}
		suppressSelect = false
	}
	profileSelect = widget.NewSelect(profileNames, func(name string) {
		if suppressSelect {
			return
		}
		if prof, ok := findProfile(c.profiles, name); ok {
			loadFields(prof)
			// Switching profile reloads the client and refreshes.
			c.activeProfile = name
			p.SetString(prefActiveProfile, name)
			c.applyProfile(prof)
		}
	})
	suppressSelect = true
	profileSelect.SetSelected(c.activeProfile)
	suppressSelect = false
	if prof, ok := findProfile(c.profiles, c.activeProfile); ok {
		loadFields(prof)
	}

	addBtn := widget.NewButton(i18n.T(i18n.KeyLabelAddProfile), func() {
		// Create a new blank profile, persist it, and select it for editing.
		name := "New profile"
		for i := 1; ; i++ {
			candidate := name
			if i > 1 {
				candidate = fmt.Sprintf("%s %d", name, i)
			}
			if _, exists := findProfile(c.profiles, candidate); !exists {
				name = candidate
				break
			}
		}
		prof := ServerProfile{Name: name, Host: "", Port: defaultPort, Scheme: "http"}
		c.profiles = append(c.profiles, prof)
		p.SetString(prefProfiles, encodeProfiles(c.profiles))
		refreshProfileOptions(name)
		loadFields(prof)
	})
	editBtn := widget.NewButton(i18n.T(i18n.KeyLabelEditProfile), func() {
		if prof, ok := findProfile(c.profiles, profileSelect.Selected); ok {
			loadFields(prof)
		}
	})
	deleteBtn := widget.NewButton(i18n.T(i18n.KeyLabelDeleteProfile), func() {
		selected := profileSelect.Selected
		if len(c.profiles) <= 1 {
			dialog.ShowInformation(i18n.T(i18n.KeyDialogConnectionSettings), "Cannot delete the last profile", c.window)
			return
		}
		kept := c.profiles[:0]
		for _, prof := range c.profiles {
			if prof.Name != selected {
				kept = append(kept, prof)
			}
		}
		c.profiles = kept
		p.SetString(prefProfiles, encodeProfiles(c.profiles))
		next := c.profiles[0]
		refreshProfileOptions(next.Name)
		loadFields(next)
		if selected == c.activeProfile {
			c.activeProfile = next.Name
			p.SetString(prefActiveProfile, next.Name)
			c.applyProfile(next)
		}
	})

	form := widget.NewForm(
		widget.NewFormItem(i18n.T(i18n.KeyLabelProfileName), nameEntry),
		widget.NewFormItem(i18n.T(i18n.KeyLabelHost), hostEntry),
		widget.NewFormItem(i18n.T(i18n.KeyLabelPort), portEntry),
		widget.NewFormItem(i18n.T(i18n.KeyLabelUsername), userEntry),
		widget.NewFormItem(i18n.T(i18n.KeyLabelPassword), passEntry),
		widget.NewFormItem(i18n.T(i18n.KeyLabelScheme), schemeSelect),
		widget.NewFormItem("", urlInfo),
		widget.NewFormItem(i18n.T(i18n.KeyLabelRefreshInterval), intervalEntry),
		widget.NewFormItem(i18n.T(i18n.KeyLabelConnectionTimeout), timeoutEntry),
		widget.NewFormItem(i18n.T(i18n.KeyLabelLanguage), langSelect),
	)
	saveConn := func() {
		// Save as the current profile. If the name was changed, the
		// old entry is replaced by name match on the old selected
		// name: update in place when possible.
		newName := strings.TrimSpace(nameEntry.Text)
		prof := ServerProfile{
			Name:     newName,
			Host:     strings.TrimSpace(hostEntry.Text),
			Port:     parsePort(portEntry.Text),
			Username: userEntry.Text,
			Password: passEntry.Text,
			Scheme:   schemeSelect.Selected,
		}
		if prof.Host == "" {
			dialog.ShowError(fmt.Errorf("host is required"), c.window)
			return
		}
		if prof.Name == "" {
			prof.Name = profileSelect.Selected
		}
		interval, err := strconv.Atoi(intervalEntry.Text)
		if err != nil || interval < 1 {
			interval = defaultIntervalForDevice()
		}
		timeout, err := strconv.Atoi(timeoutEntry.Text)
		if err != nil || timeout < 1 {
			timeout = 30
		}
		// If renamed, drop the old-name entry so saveProfileAndSettings
		// appends the new one without a duplicate.
		if oldName := profileSelect.Selected; oldName != "" && oldName != prof.Name {
			kept := make([]ServerProfile, 0, len(c.profiles))
			for _, existing := range c.profiles {
				if existing.Name != oldName {
					kept = append(kept, existing)
				}
			}
			c.profiles = kept
		}
		c.saveProfileAndSettings(prof, interval, timeout)
		lang := i18n.LangEnglish
		if langSelect.Selected == i18n.DisplayName(i18n.LangRussian) {
			lang = i18n.LangRussian
		}
		if lang != c.language {
			c.language = lang
			p.SetString(prefLanguage, lang)
			i18n.SetLanguage(lang)
		}
	}
	content := container.NewVBox(
		container.NewHBox(
			widget.NewLabel(i18n.T(i18n.KeyLabelProfile)+":"), profileSelect,
			addBtn, editBtn, deleteBtn,
		),
		form,
		restartNote,
		container.NewHBox(
			widget.NewButton(i18n.T(i18n.KeyPathMappings), c.showPathMappingsDialog),
			widget.NewButton(i18n.T(i18n.KeyLabelSave), saveConn),
		),
	)
	// Use a scrollable container so the tab is not cut off. The
	// dialog-level Close button closes the whole Settings dialog.
	return container.NewVScroll(content)
}

func parsePort(s string) int {
	if port, err := strconv.Atoi(strings.TrimSpace(s)); err == nil && port > 0 && port <= 65535 {
		return port
	}
	return defaultPort
}

// showServerSettings opens the unified Settings dialog (M13); the
// Server tab holds the session-get info and download-dir /
// seed-ratio controls. Kept as a wrapper for any old callers.
func (c *controller) showServerSettings() {
	c.showSettingsTabbed()
}

// buildServerSettingsContent builds the Server tab content:
// session-get info (version, RPC version, free space) and editable
// download-dir / seed-ratio settings (session-set). Fetch is async;
// Set applies immediately. The download-dir entry is on its own
// full-width row (label above), plus seed-ratio-limit /
// seed-ratio-limited, in scrollable content.
func (c *controller) buildServerSettingsContent() fyne.CanvasObject {
	infoLabel := widget.NewLabel("Loading…")
	infoLabel.Wrapping = fyne.TextWrapWord
	freeLabel := widget.NewLabel("")
	freeLabel.Wrapping = fyne.TextWrapWord
	downloadDirEntry := widget.NewEntry()
	downloadDirEntry.SetPlaceHolder("/home/user/Downloads")
	seedRatioEntry := widget.NewEntry()
	seedRatioEntry.SetPlaceHolder("e.g. 2.0 (-1 = unlimited)")
	seedRatioLimitedCheck := widget.NewCheck(i18n.T(i18n.KeyLabelSeedRatioLimited), nil)

	refresh := func() {
		infoLabel.SetText("Loading…")
		freeLabel.SetText("")
		go func() {
			client := c.currentClient()
			info, err := client.SessionGet()
			if err != nil {
				fyne.Do(func() {
					infoLabel.SetText(fmt.Sprintf("Session error: %v", err))
				})
				return
			}
			fyne.Do(func() {
				infoLabel.SetText(fmt.Sprintf("%s: %s  %s: %d",
					i18n.T(i18n.KeyLabelServerVersion), info.Version,
					i18n.T(i18n.KeyLabelRPCVersion), info.RPCVersion))
				if info.DownloadDir != "" && downloadDirEntry.Text == "" {
					downloadDirEntry.SetText(info.DownloadDir)
				}
				// Populate seed-ratio fields from session-get when
				// reported (Transmission 4.x); defaults 0/false if
				// the daemon omits them.
				seedRatioEntry.SetText(formatFloat(info.SeedRatioLimit))
				seedRatioLimitedCheck.SetChecked(info.SeedRatioLimited)
			})
			if info.DownloadDir != "" {
				free, ferr := client.FreeSpace(info.DownloadDir)
				fyne.Do(func() {
					if ferr != nil {
						freeLabel.SetText(fmt.Sprintf("%s: error: %v", i18n.T(i18n.KeyLabelFreeSpace), ferr))
					} else {
						freeLabel.SetText(fmt.Sprintf("%s: %s", i18n.T(i18n.KeyLabelFreeSpace), formatBytes(free)))
					}
				})
			}
		}()
	}
	setBtn := widget.NewButton(i18n.T(i18n.KeyLabelSetDownloadDir), func() {
		newDir := strings.TrimSpace(downloadDirEntry.Text)
		if newDir == "" {
			dialog.ShowError(fmt.Errorf("download-dir is empty"), c.window)
			return
		}
		go func() {
			err := c.currentClient().SessionSet(map[string]any{"download-dir": newDir})
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(err, c.window)
					return
				}
				refresh()
				c.requestRefresh()
			})
		}()
	})
	setSeedRatioBtn := widget.NewButton(i18n.T(i18n.KeyLabelSetSeedRatio), func() {
		limit, err := strconv.ParseFloat(strings.TrimSpace(seedRatioEntry.Text), 64)
		if err != nil {
			dialog.ShowError(fmt.Errorf("seed-ratio-limit: %v", err), c.window)
			return
		}
		go func() {
			err := c.currentClient().SessionSet(map[string]any{
				"seed-ratio-limit":   limit,
				"seed-ratio-limited": seedRatioLimitedCheck.Checked,
			})
			fyne.Do(func() {
				if err != nil {
					dialog.ShowError(err, c.window)
					return
				}
				refresh()
			})
		}()
	})
	content := container.NewVBox(
		infoLabel,
		freeLabel,
		widget.NewButton(i18n.T(i18n.KeyRefreshNow), refresh),
		widget.NewLabel(i18n.T(i18n.KeyLabelDownloadDir)+":"),
		downloadDirEntry,
		setBtn,
		widget.NewLabel(i18n.T(i18n.KeyLabelSeedRatioLimit)+":"),
		seedRatioEntry,
		seedRatioLimitedCheck,
		setSeedRatioBtn,
	)
	refresh()
	return container.NewVScroll(content)
}

// showSettingsTabbed opens the unified Settings dialog (M13) with
// Connection, Server, Appearance and About tabs. Desktop size
// 720x520; mobile ~90% of the window (via dialogSize).
func (c *controller) showSettingsTabbed() {
	aboutLabel := widget.NewLabel(fmt.Sprintf(i18n.T(i18n.KeyLabelAboutText), Version))
	aboutLabel.Wrapping = fyne.TextWrapWord
	tabs := container.NewAppTabs(
		container.NewTabItem(i18n.T(i18n.KeyDialogConnectionSettings), c.buildConnectionSettings()),
		container.NewTabItem(i18n.T(i18n.KeyDialogServerSettings), c.buildServerSettingsContent()),
		container.NewTabItem(i18n.T(i18n.KeyDialogAppearance), c.buildAppearanceContent()),
		container.NewTabItem(i18n.T(i18n.KeyDialogAbout), container.NewVScroll(aboutLabel)),
	)
	tabs.SetTabLocation(container.TabLocationTop)
	d := dialog.NewCustom(i18n.T(i18n.KeySettings), i18n.T(i18n.KeyLabelClose), tabs, c.window)
	if !c.isMobile {
		d.Resize(fyne.NewSize(720, 520))
	} else {
		d.Resize(c.dialogSize())
	}
	d.Show()
}

// showPathMappingsDialog manages remote -> local path mappings.
func (c *controller) showPathMappingsDialog() {
	rowsBox := container.NewVBox()
	type row struct {
		remote *widget.Entry
		local  *widget.Entry
		box    fyne.CanvasObject
	}
	var rows []*row
	addRow := func(remote, local string) {
		r := &row{remote: widget.NewEntry(), local: widget.NewEntry()}
		r.remote.SetText(remote)
		r.local.SetText(local)
		removeBtn := widget.NewButton(i18n.T(i18n.KeyLabelRemoveMapping), func() {
			for i, existing := range rows {
				if existing == r {
					rows = append(rows[:i], rows[i+1:]...)
					break
				}
			}
			rowsBox.Remove(r.box)
			rowsBox.Refresh()
		})
		r.box = container.NewHBox(
			widget.NewLabel(i18n.T(i18n.KeyLabelPathMappingRemote)+":"),
			r.remote,
			widget.NewLabel(i18n.T(i18n.KeyLabelPathMappingLocal)+":"),
			r.local,
			removeBtn,
		)
		rows = append(rows, r)
		rowsBox.Add(r.box)
	}
	for _, m := range c.pathMappings {
		addRow(m.Remote, m.Local)
	}
	addBtn := widget.NewButton(i18n.T(i18n.KeyLabelAddMapping), func() { addRow("", "") })
	content := container.NewVBox(
		container.NewHBox(widget.NewLabel(i18n.T(i18n.KeyLabelPathMappingRemote)+" -> "+i18n.T(i18n.KeyLabelPathMappingLocal)), addBtn),
		container.NewVScroll(rowsBox),
	)
	d := dialog.NewCustomConfirm(i18n.T(i18n.KeyDialogPathMappings), i18n.T(i18n.KeyLabelSave), i18n.T(i18n.KeyLabelCancel), content, func(ok bool) {
		if !ok {
			return
		}
		var mappings []PathMapping
		for _, r := range rows {
			remote := strings.TrimSpace(r.remote.Text)
			local := strings.TrimSpace(r.local.Text)
			if remote != "" && local != "" {
				mappings = append(mappings, PathMapping{Remote: remote, Local: local})
			}
		}
		c.savePathMappings(mappings)
	}, c.window)
	if !c.isMobile {
		d.Resize(fyne.NewSize(720, 480))
	} else {
		d.Resize(c.dialogSize())
	}
	d.Show()
}
