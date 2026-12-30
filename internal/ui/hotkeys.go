package ui

import (
	"encoding/json"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
)

// hotkeyBinding is one key combination: a key plus optional
// Ctrl/Alt/Shift modifiers. A zero Key means "unbound".
type hotkeyBinding struct {
	Key fyne.KeyName
	Mod fyne.KeyModifier
}

func (b hotkeyBinding) bound() bool { return b.Key != "" }

// String renders the binding as e.g. "Ctrl+Alt+1" or "F3";
// unbound bindings render as the Unbound label.
func (b hotkeyBinding) String() string {
	if !b.bound() {
		return i18n.T(i18n.KeyLabelHotkeyUnbound)
	}
	var parts []string
	if b.Mod&fyne.KeyModifierControl != 0 {
		parts = append(parts, "Ctrl")
	}
	if b.Mod&fyne.KeyModifierAlt != 0 {
		parts = append(parts, "Alt")
	}
	if b.Mod&fyne.KeyModifierShift != 0 {
		parts = append(parts, "Shift")
	}
	parts = append(parts, hotkeyKeyLabel(b.Key))
	return strings.Join(parts, "+")
}

// hotkeyKeyLabel renders a fyne KeyName for display: single letters
// are upper-cased ("b" -> "B"), everything else ("F3", "Delete",
// "-", "1") passes through.
func hotkeyKeyLabel(k fyne.KeyName) string {
	if s := string(k); len(s) == 1 && s >= "A" && s <= "Z" {
		return s
	}
	return string(k)
}

// parseHotkey parses a String() form back into a binding. It is
// case-insensitive; unknown keys or modifiers are rejected.
func parseHotkey(s string) (hotkeyBinding, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return hotkeyBinding{}, true // unbound
	}
	parts := strings.Split(s, "+")
	var mod fyne.KeyModifier
	for _, p := range parts[:len(parts)-1] {
		switch strings.ToLower(p) {
		case "ctrl", "control":
			mod |= fyne.KeyModifierControl
		case "alt":
			mod |= fyne.KeyModifierAlt
		case "shift":
			mod |= fyne.KeyModifierShift
		default:
			return hotkeyBinding{}, false
		}
	}
	key, ok := parseHotkeyKey(parts[len(parts)-1])
	if !ok {
		return hotkeyBinding{}, false
	}
	return hotkeyBinding{Key: key, Mod: mod}, true
}

func parseHotkeyKey(s string) (fyne.KeyName, bool) {
	switch strings.ToLower(s) {
	case "delete":
		return fyne.KeyDelete, true
	case "escape", "esc":
		return fyne.KeyEscape, true
	case "-":
		return fyne.KeyMinus, true
	}
	if len(s) == 1 {
		r := strings.ToLower(s)[0]
		if r >= 'a' && r <= 'z' {
			return fyne.KeyName(r - 'a' + 'A'), true
		}
		if r >= '0' && r <= '9' {
			return fyne.KeyName(r), true
		}
	}
	// Function keys F1..F12 (case-insensitive).
	if len(s) >= 2 && (s[0] == 'F' || s[0] == 'f') {
		n := 0
		for _, ch := range s[1:] {
			if ch < '0' || ch > '9' {
				return "", false
			}
			n = n*10 + int(ch-'0')
		}
		if n >= 1 && n <= 12 {
			return fyne.KeyName("F" + strconv.Itoa(n)), true
		}
	}
	return "", false
}

// hotkeyDef describes one bindable action. Default is the binding
// from the original Lazarus app (main.lfm ShortCut values) where it
// had one; verify had none, so it starts unbound.
type hotkeyDef struct {
	ID      string
	Label   string // already-translated label, resolved when the defs are built
	Default hotkeyBinding
	Run     func(*controller)
}

func bind(key fyne.KeyName, mods ...fyne.KeyModifier) hotkeyBinding {
	var m fyne.KeyModifier
	for _, mod := range mods {
		m |= mod
	}
	return hotkeyBinding{Key: key, Mod: m}
}

