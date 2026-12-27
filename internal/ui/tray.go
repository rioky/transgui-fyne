package ui

import (
	"bytes"
	"image"
	"image/png"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"transgui-fyne/internal/i18n"
)

var (
	transparentTrayIconOnce sync.Once
	transparentTrayIcon     fyne.Resource
)

// transparentTrayResource returns a shared resource holding a
// generated 16x16 fully-transparent PNG, built exactly once. Setting
// it as the tray icon before quitting forces Explorer to register an
// icon change, so the following systray.Quit() NIM_DELETE is not
// lost when the process exits (M16c). A freshly allocated NRGBA
// image has all pixels at zero alpha.
func transparentTrayResource() fyne.Resource {
	transparentTrayIconOnce.Do(func() {
		img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			// Encoding a fixed in-memory image cannot fail in
			// practice; a failure here is a programming error.
			panic("transparentTray: " + err.Error())
		}
		transparentTrayIcon = fyne.NewStaticResource("transparent-tray", buf.Bytes())
	})
	return transparentTrayIcon
}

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
	// Tray menu handlers run on the systray goroutine, not the Fyne
	// UI thread, so all UI calls go through fyne.Do (M13) to avoid
	// the "not migrated to the fyne.Do threading model" warning.
	show := func() {
		fyne.Do(func() {
			c.window.Show()
		})
	}
	quitItem := fyne.NewMenuItem(i18n.T(i18n.KeyQuit), func() {
		fyne.Do(c.quitFromTray)
	})
	// IsQuit=true suppresses the glfw driver's auto-appended English
	// "Quit", so the tray menu has exactly one Quit entry.
	quitItem.IsQuit = true
	menu := fyne.NewMenu("transgui-fyne",
		fyne.NewMenuItem(i18n.T(i18n.KeyShowWindow), show),
		fyne.NewMenuItem(i18n.T(i18n.KeyRefreshNow), func() {
			fyne.Do(func() { c.requestRefresh() })
		}),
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

// quitFromTray handles tray Quit: marks quitting, clears the tray icon
// and hides the window, then quits after a short delay. systray.Quit()
// posts WM_CLOSE + NIM_DELETE but the process exited before Explorer
// processed NIM_DELETE, so the icon lingered until hover. clearTray
// first swaps the icon for a 16x16 transparent PNG so Explorer
// registers a change, and the 600ms delay gives Explorer time to
// process NIM_DELETE before process exit (systray.Quit is sync.Once,
// so only trayStop's call matters) before app.Quit().
func (c *controller) quitFromTray() {
	c.quitting = true
	c.clearTray()
	if c.window != nil {
		c.window.Hide()
	}
	go func() {
		time.Sleep(600 * time.Millisecond)
		if c.app != nil {
			// Quit must run on the Fyne UI thread; the goroutine
			// is not the UI thread, so go through fyne.Do.
			fyne.Do(func() { c.app.Quit() })
		}
	}()
}

// clearTray removes the system-tray menu and icon before quitting.
// Fyne v2.8.5's glfw driver panics on nil: SetSystemTrayMenu(nil)
// dereferences the menu in addMissingQuitForMenu, and
// SetSystemTrayIcon(nil) dereferences the resource in
// svg.IsResourceSVG. The icon is therefore set first to a 16x16
// transparent PNG instead of nil: a valid resource avoids the panic
// and, more importantly, forces Explorer to register an icon change
// before systray.Quit() posts NIM_DELETE (M16c), and the menu is
// then reset via nil. Each call is guarded by its own recover, so a
// panic in either one cannot stop the other or the subsequent Quit()
// (which itself calls trayStop() and removes the icon). The menu is
// reset by the driver before the panic, so the menu is cleared even
// when the call panics.
func (c *controller) clearTray() {
	desk, ok := c.app.(desktop.App)
	if !ok {
		return
	}
	func() {
		defer func() { _ = recover() }()
		desk.SetSystemTrayIcon(transparentTrayResource())
	}()
	func() {
		defer func() { _ = recover() }()
		desk.SetSystemTrayMenu(nil)
	}()
}
