//go:build linux && !wayland && !android

package ui

/*
#include <X11/Xlib.h>
#include <X11/Xatom.h>
#include <stdbool.h>

static void setMaximizedX11(Display *dpy, Window win, bool maximized) {
    Atom state = XInternAtom(dpy, "_NET_WM_STATE", False);
    Atom vert = XInternAtom(dpy, "_NET_WM_STATE_MAXIMIZED_VERT", False);
    Atom horiz = XInternAtom(dpy, "_NET_WM_STATE_MAXIMIZED_HORIZ", False);
    XEvent ev;
    ev.xclient.type = ClientMessage;
    ev.xclient.window = win;
    ev.xclient.message_type = state;
    ev.xclient.format = 32;
    ev.xclient.data.l[0] = maximized ? 1 : 0; // _NET_WM_STATE_ADD / REMOVE
    ev.xclient.data.l[1] = vert;
    ev.xclient.data.l[2] = horiz;
    ev.xclient.data.l[3] = 0;
    ev.xclient.data.l[4] = 0;
    XSendEvent(dpy, DefaultRootWindow(dpy), False, SubstructureRedirectMask | SubstructureNotifyMask, &ev);
    XFlush(dpy);
}
*/
import "C"
import "unsafe"

import "fyne.io/fyne/v2"

// X11 maximize via the _NET_WM_STATE client message, so the
// window manager handles restore correctly.
func setWindowMaximizedImpl(w fyne.Window, maximized bool) {
	vw, ok := glfwViewport(w)
	if !ok {
		return
	}
	dpyM := vw.MethodByName("GetX11Display")
	winM := vw.MethodByName("GetX11Window")
	if !dpyM.IsValid() || !winM.IsValid() {
		return
	}
	dpy := (*C.Display)(unsafe.Pointer(dpyM.Call(nil)[0].Pointer()))
	win := C.Window(winM.Call(nil)[0].Uint())
	C.setMaximizedX11(dpy, win, C.bool(maximized))
}
