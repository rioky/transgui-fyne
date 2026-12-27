//go:build windows

package ui

import (
	"errors"
	"net"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

const singleInstancePipeName = `\\.\pipe\transgui-fyne-single-instance`

// Named-pipe flags (not exported by golang.org/x/sys/windows).
const (
	pipeAccessDuplex   = 0x3
	pipeTypeMessage    = 0x4
	pipeSingleInstance = 1 // maxInstances: second CreateNamedPipe gets ERROR_PIPE_BUSY
	genericRead        = 0x80000000
	genericWrite       = 0x40000000
	invalidHandleValue = windows.Handle(^uint(0))
)

// windowsSingleInstance claims the pipe name: CreateNamedPipe fails
// with ERROR_PIPE_BUSY when a server already holds it. The first
// instance is kept as the pending first Accept, so the name stays
// claimed from acquire until the first focus arrives.
type windowsSingleInstance struct {
	mu      sync.Mutex
	closed  bool
	pending windows.Handle // first instance, consumed by Accept
}

func acquireSingleInstance() singleInstanceListener {
	name, err := windows.UTF16PtrFromString(singleInstancePipeName)
	if err != nil {
		return nil
	}
	h, err := windows.CreateNamedPipe(name, pipeAccessDuplex, pipeTypeMessage, pipeSingleInstance, 512, 512, 0, nil)
	if err != nil || h == invalidHandleValue {
		if h != invalidHandleValue {
			_ = windows.CloseHandle(h)
		}
		return nil
	}
	return &windowsSingleInstance{pending: h}
}

func pingSingleInstance() bool {
	name, err := windows.UTF16PtrFromString(singleInstancePipeName)
	if err != nil {
		return false
	}
	h, err := windows.CreateFile(name, genericRead|genericWrite, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var written uint32
	_ = windows.WriteFile(h, []byte("focus\n"), &written, nil)
	return written > 0
}

func (l *windowsSingleInstance) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	if l.pending != invalidHandleValue {
		err := windows.CloseHandle(l.pending)
		l.pending = invalidHandleValue
		return err
	}
	return nil
}

func (l *windowsSingleInstance) Accept() (net.Conn, error) {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return nil, errors.New("single-instance pipe closed")
	}
	h := l.pending
	l.pending = invalidHandleValue
	l.mu.Unlock()
	if h == invalidHandleValue {
		name, err := windows.UTF16PtrFromString(singleInstancePipeName)
		if err != nil {
			return nil, err
		}
		h, err = windows.CreateNamedPipe(name, pipeAccessDuplex, pipeTypeMessage, pipeSingleInstance, 512, 512, 0, nil)
		if err != nil || h == invalidHandleValue {
			if h != invalidHandleValue {
				_ = windows.CloseHandle(h)
			}
			if err != nil {
				return nil, err
			}
			return nil, errors.New("CreateNamedPipe returned invalid handle")
		}
	}
	// The result is deliberately ignored: if the client already
	// connected (and even closed) before ConnectNamedPipe ran, the
	// error is ERROR_PIPE_CONNECTED / ERROR_MORE_DATA / "pipe is
	// being closed", but the message is already buffered and the
	// instance is usable either way.
	_ = windows.ConnectNamedPipe(h, nil)
	return &pipeConn{handle: h}, nil
}

type pipeAddr struct{ network, addr string }

func (a *pipeAddr) Network() string { return a.network }
func (a *pipeAddr) String() string  { return a.addr }

type pipeConn struct {
	handle windows.Handle
}

func (c *pipeConn) Read(b []byte) (int, error) {
	var done uint32
	if err := windows.ReadFile(c.handle, b, &done, nil); err != nil {
		return int(done), err
	}
	return int(done), nil
}

func (c *pipeConn) Write(b []byte) (int, error) {
	var done uint32
	if err := windows.WriteFile(c.handle, b, &done, nil); err != nil {
		return int(done), err
	}
	return int(done), nil
}

func (c *pipeConn) Close() error {
	_ = windows.DisconnectNamedPipe(c.handle)
	return windows.CloseHandle(c.handle)
}

func (c *pipeConn) LocalAddr() net.Addr {
	return &pipeAddr{"pipe", singleInstancePipeName}
}
func (c *pipeConn) RemoteAddr() net.Addr {
	return &pipeAddr{"pipe", singleInstancePipeName}
}
func (c *pipeConn) SetDeadline(_ time.Time) error      { return nil }
func (c *pipeConn) SetReadDeadline(_ time.Time) error  { return nil }
func (c *pipeConn) SetWriteDeadline(_ time.Time) error { return nil }
