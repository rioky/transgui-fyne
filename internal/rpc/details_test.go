package rpc

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// detailServer serves a canned torrents[0] payload for torrent-get and
// records the request arguments of the last call.
func detailServer(t *testing.T, payload string) (*httptest.Server, *capturedRequest) {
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
		_, _ = w.Write([]byte(`{"arguments":{"torrents":[` + payload + `]},"result":"success"}`))
	}))
	waitForServer(t, srv.URL)
	return srv, last
}

func TestGetPeersModernFields(t *testing.T) {
	srv, last := detailServer(t, `{"id":63,"peers":[
		{"address":"203.0.113.7","port":1455,"clientName":"qBittorrent/5.3.1","flagStr":"T?EI","isDownloadingFrom":true,"isUploadingTo":false,"isUTP":true,"progress":0.42,"rateToClient":1200,"rateToPeer":300},
		{"address":"109.71.177.32","port":58840,"clientName":"µTorrent 1.8.2","flagStr":"?EI","isDownloadingFrom":false,"isUploadingTo":true,"isUTP":false,"progress":0.0,"rateToClient":0,"rateToPeer":500}
	]}`)
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	peers, err := c.GetPeers(63)
	if err != nil {
		t.Fatalf("GetPeers: %v", err)
	}
	if len(peers) != 2 {
		t.Fatalf("got %d peers, want 2", len(peers))
	}
	if peers[0].Client != "qBittorrent/5.3.1" || peers[0].Flags != "T?EI" || !peers[0].IsDownloading || peers[0].IsUploading || !peers[0].IsUTP {
		t.Fatalf("peer 0 not converted: %+v", peers[0])
	}
	if peers[0].Progress != 0.42 || peers[0].RateToClient != 1200 || peers[0].RateToPeer != 300 {
		t.Fatalf("peer 0 rates/progress wrong: %+v", peers[0])
	}
	if !peers[1].IsUploading || peers[1].IsDownloading {
		t.Fatalf("peer 1 flags wrong: %+v", peers[1])
	}
	if _, ok := last.Arguments["format"]; ok {
		t.Fatalf("detail fetch must not use format:table: %v", last.Arguments)
	}
	if ids, ok := last.Arguments["ids"].([]any); !ok || len(ids) != 1 || ids[0].(float64) != 63 {
		t.Fatalf("ids = %v, want [63]", last.Arguments["ids"])
	}
}

func TestGetPeersLegacyFields(t *testing.T) {
	srv, _ := detailServer(t, `{"id":1,"peers":[
		{"address":"1.2.3.4","port":51413,"client":"Transmission/3.0","flags":"D","isDownloading":true,"isUploading":true,"isUTP":false,"progress":0.5,"rateToClient":100,"rateToPeer":200,"peerClientVersion":"3.0"}
	]}`)
	defer srv.Close()
	peers, err := NewClient(srv.URL, "", "").GetPeers(1)
	if err != nil {
		t.Fatalf("GetPeers legacy: %v", err)
	}
	if len(peers) != 1 || peers[0].Client != "Transmission/3.0" || peers[0].Flags != "D" || !peers[0].IsDownloading || !peers[0].IsUploading || peers[0].PeerClientVersion != "3.0" {
		t.Fatalf("legacy peer not converted: %+v", peers)
	}
}

func TestGetPeersEmpty(t *testing.T) {
	srv, _ := detailServer(t, `{"id":2,"peers":[]}`)
	defer srv.Close()
	peers, err := NewClient(srv.URL, "", "").GetPeers(2)
	if err != nil {
		t.Fatalf("GetPeers empty: %v", err)
	}
	if len(peers) != 0 {
		t.Fatalf("got %d peers, want 0", len(peers))
	}
}

