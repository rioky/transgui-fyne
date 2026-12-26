package ui

import (
	"fyne.io/fyne/v2"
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

// applyThemeVariant applies the built-in Fyne theme for the variant
// immediately (no restart needed for new windows/dialogs).
func applyThemeVariant(a fyne.App, variant string) {
	if normalizeThemeVariant(variant) == themeVariantLight {
		a.Settings().SetTheme(theme.LightTheme())
	} else {
		a.Settings().SetTheme(theme.DarkTheme())
	}
}

// showAppearance opens the Light/Dark theme dialog. The choice is persisted
// in fyne.Preferences and applied immediately; it is also restored on
// startup in loadSettings.
func (c *controller) showAppearance() {
	darkLabel := i18n.T(i18n.KeyLabelDark)
	lightLabel := i18n.T(i18n.KeyLabelLight)
	themeSelect := widget.NewSelect([]string{darkLabel, lightLabel}, nil)
	if c.themeVariant == themeVariantLight {
		themeSelect.SetSelected(lightLabel)
	} else {
		themeSelect.SetSelected(darkLabel)
	}
	form := []*widget.FormItem{
		widget.NewFormItem(i18n.T(i18n.KeyLabelTheme), themeSelect),
	}
	d := dialog.NewForm(i18n.T(i18n.KeyDialogAppearance), i18n.T(i18n.KeyLabelSave), i18n.T(i18n.KeyLabelCancel), form, func(ok bool) {
		if !ok {
			return
		}
		variant := themeVariantDark
		if themeSelect.Selected == lightLabel {
			variant = themeVariantLight
		}
		c.themeVariant = variant
		c.app.Preferences().SetString(prefThemeVariant, variant)
		applyThemeVariant(c.app, variant)
	}, c.window)
	d.Resize(c.dialogSize())
	d.Show()
}
