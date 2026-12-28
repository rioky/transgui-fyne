package ui

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

// m28WaitForServer polls until the httptest server accepts TCP
// connections (httptest starts Serve in a goroutine, so the first
// dial can race the listener). Raw TCP so handlers see no side effects.
func m28WaitForServer(t *testing.T, url string) {
	t.Helper()
	addr := strings.TrimPrefix(url, "http://")
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			c.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("server %s not ready", url)
}

// End-to-end pollOnce -> TorrentGet(false) -> onPollError: the first
// poll populates the store from a live server, the second poll hits
// an HTTP 500, and the cached list must be cleared rather than left
// on screen. (m27 tests onPollError directly; this covers the path
// that actually reaches it, including the pollCount==1 full-info
// fetch on the first poll.)
func TestM28PollOnceClearsStoreOnDisconnect(t *testing.T) {
	var failing atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method    string         `json:"method"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		if failing.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		switch req.Method {
		case "session-get":
			// rpc-version 14 keeps torrent-get in object format.
			_, _ = w.Write([]byte(`{"arguments":{"rpc-version":14,"version":"4.1.4","download-dir":"/srv/dl"},"result":"success"}`))
		case "free-space":
			_, _ = w.Write([]byte(`{"arguments":{"path":"/srv/dl","size-bytes":123456789},"result":"success"}`))
		case "torrent-get":
			_, _ = w.Write([]byte(`{"arguments":{"torrents":[{"id":1,"name":"m28-torrent","status":4,"sizeWhenDone":1000,"leftUntilDone":500,"rateDownload":10,"rateUpload":0,"totalSize":1000,"downloadDir":"/srv/dl"}]},"result":"success"}`))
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
		client:         rpc.NewClient(srv.URL, "", ""),
		trigger:        make(chan struct{}, 1),
		stop:           make(chan struct{}),
		resume:         make(chan struct{}, 1),
	}
	// Build a real table (with dummy peer/tracker tables for the
	// OnUnselected path) so the test also covers the table's own
	// selectedCell, which onPollError must drop on disconnect.
	c.peerTable = widget.NewTable(func() (int, int) { return 0, 0 }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(widget.TableCellID, fyne.CanvasObject) {})
	c.trackerTable = widget.NewTable(func() (int, int) { return 0, 0 }, func() fyne.CanvasObject { return widget.NewLabel("") }, func(widget.TableCellID, fyne.CanvasObject) {})
	c.table = c.buildTable()

	c.pollOnce()
	if c.store.Len() != 1 || c.store.ViewLen() != 1 {
		t.Fatalf("after first pollOnce: Len=%d ViewLen=%d, want 1/1", c.store.Len(), c.store.ViewLen())
	}
	if tor, ok := c.store.TorrentAt(0); !ok || tor.ID != 1 || tor.Name != "m28-torrent" {
		t.Fatalf("after first pollOnce: TorrentAt(0) = %+v, %v, want id 1 m28-torrent", tor, ok)
	}
	if c.pollCount != 1 || c.serverVersion != "4.1.4" || c.serverRPCVersion != 14 {
		t.Fatalf("after first pollOnce: pollCount=%d server=%q rpc=%d, want 1/4.1.4/14",
			c.pollCount, c.serverVersion, c.serverRPCVersion)
	}
	if strings.HasPrefix(c.statusLabel.Text, fmt.Sprintf(i18n.T(i18n.KeyStatusDisconnected), "")) {
		t.Fatalf("after first pollOnce: status = %q, want connected", c.statusLabel.Text)
	}
	// Select the row, as a user would, so the disconnect must clear
	// both the controller selection and the table's selectedCell.
	c.table.Select(widget.TableCellID{Row: 0, Col: 0})
	if !c.hasSelection || c.selectedID != 1 {
		t.Fatalf("after selecting row 0: hasSelection=%v selectedID=%d, want true/1", c.hasSelection, c.selectedID)
	}

	failing.Store(true)
	c.pollOnce()

	if c.store.Len() != 0 || c.store.ViewLen() != 0 {
		t.Fatalf("after failing pollOnce: Len=%d ViewLen=%d, want 0/0", c.store.Len(), c.store.ViewLen())
	}
	if c.pollCount != 0 || c.serverVersion != "" || c.serverRPCVersion != 0 || c.serverDownloadDir != "" {
		t.Fatalf("after failing pollOnce: pollCount=%d server=%q rpc=%d dir=%q, want 0/\"\"/0/\"\"",
			c.pollCount, c.serverVersion, c.serverRPCVersion, c.serverDownloadDir)
	}
	if want := fmt.Sprintf(i18n.T(i18n.KeyStatusDisconnected), "HTTP 500"); c.statusLabel.Text != want {
		t.Fatalf("after failing pollOnce: status = %q, want %q", c.statusLabel.Text, want)
	}
	if c.freeSpaceLabel.Text != i18n.T(i18n.KeyLabelFreeSpaceUnavailable) {
		t.Fatalf("after failing pollOnce: free space = %q, want %q",
			c.freeSpaceLabel.Text, i18n.T(i18n.KeyLabelFreeSpaceUnavailable))
	}
	if c.hasSelection || c.selectedID != 0 || c.selectedRow != -1 || len(c.selectedRows) != 0 {
		t.Fatalf("after failing pollOnce: selection has=%v id=%d row=%d rows=%v, want cleared",
			c.hasSelection, c.selectedID, c.selectedRow, c.selectedRows)
	}
	if c.detailsStatus.Text != i18n.T(i18n.KeyLabelNoTorrentSelected) || c.generalLabel.Text != i18n.T(i18n.KeyLabelNoTorrentSelected) {
		t.Fatalf("after failing pollOnce: details labels = %q / %q, want no-torrent placeholder",
			c.detailsStatus.Text, c.generalLabel.Text)
	}

	// Reconnect: the same row must be selectable again. Without
	// UnselectAll in onPollError the table still thinks row 0 is
	// selected and this Select early-returns without firing
	// OnSelected.
	failing.Store(false)
	c.pollOnce()
	if c.store.Len() != 1 || c.store.ViewLen() != 1 {
		t.Fatalf("after reconnect pollOnce: Len=%d ViewLen=%d, want 1/1", c.store.Len(), c.store.ViewLen())
	}
	c.table.Select(widget.TableCellID{Row: 0, Col: 0})
	if !c.hasSelection || c.selectedID != 1 {
		t.Fatalf("after reconnect, selecting row 0: hasSelection=%v selectedID=%d, want true/1", c.hasSelection, c.selectedID)
	}
}
