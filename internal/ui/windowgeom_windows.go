//go:build windows

package ui

import (
	"fyne.io/fyne/v2"
	"golang.org/x/sys/windows"
)

var showWindow = windows.NewLazyDLL("user32.dll").NewProc("ShowWindow")

// Windows maximize via the native HWND (GetWin32Window on the GLFW
// viewport), so the window manager handles restore correctly.
func setWindowMaximizedImpl(w fyne.Window, maximized bool) {
	vw, ok := glfwViewport(w)
	if !ok {
		return
	}
	m := vw.MethodByName("GetWin32Window")
	if !m.IsValid() {
		return
	}
	hwnd := windows.HWND(m.Call(nil)[0].Pointer())
	if maximized {
		showWindow.Call(uintptr(hwnd), windows.SW_MAXIMIZE)
	} else {
		showWindow.Call(uintptr(hwnd), windows.SW_RESTORE)
	}
}
