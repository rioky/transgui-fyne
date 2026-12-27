package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

func TestM24DefaultProfileRPCPathFilled(t *testing.T) {
	clearTransmissionEnv(t)
	// The raw default (before any normalizeProfile call) must already
	// carry the default RPC path, so the settings field is not empty.
	if p := defaultProfile(); p.RPCPath != defaultRPCPath {
		t.Fatalf("defaultProfile RPCPath = %q, want %q", p.RPCPath, defaultRPCPath)
	}
	// An explicit env override still wins.
	t.Setenv("TRANSMISSION_RPC_PATH", "custom/rpc/")
	if p := defaultProfile(); p.RPCPath != "custom/rpc/" {
		t.Fatalf("env defaultProfile RPCPath = %q, want env value", p.RPCPath)
	}
	// And a profile built without a path (e.g. Add) is normalized to it.
	if p := normalizeProfile(ServerProfile{Host: "h"}); p.RPCPath != defaultRPCPath {
		t.Fatalf("normalize empty RPCPath = %q, want %q", p.RPCPath, defaultRPCPath)
	}
}

func TestM24IsLocalHost(t *testing.T) {
	for _, host := range []string{
		"localhost", "LOCALHOST", "localhost.", "127.0.0.1", "127.5.6.7",
		"::1", "[::1]", "0.0.0.0", "::",
	} {
		if !isLocalHost(host) {
			t.Fatalf("isLocalHost(%q) = false, want true", host)
		}
	}
	for _, host := range []string{
		"", "example.com", "192.168.1.3", "10.0.0.2", "localhost.example",
		"128.0.0.1", "::2",
	} {
		if isLocalHost(host) {
			t.Fatalf("isLocalHost(%q) = true, want false", host)
		}
	}
}

func TestM24ResolveLocalPath(t *testing.T) {
	// Local server: daemon path is a local path, no mapping needed.
	c := &controller{
		profiles:      []ServerProfile{{Name: "Local", Host: "localhost", Port: 9091}},
		activeProfile: "Local",
	}
	if got, ok := c.resolveLocalPath("/home/user/Downloads/file.iso"); !ok || got != "/home/user/Downloads/file.iso" {
		t.Fatalf("local = %q,%v, want remote path as-is", got, ok)
	}
	// A 127/8 server is local too.
	c.profiles[0].Host = "127.0.0.2"
	if _, ok := c.resolveLocalPath("/home/user/Downloads/file.iso"); !ok {
		t.Fatal("127.0.0.2 should be local")
	}
	// Remote server without a mapping: no local path.
	c.profiles[0].Host = "192.168.1.3"
	if got, ok := c.resolveLocalPath("/home/user/Downloads/file.iso"); ok || got != "" {
		t.Fatalf("remote no mapping = %q,%v, want \"\",false", got, ok)
	}
	// An explicit mapping wins, even on a local server.
	c.pathMappings = []PathMapping{{Remote: "/home/user", Local: `D:\Home`}}
	c.profiles[0].Host = "localhost"
	if got, ok := c.resolveLocalPath("/home/user/Downloads/file.iso"); !ok || got != `D:\Home\Downloads\file.iso` {
		t.Fatalf("mapping on local = %q,%v, want mapped path", got, ok)
	}
	c.profiles[0].Host = "nas.example.lan"
	if got, ok := c.resolveLocalPath("/home/user/Downloads/file.iso"); !ok || got != `D:\Home\Downloads\file.iso` {
		t.Fatalf("mapping on remote = %q,%v, want mapped path", got, ok)
	}
	// Empty path and unknown active profile never resolve.
	if _, ok := c.resolveLocalPath(""); ok {
		t.Fatal("empty remote should not resolve")
	}
	c.activeProfile = "Missing"
	c.pathMappings = nil
	if _, ok := c.resolveLocalPath("/home/user/Downloads/file.iso"); ok {
		t.Fatal("unknown active profile should not resolve without mapping")
	}
}

func TestM24ApplyProfileClearsOldServerState(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{
		app:            app,
		store:          model.NewStore(),
		trigger:        make(chan struct{}, 1),
		timeoutSeconds: 30,
		profiles: []ServerProfile{
			{Name: "Old", Host: "old.example", Port: 9091, Scheme: "http"},
			{Name: "New", Host: "new.example", Port: 9091, Scheme: "http"},
		},
		activeProfile: "Old",
	}
	// Populate everything a poll of the old server would have left.
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "old-torrent", Status: model.StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50, DownloadDir: "/old/dl"},
	})
	c.store.UpdateDownloadDirs([]model.Torrent{{ID: 1, DownloadDir: "/old/dl"}})
	c.store.SetFilter(model.FilterDownloading)
	c.store.SetLocation("/old/dl")
	c.store.SetQuery("old")
	c.selectedID = 1
	c.selectedRow = 0
	c.hasSelection = true
	c.selectedRows = map[int]bool{0: true}
	c.anchorRow = 0
	c.detailPeers = []model.Peer{{Address: "1.2.3.4"}}
	c.detailTrackers = []model.Tracker{{AnnounceURL: "https://tracker.example"}}
	c.detailGeneral = &model.GeneralInfo{ID: 1, DownloadDir: "/old/dl"}
	c.selectedFilePath = "file.iso"
	c.serverVersion = "4.1.4"
	c.serverRPCVersion = 19
	c.serverDownloadDir = "/old/dl"
	c.pollCount = 3
	genBefore := c.gen.Load()

	c.applyProfile(c.profiles[1])

	if c.activeProfile != "New" {
		t.Fatalf("activeProfile = %q, want New", c.activeProfile)
	}
	if c.currentClient() == nil {
		t.Fatal("applyProfile should install a client for the new profile")
	}
	if c.gen.Load() <= genBefore {
		t.Fatal("applyProfile should bump gen to discard stale polls")
	}
	if c.store.Len() != 0 || c.store.ViewLen() != 0 {
		t.Fatalf("store after switch: Len=%d ViewLen=%d, want 0/0", c.store.Len(), c.store.ViewLen())
	}
	if c.store.Filter() != model.FilterAll || c.store.Location() != "" || c.store.Query() != "" || c.store.DownloadDirsKnown() {
		t.Fatalf("filters after switch: %v %q %q known=%v, want All/\"\"/\"\"/false",
			c.store.Filter(), c.store.Location(), c.store.Query(), c.store.DownloadDirsKnown())
	}
	if c.hasSelection || c.selectedID != 0 || c.selectedRow != -1 || len(c.selectedRows) != 0 || c.anchorRow != -1 {
		t.Fatalf("selection after switch: has=%v id=%d row=%d rows=%v anchor=%d, want cleared",
			c.hasSelection, c.selectedID, c.selectedRow, c.selectedRows, c.anchorRow)
	}
	if c.detailPeers != nil || c.detailTrackers != nil || c.detailGeneral != nil || c.detailFiles != nil || c.selectedFilePath != "" {
		t.Fatal("details after switch should be cleared")
	}
	if c.serverVersion != "" || c.serverRPCVersion != 0 || c.serverDownloadDir != "" || c.pollCount != 0 {
		t.Fatalf("server metadata after switch: %q %d %q polls=%d, want cleared",
			c.serverVersion, c.serverRPCVersion, c.serverDownloadDir, c.pollCount)
	}
}
