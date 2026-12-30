//go:build darwin

package ui

/*
#include <objc/runtime.h>
#include <objc/message.h>
#include <stdbool.h>

static bool nsWindowIsZoomed(void *win) {
    return (bool)((BOOL (*)(id, SEL))objc_msgSend)((id)win, sel_registerName("isZoomed"));
}

static void nsWindowZoom(void *win) {
    ((void (*)(id, SEL))objc_msgSend)((id)win, sel_registerName("zoom"));
}
*/
import "C"
import "unsafe"

import "fyne.io/fyne/v2"

// macOS maximize via the native NSWindow (GetCocoaWindow on the
// GLFW viewport): zoom toggles, so only call it when the state
// differs.
func setWindowMaximizedImpl(w fyne.Window, maximized bool) {
	vw, ok := glfwViewport(w)
	if !ok {
		return
	}
	m := vw.MethodByName("GetCocoaWindow")
	if !m.IsValid() {
		return
	}
	nsWin := unsafe.Pointer(m.Call(nil)[0].Pointer())
	if nsWin == nil {
		return
	}
	if C.nsWindowIsZoomed(nsWin) != C.bool(maximized) {
		C.nsWindowZoom(nsWin)
	}
}
