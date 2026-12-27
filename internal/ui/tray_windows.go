//go:build windows

package ui

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// notifyIconDataW mirrors the Win32 NOTIFYICONDATAW layout. Only
// cbSize, hWnd and uID are used for NIM_DELETE, but the full struct
// is declared so cbSize matches what Shell_NotifyIcon expects.
type notifyIconDataW struct {
	cbSize        uint32
	hWnd          windows.Handle
	uID           uint32
	uFlags        uint32
	hIcon         windows.Handle
	szTip         [128]uint16
	dwState       uint32
	dwStateMask   uint32
	szInfo        [256]uint16
	uTimeout      uint32
	uVersion      uint32
	szInfoTitle   [64]uint16
	dwInfoFlags   uint32
	guidItem      [16]byte
	hBalloonIcon  windows.Handle
}

var (
	shell32         = windows.NewLazyDLL("Shell32.dll")
	procNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	user32          = windows.NewLazyDLL("User32.dll")
	procFindWindow  = user32.NewProc("FindWindowW")
)

// deleteWindowsTrayIcon removes the tray icon directly via
// Shell_NotifyIcon(NIM_DELETE), independent of Fyne's systray state.
//
// This is needed because Fyne's driver.Quit() only calls trayStop()
// (which posts the NIM_DELETE) when curWindow != nil, and curWindow
// is cleared as soon as the window loses focus — i.e. whenever it is
// hidden in the tray. Quitting from the tray therefore never deleted
// the icon, leaving a square (the last icon, rendered opaque) behind.
// The systray package registers its hidden message window under the
// class name "SystrayClass" with uID 100, so FindWindowW locates it
// and NIM_DELETE with the same hWnd/uID removes the icon.
func deleteWindowsTrayIcon() {
	classPtr, err := windows.UTF16PtrFromString("SystrayClass")
	if err != nil {
		return
	}
	hWnd, _, _ := procFindWindow.Call(uintptr(unsafe.Pointer(classPtr)), 0)
	nid := notifyIconDataW{
		cbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
		hWnd:   windows.Handle(hWnd),
		uID:    100,
	}
	procNotifyIcon.Call(2, uintptr(unsafe.Pointer(&nid))) // NIM_DELETE
}
