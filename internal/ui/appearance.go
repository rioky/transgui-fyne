package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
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
	themeSelect := widget.NewSelect([]string{"Dark", "Light"}, nil)
	if c.themeVariant == themeVariantLight {
		themeSelect.SetSelected("Light")
	} else {
		themeSelect.SetSelected("Dark")
	}
	form := []*widget.FormItem{
		widget.NewFormItem("Theme", themeSelect),
	}
	d := dialog.NewForm("Appearance", "Save", "Cancel", form, func(ok bool) {
		if !ok {
			return
		}
		variant := themeVariantDark
		if themeSelect.Selected == "Light" {
			variant = themeVariantLight
		}
		c.themeVariant = variant
		c.app.Preferences().SetString(prefThemeVariant, variant)
		applyThemeVariant(c.app, variant)
	}, c.window)
	d.Resize(c.dialogSize())
	d.Show()
}
