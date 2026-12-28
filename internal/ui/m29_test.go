package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

// Reconnect backoff: the first failed poll still waits the configured
// interval, the second consecutive failure switches to the 30s
// backoff, and a successful poll resets the counter (and the wait).
// The handler fails the first two torrent-get requests and succeeds
// afterwards; pollOnce is driven directly, with no real sleeps, and
// nextPollInterval() (what pollLoop waits on) is asserted alongside
// the counter. The trigger/stop wake-up in pollLoop is unaffected by
// the wait length, so a manual refresh still wakes immediately.
func TestM29PollFailuresBackoff(t *testing.T) {
	var torrentGets atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "session-get":
			// rpc-version 14 keeps torrent-get in object format.
			_, _ = w.Write([]byte(`{"arguments":{"rpc-version":14,"version":"4.1.4","download-dir":"/srv/dl"},"result":"success"}`))
		case "free-space":
			_, _ = w.Write([]byte(`{"arguments":{"path":"/srv/dl","size-bytes":123456789},"result":"success"}`))
		case "torrent-get":
			if torrentGets.Add(1) <= 2 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte(`{"arguments":{"torrents":[{"id":1,"name":"m29-torrent","status":4,"sizeWhenDone":1000,"leftUntilDone":500,"rateDownload":10,"rateUpload":0,"totalSize":1000,"downloadDir":"/srv/dl"}]},"result":"success"}`))
		default:
			_, _ = w.Write([]byte(`{"arguments":{},"result":"success"}`))
		}
	}))
	defer srv.Close()
	m28WaitForServer(t, srv.URL)

	app := test.NewApp()
	defer app.Quit()
	c := &controller{
		app:            app,
		store:          model.NewStore(),
		selectedRows:   make(map[int]bool),
		anchorRow:      -1,
		selectedRow:    -1,
		statusLabel:    widget.NewLabel("starting"),
		freeSpaceLabel: widget.NewLabel("Free space: unavailable"),
		detailsStatus:  widget.NewLabel(""),
		generalLabel:   widget.NewLabel(""),
		isMobile:       false,
		interval:       5 * time.Second,
		client:         rpc.NewClient(srv.URL, "", ""),
		trigger:        make(chan struct{}, 1),
		stop:           make(chan struct{}),
		resume:         make(chan struct{}, 1),
	}
	if got := c.nextPollInterval(); got != 5*time.Second {
		t.Fatalf("initial nextPollInterval = %v, want 5s", got)
	}

	c.pollOnce()
	if got := c.pollFailures.Load(); got != 1 {
		t.Fatalf("after first failed poll: pollFailures=%d, want 1", got)
	}
	if got := c.nextPollInterval(); got != 5*time.Second {
		t.Fatalf("after first failed poll: nextPollInterval = %v, want 5s (configured)", got)
	}
	if c.pollCount != 0 {
		t.Fatalf("after first failed poll: pollCount=%d, want 0", c.pollCount)
	}

	c.pollOnce()
	if got := c.pollFailures.Load(); got != 2 {
		t.Fatalf("after second failed poll: pollFailures=%d, want 2", got)
	}
	if got := c.nextPollInterval(); got != reconnectBackoffInterval {
		t.Fatalf("after second failed poll: nextPollInterval = %v, want %v backoff", got, reconnectBackoffInterval)
	}

	c.pollOnce()
	if got := c.pollFailures.Load(); got != 0 {
		t.Fatalf("after successful poll: pollFailures=%d, want 0", got)
	}
	if got := c.nextPollInterval(); got != 5*time.Second {
		t.Fatalf("after successful poll: nextPollInterval = %v, want 5s (configured)", got)
	}
	if c.pollCount != 1 || c.store.Len() != 1 {
		t.Fatalf("after successful poll: pollCount=%d store Len=%d, want 1/1", c.pollCount, c.store.Len())
	}
}

// Switching profile starts fresh, like pollCount: stale failures from
// the old server must not put the new server on the 30s backoff.
func TestM29ApplyProfileResetsPollFailures(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{
		app:          app,
		store:        model.NewStore(),
		selectedRows: make(map[int]bool),
		anchorRow:    -1,
		selectedRow:  -1,
		statusLabel:  widget.NewLabel("starting"),
		trigger:      make(chan struct{}, 1),
		stop:         make(chan struct{}),
		resume:       make(chan struct{}, 1),
	}
	c.pollCount = 3
	c.pollFailures.Store(5)

	c.applyProfile(defaultProfile())

	if got := c.pollFailures.Load(); got != 0 {
		t.Fatalf("after applyProfile: pollFailures=%d, want 0", got)
	}
	if c.pollCount != 0 {
		t.Fatalf("after applyProfile: pollCount=%d, want 0", c.pollCount)
	}
}
