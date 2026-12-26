package ui

import (
	"fmt"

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

// showAppearance opens the Light/Dark theme dialog plus the M9 row-height
// selector. Choices are persisted in fyne.Preferences and applied
// immediately; the theme is also restored on startup in loadSettings.
// A row-height change rebuilds the desktop table (mobile has no table).
func (c *controller) showAppearance() {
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
	columnsBtn := widget.NewButton(i18n.T(i18n.KeyColumns), func() {
		if !c.isMobile {
			c.showColumnsDialog()
		}
	})
	if c.isMobile {
		columnsBtn.Disable()
	}
	form := []*widget.FormItem{
		widget.NewFormItem(i18n.T(i18n.KeyLabelTheme), themeSelect),
		widget.NewFormItem(i18n.T(i18n.KeyLabelRowHeight), rowHeightSelect),
		widget.NewFormItem(i18n.T(i18n.KeyColumns), columnsBtn),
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
		if h := rowHeightForLabel(rowHeightSelect.Selected); h != c.rowHeight {
			c.rowHeight = h
			c.app.Preferences().SetInt(prefRowHeight, h)
			if !c.isMobile && c.tableHolder != nil {
				c.rebuildTable()
			}
		}
	}, c.window)
	d.Resize(c.dialogSize())
	d.Show()
}
