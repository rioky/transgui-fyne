//go:build linux && wayland

package ui

import "fyne.io/fyne/v2"

// Wayland: GLFW exposes no xdg_toplevel handle, so maximize fills
// the video-mode rectangle and the compositor clamps it as it sees
// fit.
func setWindowMaximizedImpl(w fyne.Window, maximized bool) {
	setWindowMaximizedFill(w, maximized)
}
