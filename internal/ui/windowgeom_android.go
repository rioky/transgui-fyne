//go:build android

package ui

import "fyne.io/fyne/v2"

// Android: the mobile window fills the screen already; maximize
// is a desktop-only concept.
func setWindowMaximizedImpl(fyne.Window, bool) {}
