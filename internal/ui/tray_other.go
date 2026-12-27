//go:build !windows

package ui

// deleteWindowsTrayIcon is a no-op off Windows: Fyne's systray
// teardown handles the icon there.
func deleteWindowsTrayIcon() {}
