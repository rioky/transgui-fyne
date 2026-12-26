package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// fakeDesktopApp wraps a test app and records tray calls, panicking
// on nil menu/icon like the real glfw driver does.
type fakeDesktopApp struct {
	fyne.App
	menuCalls int
	iconCalls int
}

func (f *fakeDesktopApp) SetSystemTrayMenu(m *fyne.Menu) {
	f.menuCalls++
	if m == nil {
		panic("nil menu")
	}
}

func (f *fakeDesktopApp) SetSystemTrayIcon(icon fyne.Resource) {
	f.iconCalls++
	if icon == nil {
		panic("nil icon")
	}
}

func (f *fakeDesktopApp) SetSystemTrayWindow(w fyne.Window) {}

func TestClearTrayRecoversNilPanic(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	fake := &fakeDesktopApp{App: app}
	c := &controller{app: fake}
	// Both calls panic on nil in the real driver; clearTray must
	// recover each independently and not propagate.
	c.clearTray()
	if fake.menuCalls != 1 || fake.iconCalls != 1 {
		t.Fatalf("menuCalls=%d iconCalls=%d, want 1 each", fake.menuCalls, fake.iconCalls)
	}
}

func TestClearTrayNonDesktopAppNoPanic(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app}
	// test app is not a desktop.App: clearTray is a no-op.
	c.clearTray()
}
