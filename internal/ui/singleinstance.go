package ui

import "net"

// Desktop single-instance support: the first process claims a
// loopback-free name (a named pipe on Windows, a unix socket on
// other desktops — no TCP port, so PortMaster/Firewall rules are not
// involved) and accepts "focus" messages; a second launch opens the
// pipe, sends one message and exits, so the existing window is raised
// instead of a duplicate app (with a duplicate tray icon) appearing.
type singleInstanceListener interface {
	Accept() (net.Conn, error)
	Close() error
}

// runSingleInstanceServer accepts focus messages on ln and raises the
// window on each one. It runs until the process exits.
func runSingleInstanceServer(ln singleInstanceListener, onFocus func()) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		_ = conn.Close()
		if onFocus != nil {
			onFocus()
		}
	}
}
