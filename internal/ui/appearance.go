package ui

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
)

// Theme variant preference values.
const (
	themeVariantDark  = "dark"
	themeVariantLight = "light"
)

// normalizeThemeVariant returns "light" for a light preference and "dark"
// for anything else (including an unset value, the historical default).
func normalizeThemeVariant(s string) string {
	if s == themeVariantLight {
		return themeVariantLight
	}
	return themeVariantDark
}

// lightButtonTheme wraps the built-in LightTheme, darkening only
// ColorNameButton. In the stock light theme buttons (#f5f5f5) have no
// border and only a fill, so they nearly merge into the white
// (#ffffff) background; #d9d9d9 keeps them distinguishable. All other
// colours, fonts, icons and sizes delegate to the wrapped theme.
type lightButtonTheme struct{ fyne.Theme }

func (t lightButtonTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameButton {
		return color.NRGBA{0xd9, 0xd9, 0xd9, 0xff}
	}
	return t.Theme.Color(name, variant)
}

func (t lightButtonTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.Theme.Font(style)
}

func (t lightButtonTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.Theme.Icon(name)
}

func (t lightButtonTheme) Size(name fyne.ThemeSizeName) float32 {
	return t.Theme.Size(name)
}

// scaledTextTheme wraps a base theme, scaling only the text sizes
// relative to the 14px default: text -> textSize, heading ->
// textSize*24/14, sub-heading -> *18/14, caption -> *11/14. All
// other sizes, colours, fonts and icons delegate to the base theme.
type scaledTextTheme struct {
	base     fyne.Theme
	textSize float32
}

func (t scaledTextTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	return t.base.Color(name, variant)
}

func (t scaledTextTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.base.Font(style)
}

func (t scaledTextTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.base.Icon(name)
}

func (t scaledTextTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return t.textSize
	case theme.SizeNameHeadingText:
		return t.textSize * 24 / 14
	case theme.SizeNameSubHeadingText:
		return t.textSize * 18 / 14
	case theme.SizeNameCaptionText:
		return t.textSize * 11 / 14
	default:
		return t.base.Size(name)
	}
}

// applyThemeVariant applies the built-in Fyne theme for the variant
// immediately (no restart needed for new windows/dialogs), at the
// default 14px text size.
func applyThemeVariant(a fyne.App, variant string) {
	applyThemeScaled(a, variant, 0)
}

// applyThemeScaled applies the built-in Fyne theme for the variant at
// the given text size. A size of <=0 or 14 uses the plain base theme;
// other sizes wrap it in a scaledTextTheme.
func applyThemeScaled(a fyne.App, variant string, textSize float32) {
	var base fyne.Theme
	if normalizeThemeVariant(variant) == themeVariantLight {
		base = lightButtonTheme{theme.LightTheme()}
	} else {
		base = theme.DarkTheme()
	}
	if textSize <= 0 || textSize == 14 {
		a.Settings().SetTheme(base)
		return
	}
	a.Settings().SetTheme(scaledTextTheme{base: base, textSize: textSize})
}

// Allowed main-table row heights (M9, extended in M10 with 16 and 20).
var allowedRowHeights = []int{16, 20, 24, 32, 40, 48}

func isAllowedRowHeight(h int) bool {
	for _, v := range allowedRowHeights {
		if v == h {
			return true
		}
	}
	return false
}

func rowHeightLabel(h int) string {
	var desc string
	switch h {
	case 16:
		desc = i18n.T(i18n.KeyRowHeightVeryCompact)
	case 20:
		desc = i18n.T(i18n.KeyRowHeightCompact)
	case 24:
		return "24 px"
	case 40:
		desc = i18n.T(i18n.KeyRowHeightLarge)
	case 48:
		desc = i18n.T(i18n.KeyRowHeightExtraLarge)
	default:
		desc = i18n.T(i18n.KeyRowHeightNormal)
	}
	return fmt.Sprintf("%d px (%s)", h, desc)
}

func rowHeightOptions() []string {
	opts := make([]string, 0, len(allowedRowHeights))
	for _, h := range allowedRowHeights {
		opts = append(opts, rowHeightLabel(h))
	}
	return opts
}

func rowHeightForLabel(s string) int {
	for _, h := range allowedRowHeights {
		if rowHeightLabel(h) == s {
			return h
		}
	}
	return 32
}

// Allowed font (text) sizes (M19): 12/14/16/18 px.
var allowedFontSizes = []int{12, 14, 16, 18}

func isAllowedFontSize(s int) bool {
	for _, v := range allowedFontSizes {
		if v == s {
			return true
		}
	}
	return false
}

func fontSizeLabel(s int) string {
	var desc string
	switch s {
	case 12:
		desc = i18n.T(i18n.KeyFontSizeSmall)
	case 16:
		desc = i18n.T(i18n.KeyFontSizeLarge)
	case 18:
		desc = i18n.T(i18n.KeyFontSizeExtraLarge)
	default:
		desc = i18n.T(i18n.KeyFontSizeNormal)
	}
	return fmt.Sprintf("%d px (%s)", s, desc)
}

func fontSizeOptions() []string {
	opts := make([]string, 0, len(allowedFontSizes))
	for _, s := range allowedFontSizes {
		opts = append(opts, fontSizeLabel(s))
	}
	return opts
}

func fontSizeForLabel(s string) int {
	for _, v := range allowedFontSizes {
		if fontSizeLabel(v) == s {
			return v
		}
	}
	return 14
}

