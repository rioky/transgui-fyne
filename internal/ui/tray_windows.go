//go:build windows

package ui

import (
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// notifyIconDataW mirrors the Win32 NOTIFYICONDATAW layout. Only
// cbSize, hWnd and uID are used for NIM_DELETE, but the full struct
// is declared so cbSize matches what Shell_NotifyIcon expects.
type notifyIconDataW struct {
	cbSize       uint32
	hWnd         windows.Handle
	uID          uint32
	uFlags       uint32
	hIcon        windows.Handle
	szTip        [128]uint16
	dwState      uint32
	dwStateMask  uint32
	szInfo       [256]uint16
	uTimeout     uint32
	uVersion     uint32
	szInfoTitle  [64]uint16
	dwInfoFlags  uint32
	guidItem     [16]byte
	hBalloonIcon windows.Handle
}

var (
	shell32        = windows.NewLazyDLL("Shell32.dll")
	procNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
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
	hWnd := findOwnSystrayWindow()
	if hWnd == 0 {
		return
	}
	nid := notifyIconDataW{
		cbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
		hWnd:   hWnd,
		uID:    100,
	}
	procNotifyIcon.Call(2, uintptr(unsafe.Pointer(&nid))) // NIM_DELETE
}

// findOwnSystrayWindow returns the "SystrayClass" message window
// owned by this process, or 0 when there is none. FindWindowW alone
// is not enough: it returns the first such window in the system,
// which may belong to another process — the test binary then deleted
// the running app's tray icon, and the hidden window could only be
// restored by killing the process.
func findOwnSystrayWindow() windows.Handle {
	var found windows.Handle
	ownPID := uint32(os.Getpid())
	cb := syscall.NewCallback(func(hWnd windows.HWND, _ uintptr) uintptr {
		var pid uint32
		_, _ = windows.GetWindowThreadProcessId(hWnd, &pid)
		if pid != ownPID {
			return 1
		}
		var buf [64]uint16
		copied, _ := windows.GetClassName(hWnd, &buf[0], int32(len(buf)))
		if copied > 0 && syscall.UTF16ToString(buf[:copied]) == "SystrayClass" {
			found = windows.Handle(hWnd)
			return 0 // stop enumerating
		}
		return 1
	})
	_ = windows.EnumWindows(cb, nil)
	return found
}
