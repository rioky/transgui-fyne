//go:build windows

package ui

import "golang.org/x/sys/windows/registry"

// setAutostart enables or disables the login entry in the per-user
// Run key. The entry always passes --autostart, so a login launch
// starts hidden (collapsed to the tray); manual launches show the
// window normally.
func setAutostart(enabled bool) error {
	key, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if !enabled {
		// Deleting a missing value reports ErrNotExist; that is
		// already the desired state, not an error.
		err := key.DeleteValue("Transmission Remote GUI (Fyne)")
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}
	cmd, err := autostartCommand()
	if err != nil {
		return err
	}
	return key.SetStringValue("Transmission Remote GUI (Fyne)", cmd)
}
