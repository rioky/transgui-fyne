package model

import "testing"

// TestSortByDownloadDir checks sorting by download directory:
// ascending puts paths first (case-insensitively), unknown
// (empty) dirs last in both directions.
func TestSortByDownloadDir(t *testing.T) {
	a := mk(1, "a", StatusDownloading)
	a.DownloadDir = "/data/Zebra"
	b := mk(2, "b", StatusDownloading)
	b.DownloadDir = "/data/apple"
	c := mk(3, "c", StatusDownloading) // unknown dir
	d := mk(4, "d", StatusDownloading)
	d.DownloadDir = "/other"
	s := NewStore()
	s.ApplySnapshot([]Torrent{a, b, c, d})

	s.SetSort(SortByDownloadDir, false)
	got := s.View()
	wantAsc := []int64{2, 1, 4, 3} // /data/apple < /data/Zebra < /other < (unknown)
	for i, id := range wantAsc {
		if got[i].ID != id {
			t.Fatalf("asc view[%d] = %d, want %d (full %v)", i, got[i].ID, id, got)
		}
	}
	s.SetSort(SortByDownloadDir, true)
	got = s.View()
	wantDesc := []int64{4, 1, 2, 3}
	for i, id := range wantDesc {
		if got[i].ID != id {
			t.Fatalf("desc view[%d] = %d, want %d (full %v)", i, got[i].ID, id, got)
		}
	}
}
