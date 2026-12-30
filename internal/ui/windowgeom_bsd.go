//go:build !windows && !android && !darwin && !linux

package ui

import "fyne.io/fyne/v2"

// BSDs: fill the video-mode rectangle.
func setWindowMaximizedImpl(w fyne.Window, maximized bool) {
	setWindowMaximizedFill(w, maximized)
}
