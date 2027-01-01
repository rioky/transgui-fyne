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

// GLFW attribute constants (glfw3.h).
const (
	glfwHidden    = 0x00020002
	glfwMinimized = 0x00020003
	glfwMaximized = 0x00020008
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

// windowAttrib reads one GLFW window attribute (ok=false when the
// native window is not available).
func windowAttrib(w fyne.Window, attr int) (bool, bool) {
	if vw, ok := glfwViewport(w); ok {
		m := vw.MethodByName("GetAttrib")
		if !m.IsValid() {
			return false, false
		}
		out := m.Call([]reflect.Value{
			reflect.ValueOf(attr).Convert(m.Type().In(0)),
		})
		return out[0].Int() != 0, true
	}
	return false, false
}

// windowMaximized reports whether the window is maximized (via
// glfwGetWindowAttrib, which works on every platform).
func windowMaximized(w fyne.Window) (bool, bool) {
	return windowAttrib(w, glfwMaximized)
}

// windowMinimized reports whether the window is minimized/iconified.
// GLFW reports the position of a minimized window as -32000/-32000
// on Windows, so a close while minimized used to poison every later
// start with an off-screen window.
func windowMinimized(w fyne.Window) (bool, bool) {
	return windowAttrib(w, glfwMinimized)
}

// workArea is a monitor's usable area (screen minus taskbars/docks).
type workArea struct {
	x, y, width, height int
}

// windowWorkArea returns the work area of the monitor the window is
// on, via glfwMonitorGetWorkArea. The window's monitor is the
// primary one before the first RequestPosition, so restore-time
// checks see the primary area.
func windowWorkArea(w fyne.Window) (workArea, bool) {
	if vw, ok := glfwViewport(w); ok {
		m := vw.MethodByName("GetMonitor")
		if !m.IsValid() {
			return workArea{}, false
		}
		mon := m.Call(nil)[0]
		if mon.IsNil() {
			return workArea{}, false
		}
		getWorkArea := mon.MethodByName("GetWorkArea")
		if !getWorkArea.IsValid() {
			return workArea{}, false
		}
		out := getWorkArea.Call(nil)
		if len(out) != 4 {
			return workArea{}, false
		}
		return workArea{x: int(out[0].Int()), y: int(out[1].Int()),
			width: int(out[2].Int()), height: int(out[3].Int())}, true
	}
	return workArea{}, false
}

// rectOnWorkArea reports whether a window at (x, y) with the given
// size leaves enough of itself inside the work area to grab and move
// it back: at least 80px wide and 30px tall of intersection (enough
// for the title bar). Fully off-screen or mostly under a taskbar
// positions are rejected.
func rectOnWorkArea(x, y, width, height int, area workArea) bool {
	if width <= 0 || height <= 0 || area.width <= 0 || area.height <= 0 {
		return false
	}
	ix1 := max(x, area.x)
	iy1 := max(y, area.y)
	ix2 := min(x+width, area.x+area.width)
	iy2 := min(y+height, area.y+area.height)
	return ix2-ix1 >= 80 && iy2-iy1 >= 30
}

// positionOnScreen reports whether restoring a window at (x, y) with
// the given size would leave it reachable on a monitor. Without a
// native window (tests, pre-start) it falls back to coarse bounds,
// which still reject the -32000/-32000 minimized sentinel.
func positionOnScreen(w fyne.Window, x, y, width, height int) bool {
	if area, ok := windowWorkArea(w); ok {
		return rectOnWorkArea(x, y, width, height, area)
	}
	return x >= -100 && y >= -100 && x <= 10000 && y <= 10000
}

// setWindowMaximized maximizes or restores the window; the
// mechanism is platform-specific (see windowgeom_windows.go and
// windowgeom_other.go). Note glfwSetWindowAttrib has no MAXIMIZED
// entry — maximize is a creation hint only.
func setWindowMaximized(w fyne.Window, maximized bool) {
	setWindowMaximizedImpl(w, maximized)
}
