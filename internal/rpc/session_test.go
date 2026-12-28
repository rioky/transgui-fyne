package rpc

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSessionSetAndFreeSpace(t *testing.T) {
	var gotMethod, gotDownloadDir string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method    string         `json:"method"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		gotMethod = req.Method
		switch req.Method {
		case "session-set":
			gotDownloadDir, _ = req.Arguments["download-dir"].(string)
			_, _ = w.Write([]byte(`{"arguments":{},"result":"success"}`))
		case "free-space":
			if req.Arguments["path"] != "/home/user/Downloads" {
				t.Errorf("free-space path = %v", req.Arguments["path"])
			}
			// Transmission 4.1.4 form: size-bytes (live value for
			// /home/user/Downloads was 100740132864).
			_, _ = w.Write([]byte(`{"arguments":{"path":"/home/user/Downloads","size-bytes":100740132864,"total_size":200000000000},"result":"success"}`))
		default:
			t.Errorf("unexpected method %q", req.Method)
			_, _ = w.Write([]byte(`{"arguments":{},"result":"success"}`))
		}
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")
	if err := c.SessionSet(map[string]any{"download-dir": "/home/user/Downloads"}); err != nil {
		t.Fatalf("SessionSet: %v", err)
	}
	if gotMethod != "session-set" || gotDownloadDir != "/home/user/Downloads" {
		t.Fatalf("session-set got %q %q", gotMethod, gotDownloadDir)
	}
	free, err := c.FreeSpace("/home/user/Downloads")
	if err != nil {
		t.Fatalf("FreeSpace: %v", err)
	}
	if free != 100740132864 {
		t.Fatalf("free = %d, want 100740132864 (size-bytes)", free)
	}
	if _, err := c.FreeSpace(""); err == nil {
		t.Fatal("FreeSpace empty should error")
	}
	if err := c.SessionSet(nil); err == nil {
		t.Fatal("SessionSet empty should error")
	}
}

func TestFreeSpaceFallbackLegacy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"arguments":{"free-space":98765},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")
	free, err := c.FreeSpace("/home/user/Downloads")
	if err != nil {
		t.Fatalf("FreeSpace: %v", err)
	}
	if free != 98765 {
		t.Fatalf("free = %d, want 98765 (legacy free-space fallback)", free)
	}
}

func TestFreeSpaceSizeBytesPreferred(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"arguments":{"size-bytes":111,"free-space":222},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")
	free, err := c.FreeSpace("/home/user/Downloads")
	if err != nil {
		t.Fatalf("FreeSpace: %v", err)
	}
	if free != 111 {
		t.Fatalf("free = %d, want 111 (size-bytes preferred over free-space)", free)
	}
}

func TestSessionGetSeedRatio(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"arguments":{"rpc-version":19,"version":"4.1.4","download-dir":"/home/user/Downloads","seedRatioLimit":2.0,"seedRatioLimited":true},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")
	info, err := c.SessionGet()
	if err != nil {
		t.Fatalf("SessionGet: %v", err)
	}
	if info.SeedRatioLimit != 2.0 || !info.SeedRatioLimited {
		t.Fatalf("seed ratio = %v/%v, want 2.0/true", info.SeedRatioLimit, info.SeedRatioLimited)
	}
}

func TestSessionGetNewFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"arguments":{"rpc-version":19,"version":"4.1.4","download-dir":"/dl","cache-size-mb":64,"idle-seeding-limit":30,"idle-seeding-limit-enabled":true,"peer-port":51413,"port-forwarding-enabled":true,"encryption":"preferred","peer-limit-global":240,"pex-enabled":true,"dht-enabled":true,"lpd-enabled":false,"utp-enabled":true,"speed-limit-down":100,"speed-limit-down-enabled":true,"speed-limit-up":50,"speed-limit-up-enabled":false,"download-queue-enabled":true,"download-queue-size":5,"seed-queue-enabled":true,"seed-queue-size":10,"queue-stalled-enabled":true,"queue-stalled-minutes":60},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")
	info, err := c.SessionGet()
	if err != nil {
		t.Fatalf("SessionGet: %v", err)
	}
	if info.CacheSizeMB != 64 || info.IdleSeedingLimit != 30 || !info.IdleSeedingLimitEnabled {
		t.Fatalf("cache/idle = %d/%d/%v", info.CacheSizeMB, info.IdleSeedingLimit, info.IdleSeedingLimitEnabled)
	}
	if info.PeerPort != 51413 || !info.PortForwardingEnabled || info.Encryption != "preferred" || info.PeerLimitGlobal != 240 {
		t.Fatalf("peer = %d/%v/%q/%d", info.PeerPort, info.PortForwardingEnabled, info.Encryption, info.PeerLimitGlobal)
	}
	if !info.PexEnabled || !info.DHTEnabled || info.LPDEnabled || !info.UTPEnabled {
		t.Fatalf("discovery = pex:%v dht:%v lpd:%v utp:%v", info.PexEnabled, info.DHTEnabled, info.LPDEnabled, info.UTPEnabled)
	}
	if info.SpeedLimitDown != 100 || !info.SpeedLimitDownEnabled || info.SpeedLimitUp != 50 || info.SpeedLimitUpEnabled {
		t.Fatalf("speed limits = %d/%v %d/%v", info.SpeedLimitDown, info.SpeedLimitDownEnabled, info.SpeedLimitUp, info.SpeedLimitUpEnabled)
	}
	if !info.DownloadQueueEnabled || info.DownloadQueueSize != 5 || !info.SeedQueueEnabled || info.SeedQueueSize != 10 || !info.QueueStalledEnabled || info.QueueStalledMinutes != 60 {
		t.Fatalf("queues = dl:%v/%d seed:%v/%d stalled:%v/%d", info.DownloadQueueEnabled, info.DownloadQueueSize, info.SeedQueueEnabled, info.SeedQueueSize, info.QueueStalledEnabled, info.QueueStalledMinutes)
	}
}

func TestPortTest(t *testing.T) {
	var gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		gotMethod = req.Method
		_, _ = w.Write([]byte(`{"arguments":{"port-test":true},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")
	open, err := c.PortTest()
	if err != nil {
		t.Fatalf("PortTest: %v", err)
	}
	if !open || gotMethod != "port-test" {
		t.Fatalf("PortTest = %v method %q, want true / port-test", open, gotMethod)
	}
}

func TestPortTestPortIsOpen(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"arguments":{"ip_protocol":"ipv4","port-is-open":true},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")
	open, err := c.PortTest()
	if err != nil {
		t.Fatalf("PortTest: %v", err)
	}
	if !open {
		t.Fatal("PortTest = false, want true from port-is-open")
	}
}

func TestPortTestDetailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"arguments":{"port-is-open":true,"ip-protocol":"ipv4"},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")
	open, proto, err := c.PortTestDetailed()
	if err != nil {
		t.Fatalf("PortTestDetailed: %v", err)
	}
	if !open || proto != "ipv4" {
		t.Fatalf("PortTestDetailed = %v %q, want true \"ipv4\"", open, proto)
	}
	// PortTest is a wrapper over PortTestDetailed.
	if open, err := c.PortTest(); err != nil || !open {
		t.Fatalf("PortTest = %v %v, want true nil", open, err)
	}
}

func TestPortTestDetailedUnderscoreClosed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"arguments":{"port_is_open":false,"ip_protocol":"ipv6"},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")
	open, proto, err := c.PortTestDetailed()
	if err != nil {
		t.Fatalf("PortTestDetailed: %v", err)
	}
	if open || proto != "ipv6" {
		t.Fatalf("PortTestDetailed = %v %q, want false \"ipv6\"", open, proto)
	}
}

func TestSessionGetDownloadDir(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"arguments":{"rpc-version":19,"version":"4.1.4","download-dir":"/home/user/Downloads"},"result":"success"}`))
	}))
	defer srv.Close()
	waitForServer(t, srv.URL)
	c := NewClient(srv.URL, "", "")
	info, err := c.SessionGet()
	if err != nil {
		t.Fatalf("SessionGet: %v", err)
	}
	if info.DownloadDir != "/home/user/Downloads" {
		t.Fatalf("DownloadDir = %q", info.DownloadDir)
	}
}