func (c *controller) hotkeyDefs() []hotkeyDef {
	ctrl, alt := fyne.KeyModifierControl, fyne.KeyModifierAlt
	// Details tabs: 0 General, 1 Settings, 2 Peers, 3 Files, 4 Trackers.
	tab := func(idx int) func(*controller) {
		return func(c *controller) {
			if c.detailsTabs != nil {
				c.detailsTabs.SelectTabIndex(idx)
			}
		}
	}
	return []hotkeyDef{
		{ID: "start", Label: i18n.T(i18n.KeyStart), Default: bind(fyne.KeyF3), Run: func(c *controller) { c.startSelected() }},
		{ID: "stop", Label: i18n.T(i18n.KeyStop), Default: bind(fyne.KeyF4), Run: func(c *controller) { c.stopSelected() }},
		{ID: "startNow", Label: i18n.T(i18n.KeyStartNow), Default: bind(fyne.KeyB, ctrl), Run: func(c *controller) { c.startNowSelected() }},
		{ID: "remove", Label: i18n.T(i18n.KeyRemove), Default: bind(fyne.KeyDelete), Run: func(c *controller) { c.removeSelected() }},
		{ID: "removeData", Label: i18n.T(i18n.KeyLabelHotkeyRemoveAndData), Default: bind(fyne.KeyDelete, ctrl), Run: func(c *controller) { c.removeSelectedWithData() }},
		{ID: "verify", Label: i18n.T(i18n.KeyVerify), Default: hotkeyBinding{}, Run: func(c *controller) { c.verifySelected() }},
		{ID: "reannounce", Label: i18n.T(i18n.KeyReannounce), Default: bind(fyne.KeyB, alt), Run: func(c *controller) { c.reannounceSelected() }},
		{ID: "queueTop", Label: i18n.T(i18n.KeyMoveToTop), Default: bind(fyne.Key1, ctrl, alt), Run: func(c *controller) { c.queueMoveSelected(i18n.T(i18n.KeyMoveToTop), "queue-move-top") }},
		{ID: "queueUp", Label: i18n.T(i18n.KeyMoveUp), Default: bind(fyne.KeyQ, alt), Run: func(c *controller) { c.queueMoveSelected(i18n.T(i18n.KeyMoveUp), "queue-move-up") }},
		{ID: "queueDown", Label: i18n.T(i18n.KeyMoveDown), Default: bind(fyne.KeyW, alt), Run: func(c *controller) { c.queueMoveSelected(i18n.T(i18n.KeyMoveDown), "queue-move-down") }},
		{ID: "queueBottom", Label: i18n.T(i18n.KeyMoveToBottom), Default: bind(fyne.Key2, ctrl, alt), Run: func(c *controller) { c.queueMoveSelected(i18n.T(i18n.KeyMoveToBottom), "queue-move-bottom") }},
		{ID: "openFolder", Label: i18n.T(i18n.KeyLabelOpenFolder), Default: bind(fyne.Key5, alt), Run: func(c *controller) { c.openSelectedDownloadDir() }},
		{ID: "addTorrent", Label: i18n.T(i18n.KeyAddTorrent), Default: bind(fyne.KeyMinus), Run: func(c *controller) { c.showAddTorrent() }},
		{ID: "selectAll", Label: i18n.T(i18n.KeyLabelHotkeySelectAll), Default: bind(fyne.KeyA, ctrl), Run: func(c *controller) { c.selectAllRows() }},
		{ID: "startAll", Label: i18n.T(i18n.KeyLabelHotkeyStartAll), Default: bind(fyne.KeyR, alt), Run: func(c *controller) { c.startAllTorrents() }},
		{ID: "stopAll", Label: i18n.T(i18n.KeyLabelHotkeyStopAll), Default: bind(fyne.KeyS, alt), Run: func(c *controller) { c.stopAllTorrents() }},
		{ID: "refresh", Label: i18n.T(i18n.KeyRefreshNow), Default: bind(fyne.KeyF5), Run: func(c *controller) { c.requestRefresh() }},
		{ID: "settings", Label: i18n.T(i18n.KeyLabelHotkeySettings), Default: bind(fyne.KeyX, alt), Run: func(c *controller) { c.showSettingsTabbed() }},
		{ID: "detailsGeneral", Label: i18n.T(i18n.KeyTabGeneral), Default: bind(fyne.KeyG, alt), Run: tab(0)},
		{ID: "detailsPeers", Label: i18n.T(i18n.KeyTabPeers), Default: bind(fyne.KeyP, alt), Run: tab(2)},
		{ID: "detailsFiles", Label: i18n.T(i18n.KeyTabFiles), Default: bind(fyne.KeyF, alt), Run: tab(3)},
		{ID: "detailsTrackers", Label: i18n.T(i18n.KeyTabTrackers), Default: bind(fyne.KeyK, alt), Run: tab(4)},
	}
}

