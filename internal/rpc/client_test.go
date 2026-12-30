package rpc

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// waitForServer polls until the httptest server accepts TCP connections
// (httptest starts Serve in a goroutine, so the first dial can race
// the listener on this machine). Uses raw TCP so handlers see no side
// effects.
func waitForServer(t *testing.T, url string) {
	t.Helper()
	addr := url[len("http://"):]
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

func TestSessionIDRetry(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("X-Transmission-Session-Id", "abc123")
			w.WriteHeader(http.StatusConflict)
			return
		}
		if r.Header.Get("X-Transmission-Session-Id") != "abc123" {
			t.Errorf("second request missing session id header")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"arguments":{"rpc-version":16,"version":"4.0.0"},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)

	c := NewClient(srv.URL, "", "")
	info, err := c.SessionGet()
	if err != nil {
		t.Fatalf("SessionGet: %v", err)
	}
	if info.RPCVersion != 16 {
		t.Fatalf("RPCVersion = %d, want 16", info.RPCVersion)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2 (one 409 retry)", calls)
	}
}

// TestDoRequestRetriesAfterReset checks a connection reset mid-flight
// (server restarted, idle keep-alive dropped) is retried inside one
// doRequest instead of surfacing as a failed poll.
func TestDoRequestRetriesAfterReset(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			hj, ok := w.(http.Hijacker)
			if !ok {
				t.Fatal("response writer is not a hijacker")
			}
			conn, _, err := hj.Hijack()
			if err != nil {
				t.Fatalf("hijack: %v", err)
			}
			_ = conn.Close() // reset before any response bytes
			return
		}
		_, _ = w.Write([]byte(`{"arguments":{"rpc-version":16,"version":"4.0.0"},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)

	c := NewClient(srv.URL, "", "")
	info, err := c.SessionGet()
	if err != nil {
		t.Fatalf("SessionGet after reset: %v", err)
	}
	if info.RPCVersion != 16 {
		t.Fatalf("RPCVersion = %d, want 16", info.RPCVersion)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2 (one reset retry)", calls)
	}
}

func TestGzipResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept-Encoding") != "gzip" {
			t.Errorf("missing Accept-Encoding: gzip")
		}
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		_, _ = gz.Write([]byte(`{"arguments":{"rpc-version":14},"result":"success"}`))
		_ = gz.Close()
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)

	c := NewClient(srv.URL, "", "")
	if _, err := c.SessionGet(); err != nil {
		t.Fatalf("SessionGet with gzip: %v", err)
	}
	if c.RPCVersion() != 14 {
		t.Fatalf("RPCVersion = %d, want 14", c.RPCVersion())
	}
}

func TestTorrentGetObjectFormat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method    string         `json:"method"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Method == "session-get" {
			_, _ = w.Write([]byte(`{"arguments":{"rpc-version":14},"result":"success"}`))
			return
		}
		fields, _ := req.Arguments["fields"].([]any)
		found := false
		for _, f := range fields {
			if f == "name" {
				found = true
			}
		}
		if !found {
			t.Errorf("fields missing name: %v", fields)
		}
		_, _ = w.Write([]byte(`{"arguments":{"torrents":[{"id":1,"name":"ubuntu.iso","status":4,"sizeWhenDone":1000,"leftUntilDone":250,"rateDownload":500,"rateUpload":10,"totalSize":1000}]},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)

	c := NewClient(srv.URL, "", "")
	torrents, err := c.TorrentGet(false)
	if err != nil {
		t.Fatalf("TorrentGet: %v", err)
	}
	if len(torrents) != 1 {
		t.Fatalf("got %d torrents, want 1", len(torrents))
	}
	if torrents[0].Name != "ubuntu.iso" || torrents[0].DownSpeed != 500 {
		t.Fatalf("unexpected torrent: %+v", torrents[0])
	}
	if torrents[0].Progress() != 0.75 {
		t.Fatalf("progress = %v, want 0.75", torrents[0].Progress())
	}
}

func TestTorrentGetTableFormat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method    string         `json:"method"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Method == "session-get" {
			_, _ = w.Write([]byte(`{"arguments":{"rpc-version":16},"result":"success"}`))
			return
		}
		if req.Arguments["format"] != "table" {
			t.Errorf("expected format: table, got %v", req.Arguments["format"])
		}
		_, _ = w.Write([]byte(`{"arguments":{"table":{"fields":["id","name","status","sizeWhenDone","leftUntilDone","rateDownload"],"rows":[["id","name","status","sizeWhenDone","leftUntilDone","rateDownload"],[7,"table-torrent",4,2000,500,300]]}},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)

	c := NewClient(srv.URL, "", "")
	torrents, err := c.TorrentGet(false)
	if err != nil {
		t.Fatalf("TorrentGet table: %v", err)
	}
	if len(torrents) != 1 || torrents[0].ID != 7 || torrents[0].Name != "table-torrent" {
		t.Fatalf("unexpected torrents: %+v", torrents)
	}
	if torrents[0].DownSpeed != 300 || torrents[0].Progress() != 0.75 {
		t.Fatalf("bad table conversion: %+v", torrents[0])
	}
}

func TestTorrentGetTableRowsInTorrentsArray(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Method == "session-get" {
			_, _ = w.Write([]byte(`{"arguments":{"rpc-version":16},"result":"success"}`))
			return
		}
		_, _ = w.Write([]byte(`{"arguments":{"torrents":[["id","name","status","totalSize","leftUntilDone"],[9,"array-table",0,1000,1000]]},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)

	c := NewClient(srv.URL, "", "")
	torrents, err := c.TorrentGet(false)
	if err != nil {
		t.Fatalf("TorrentGet array-table: %v", err)
	}
	if len(torrents) != 1 || torrents[0].ID != 9 {
		t.Fatalf("unexpected: %+v", torrents)
	}
}

func TestTorrentGetObjectFormatLTFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method    string         `json:"method"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Method == "session-get" {
			_, _ = w.Write([]byte(`{"arguments":{"rpc-version":14},"result":"success"}`))
			return
		}
		fields, _ := req.Arguments["fields"].([]any)
		for _, want := range []string{"eta_idle", "primary_mime_type"} {
			found := false
			for _, f := range fields {
				if f == want {
					found = true
				}
			}
			if !found {
				t.Errorf("fields missing %s: %v", want, fields)
			}
		}
		_, _ = w.Write([]byte(`{"arguments":{"torrents":[{"id":11,"name":"movie.mkv","status":6,"sizeWhenDone":1000,"leftUntilDone":0,"totalSize":1000,"eta":-1,"eta_idle":3725,"primary_mime_type":"video/x-matroska"}]},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)

	c := NewClient(srv.URL, "", "")
	torrents, err := c.TorrentGet(false)
	if err != nil {
		t.Fatalf("TorrentGet: %v", err)
	}
	if len(torrents) != 1 {
		t.Fatalf("got %d torrents, want 1", len(torrents))
	}
	if torrents[0].ETAIdle != 3725 {
		t.Fatalf("ETAIdle = %d, want 3725", torrents[0].ETAIdle)
	}
	if torrents[0].PrimaryMimeType != "video/x-matroska" {
		t.Fatalf("PrimaryMimeType = %q, want %q", torrents[0].PrimaryMimeType, "video/x-matroska")
	}
}

func TestTorrentGetTableFormatLTFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method    string         `json:"method"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Method == "session-get" {
			_, _ = w.Write([]byte(`{"arguments":{"rpc-version":16},"result":"success"}`))
			return
		}
		_, _ = w.Write([]byte(`{"arguments":{"table":{"fields":["id","name","eta_idle","primary_mime_type"],"rows":[["id","name","eta_idle","primary_mime_type"],[12,"song.mp3",-1,"audio/mpeg"]]}},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)

	c := NewClient(srv.URL, "", "")
	torrents, err := c.TorrentGet(false)
	if err != nil {
		t.Fatalf("TorrentGet table: %v", err)
	}
	if len(torrents) != 1 || torrents[0].ETAIdle != -1 || torrents[0].PrimaryMimeType != "audio/mpeg" {
		t.Fatalf("unexpected table torrents: %+v", torrents)
	}
}

func TestParseTorrentGetResponseEmpty(t *testing.T) {
	if _, err := parseTorrentGetResponse([]byte(`{"torrents":[]}`), baseTorrentFields); err != nil {
		t.Fatalf("empty torrents should not error: %v", err)
	}
}
