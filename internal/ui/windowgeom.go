package ui

import (
	"reflect"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// Window position/maximize persistence. The fyne.Window interface
// exposes neither a position getter nor a maximized state, so the
// GLFW driver window is reached by reflection: its unexported
// `viewport` field is the *glfw.Window. The viewport's methods are
// called by reflection too, so this file needs no glfw import and
// builds on every platform (the Android c-shared lib also uses the
// GL driver, with GOOS=linux). Before the native window exists (or
// on the test/mobile drivers) the lookup fails and the helpers
// report ok=false.

// GLFW attribute/method constants (glfw3.h).
const (
	glfwMaximized = 0x00020008
	glfwTrue      = 1
	glfwFalse     = 0
)

// glfwViewport returns the driver's *glfw.Window, or nil when the
// window is not a GLFW window (yet).
func glfwViewport(w fyne.Window) (reflect.Value, bool) {
	if w == nil {
		return reflect.Value{}, false
	}
	v := reflect.ValueOf(w)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return reflect.Value{}, false
	}
	f := v.Elem().FieldByName("viewport")
	if !f.IsValid() || f.Kind() != reflect.Pointer || f.IsNil() {
		return reflect.Value{}, false
	}
	pv := reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem()
	return pv, true
}

// windowPosition returns the window's top-left position in native
// coordinates, ok=false when not available.
func windowPosition(w fyne.Window) (x, y int, ok bool) {
	if vw, ok := glfwViewport(w); ok {
		out := vw.MethodByName("GetPos").Call(nil)
		return int(out[0].Int()), int(out[1].Int()), true
	}
	return 0, 0, false
}

// setWindowPosition moves the window, preferring the desktop.Window
// interface (which defers safely until the native window exists).
func setWindowPosition(w fyne.Window, x, y int) {
	if dw, ok := w.(desktop.Window); ok {
		dw.RequestPosition(x, y)
		return
	}
	if vw, ok := glfwViewport(w); ok {
		vw.MethodByName("SetPos").Call([]reflect.Value{
			reflect.ValueOf(x), reflect.ValueOf(y),
		})
	}
}

// hintArg converts the numeric GLFW attribute to the method's
// Hint parameter type (glfw.Hint, not plain int).
func hintArg(m reflect.Value, v int) reflect.Value {
	return reflect.ValueOf(v).Convert(m.Type().In(0))
}

// windowMaximized reports whether the window is maximized.
func windowMaximized(w fyne.Window) (bool, bool) {
	if vw, ok := glfwViewport(w); ok {
		m := vw.MethodByName("GetAttrib")
		out := m.Call([]reflect.Value{hintArg(m, glfwMaximized)})
		return out[0].Int() == glfwTrue, true
	}
	return false, false
}

// setWindowMaximized maximizes or restores the window.
func setWindowMaximized(w fyne.Window, maximized bool) {
	if vw, ok := glfwViewport(w); ok {
		v := glfwFalse
		if maximized {
			v = glfwTrue
		}
		m := vw.MethodByName("SetAttrib")
		m.Call([]reflect.Value{hintArg(m, glfwMaximized), reflect.ValueOf(v)})
	}
}
