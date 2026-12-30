package ui

import (
	"fmt"
	"net/url"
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
	rpcPathEntry := widget.NewEntry()
	rpcPathEntry.SetPlaceHolder(defaultRPCPath)
	useProxyCheck := widget.NewCheck(i18n.T(i18n.KeyLabelUseProxy), nil)
	proxyHostEntry := widget.NewEntry()
	proxyPortEntry := widget.NewEntry()
	proxySocks5Check := widget.NewCheck(i18n.T(i18n.KeyLabelProxySocks5), nil)
	proxyUserEntry := widget.NewEntry()
	proxyPassEntry := widget.NewPasswordEntry()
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
		// Show the values that will actually be used: a stored
		// profile saved before a field had a default (e.g. an
		// empty RPC path) must display that default, not "".
		prof = normalizeProfile(prof)
		nameEntry.SetText(prof.Name)
		hostEntry.SetText(prof.Host)
		portEntry.SetText(strconv.Itoa(prof.Port))
		userEntry.SetText(prof.Username)
		passEntry.SetText(prof.Password)
		schemeSelect.SetSelected(prof.Scheme)
		rpcPathEntry.SetText(prof.RPCPath)
		useProxyCheck.SetChecked(prof.UseProxy)
		proxyHostEntry.SetText(prof.ProxyHost)
		if prof.ProxyPort > 0 {
			proxyPortEntry.SetText(strconv.Itoa(prof.ProxyPort))
		} else {
			proxyPortEntry.SetText("")
		}
		proxySocks5Check.SetChecked(prof.ProxySocks5)
		proxyUserEntry.SetText(prof.ProxyUser)
		proxyPassEntry.SetText(prof.ProxyPass)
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
		prof := ServerProfile{Name: name, Host: "", Port: envPort(), Scheme: "http", RPCPath: defaultRPCPath}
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

	form := c.makeForm([]formField{
		{label: i18n.T(i18n.KeyLabelProfileName), widget: nameEntry},
		{label: i18n.T(i18n.KeyLabelHost), widget: hostEntry},
		{label: i18n.T(i18n.KeyLabelPort), widget: portEntry},
		{label: i18n.T(i18n.KeyLabelUsername), widget: userEntry},
		{label: i18n.T(i18n.KeyLabelPassword), widget: passEntry},
		{label: i18n.T(i18n.KeyLabelScheme), widget: schemeSelect},
		{label: i18n.T(i18n.KeyLabelRPCPath), widget: rpcPathEntry},
		{label: i18n.T(i18n.KeyLabelUseProxy), widget: useProxyCheck},
		{label: i18n.T(i18n.KeyLabelProxyHost), widget: proxyHostEntry},
		{label: i18n.T(i18n.KeyLabelProxyPort), widget: proxyPortEntry},
		{label: i18n.T(i18n.KeyLabelProxySocks5), widget: proxySocks5Check},
		{label: i18n.T(i18n.KeyLabelProxyUser), widget: proxyUserEntry},
		{label: i18n.T(i18n.KeyLabelProxyPassword), widget: proxyPassEntry},
		{label: "", widget: urlInfo},
		{label: i18n.T(i18n.KeyLabelRefreshInterval), widget: intervalEntry},
		{label: i18n.T(i18n.KeyLabelConnectionTimeout), widget: timeoutEntry},
		{label: i18n.T(i18n.KeyLabelLanguage), widget: langSelect},
	})
	saveConn := func() {
		// Save as the current profile. If the name was changed, the
		// old entry is replaced by name match on the old selected
		// name: update in place when possible.
		newName := strings.TrimSpace(nameEntry.Text)
		// ProxyPort: only set when parsed > 0; normalizeProfile (via
		// saveProfileAndSettings) fills 1080/8080 when UseProxy.
		proxyPort := 0
		if parsed, err := strconv.Atoi(strings.TrimSpace(proxyPortEntry.Text)); err == nil && parsed > 0 && parsed <= 65535 {
			proxyPort = parsed
		}
		prof := ServerProfile{
			Name:        newName,
			Host:        strings.TrimSpace(hostEntry.Text),
			Port:        parsePort(portEntry.Text),
			Username:    userEntry.Text,
			Password:    passEntry.Text,
			Scheme:      schemeSelect.Selected,
			RPCPath:     strings.TrimSpace(rpcPathEntry.Text),
			UseProxy:    useProxyCheck.Checked,
			ProxyHost:   strings.TrimSpace(proxyHostEntry.Text),
			ProxyPort:   proxyPort,
			ProxyUser:   proxyUserEntry.Text,
			ProxyPass:   proxyPassEntry.Text,
			ProxySocks5: proxySocks5Check.Checked,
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
		// Refresh the dropdown in place: without this a rename kept
		// showing the old name (and a cleared RPC path stayed empty)
		// until the dialog was reopened. loadFields also re-displays
		// the normalized profile (e.g. the default RPC path).
		refreshProfileOptions(prof.Name)
		loadFields(prof)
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
	profileRow := func() fyne.CanvasObject {
		if c.isMobile {
			// Full-width profile select above a 3-up button grid,
			// instead of a single HBox that overflows ~360px.
			return container.NewVBox(
				profileSelect,
				container.NewGridWithColumns(3, addBtn, editBtn, deleteBtn),
			)
		}
		return container.NewHBox(
			widget.NewLabel(i18n.T(i18n.KeyLabelProfile)+":"), profileSelect,
			addBtn, editBtn, deleteBtn,
		)
	}
	buttonRow := func() fyne.CanvasObject {
		pathMappingsBtn := widget.NewButton(i18n.T(i18n.KeyPathMappings), c.showPathMappingsDialog)
		saveBtn := widget.NewButton(i18n.T(i18n.KeyLabelSave), saveConn)
		if c.isMobile {
			return container.NewGridWithColumns(2, pathMappingsBtn, saveBtn)
		}
		return container.NewHBox(pathMappingsBtn, saveBtn)
	}
	content := container.NewVBox(
		profileRow(),
		form,
		restartNote,
		buttonRow(),
	)
	// Use a scrollable container so the tab is not cut off. The
	// dialog-level Close button closes the whole Settings dialog.
	return c.scrollableVScroll(content)
}

func parsePort(s string) int {
	if port, err := strconv.Atoi(strings.TrimSpace(s)); err == nil && port > 0 && port <= 65535 {
		return port
	}
	return envPort()
}

// showServerSettings opens the unified Settings dialog (M13); the
// Server tab holds the session-get info and download-dir /
// seed-ratio controls. Kept as a wrapper for any old callers.
func (c *controller) showServerSettings() {
	c.showSettingsTabbed()
}

// buildServerSettingsContent builds the Server tab content:
// session-get info (version, RPC version, free space), download-dir
// / seed-ratio (own Set buttons), plus cache/idle-seeding, peer port
// & forwarding, encryption, peer limits & discovery, speed limits and
// queues, applied together by one "Save server settings" button.
// Fetch is async; refresh populates all fields from session-get.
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

	cacheSizeEntry := widget.NewEntry()
	idleSeedingLimitEntry := widget.NewEntry()
	idleSeedingLimitEnabledCheck := widget.NewCheck(i18n.T(i18n.KeyLabelIdleSeedingLimitEnabled), nil)
	peerPortEntry := widget.NewEntry()
	portForwardingEnabledCheck := widget.NewCheck(i18n.T(i18n.KeyLabelPortForwardingEnabled), nil)
	portTestResult := widget.NewLabel("")
	encryptionSelect := widget.NewSelect([]string{"required", "preferred", "allowed", "tolerated"}, nil)
	peerLimitGlobalEntry := widget.NewEntry()
	pexEnabledCheck := widget.NewCheck(i18n.T(i18n.KeyLabelPexEnabled), nil)
	dhtEnabledCheck := widget.NewCheck(i18n.T(i18n.KeyLabelDHTEnabled), nil)
	lpdEnabledCheck := widget.NewCheck(i18n.T(i18n.KeyLabelLPDEnabled), nil)
	utpEnabledCheck := widget.NewCheck(i18n.T(i18n.KeyLabelUTPEnabled), nil)
	speedLimitDownEntry := widget.NewEntry()
	speedLimitDownEnabledCheck := widget.NewCheck(i18n.T(i18n.KeyLabelSpeedLimitDownEnabled), nil)
	speedLimitUpEntry := widget.NewEntry()
	speedLimitUpEnabledCheck := widget.NewCheck(i18n.T(i18n.KeyLabelSpeedLimitUpEnabled), nil)
	downloadQueueEnabledCheck := widget.NewCheck(i18n.T(i18n.KeyLabelDownloadQueueEnabled), nil)
	downloadQueueSizeEntry := widget.NewEntry()
	seedQueueEnabledCheck := widget.NewCheck(i18n.T(i18n.KeyLabelSeedQueueEnabled), nil)
	seedQueueSizeEntry := widget.NewEntry()
	queueStalledEnabledCheck := widget.NewCheck(i18n.T(i18n.KeyLabelQueueStalledEnabled), nil)
	queueStalledMinutesEntry := widget.NewEntry()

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
					i18n.T(i18n.KeyLabelServerVersion), displayServerVersion(info.Version),
					i18n.T(i18n.KeyLabelRPCVersion), info.RPCVersion))
				if info.DownloadDir != "" && downloadDirEntry.Text == "" {
					downloadDirEntry.SetText(info.DownloadDir)
				}
				seedRatioEntry.SetText(formatFloat(info.SeedRatioLimit))
				seedRatioLimitedCheck.SetChecked(info.SeedRatioLimited)
				cacheSizeEntry.SetText(strconv.Itoa(info.CacheSizeMB))
				idleSeedingLimitEntry.SetText(strconv.Itoa(info.IdleSeedingLimit))
				idleSeedingLimitEnabledCheck.SetChecked(info.IdleSeedingLimitEnabled)
				peerPortEntry.SetText(strconv.Itoa(info.PeerPort))
				portForwardingEnabledCheck.SetChecked(info.PortForwardingEnabled)
				if info.Encryption != "" {
					encryptionSelect.SetSelected(info.Encryption)
				}
				peerLimitGlobalEntry.SetText(strconv.Itoa(info.PeerLimitGlobal))
				pexEnabledCheck.SetChecked(info.PexEnabled)
				dhtEnabledCheck.SetChecked(info.DHTEnabled)
				lpdEnabledCheck.SetChecked(info.LPDEnabled)
				utpEnabledCheck.SetChecked(info.UTPEnabled)
				speedLimitDownEntry.SetText(strconv.Itoa(info.SpeedLimitDown))
				speedLimitDownEnabledCheck.SetChecked(info.SpeedLimitDownEnabled)
				speedLimitUpEntry.SetText(strconv.Itoa(info.SpeedLimitUp))
				speedLimitUpEnabledCheck.SetChecked(info.SpeedLimitUpEnabled)
				downloadQueueEnabledCheck.SetChecked(info.DownloadQueueEnabled)
				downloadQueueSizeEntry.SetText(strconv.Itoa(info.DownloadQueueSize))
				seedQueueEnabledCheck.SetChecked(info.SeedQueueEnabled)
				seedQueueSizeEntry.SetText(strconv.Itoa(info.SeedQueueSize))
				queueStalledEnabledCheck.SetChecked(info.QueueStalledEnabled)
				queueStalledMinutesEntry.SetText(strconv.Itoa(info.QueueStalledMinutes))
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
	var testPortBtn *widget.Button
	testPortBtn = widget.NewButton(i18n.T(i18n.KeyLabelTestPort), func() {
		// Show feedback synchronously, before the request: the
		// daemon may take seconds, and a disabled button also
		// guards against double-clicks while it is running.
		testPortBtn.Disable()
		portTestResult.SetText(i18n.T(i18n.KeyLabelPortTestTesting))
		go func() {
			open, ipProtocol, err := c.currentClient().PortTestDetailed()
			fyne.Do(func() {
				testPortBtn.Enable()
				if err != nil {
					portTestResult.SetText(fmt.Sprintf("%s: %v", i18n.T(i18n.KeyLabelTestPort), err))
					return
				}
				result := i18n.T(i18n.KeyLabelPortTestClosed)
				if open {
					result = i18n.T(i18n.KeyLabelPortTestOpen)
				}
				if ipProtocol != "" {
					result = fmt.Sprintf("%s (%s)", result, ipProtocol)
				}
				portTestResult.SetText(result)
			})
		}()
	})
	saveServerSettingsBtn := widget.NewButton(i18n.T(i18n.KeyLabelSaveServerSettings), func() {
		fields := make(map[string]any)
		addInt := func(entry *widget.Entry, key string) bool {
			s := strings.TrimSpace(entry.Text)
			if s == "" {
				return true
			}
			v, err := strconv.Atoi(s)
			if err != nil {
				dialog.ShowError(fmt.Errorf("%s: %v", key, err), c.window)
				return false
			}
			fields[key] = v
			return true
		}
		for _, p := range []struct {
			entry *widget.Entry
			key   string
		}{
			{cacheSizeEntry, "cache-size-mb"},
			{idleSeedingLimitEntry, "idle-seeding-limit"},
			{peerPortEntry, "peer-port"},
			{peerLimitGlobalEntry, "peer-limit-global"},
			{speedLimitDownEntry, "speed-limit-down"},
			{speedLimitUpEntry, "speed-limit-up"},
			{downloadQueueSizeEntry, "download-queue-size"},
			{seedQueueSizeEntry, "seed-queue-size"},
			{queueStalledMinutesEntry, "queue-stalled-minutes"},
		} {
			if !addInt(p.entry, p.key) {
				return
			}
		}
		fields["idle-seeding-limit-enabled"] = idleSeedingLimitEnabledCheck.Checked
		fields["port-forwarding-enabled"] = portForwardingEnabledCheck.Checked
		if encryptionSelect.Selected != "" {
			fields["encryption"] = encryptionSelect.Selected
		}
		fields["pex-enabled"] = pexEnabledCheck.Checked
		fields["dht-enabled"] = dhtEnabledCheck.Checked
		fields["lpd-enabled"] = lpdEnabledCheck.Checked
		fields["utp-enabled"] = utpEnabledCheck.Checked
		fields["speed-limit-down-enabled"] = speedLimitDownEnabledCheck.Checked
		fields["speed-limit-up-enabled"] = speedLimitUpEnabledCheck.Checked
		fields["download-queue-enabled"] = downloadQueueEnabledCheck.Checked
		fields["seed-queue-enabled"] = seedQueueEnabledCheck.Checked
		fields["queue-stalled-enabled"] = queueStalledEnabledCheck.Checked
		if len(fields) == 0 {
			return
		}
		go func() {
			err := c.currentClient().SessionSet(fields)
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
	cacheForm := c.makeForm([]formField{
		{label: i18n.T(i18n.KeyLabelCacheSizeMB), widget: cacheSizeEntry},
		{label: i18n.T(i18n.KeyLabelIdleSeedingLimit), widget: idleSeedingLimitEntry},
		{label: "", widget: idleSeedingLimitEnabledCheck},
	})
	peerForm := c.makeForm([]formField{
		{label: i18n.T(i18n.KeyLabelPeerPort), widget: peerPortEntry},
		{label: "", widget: portForwardingEnabledCheck},
		{label: i18n.T(i18n.KeyLabelEncryption), widget: encryptionSelect},
	})
	discoveryForm := c.makeForm([]formField{
		{label: i18n.T(i18n.KeyLabelPeerLimitGlobal), widget: peerLimitGlobalEntry},
		{label: "", widget: pexEnabledCheck},
		{label: "", widget: dhtEnabledCheck},
		{label: "", widget: lpdEnabledCheck},
		{label: "", widget: utpEnabledCheck},
	})
	speedForm := c.makeForm([]formField{
		{label: i18n.T(i18n.KeyLabelSpeedLimitDown), widget: speedLimitDownEntry},
		{label: "", widget: speedLimitDownEnabledCheck},
		{label: i18n.T(i18n.KeyLabelSpeedLimitUp), widget: speedLimitUpEntry},
		{label: "", widget: speedLimitUpEnabledCheck},
	})
	queueForm := c.makeForm([]formField{
		{label: "", widget: downloadQueueEnabledCheck},
		{label: i18n.T(i18n.KeyLabelDownloadQueueSize), widget: downloadQueueSizeEntry},
		{label: "", widget: seedQueueEnabledCheck},
		{label: i18n.T(i18n.KeyLabelSeedQueueSize), widget: seedQueueSizeEntry},
		{label: "", widget: queueStalledEnabledCheck},
		{label: i18n.T(i18n.KeyLabelQueueStalledMinutes), widget: queueStalledMinutesEntry},
	})
	testPortRow := func() fyne.CanvasObject {
		if c.isMobile {
			return container.NewVBox(testPortBtn, portTestResult)
		}
		return container.NewHBox(testPortBtn, portTestResult)
	}
	// No Refresh button: refresh() runs when the tab opens and
	// after each setter, and the status bar updates free space
	// from the poll loop.
	content := container.NewVBox(
		infoLabel,
		freeLabel,
		widget.NewLabel(i18n.T(i18n.KeyLabelDownloadDir)+":"),
		downloadDirEntry,
		setBtn,
		widget.NewLabel(i18n.T(i18n.KeyLabelSeedRatioLimit)+":"),
		seedRatioEntry,
		seedRatioLimitedCheck,
		setSeedRatioBtn,
		widget.NewLabel(i18n.T(i18n.KeyLabelCacheIdleSection)),
		cacheForm,
		widget.NewLabel(i18n.T(i18n.KeyLabelPeerSection)),
		peerForm,
		testPortRow(),
		widget.NewLabel(i18n.T(i18n.KeyLabelDiscoverySection)),
		discoveryForm,
		widget.NewLabel(i18n.T(i18n.KeyLabelSpeedLimitsSection)),
		speedForm,
		widget.NewLabel(i18n.T(i18n.KeyLabelQueuesSection)),
		queueForm,
		// Bandwidth groups are server-wide (group-get/group-set),
		// so they are edited here, not per torrent.
		c.buildGroupEditor(),
		saveServerSettingsBtn,
	)
	refresh()
	return c.scrollableVScroll(content)
}

// settingsDialogSize returns the desktop Settings dialog size for a
// window of windowSize: 60% of the window width (minimum 720, capped
// at 85%) by 65% of the window height (minimum 520, capped at 90%).
// Unknown (non-positive) window sizes fall back to 720x520.
func settingsDialogSize(windowSize fyne.Size) fyne.Size {
	if windowSize.Width <= 0 || windowSize.Height <= 0 {
		return fyne.NewSize(720, 520)
	}
	w := clampDialogSize(int(float64(windowSize.Width)*0.6), 720, int(float64(windowSize.Width)*0.85))
	h := clampDialogSize(int(float64(windowSize.Height)*0.65), 520, int(float64(windowSize.Height)*0.9))
	return fyne.NewSize(float32(w), float32(h))
}

func clampDialogSize(v, min, max int) int {
	if v < min {
		v = min
	}
	if v > max {
		v = max
	}
	return v
}

// aboutLinkRow renders a heading above a clickable URL for the
// About tab (the original app's repo and this Fyne rewrite's repo).
func aboutLinkRow(heading, rawURL string) fyne.CanvasObject {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed == nil {
		return widget.NewLabel(rawURL)
	}
	return container.NewVBox(
		widget.NewLabel(heading),
		widget.NewHyperlink(rawURL, parsed),
	)
}

// showSettingsTabbed opens the unified Settings dialog (M13) with
// Connection, Server, Appearance and About tabs. Desktop size is
// settingsDialogSize(window); mobile ~90% of the window (via dialogSize).
func (c *controller) showSettingsTabbed() {
	aboutLabel := widget.NewLabel(fmt.Sprintf(i18n.T(i18n.KeyLabelAboutText), Version))
	aboutLabel.Wrapping = fyne.TextWrapWord
	aboutContent := container.NewVBox(
		aboutLabel,
		aboutLinkRow(i18n.T(i18n.KeyLabelAboutOriginal), "https://github.com/transmission-remote-gui/transgui"),
		aboutLinkRow(i18n.T(i18n.KeyLabelAboutThisProject), "https://github.com/rioky/transgui-fyne"),
	)
	tabs := container.NewAppTabs(
		container.NewTabItem(i18n.T(i18n.KeyDialogConnectionSettings), c.buildConnectionSettings()),
		container.NewTabItem(i18n.T(i18n.KeyDialogServerSettings), c.buildServerSettingsContent()),
		container.NewTabItem(i18n.T(i18n.KeyDialogAppearance), c.buildAppearanceContent()),
		container.NewTabItem(i18n.T(i18n.KeyDialogHotkeys), c.buildHotkeysContent()),
		container.NewTabItem(i18n.T(i18n.KeyDialogAbout), container.NewVScroll(aboutContent)),
	)
	tabs.SetTabLocation(container.TabLocationTop)
	d := dialog.NewCustom(i18n.T(i18n.KeySettings), i18n.T(i18n.KeyLabelClose), tabs, c.window)
	if !c.isMobile {
		var windowSize fyne.Size
		if c.window != nil && c.window.Canvas() != nil {
			windowSize = c.window.Canvas().Size()
		}
		c.showDialog(d, settingsDialogSize(windowSize))
	} else {
		c.showDialog(d, fyne.NewSize(0, 0))
	}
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
	var mappingsScroll *container.Scroll // set below; addRow wraps entries once it exists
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
		// VBox (not HBox) so each entry expands to the full dialog
		// width: remote label above the remote entry, local label
		// above the local entry, Remove on its own line. A single
		// mapping fits without scrolling; many mappings scroll via
		// the VScroll wrapping rowsBox.
		r.box = container.NewVBox(
			widget.NewLabel(i18n.T(i18n.KeyLabelPathMappingRemote)+":"),
			r.remote,
			widget.NewLabel(i18n.T(i18n.KeyLabelPathMappingLocal)+":"),
			r.local,
			removeBtn,
		)
		rows = append(rows, r)
		rowsBox.Add(r.box)
		if mappingsScroll != nil {
			installScrollEntryOverlays(r.box, mappingsScroll, c.isMobile)
			mappingsScroll.Refresh()
		}
	}
	for _, m := range c.pathMappings {
		addRow(m.Remote, m.Local)
	}
	addBtn := widget.NewButton(i18n.T(i18n.KeyLabelAddMapping), func() { addRow("", "") })
	// Border (not VBox): a VBox gives the VScroll only its MinSize
	// height, so the scroll area stayed tiny and even one mapping
	// needed scrolling. As the centre of a Border, the VScroll
	// expands to the dialog's full remaining height below the
	// header/Add row, while still scrolling for many mappings.
	mappingsScroll = c.scrollableVScroll(rowsBox)
	content := container.NewBorder(
		container.NewHBox(widget.NewLabel(i18n.T(i18n.KeyLabelPathMappingRemote)+" -> "+i18n.T(i18n.KeyLabelPathMappingLocal)), addBtn),
		nil, nil, nil,
		mappingsScroll,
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
	c.showDialog(d, fyne.NewSize(720, 560))
}
