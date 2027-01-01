package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
	"transgui-fyne/internal/rpc"
)

// TestM68PollHeapStable checks the Go heap does not grow over many
// polls with a constant torrent set: pollOnce must not accumulate
// state (store, caches, table cells). The test driver has no GL, so
// a growth here is in our data structures; a growth only in the real
// app points at the driver/textures instead.
func TestM68PollHeapStable(t *testing.T) {
	var polls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "session-get":
			_, _ = w.Write([]byte(`{"arguments":{"rpc-version":19,"version":"4.1.4","download-dir":"/srv/dl"},"result":"success"}`))
		case "free-space":
			_, _ = w.Write([]byte(`{"arguments":{"path":"/srv/dl","size-bytes":123456789},"result":"success"}`))
		case "torrent-get":
			n := polls.Add(1)
			var b strings.Builder
			b.WriteString(`{"arguments":{"torrents":[`)
			for i := 1; i <= 1875; i++ {
				if i > 1 {
					b.WriteByte(',')
				}
				fmt.Fprintf(&b, `{"id":%d,"name":"torrent-%04d","status":4,"sizeWhenDone":1000000,"leftUntilDone":500000,"rateDownload":%d,"rateUpload":%d,"totalSize":1000000,"downloadDir":"/srv/dl"}`, i, i, n*1000+int64(i), n*500+int64(i))
			}
			b.WriteString(`]},"result":"success"}`)
			_, _ = w.Write([]byte(b.String()))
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
		selectedIDs:    make(map[int64]bool),
		selectedRow:    -1,
		statusLabel:    widget.NewLabel("starting"),
		freeSpaceLabel: widget.NewLabel("Free space: unavailable"),
		generalLabel:   widget.NewLabel(""),
		isMobile:       false,
		client:         rpc.NewClient(srv.URL, "", ""),
		trigger:        make(chan struct{}, 1),
		stop:           make(chan struct{}),
		resume:         make(chan struct{}, 1),
	}
	c.table = c.buildTable()

	measure := func() uint64 {
		runtime.GC()
		time.Sleep(20 * time.Millisecond)
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	for i := 0; i < 5; i++ {
		c.pollOnce()
	}
	time.Sleep(100 * time.Millisecond)
	before := measure()
	for i := 0; i < 50; i++ {
		c.pollOnce()
	}
	time.Sleep(100 * time.Millisecond)
	after := measure()
	t.Logf("HeapAlloc after warmup=%d after 50 polls=%d delta=%d", before, after, int64(after)-int64(before))
	if after > before+4<<20 {
		t.Fatalf("heap grew by %d bytes over 50 polls (before=%d after=%d), want < 4 MiB", int64(after)-int64(before), before, after)
	}
	if c.store.Len() != 1875 {
		t.Fatalf("store Len=%d, want 1875", c.store.Len())
	}
}
