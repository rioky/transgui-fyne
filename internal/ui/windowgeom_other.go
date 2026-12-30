//go:build !windows && !android

package ui

import (
	"fyne.io/fyne/v2"
	"github.com/go-gl/glfw/v3.4/glfw"
)

// Non-Windows maximize fills the primary monitor's video-mode
// rectangle (GLFW has no SetAttrib entry for MAXIMIZED; X11/Wayland
// maximize would need a client message). Restoring uses the saved
// size/position prefs on next launch.
func setWindowMaximizedImpl(w fyne.Window, maximized bool) {
	if !maximized {
		return
	}
	mon := glfw.GetPrimaryMonitor()
	if mon == nil {
		return
	}
	mode := mon.GetVideoMode()
	if mode == nil {
		return
	}
	x, y := mon.GetPos()
	w.Resize(fyne.NewSize(float32(mode.Width), float32(mode.Height)))
	setWindowPosition(w, x, y)
}