func (c *controller) hotkeyFor(id string) hotkeyBinding {
	if c.hotkeys == nil {
		return hotkeyBinding{}
	}
	return c.hotkeys[id]
}

// loadHotkeys starts from the defaults and overlays any saved
// bindings for known actions; unknown or unparseable entries are
// dropped.
func loadHotkeys(saved string) map[string]hotkeyBinding {
	out := make(map[string]hotkeyBinding)
	// Defaults need no controller: rebuild them from a bare one.
	c := &controller{}
	for _, d := range c.hotkeyDefs() {
		out[d.ID] = d.Default
	}
	if saved == "" {
		return out
	}
	var raw map[string]string
	if err := json.Unmarshal([]byte(saved), &raw); err != nil {
		return out
	}
	for id, s := range raw {
		if _, ok := out[id]; !ok {
			continue
		}
		if b, ok := parseHotkey(s); ok {
			out[id] = b
		}
	}
	return out
}

func (c *controller) saveHotkeys() {
	if c.app == nil || c.hotkeys == nil {
		return
	}
	raw := make(map[string]string, len(c.hotkeys))
	for id, b := range c.hotkeys {
		raw[id] = b.String()
	}
	// String() renders unbound as a label; store "" for those instead.
	for id, b := range c.hotkeys {
		if !b.bound() {
			raw[id] = ""
		}
	}
	if data, err := json.Marshal(raw); err == nil {
		c.app.Preferences().SetString(prefHotkeys, string(data))
	}
}

// runHotkey fires the first action bound to b (defs order wins on
// duplicates) and reports whether one fired.
func (c *controller) runHotkey(b hotkeyBinding) bool {
	if !b.bound() || c.hotkeys == nil {
		return false
	}
	for _, d := range c.hotkeyDefs() {
		if c.hotkeys[d.ID] == b {
			d.Run(c)
			return true
		}
	}
	return false
}

// shortcutToBinding converts a driver shortcut to a binding. The
// driver sends desktop.CustomShortcut for most modifier combos and
// dedicated types for the common Ctrl+letter ones (Ctrl+A select-all
// included, which our default select-all binding uses).
func shortcutToBinding(s fyne.Shortcut) (hotkeyBinding, bool) {
	switch v := s.(type) {
	case *desktop.CustomShortcut:
		return hotkeyBinding{Key: v.KeyName, Mod: v.Modifier}, true
	case *fyne.ShortcutSelectAll:
		return bind(fyne.KeyA, fyne.KeyModifierControl), true
	case *fyne.ShortcutCopy:
		return bind(fyne.KeyC, fyne.KeyModifierControl), true
	case *fyne.ShortcutCut:
		return bind(fyne.KeyX, fyne.KeyModifierControl), true
	case *fyne.ShortcutPaste:
		return bind(fyne.KeyV, fyne.KeyModifierControl), true
	case *fyne.ShortcutUndo:
		return bind(fyne.KeyZ, fyne.KeyModifierControl), true
	case *fyne.ShortcutRedo:
		return bind(fyne.KeyY, fyne.KeyModifierControl), true
	}
	return hotkeyBinding{}, false
}

// hotkeyCapture is a zero-size focusable that swallows the next key
// press while a binding is being edited. It lives in the Hotkeys tab
// (invisible in layout) and is focused by a binding button.
type hotkeyCapture struct {
	widget.BaseWidget
	onBinding func(b hotkeyBinding, cancelled bool)
}

