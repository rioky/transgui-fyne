//go:build windows

package ui

import "testing"

// TestDeleteWindowsTrayIconNoPanic: with no tray running, FindWindow
// returns 0 and Shell_NotifyIcon(NIM_DELETE) is a no-op; it must not
// panic and must be safe to call before/after setupTray.
func TestDeleteWindowsTrayIconNoPanic(t *testing.T) {
	deleteWindowsTrayIcon()
	deleteWindowsTrayIcon()
}
