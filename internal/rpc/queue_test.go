package rpc

import (
	"testing"
)

func TestQueueMoveRequestShapes(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	for _, method := range []string{"queue-move-top", "queue-move-up", "queue-move-down", "queue-move-bottom"} {
		if err := c.QueueMove(method, []int64{1, 2}); err != nil {
			t.Fatalf("QueueMove(%s): %v", method, err)
		}
		if last.Method != method {
			t.Fatalf("method = %s, want %s", last.Method, method)
		}
		ids, _ := last.Arguments["ids"].([]any)
		if len(ids) != 2 || ids[0].(float64) != 1 || ids[1].(float64) != 2 {
			t.Fatalf("%s ids = %v, want [1 2]", method, last.Arguments["ids"])
		}
	}
	if err := c.QueueMove("queue-move-sideways", []int64{1}); err == nil {
		t.Fatal("expected error for unknown queue method")
	}
	if err := c.QueueMove("queue-move-top", nil); err == nil {
		t.Fatal("expected error for empty ids")
	}
}

func TestTorrentStartNowAndReannounce(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	if err := c.TorrentStartNow([]int64{7}); err != nil {
		t.Fatalf("TorrentStartNow: %v", err)
	}
	if last.Method != "torrent-start-now" {
		t.Fatalf("method = %s, want torrent-start-now", last.Method)
	}
	if err := c.TorrentReannounce([]int64{7, 8}); err != nil {
		t.Fatalf("TorrentReannounce: %v", err)
	}
	if last.Method != "torrent-reannounce" {
		t.Fatalf("method = %s, want torrent-reannounce", last.Method)
	}
	if err := c.TorrentStartNow(nil); err == nil {
		t.Fatal("expected error for empty ids")
	}
	if err := c.TorrentReannounce(nil); err == nil {
		t.Fatal("expected error for empty ids")
	}
}

func TestTorrentSetLocation(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	if err := c.TorrentSetLocation([]int64{3}, "/server/data/torrents"); err != nil {
		t.Fatalf("TorrentSetLocation: %v", err)
	}
	if last.Method != "torrent-set-location" {
		t.Fatalf("method = %s, want torrent-set-location", last.Method)
	}
	if last.Arguments["location"] != "/server/data/torrents" || last.Arguments["move"] != true {
		t.Fatalf("unexpected arguments: %+v", last.Arguments)
	}
	if err := c.TorrentSetLocation(nil, "/x"); err == nil {
		t.Fatal("expected error for empty ids")
	}
	if err := c.TorrentSetLocation([]int64{3}, "  "); err == nil {
		t.Fatal("expected error for empty location")
	}
}

func TestTorrentSetFields(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	fields := map[string]any{"download-limit": int64(512), "download-limit-enabled": true, "labels": []string{"tv"}}
	if err := c.TorrentSetFields([]int64{9}, fields); err != nil {
		t.Fatalf("TorrentSetFields: %v", err)
	}
	if last.Method != "torrent-set" {
		t.Fatalf("method = %s, want torrent-set", last.Method)
	}
	if last.Arguments["download-limit"] != float64(512) || last.Arguments["download-limit-enabled"] != true {
		t.Fatalf("fields not sent: %+v", last.Arguments)
	}
	if _, ok := fields["ids"]; ok {
		t.Fatalf("TorrentSetFields must not mutate the caller's map: %+v", fields)
	}
	if err := c.TorrentSetFields(nil, fields); err == nil {
		t.Fatal("expected error for empty ids")
	}
	if err := c.TorrentSetFields([]int64{9}, nil); err == nil {
		t.Fatal("expected error for empty fields")
	}
}
