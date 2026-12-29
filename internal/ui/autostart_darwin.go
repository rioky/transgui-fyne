//go:build darwin

package ui

import (
	"os"
	"path/filepath"
	"strings"
)

// setAutostart enables or disables the LaunchAgent in
// ~/Library/LaunchAgents. The agent always passes --autostart, so
// a login launch starts hidden (collapsed to the tray); manual
// launches show the window normally.
func setAutostart(enabled bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := filepath.Join(home, "Library", "LaunchAgents", "net.rioky.transgui.fyne.plist")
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
	// The .plist wants a bare executable path (no quotes); the flag
	// goes in ArgumentValues instead.
	exe := strings.Trim(cmd, `"`)
	parts := strings.SplitN(exe, " "+autostartFlag, 2)
	exe = parts[0]
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>net.rioky.transgui.fyne</string>
	<key>ProgramArguments</key>
	<array>
		<string>`+exe+`</string>
		<string>`+autostartFlag+`</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
</dict>
</plist>
`), 0o644)
}
