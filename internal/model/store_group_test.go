package model

import "testing"

func TestStoreGroupFilterAndCounts(t *testing.T) {
	s := NewStore()
	s.ApplySnapshot([]Torrent{
		{ID: 1, Name: "a", Status: StatusDownloading, Group: "movies"},
		{ID: 2, Name: "b", Status: StatusDownloading, Group: "movies"},
		{ID: 3, Name: "c", Status: StatusDownloading, Group: "seedbox"},
		{ID: 4, Name: "d", Status: StatusDownloading},
	})
	counts := s.GroupCounts()
	if len(counts) != 3 || counts[0].Name != "" || counts[0].Count != 1 || counts[1].Name != "movies" || counts[1].Count != 2 || counts[2].Name != "seedbox" || counts[2].Count != 1 {
		t.Fatalf("GroupCounts = %+v, want [{ 1} {movies 2} {seedbox 1}]", counts)
	}
	s.SetGroup("movies")
	if s.ViewLen() != 2 {
		t.Fatalf("ViewLen with group=movies = %d, want 2", s.ViewLen())
	}
	s.SetGroup(GroupNone)
	if s.ViewLen() != 1 {
		t.Fatalf("ViewLen with GroupNone = %d, want 1", s.ViewLen())
	}
	if tor, ok := s.TorrentAt(0); !ok || tor.ID != 4 {
		t.Fatalf("GroupNone view = %+v, want torrent 4", tor)
	}
	s.SetGroup("")
	if s.ViewLen() != 4 {
		t.Fatalf("ViewLen with all groups = %d, want 4", s.ViewLen())
	}
	s.SetGroup("seedbox")
	s.Reset()
	if s.Group() != "" || s.ViewLen() != 0 {
		t.Fatalf("after Reset group=%q len=%d, want empty/0", s.Group(), s.ViewLen())
	}
}
