//go:build windows

package ui

import "testing"

// TestDeleteWindowsTrayIconNoPanic: with no systray window of our own
// the lookup returns 0 and Shell_NotifyIcon is not called; it must
// not panic and must be safe to call before/after setupTray. The
// scoping matters: the test process shares the desktop with a possibly
// running app, whose SystrayClass window must not be picked up.
func TestDeleteWindowsTrayIconNoPanic(t *testing.T) {
	if got := findOwnSystrayWindow(); got != 0 {
		t.Fatalf("findOwnSystrayWindow = %v, want 0 (test process has no systray window)", got)
	}
	deleteWindowsTrayIcon()
	deleteWindowsTrayIcon()
}
