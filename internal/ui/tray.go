package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"transgui-fyne/internal/i18n"
)

// setupTray installs the desktop system-tray icon and menu and makes
// the window hide on close instead of quitting. It is a no-op on
// mobile / non-desktop drivers (the type assertion fails). Returns
// whether a tray was installed, so the caller only intercepts close
// when the tray can restore the window.
func (c *controller) setupTray() bool {
	desk, ok := c.app.(desktop.App)
	if !ok {
		return false
	}
	show := func() {
		c.window.Show()
	}
	quitItem := fyne.NewMenuItem(i18n.T(i18n.KeyQuit), func() {
		c.quitting = true
		if desk, ok := c.app.(desktop.App); ok {
			desk.SetSystemTrayMenu(nil)
			desk.SetSystemTrayIcon(nil)
		}
		c.app.Quit()
	})
	// IsQuit=true suppresses the glfw driver's auto-appended English
	// "Quit", so the tray menu has exactly one Quit entry.
	quitItem.IsQuit = true
	menu := fyne.NewMenu("transgui-fyne",
		fyne.NewMenuItem(i18n.T(i18n.KeyShowWindow), show),
		fyne.NewMenuItem(i18n.T(i18n.KeyRefreshNow), func() { c.requestRefresh() }),
		fyne.NewMenuItemSeparator(),
		quitItem,
	)
	desk.SetSystemTrayMenu(menu)
	desk.SetSystemTrayIcon(fyne.NewStaticResource("transgui-fyne", appIcon))
	desk.SetSystemTrayWindow(c.window)
	c.window.SetCloseIntercept(func() {
		if c.quitting {
			return
		}
		// Hide to tray; the app keeps running and polling. The tray
		// menu (and a left-tap on the tray icon via
		// SetSystemTrayWindow) restores the window.
		c.window.Hide()
	})
	return true
}
