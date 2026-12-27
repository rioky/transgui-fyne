package ui

import (
	"bytes"
	"image"
	_ "image/png"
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
	lastIcon  fyne.Resource
}

func (f *fakeDesktopApp) SetSystemTrayMenu(m *fyne.Menu) {
	f.menuCalls++
	if m == nil {
		panic("nil menu")
	}
}

func (f *fakeDesktopApp) SetSystemTrayIcon(icon fyne.Resource) {
	f.iconCalls++
	f.lastIcon = icon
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
	// The menu call panics on nil in the real driver; clearTray must
	// recover it independently and not propagate. The icon call must
	// use the 16x16 transparent PNG (M16c), not nil.
	c.clearTray()
	if fake.menuCalls != 1 || fake.iconCalls != 1 {
		t.Fatalf("menuCalls=%d iconCalls=%d, want 1 each", fake.menuCalls, fake.iconCalls)
	}
	if fake.lastIcon == nil || len(fake.lastIcon.Content()) == 0 {
		t.Fatal("lastIcon is empty, want transparent resource")
	}
}

func TestTransparentTrayResourceIs16x16PNG(t *testing.T) {
	r := transparentTrayResource()
	if r == nil {
		t.Fatal("transparentTrayResource returned nil")
	}
	if got := transparentTrayResource(); got != r {
		t.Fatal("transparentTrayResource returned a different resource on second call, want generated once")
	}
	img, _, err := image.Decode(bytes.NewReader(r.Content()))
	if err != nil {
		t.Fatalf("decode transparent tray PNG: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 16 || bounds.Dy() != 16 {
		t.Fatalf("PNG size = %dx%d, want 16x16", bounds.Dx(), bounds.Dy())
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				t.Fatalf("pixel (%d,%d) alpha = %d, want 0", x, y, a)
			}
		}
	}
}

func TestClearTrayNonDesktopAppNoPanic(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app}
	// test app is not a desktop.App: clearTray is a no-op.
	c.clearTray()
}