func TestGetFilesIntWanted(t *testing.T) {
	srv, _ := detailServer(t, `{"id":63,"downloadDir":"/home/user/Downloads","files":[
		{"name":"ubuntu.iso","length":1000,"bytesCompleted":250},
		{"name":"readme.txt","length":100,"bytesCompleted":0}
	],"priorities":[1,-1],"wanted":[1,0]}`)
	defer srv.Close()
	tf, err := NewClient(srv.URL, "", "").GetFiles(63)
	if err != nil {
		t.Fatalf("GetFiles: %v", err)
	}
	if tf.ID != 63 || tf.DownloadDir != "/home/user/Downloads" || len(tf.Files) != 2 {
		t.Fatalf("bad TorrentFiles: %+v", tf)
	}
	if tf.Files[0].Priority != 1 || !tf.Files[0].Wanted || tf.Files[0].BytesCompleted != 250 {
		t.Fatalf("file 0 wrong: %+v", tf.Files[0])
	}
	if tf.Files[1].Priority != -1 || tf.Files[1].Wanted {
		t.Fatalf("file 1 wrong (int wanted 0 must be unwanted): %+v", tf.Files[1])
	}
}

func TestGetFilesBoolWantedAndMissingArrays(t *testing.T) {
	srv, _ := detailServer(t, `{"id":5,"downloadDir":"/dl","files":[
		{"name":"a.bin","length":10,"bytesCompleted":10}
	],"wanted":[true]}`)
	defer srv.Close()
	tf, err := NewClient(srv.URL, "", "").GetFiles(5)
	if err != nil {
		t.Fatalf("GetFiles bool wanted: %v", err)
	}
	if !tf.Files[0].Wanted || tf.Files[0].Priority != 0 {
		t.Fatalf("defaults wrong: %+v", tf.Files[0])
	}
}

func TestGetFilesEmpty(t *testing.T) {
	srv, _ := detailServer(t, `{"id":6,"downloadDir":"/dl","files":[]}`)
	defer srv.Close()
	tf, err := NewClient(srv.URL, "", "").GetFiles(6)
	if err != nil {
		t.Fatalf("GetFiles empty: %v", err)
	}
	if len(tf.Files) != 0 {
		t.Fatalf("got %d files, want 0", len(tf.Files))
	}
}

func TestGetTrackersJoinsStats(t *testing.T) {
	srv, _ := detailServer(t, `{"id":63,"trackers":[
		{"announce":"http://plab.site/ann?uk=IKtruuLx1z","tier":0},
		{"announce":"http://backup.example/ann","tier":1}
	],"trackerStats":[
		{"announce":"http://plab.site/ann?uk=IKtruuLx1z","announceState":1,"lastAnnounceSucceeded":true,"lastAnnounceResult":"Success","seederCount":54,"leecherCount":15,"nextAnnounceTime":1798287175,"isEnabled":true}
	],"nextAnnounceTime":1798287175}`)
	defer srv.Close()
	trackers, err := NewClient(srv.URL, "", "").GetTrackers(63)
	if err != nil {
		t.Fatalf("GetTrackers: %v", err)
	}
	if len(trackers) != 2 {
		t.Fatalf("got %d trackers, want 2", len(trackers))
	}
	if trackers[0].SeederCount != 54 || trackers[0].LeecherCount != 15 || !trackers[0].LastAnnounceSucceeded || trackers[0].LastAnnounceResult != "Success" || trackers[0].AnnounceState != 1 || trackers[0].NextAnnounceTime != 1798287175 {
		t.Fatalf("tracker 0 not joined: %+v", trackers[0])
	}
	if trackers[1].Tier != 1 || trackers[1].SeederCount != 0 {
		t.Fatalf("tracker 1 (no stats) wrong: %+v", trackers[1])
	}
}

func TestGetTrackersFallbackToStats(t *testing.T) {
	srv, _ := detailServer(t, `{"id":9,"trackers":[],"trackerStats":[
		{"announce":"http://t/ann","announceState":1,"seederCount":3,"leecherCount":2,"lastAnnounceSucceeded":true,"lastAnnounceResult":"Success"}
	]}`)
	defer srv.Close()
	trackers, err := NewClient(srv.URL, "", "").GetTrackers(9)
	if err != nil {
		t.Fatalf("GetTrackers fallback: %v", err)
	}
	if len(trackers) != 1 || trackers[0].AnnounceURL != "http://t/ann" || trackers[0].SeederCount != 3 {
		t.Fatalf("fallback wrong: %+v", trackers)
	}
}