// showAppearance opens the unified Settings dialog (M13); the
// Appearance tab holds the theme and row-height controls. Kept as
// a wrapper for any old callers.
func (c *controller) showAppearance() {
	c.showSettingsTabbed()
}

// buildAppearanceContent builds the Application settings tab:
// Light/Dark theme select, row-height selector (16/20/24/32/40/48),
// font size, and (desktop only) the completion-notification and
// autostart checks. Choices are persisted in fyne.Preferences and
// applied by the Save button; the theme is also restored on startup
// in loadSettings. A row-height change rebuilds the desktop table
// (mobile has no table). Columns are header-only (right-click
// header), so there is no Columns button here.
func (c *controller) buildAppearanceContent() fyne.CanvasObject {
	darkLabel := i18n.T(i18n.KeyLabelDark)
	lightLabel := i18n.T(i18n.KeyLabelLight)
	themeSelect := widget.NewSelect([]string{darkLabel, lightLabel}, nil)
	if c.themeVariant == themeVariantLight {
		themeSelect.SetSelected(lightLabel)
	} else {
		themeSelect.SetSelected(darkLabel)
	}
	rowHeightSelect := widget.NewSelect(rowHeightOptions(), nil)
	if c.rowHeight <= 0 {
		c.rowHeight = 32
	}
	rowHeightSelect.SetSelected(rowHeightLabel(c.rowHeight))
	fontSizeSelect := widget.NewSelect(fontSizeOptions(), nil)
	fontSize := int(c.fontScale)
	if !isAllowedFontSize(fontSize) {
		fontSize = 14
	}
	fontSizeSelect.SetSelected(fontSizeLabel(fontSize))
	deleteTorrentFileCheck := widget.NewCheck(i18n.T(i18n.KeyLabelAddDeleteTorrentFile), nil)
	if c.app.Preferences().BoolWithFallback(prefAddDeleteTorrentFile, false) {
		deleteTorrentFileCheck.SetChecked(true)
	}
	// Desktop-only behaviour toggles: completion popups, the login
	// autostart entry (which starts hidden, in the tray) and the
	// sidebar locations tree (collapsible, collapsed state saved).
	var notificationsCheck, autostartCheck, locationsTreeCheck *widget.Check
	if !c.isMobile {
		notificationsCheck = widget.NewCheck(i18n.T(i18n.KeyLabelNotifications), nil)
		if c.app.Preferences().BoolWithFallback(prefNotifications, true) {
			notificationsCheck.SetChecked(true)
		}
		autostartCheck = widget.NewCheck(i18n.T(i18n.KeyLabelAutostart), nil)
		if c.app.Preferences().BoolWithFallback(prefAutostart, false) {
			autostartCheck.SetChecked(true)
		}
		locationsTreeCheck = widget.NewCheck(i18n.T(i18n.KeyLabelLocationsTree), nil)
		if c.app.Preferences().BoolWithFallback(prefLocationsTree, false) {
			locationsTreeCheck.SetChecked(true)
		}
	}
	fields := []formField{
		{label: i18n.T(i18n.KeyLabelTheme), widget: themeSelect},
		{label: i18n.T(i18n.KeyLabelRowHeight), widget: rowHeightSelect},
		{label: i18n.T(i18n.KeyLabelFontSize), widget: fontSizeSelect},
		{label: "", widget: deleteTorrentFileCheck},
	}
	if notificationsCheck != nil {
		fields = append(fields,
			formField{label: "", widget: notificationsCheck},
			formField{label: "", widget: autostartCheck},
			formField{label: "", widget: locationsTreeCheck},
		)
	}
	form := c.makeForm(fields)
	saveBtn := widget.NewButton(i18n.T(i18n.KeyLabelSave), func() {
		variant := themeVariantDark
		if themeSelect.Selected == lightLabel {
			variant = themeVariantLight
		}
		c.themeVariant = variant
		c.app.Preferences().SetString(prefThemeVariant, variant)
		size := fontSizeForLabel(fontSizeSelect.Selected)
		c.fontScale = float32(size)
		c.app.Preferences().SetInt(prefFontScale, size)
		c.app.Preferences().SetBool(prefAddDeleteTorrentFile, deleteTorrentFileCheck.Checked)
		if notificationsCheck != nil {
			c.app.Preferences().SetBool(prefNotifications, notificationsCheck.Checked)
			c.app.Preferences().SetBool(prefAutostart, autostartCheck.Checked)
			if err := setAutostart(autostartCheck.Checked); err != nil && c.window != nil {
				dialog.ShowError(err, c.window)
			}
			c.locationsTree = locationsTreeCheck.Checked
			c.app.Preferences().SetBool(prefLocationsTree, c.locationsTree)
			if c.sidebarLocationBox != nil {
				// Rebuild immediately: the signature carries
				// the tree flag, so a stale flat list would
				// otherwise linger until the next poll.
				c.sidebarLocationsSig = ""
				c.rebuildSidebarLocations()
			}
		}
		applyThemeScaled(c.app, variant, float32(size))
		if h := rowHeightForLabel(rowHeightSelect.Selected); h != c.rowHeight {
			c.rowHeight = h
			c.app.Preferences().SetInt(prefRowHeight, h)
			if !c.isMobile && c.tableHolder != nil {
				c.rebuildTable()
				c.applyRowHeight()
			}
		}
	})
	return container.NewVBox(form, saveBtn)
}
