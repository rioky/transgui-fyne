package rpc

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type capturedRequest struct {
	Method    string
	Arguments map[string]any
}

// newCaptureServer returns a server that records the last request and
// delegates the response to respond.
func newCaptureServer(t *testing.T, respond func(req capturedRequest) string) (*httptest.Server, *capturedRequest) {
	t.Helper()
	last := &capturedRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method    string         `json:"method"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		*last = capturedRequest{Method: req.Method, Arguments: req.Arguments}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(respond(*last)))
	}))
	waitForServer(t, srv.URL)
	return srv, last
}

func TestTorrentAddReturnsAddedID(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		if req.Method == "session-get" {
			return `{"arguments":{"rpc-version":19},"result":"success"}`
		}
		return `{"arguments":{"torrent-added":{"id":42,"name":"x","hash":"abc"}},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	res, err := c.TorrentAdd("magnet:?xt=urn:btih:abc", nil)
	if err != nil {
		t.Fatalf("TorrentAdd: %v", err)
	}
	if res.ID != 42 || res.Duplicate {
		t.Fatalf("AddResult = %+v, want ID 42, not duplicate", res)
	}
	if last.Method != "torrent-add" || last.Arguments["filename"] != "magnet:?xt=urn:btih:abc" {
		t.Fatalf("unexpected request: %+v", last)
	}
}

func TestTorrentAddDuplicate(t *testing.T) {
	srv, _ := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{"torrent-duplicate":{"id":7,"name":"x","hash":"abc"}},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	res, err := c.TorrentAddMagnet("magnet:?xt=urn:btih:abc", nil)
	if err != nil || res.ID != 7 || !res.Duplicate {
		t.Fatalf("TorrentAddMagnet duplicate: res=%+v err=%v, want ID 7, duplicate", res, err)
	}
}

func TestTorrentAddMagnetRejectsNonMagnet(t *testing.T) {
	c := NewClient("http://127.0.0.1:1", "", "")
	if _, err := c.TorrentAddMagnet("http://example.com/x.torrent", nil); err == nil {
		t.Fatal("expected error for non-magnet URI")
	}
}

func TestTorrentAddMetainfoSendsBase64(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{"torrent-added":{"id":9}},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	res, err := c.TorrentAddMetainfo([]byte("d8:announce"), &AddOptions{Paused: true})
	if err != nil || res.ID != 9 || res.Duplicate {
		t.Fatalf("TorrentAddMetainfo: res=%+v err=%v, want ID 9, not duplicate", res, err)
	}
	if last.Arguments["filename"] != nil {
		t.Fatalf("metainfo add should not set filename: %+v", last.Arguments)
	}
	decoded, err := base64.StdEncoding.DecodeString(last.Arguments["metainfo"].(string))
	if err != nil || string(decoded) != "d8:announce" {
		t.Fatalf("metainfo = %q err=%v", decoded, err)
	}
	if last.Arguments["paused"] != true {
		t.Fatalf("expected paused:true, got %+v", last.Arguments)
	}
}

func TestTorrentAddMagnetAppliesOptions(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{"torrent-added":{"id":11}},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	res, err := c.TorrentAddMagnet("magnet:?xt=urn:btih:abc", &AddOptions{DownloadDir: "/data/torrents", Paused: true})
	if err != nil || res.ID != 11 {
		t.Fatalf("TorrentAddMagnet: res=%+v err=%v, want ID 11", res, err)
	}
	if last.Arguments["download-dir"] != "/data/torrents" || last.Arguments["paused"] != true {
		t.Fatalf("magnet opts not sent: %+v", last.Arguments)
	}
}

func TestTorrentAddEmptyErrors(t *testing.T) {
	c := NewClient("http://127.0.0.1:1", "", "")
	if _, err := c.TorrentAdd("  ", nil); err == nil {
		t.Fatal("expected error for empty filename")
	}
	if _, err := c.TorrentAddMetainfo(nil, nil); err == nil {
		t.Fatal("expected error for empty metainfo")
	}
}

func TestStartStopVerifyRequestShapes(t *testing.T) {
	var methods []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method    string         `json:"method"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		methods = append(methods, req.Method)
		// Capture ids for the last call to validate below via closure var.
		lastMethod = req.Method
		lastIDs = req.Arguments["ids"]
		_, _ = w.Write([]byte(`{"arguments":{},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")

	if err := c.TorrentStart([]int64{1, 2}); err != nil {
		t.Fatalf("TorrentStart: %v", err)
	}
	if lastMethod != "torrent-start" {
		t.Fatalf("method = %s, want torrent-start", lastMethod)
	}
	if got := lastIDs; len(got.([]any)) != 2 || got.([]any)[0].(float64) != 1 {
		t.Fatalf("ids = %v, want [1 2]", got)
	}
	if err := c.TorrentStop([]int64{3}); err != nil {
		t.Fatalf("TorrentStop: %v", err)
	}
	if lastMethod != "torrent-stop" {
		t.Fatalf("method = %s, want torrent-stop", lastMethod)
	}
	if err := c.TorrentVerify([]int64{3}); err != nil {
		t.Fatalf("TorrentVerify: %v", err)
	}
	if lastMethod != "torrent-verify" {
		t.Fatalf("method = %s, want torrent-verify", lastMethod)
	}
	if err := c.TorrentStart(nil); err == nil {
		t.Fatal("expected error for empty ids on start")
	}
}

// lastMethod/lastIDs are shared by the shape test above.
var (
	lastMethod string
	lastIDs    any
)

func TestTorrentRemoveRequestShape(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	if err := c.TorrentRemove([]int64{5}, true); err != nil {
		t.Fatalf("TorrentRemove: %v", err)
	}
	if last.Method != "torrent-remove" || last.Arguments["deleteLocalData"] != true {
		t.Fatalf("unexpected request: %+v", last)
	}
	if err := c.TorrentRemove(nil, false); err == nil {
		t.Fatal("expected error for empty ids")
	}
}

func TestTorrentSetPriority(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	if err := c.TorrentSet([]int64{1}, 1); err != nil {
		t.Fatalf("TorrentSet high: %v", err)
	}
	if last.Arguments["bandwidthPriority"] != float64(1) {
		t.Fatalf("bandwidthPriority = %v, want 1", last.Arguments["bandwidthPriority"])
	}
	if err := c.TorrentSet([]int64{1}, 2); err == nil {
		t.Fatal("expected error for priority 2")
	}
	if err := c.TorrentSet(nil, 0); err == nil {
		t.Fatal("expected error for empty ids")
	}
}

func TestTorrentGetFullInfoUsesObjectFormatAndDerivesSeeders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method    string         `json:"method"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Method == "session-get" {
			_, _ = w.Write([]byte(`{"arguments":{"rpc-version":19},"result":"success"}`))
			return
		}
		if _, ok := req.Arguments["format"]; ok {
			t.Errorf("fullInfo fetch must not use format:table, got %v", req.Arguments["format"])
		}
		fields, _ := req.Arguments["fields"].([]any)
		hasTracker := false
		for _, f := range fields {
			if f == "trackerStats" {
				hasTracker = true
			}
		}
		if !hasTracker {
			t.Errorf("fullInfo fetch should request trackerStats: %v", fields)
		}
		// 4.1.4 style: no top-level seeders/leechers, new tracker fields.
		_, _ = w.Write([]byte(`{"arguments":{"torrents":[{"id":1562,"name":"active","status":6,"sizeWhenDone":1000,"leftUntilDone":0,"totalSize":1000,"trackerStats":[{"announce":"https://plab.site/ann","announceState":1,"seederCount":54,"leecherCount":15,"isEnabled":true}]}]},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")
	torrents, err := c.TorrentGet(true)
	if err != nil {
		t.Fatalf("TorrentGet(fullInfo): %v", err)
	}
	if len(torrents) != 1 {
		t.Fatalf("got %d torrents", len(torrents))
	}
	if torrents[0].Seeders != 54 || torrents[0].Leechers != 15 {
		t.Fatalf("seeders/leechers = %d/%d, want 54/15 from trackerStats", torrents[0].Seeders, torrents[0].Leechers)
	}
	if len(torrents[0].TrackerStats) != 1 || torrents[0].TrackerStats[0].AnnounceURL != "https://plab.site/ann" {
		t.Fatalf("trackerStats not converted: %+v", torrents[0].TrackerStats)
	}
}

func TestTorrentGetPollingStillUsesTableFormat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method    string         `json:"method"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Method == "session-get" {
			_, _ = w.Write([]byte(`{"arguments":{"rpc-version":19},"result":"success"}`))
			return
		}
		if req.Arguments["format"] != "table" {
			t.Errorf("polling should use format:table, got %v", req.Arguments["format"])
		}
		_, _ = w.Write([]byte(`{"arguments":{"torrents":[["id","name","status"],[1,"x",0]]},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")
	if _, err := c.TorrentGet(false); err != nil {
		t.Fatalf("TorrentGet(false): %v", err)
	}
}

func TestSeedersFromLegacyTrackerStats(t *testing.T) {
	raw := []byte(`{"torrents":[{"id":1,"name":"x","status":0,"trackerStats":[{"announceURL":"http://t/ann","status":1,"seeders":3,"leechers":2,"isEnabled":true}]}]}`)
	torrents, err := parseTorrentGetResponse(raw, fullTorrentFields)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if torrents[0].Seeders != 3 || torrents[0].Leechers != 2 {
		t.Fatalf("legacy trackerStats seeders/leechers = %d/%d, want 3/2", torrents[0].Seeders, torrents[0].Leechers)
	}
}

func TestSeedersTopLevelWinsOverTrackerStats(t *testing.T) {
	raw := []byte(`{"torrents":[{"id":1,"name":"x","status":0,"seeders":10,"leechers":4,"trackerStats":[{"announce":"http://t/ann","seederCount":99,"leecherCount":99}]}]}`)
	torrents, err := parseTorrentGetResponse(raw, fullTorrentFields)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if torrents[0].Seeders != 10 || torrents[0].Leechers != 4 {
		t.Fatalf("top-level should win: %d/%d", torrents[0].Seeders, torrents[0].Leechers)
	}
}

func TestTorrentTrackersAndAddTrackers(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		if req.Method == "torrent-get" {
			return `{"arguments":{"torrents":[{"id":5,"trackers":[{"announce":"http://t1/ann","tier":0},{"announce":"http://t2/ann","tier":1}]}]},"result":"success"}`
		}
		return `{"arguments":{},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	got, err := c.TorrentTrackers(5)
	if err != nil {
		t.Fatalf("TorrentTrackers: %v", err)
	}
	if len(got) != 2 || got[0] != "http://t1/ann" || got[1] != "http://t2/ann" {
		t.Fatalf("trackers = %v, want [http://t1/ann http://t2/ann]", got)
	}
	if err := c.TorrentAddTrackers(5, []string{"http://t3/ann"}); err != nil {
		t.Fatalf("TorrentAddTrackers: %v", err)
	}
	if last.Method != "torrent-set" {
		t.Fatalf("method = %s, want torrent-set", last.Method)
	}
	ids, _ := last.Arguments["ids"].([]any)
	if len(ids) != 1 || ids[0].(float64) != 5 {
		t.Fatalf("ids = %v, want [5]", last.Arguments["ids"])
	}
	added, _ := last.Arguments["trackerAdd"].([]any)
	if len(added) != 1 || added[0] != "http://t3/ann" {
		t.Fatalf("trackerAdd = %v, want [http://t3/ann]", last.Arguments["trackerAdd"])
	}
	// Empty list is a no-op (no request needed, but must not error).
	if err := c.TorrentAddTrackers(5, nil); err != nil {
		t.Fatalf("TorrentAddTrackers empty: %v", err)
	}
	if err := c.TorrentAddTrackers(0, []string{"http://t3/ann"}); err == nil {
		t.Fatal("expected error for id 0")
	}
	if _, err := c.TorrentTrackers(0); err == nil {
		t.Fatal("expected error for id 0")
	}
}

func TestSeedersUnknownTrackerSkipped(t *testing.T) {
	raw := []byte(`{"torrents":[{"id":1,"name":"x","status":0,"trackerStats":[{"announce":"http://a/ann","seederCount":-1,"leecherCount":-1},{"announce":"http://b/ann","seederCount":5,"leecherCount":1}]}]}`)
	torrents, err := parseTorrentGetResponse(raw, fullTorrentFields)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if torrents[0].Seeders != 5 || torrents[0].Leechers != 1 {
		t.Fatalf("expected first known tracker 5/1, got %d/%d", torrents[0].Seeders, torrents[0].Leechers)
	}
}