func TestGetGeneralInfo(t *testing.T) {
	srv, last := detailServer(t, `{"id":63,"name":"[HCG] Active Soft","status":4,"rateDownload":100,"rateUpload":50,"totalSize":210805173,"sizeWhenDone":210805173,"leftUntilDone":100000000,"pieceCount":805,"pieceSize":262144,"haveValid":100,"comment":"c","downloadedEver":500,"uploadedEver":600,"corruptEver":0,"errorString":"","downloadLimit":7000,"uploadLimit":10000,"maxConnectedPeers":50,"eta":-2,"peersSendingToUs":2,"peersGettingFromUs":0,"uploadRatio":1.2,"addedDate":1783235449,"doneDate":0,"activityDate":0,"downloadDir":"/home/user/Downloads","bandwidthPriority":0,"isPrivate":true,"labels":[],"secondsDownloading":100,"secondsSeeding":0}`)
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	g, err := c.GetGeneralInfo(63)
	if err != nil {
		t.Fatalf("GetGeneralInfo: %v", err)
	}
	if g.ID != 63 || g.Name != "[HCG] Active Soft" || g.PieceCount != 805 || g.PieceSize != 262144 || g.DownloadLimit != 7000 || g.BandwidthPriority != 0 || !g.IsPrivate {
		t.Fatalf("general fields wrong: %+v", g)
	}
	if g.Progress() <= 0 || g.Progress() >= 1 {
		t.Fatalf("progress = %v, want in (0,1)", g.Progress())
	}
	fields, _ := last.Arguments["fields"].([]any)
	found := false
	for _, f := range fields {
		if f == "pieceCount" {
			found = true
		}
	}
	if !found {
		t.Fatalf("general fetch should request pieceCount: %v", fields)
	}
}

func TestGetGeneralInfoEditableFields(t *testing.T) {
	srv, last := detailServer(t, `{"id":63,"name":"x","status":4,"downloadLimit":7000,"downloadLimited":true,"uploadLimit":10000,"uploadLimited":false,"seedRatioLimit":2.5,"seedRatioMode":2,"seedIdleLimit":120,"seedIdleMode":1,"honorsSessionLimits":true,"sequentialDownload":true,"peerLimit":-1,"group":"movies","labels":["tv"]}`)
	defer srv.Close()
	g, err := NewClient(srv.URL, "", "").GetGeneralInfo(63)
	if err != nil {
		t.Fatalf("GetGeneralInfo: %v", err)
	}
	if !g.DownloadLimited || g.UploadLimited {
		t.Fatalf("limited flags = %v/%v, want true/false", g.DownloadLimited, g.UploadLimited)
	}
	if g.SeedRatioLimit != 2.5 || g.SeedRatioMode != 2 || g.SeedIdleLimit != 120 || g.SeedIdleMode != 1 {
		t.Fatalf("seed limits wrong: %+v", g)
	}
	if !g.HonorsSessionLimits || !g.SequentialDownload || g.PeerLimit != -1 || g.Group != "movies" {
		t.Fatalf("session/sequential/peer/group wrong: %+v", g)
	}
	fields, _ := last.Arguments["fields"].([]any)
	want := map[string]bool{"downloadLimited": false, "uploadLimited": false, "seedRatioLimit": false, "seedRatioMode": false, "seedIdleLimit": false, "seedIdleMode": false, "honorsSessionLimits": false, "sequentialDownload": false, "peerLimit": false, "group": false}
	for _, f := range fields {
		if s, ok := f.(string); ok {
			if _, present := want[s]; present {
				want[s] = true
			}
		}
	}
	for k, found := range want {
		if !found {
			t.Fatalf("general fetch should request %q: %v", k, fields)
		}
	}
}

