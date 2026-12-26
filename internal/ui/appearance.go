package ui

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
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

// applyThemeVariant applies the built-in Fyne theme for the variant
// immediately (no restart needed for new windows/dialogs).
func applyThemeVariant(a fyne.App, variant string) {
	if normalizeThemeVariant(variant) == themeVariantLight {
		a.Settings().SetTheme(lightButtonTheme{theme.LightTheme()})
	} else {
		a.Settings().SetTheme(theme.DarkTheme())
	}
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

// showAppearance opens the unified Settings dialog (M13); the
// Appearance tab holds the theme and row-height controls. Kept as
// a wrapper for any old callers.
func (c *controller) showAppearance() {
	c.showSettingsTabbed()
}

// buildAppearanceContent builds the Appearance tab: Light/Dark theme
// select plus row-height selector (16/20/24/32/40/48). Choices are
// persisted in fyne.Preferences and applied by the Save button; the
// theme is also restored on startup in loadSettings. A row-height
// change rebuilds the desktop table (mobile has no table). Columns
// are header-only (right-click header), so there is no Columns
// button here.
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
	form := c.makeForm([]formField{
		{label: i18n.T(i18n.KeyLabelTheme), widget: themeSelect},
		{label: i18n.T(i18n.KeyLabelRowHeight), widget: rowHeightSelect},
	})
	saveBtn := widget.NewButton(i18n.T(i18n.KeyLabelSave), func() {
		variant := themeVariantDark
		if themeSelect.Selected == lightLabel {
			variant = themeVariantLight
		}
		c.themeVariant = variant
		c.app.Preferences().SetString(prefThemeVariant, variant)
		applyThemeVariant(c.app, variant)
		if h := rowHeightForLabel(rowHeightSelect.Selected); h != c.rowHeight {
			c.rowHeight = h
			c.app.Preferences().SetInt(prefRowHeight, h)
			if !c.isMobile && c.tableHolder != nil {
				c.rebuildTable()
			}
		}
	})
	return container.NewVBox(form, saveBtn)
}
