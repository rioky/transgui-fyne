package ui

import (
	"os"
	"strings"
)

// autostartFlag is the CLI argument the autostart entry passes so a
// login launch starts hidden (collapsed to the tray) instead of
// showing the window, while a manual launch shows it normally.
const autostartFlag = "--autostart"

// isAutostartLaunch reports whether this process was started by the
// autostart entry (see setAutostart).
func isAutostartLaunch() bool {
	for _, arg := range os.Args[1:] {
		if arg == autostartFlag {
			return true
		}
	}
	return false
}

// autostartCommand returns the shell command that launches the app
// hidden: the executable path (quoted when it contains spaces) plus
// the autostart flag.
func autostartCommand() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if strings.ContainsAny(exe, " \t") {
		exe = `"` + exe + `"`
	}
	return exe + " " + autostartFlag, nil
}