var (
	_ fyne.Focusable    = (*hotkeyCapture)(nil)
	_ fyne.Shortcutable = (*hotkeyCapture)(nil)
)

func (h *hotkeyCapture) FocusGained() {}
func (h *hotkeyCapture) FocusLost()   {}
func (h *hotkeyCapture) TypedRune(r rune) {
	// A typed letter arrives as a rune when no modifier is held;
	// treat it like a plain key press, normalizing letters to the
	// uppercase KeyName form (fyne.KeyB == "B").
	if h.onBinding != nil {
		if r >= 'a' && r <= 'z' {
			r = r - 'a' + 'A'
		}
		h.onBinding(hotkeyBinding{Key: fyne.KeyName(r)}, false)
	}
}

func (h *hotkeyCapture) TypedKey(ev *fyne.KeyEvent) {
	if h.onBinding == nil {
		return
	}
	if ev.Name == fyne.KeyEscape {
		h.onBinding(hotkeyBinding{}, true)
		return
	}
	h.onBinding(hotkeyBinding{Key: ev.Name}, false)
}

func (h *hotkeyCapture) TypedShortcut(s fyne.Shortcut) {
	if h.onBinding == nil {
		return
	}
	if b, ok := shortcutToBinding(s); ok {
		h.onBinding(b, false)
	}
}

func (h *hotkeyCapture) CreateRenderer() fyne.WidgetRenderer {
	return &hotkeyCaptureRenderer{capture: h}
}

type hotkeyCaptureRenderer struct{ capture *hotkeyCapture }

func (r *hotkeyCaptureRenderer) Layout(fyne.Size)               {}
func (r *hotkeyCaptureRenderer) MinSize() fyne.Size             { return fyne.NewSize(0, 0) }
func (r *hotkeyCaptureRenderer) Paint(fyne.Size)                {}
func (r *hotkeyCaptureRenderer) Destroy()                        {}
func (r *hotkeyCaptureRenderer) Refresh()                        {}
func (r *hotkeyCaptureRenderer) Objects() []fyne.CanvasObject    { return nil }

// buildHotkeysContent builds the Hotkeys settings tab: one row per
// bindable action (label + button showing the current binding).
// Clicking a button captures the next key press; Esc cancels. A
// Reset button restores the original app's defaults.
func (c *controller) buildHotkeysContent() fyne.CanvasObject {
	if c.hotkeys == nil {
		c.hotkeys = loadHotkeys("")
	}
	capture := &hotkeyCapture{}
	capture.ExtendBaseWidget(capture)
	var buttons []*widget.Button
	rows := container.NewVBox()
	for _, d := range c.hotkeyDefs() {
		def := d
		var btn *widget.Button
		btn = widget.NewButton("", func() {
			if capture.onBinding != nil {
				return // already capturing
			}
			btn.SetText(i18n.T(i18n.KeyLabelHotkeyPressKey))
			capture.onBinding = func(b hotkeyBinding, cancelled bool) {
				capture.onBinding = nil
				if !cancelled {
					c.hotkeys[def.ID] = b
					c.saveHotkeys()
				}
				btn.SetText(c.hotkeyFor(def.ID).String())
				if c.window != nil && c.window.Canvas() != nil {
					c.window.Canvas().Unfocus()
				}
			}
			if c.window != nil && c.window.Canvas() != nil {
				c.window.Canvas().Focus(capture)
			}
		})
		btn.SetText(c.hotkeyFor(def.ID).String())
		buttons = append(buttons, btn)
		rows.Add(container.NewHBox(widget.NewLabel(def.Label), btn))
	}
	resetBtn := widget.NewButton(i18n.T(i18n.KeyLabelHotkeyResetDefaults), func() {
		c.hotkeys = loadHotkeys("")
		c.saveHotkeys()
		for i, d := range c.hotkeyDefs() {
			if i < len(buttons) {
				buttons[i].SetText(c.hotkeyFor(d.ID).String())
			}
		}
	})
	content := container.NewVBox(
		capture,
		rows,
		resetBtn,
	)
	return c.scrollableVScroll(content)
}
