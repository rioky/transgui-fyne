//go:build !windows

package ui

import (
	"net"
	"os"
	"path/filepath"
	"time"
)

func singleInstanceSocketPath() string {
	return filepath.Join(os.TempDir(), "transgui-fyne-single-instance.sock")
}

func acquireSingleInstance() singleInstanceListener {
	path := singleInstanceSocketPath()
	if ln, err := net.Listen("unix", path); err == nil {
		return ln
	}
	// A socket file may be stale from a previous run: only keep the
	// first instance if a ping actually answers, otherwise replace it.
	if pingSingleInstance() {
		return nil
	}
	_ = os.Remove(path)
	if ln, err := net.Listen("unix", path); err == nil {
		return ln
	}
	return nil
}

func pingSingleInstance() bool {
	conn, err := net.DialTimeout("unix", singleInstanceSocketPath(), 200*time.Millisecond)
	if err != nil {
		return false
	}
	defer conn.Close()
	_, err = conn.Write([]byte("focus\n"))
	return err == nil
}
