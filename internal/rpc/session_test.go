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
			_, _ = w.Write([]byte(`{"arguments":{"free-space":123456},"result":"success"}`))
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
	if free != 123456 {
		t.Fatalf("free = %d, want 123456", free)
	}
	if _, err := c.FreeSpace(""); err == nil {
		t.Fatal("FreeSpace empty should error")
	}
	if err := c.SessionSet(nil); err == nil {
		t.Fatal("SessionSet empty should error")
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
