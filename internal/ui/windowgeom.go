package ui

import (
	"reflect"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/go-gl/glfw/v3.4/glfw"
)

// Window position/maximize persistence. The fyne.Window interface
// exposes neither a position getter nor a maximized state, so the
// GLFW driver window is reached by reflection (its unexported
// `viewport` field is the *glfw.Window). On drivers without that
// field (test, mobile) the helpers report ok=false and position
// restore is a no-op.

// glfwView returns the underlying GLFW window, or nil when the
// window is not a GLFW window (yet).
func glfwView(w fyne.Window) *glfw.Window {
	if w == nil {
		return nil
	}
	v := reflect.ValueOf(w)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return nil
	}
	f := v.Elem().FieldByName("viewport")
	if !f.IsValid() || f.Kind() != reflect.Pointer || f.IsNil() {
		return nil
	}
	pv := reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr()))
	if iface, ok := pv.Elem().Interface().(*glfw.Window); ok {
		return iface
	}
	return nil
}

// windowPosition returns the window's top-left position in native
// coordinates, ok=false when not available.
func windowPosition(w fyne.Window) (x, y int, ok bool) {
	if vw := glfwView(w); vw != nil {
		x, y = vw.GetPos()
		return x, y, true
	}
	return 0, 0, false
}

// setWindowPosition moves the window, preferring the desktop.Window
// interface (which defers safely until the native window exists)
// and falling back to the GLFW window directly.
func setWindowPosition(w fyne.Window, x, y int) {
	if dw, ok := w.(desktop.Window); ok {
		dw.RequestPosition(x, y)
		return
	}
	if vw := glfwView(w); vw != nil {
		vw.SetPos(x, y)
	}
}

// windowMaximized reports whether the window is maximized.
func windowMaximized(w fyne.Window) (bool, bool) {
	if vw := glfwView(w); vw != nil {
		return vw.GetAttrib(glfw.Maximized) == glfw.True, true
	}
	return false, false
}

// setWindowMaximized maximizes or restores the window.
func setWindowMaximized(w fyne.Window, maximized bool) {
	if vw := glfwView(w); vw != nil {
		v := glfw.False
		if maximized {
			v = glfw.True
		}
		vw.SetAttrib(glfw.Maximized, v)
	}
}