func TestGetGeneralInfoPeerLimitHyphenAndUnlimited(t *testing.T) {
	// Upstream spells it "peer-limit" only and reports -1 as 65535.
	srv, last := detailServer(t, `{"id":4,"name":"bare","status":0,"peer-limit":65535}`)
	defer srv.Close()
	g, err := NewClient(srv.URL, "", "").GetGeneralInfo(4)
	if err != nil {
		t.Fatalf("GetGeneralInfo: %v", err)
	}
	if g.PeerLimit != -1 {
		t.Fatalf("PeerLimit = %d, want -1 (65535 sentinel)", g.PeerLimit)
	}
	fields, _ := last.Arguments["fields"].([]any)
	found := false
	for _, f := range fields {
		if f == "peer-limit" {
			found = true
		}
	}
	if !found {
		t.Fatalf("general fetch should request peer-limit: %v", fields)
	}
	// A concrete hyphenated value passes through.
	srv2, _ := detailServer(t, `{"id":4,"name":"bare","status":0,"peer-limit":7}`)
	defer srv2.Close()
	g2, err := NewClient(srv2.URL, "", "").GetGeneralInfo(4)
	if err != nil {
		t.Fatalf("GetGeneralInfo: %v", err)
	}
	if g2.PeerLimit != 7 {
		t.Fatalf("PeerLimit = %d, want 7", g2.PeerLimit)
	}
}

func TestGetGeneralInfoMissingEditableFieldsDefaultZero(t *testing.T) {
	srv, _ := detailServer(t, `{"id":4,"name":"bare","status":0}`)
	defer srv.Close()
	g, err := NewClient(srv.URL, "", "").GetGeneralInfo(4)
	if err != nil {
		t.Fatalf("GetGeneralInfo: %v", err)
	}
	if g.DownloadLimited || g.UploadLimited || g.SeedRatioLimit != 0 || g.SeedRatioMode != 0 ||
		g.SeedIdleLimit != 0 || g.SeedIdleMode != 0 || g.HonorsSessionLimits || g.SequentialDownload ||
		g.PeerLimit != 0 || g.Group != "" {
		t.Fatalf("missing editable fields should be zero: %+v", g)
	}
}

func TestTorrentSetWanted(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	if err := c.TorrentSetWanted(63, 5, false); err != nil {
		t.Fatalf("TorrentSetWanted: %v", err)
	}
	if last.Method != "torrent-set" {
		t.Fatalf("method = %s, want torrent-set", last.Method)
	}
	wanted, ok := last.Arguments["wanted"].(map[string]any)
	if !ok || wanted["5"] != false {
		t.Fatalf("wanted = %v, want {\"5\": false}", last.Arguments["wanted"])
	}
	if err := c.TorrentSetWanted(63, -1, true); err == nil {
		t.Fatal("expected error for negative file index")
	}
}

func TestTorrentSetFilePriority(t *testing.T) {
	srv, last := newCaptureServer(t, func(req capturedRequest) string {
		return `{"arguments":{},"result":"success"}`
	})
	defer srv.Close()
	c := NewClient(srv.URL, "", "")
	if err := c.TorrentSetPriority(63, 3, -1); err != nil {
		t.Fatalf("TorrentSetPriority: %v", err)
	}
	if last.Method != "torrent-set" {
		t.Fatalf("method = %s, want torrent-set", last.Method)
	}
	priority, ok := last.Arguments["priority"].(map[string]any)
	if !ok || priority["3"] != float64(-1) {
		t.Fatalf("priority = %v, want {\"3\": -1}", last.Arguments["priority"])
	}
	if err := c.TorrentSetPriority(63, 3, 2); err == nil {
		t.Fatal("expected error for priority 2")
	}
}

func TestDetailFetchNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"arguments":{"torrents":[]},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	if _, err := NewClient(srv.URL, "", "").GetPeers(42); err == nil {
		t.Fatal("expected error for empty torrents")
	}
}
