package model

import "testing"

// TestStoreLocationPrefix checks SetLocationPrefix matches a
// directory and its subdirectories (tree parent nodes), while
// SetLocation stays exact, and the two modes switch each other.
func TestStoreLocationPrefix(t *testing.T) {
	s := NewStore()
	s.ApplySnapshot([]Torrent{
		{ID: 1, Name: "a", Status: StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50, DownloadDir: "/data"},
		{ID: 2, Name: "b", Status: StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50, DownloadDir: "/data/sub"},
		{ID: 3, Name: "c", Status: StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50, DownloadDir: "/data/sub/deep"},
		{ID: 4, Name: "d", Status: StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50, DownloadDir: "/other"},
		{ID: 5, Name: "e", Status: StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50, DownloadDir: "/database"},
	})
	if s.LocationPrefix() {
		t.Fatal("LocationPrefix() = true before any selection, want false")
	}
	s.SetLocationPrefix("/data")
	if !s.LocationPrefix() || s.Location() != "/data" {
		t.Fatalf("after SetLocationPrefix: loc=%q prefix=%v, want /data true", s.Location(), s.LocationPrefix())
	}
	if got := s.ViewLen(); got != 3 {
		t.Fatalf("prefix /data view = %d torrents, want 3 (exact + sub + deep, not /database)", got)
	}
	s.SetLocation("/data")
	if s.LocationPrefix() {
		t.Fatal("SetLocation should switch back to exact mode")
	}
	if got := s.ViewLen(); got != 1 {
		t.Fatalf("exact /data view = %d torrents, want 1", got)
	}
	s.SetLocationPrefix("C:\\dl")
	if got := s.ViewLen(); got != 0 {
		t.Fatalf("prefix C:\\\\dl view = %d torrents, want 0", got)
	}
}

func TestPathWithinDir(t *testing.T) {
	cases := []struct {
		dir, prefix string
		want        bool
	}{
		{"/data", "/data", true},
		{"/data/sub", "/data", true},
		{"/database", "/data", false},
		{"/data", "/data/sub", false},
		{"C:\\dl\\sub", "C:/dl", true},
		{"C:/dl", "C:\\dl\\", true},
		{"/dl", "", true},
		{"/dl", "/", true},
		{"", "/dl", false},
	}
	for _, tc := range cases {
		if got := PathWithinDir(tc.dir, tc.prefix); got != tc.want {
			t.Errorf("PathWithinDir(%q, %q) = %v, want %v", tc.dir, tc.prefix, got, tc.want)
		}
	}
	if got := NormalizeDirPath("C:\\dl\\"); got != "C:/dl" {
		t.Errorf("NormalizeDirPath = %q, want C:/dl", got)
	}
	if got := NormalizeDirPath("/dl/"); got != "/dl" {
		t.Errorf("NormalizeDirPath = %q, want /dl", got)
	}
}
