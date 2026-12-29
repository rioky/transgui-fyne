//go:build linux

package ui

import (
	"os"
	"path/filepath"
)

// setAutostart enables or disables the XDG autostart entry in
// ~/.config/autostart. The entry always passes --autostart, so a
// login launch starts hidden (collapsed to the tray); manual
// launches show the window normally.
func setAutostart(enabled bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := filepath.Join(home, ".config", "autostart", "transgui-fyne.desktop")
	if !enabled {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	cmd, err := autostartCommand()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(`[Desktop Entry]
Type=Application
Name=Transmission Remote GUI (Fyne)
Exec=`+cmd+`
X-GNOME-Autostart-enabled=true
NoDisplay=false
Comment=Transmission Remote GUI (Fyne)
`), 0o644)
}
