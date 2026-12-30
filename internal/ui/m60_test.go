package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

// TestM60HotkeyDefaultsAndParsing checks the original app's defaults
// survive a load/save round-trip and that parsing is strict.
func TestM60HotkeyDefaultsAndParsing(t *testing.T) {
	c := &controller{}
	byID := map[string]hotkeyBinding{}
	for _, d := range c.hotkeyDefs() {
		byID[d.ID] = d.Default
	}
	if byID["start"] != bind(fyne.KeyF3) {
		t.Errorf("start default = %v, want F3", byID["start"])
	}
	if byID["queueTop"] != bind(fyne.Key1, fyne.KeyModifierControl, fyne.KeyModifierAlt) {
		t.Errorf("queueTop default = %v, want Ctrl+Alt+1", byID["queueTop"])
	}
	if byID["selectAll"] != bind(fyne.KeyA, fyne.KeyModifierControl) {
		t.Errorf("selectAll default = %v, want Ctrl+A", byID["selectAll"])
	}
	if byID["verify"].bound() {
		t.Errorf("verify default = %v, want unbound", byID["verify"])
	}
	for _, tc := range []struct {
		in   string
		want hotkeyBinding
		ok   bool
	}{
		{"F3", bind(fyne.KeyF3), true},
		{"ctrl+alt+1", bind(fyne.Key1, fyne.KeyModifierControl, fyne.KeyModifierAlt), true},
		{"Ctrl+Delete", bind(fyne.KeyDelete, fyne.KeyModifierControl), true},
		{"Alt+5", bind(fyne.Key5, fyne.KeyModifierAlt), true},
		{"-", bind(fyne.KeyMinus), true},
		{"", hotkeyBinding{}, true},
		{"Meta+X", hotkeyBinding{}, false},
		{"F13", hotkeyBinding{}, false},
		{"Ctrl+", hotkeyBinding{}, false},
	} {
		got, ok := parseHotkey(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("parseHotkey(%q) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
	// Round-trip every default through String/parse.
	for id, b := range byID {
		if b.bound() {
			if back, ok := parseHotkey(b.String()); !ok || back != b {
				t.Errorf("round-trip %s: %q -> %v, %v; want %v", id, b.String(), back, ok, b)
			}
		}
	}
	// Saved JSON overlays only known, parseable entries.
	loaded := loadHotkeys(`{"start":"F9","bogus":"F1","stop":"nonsense"}`)
	if loaded["start"] != bind(fyne.KeyF9) {
		t.Errorf("loaded start = %v, want F9", loaded["start"])
	}
	if loaded["stop"] != bind(fyne.KeyF4) {
		t.Errorf("loaded stop = %v, want default F4", loaded["stop"])
	}
}

// TestM60RunHotkeyAndShortcutConversion checks dispatch by binding
// (refresh pushes to the poll trigger) and the driver-shortcut
// conversion, including Ctrl+A's dedicated type.
func TestM60RunHotkeyAndShortcutConversion(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.hotkeys = loadHotkeys("")
	if !c.runHotkey(bind(fyne.KeyF5)) {
		t.Fatal("runHotkey(F5) = false, want true")
	}
	select {
	case <-c.trigger:
	default:
		t.Fatal("refresh hotkey did not trigger a poll")
	}
	if c.runHotkey(bind(fyne.KeyF12)) {
		t.Error("runHotkey(F12) = true, want false")
	}
	if b, ok := shortcutToBinding(&desktop.CustomShortcut{KeyName: fyne.KeyQ, Modifier: fyne.KeyModifierAlt}); !ok || b != bind(fyne.KeyQ, fyne.KeyModifierAlt) {
		t.Errorf("CustomShortcut Alt+Q -> %v, %v", b, ok)
	}
	if b, ok := shortcutToBinding(&fyne.ShortcutSelectAll{}); !ok || b != bind(fyne.KeyA, fyne.KeyModifierControl) {
		t.Errorf("ShortcutSelectAll -> %v, %v", b, ok)
	}
}
