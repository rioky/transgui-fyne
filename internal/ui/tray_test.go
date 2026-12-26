package ui

import (
	"bytes"
	"encoding/base64"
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
	// use the 1x1 transparent PNG (M16c), not nil.
	c.clearTray()
	if fake.menuCalls != 1 || fake.iconCalls != 1 {
		t.Fatalf("menuCalls=%d iconCalls=%d, want 1 each", fake.menuCalls, fake.iconCalls)
	}
	if fake.lastIcon == nil {
		t.Fatal("lastIcon is nil, want transparent resource")
	}
	want, err := base64.StdEncoding.DecodeString(transparentTrayPNG)
	if err != nil {
		t.Fatalf("decode transparentTrayPNG: %v", err)
	}
	if !bytes.Equal(fake.lastIcon.Content(), want) {
		t.Fatalf("lastIcon content = %d bytes, want %d bytes of transparent PNG", len(fake.lastIcon.Content()), len(want))
	}
}

func TestTransparentTrayResourceIs1x1PNG(t *testing.T) {
	r := transparentTrayResource()
	if r == nil {
		t.Fatal("transparentTrayResource returned nil")
	}
	if got := transparentTrayResource(); got != r {
		t.Fatal("transparentTrayResource returned a different resource on second call, want decoded once")
	}
	content := r.Content()
	// PNG signature, then IHDR width/height (bytes 16-23, big-endian).
	if len(content) < 24 || !bytes.Equal(content[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		t.Fatalf("content is not a PNG: % x", content[:min(8, len(content))])
	}
	if w := uint32(content[16])<<24 | uint32(content[17])<<16 | uint32(content[18])<<8 | uint32(content[19]); w != 1 {
		t.Fatalf("PNG width = %d, want 1", w)
	}
	if h := uint32(content[20])<<24 | uint32(content[21])<<16 | uint32(content[22])<<8 | uint32(content[23]); h != 1 {
		t.Fatalf("PNG height = %d, want 1", h)
	}
}

func TestClearTrayNonDesktopAppNoPanic(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app}
	// test app is not a desktop.App: clearTray is a no-op.
	c.clearTray()
}
