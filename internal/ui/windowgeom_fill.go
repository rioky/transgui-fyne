//go:build !windows && !android && !darwin

package ui

import (
	"fyne.io/fyne/v2"
	"github.com/go-gl/glfw/v3.4/glfw"
)

// setWindowMaximizedFill fills the primary monitor's video-mode
// rectangle. Used where a real maximize call is not available
// (Wayland, BSDs). Restoring uses the saved size/position prefs
// on next launch.
func setWindowMaximizedFill(w fyne.Window, maximized bool) {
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
