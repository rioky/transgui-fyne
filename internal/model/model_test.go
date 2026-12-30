package model

import "testing"

func mk(id int64, name string, status Status) Torrent {
	return Torrent{ID: id, Name: name, Status: status, TotalSize: 1000, SizeWhenDone: 1000, LeftUntilDone: 500}
}

func TestApplySnapshotInsertUpdateDelete(t *testing.T) {
	s := NewStore()
	d := s.ApplySnapshot([]Torrent{mk(1, "a", StatusDownloading), mk(2, "b", StatusStopped)})
	if d.Added != 2 || d.Updated != 0 || d.Removed != 0 {
		t.Fatalf("first snapshot diff = %+v, want 2 added", d)
	}
	if s.Len() != 2 {
		t.Fatalf("Len = %d, want 2", s.Len())
	}
	// Update id 1, drop id 2, add id 3.
	d = s.ApplySnapshot([]Torrent{mk(1, "a", StatusSeeding), mk(3, "c", StatusDownloading)})
	if d.Added != 1 || d.Updated != 1 || d.Removed != 1 {
		t.Fatalf("second snapshot diff = %+v, want 1 added, 1 updated, 1 removed", d)
	}
	if s.Len() != 2 {
		t.Fatalf("Len = %d, want 2", s.Len())
	}
	view := s.View()
	if len(view) != 2 {
		t.Fatalf("view len = %d, want 2", len(view))
	}
	for _, v := range view {
		if v.ID == 2 {
			t.Fatal("removed torrent 2 still present")
		}
		if v.ID == 1 && v.Status != StatusSeeding {
			t.Fatalf("torrent 1 status = %v, want seeding", v.Status)
		}
	}
}

func TestSpeedsAreLatestPoll(t *testing.T) {
	s := NewStore()
	a := mk(1, "a", StatusDownloading)
	a.DownSpeed, a.UpSpeed = 100, 10
	s.ApplySnapshot([]Torrent{a})
	if got := s.View()[0].DownSpeed; got != 100 {
		t.Fatalf("down = %d, want 100", got)
	}
	// A fresh poll replaces the rates outright (no averaging over
	// past polls, which lagged behind a burst the details pane
	// caught instantly).
	a.DownSpeed, a.UpSpeed = 200, 20
	s.ApplySnapshot([]Torrent{a})
	if got := s.View()[0].DownSpeed; got != 200 {
		t.Fatalf("down = %d, want 200", got)
	}
	if got := s.View()[0].UpSpeed; got != 20 {
		t.Fatalf("up = %d, want 20", got)
	}
}

func TestSorting(t *testing.T) {
	s := NewStore()
	s.ApplySnapshot([]Torrent{
		mk(2, "beta", StatusDownloading),
		mk(1, "alpha", StatusStopped),
		mk(3, "gamma", StatusDownloading),
	})
	s.SetSort(SortByName, false)
	names := []string{}
	for _, v := range s.View() {
		names = append(names, v.Name)
	}
	if names[0] != "alpha" || names[2] != "gamma" {
		t.Fatalf("ascending name sort = %v", names)
	}
	s.SetSort(SortByName, true)
	names = names[:0]
	for _, v := range s.View() {
		names = append(names, v.Name)
	}
	if names[0] != "gamma" {
		t.Fatalf("descending name sort = %v", names)
	}
	s.SetSort(SortByID, false)
	if s.View()[0].ID != 1 {
		t.Fatalf("id sort first = %d, want 1", s.View()[0].ID)
	}
}

func TestFiltering(t *testing.T) {
	s := NewStore()
	dl := mk(1, "dl", StatusDownloading)
	st := mk(2, "st", StatusStopped)
	se := mk(3, "se", StatusSeeding)
	errT := mk(4, "err", StatusStopped)
	errT.ErrorString = "boom"
	wt := mk(5, "wt", StatusDownloadWait)
	s.ApplySnapshot([]Torrent{dl, st, se, errT, wt})

	check := func(f Filter, want int) {
		s.SetFilter(f)
		if got := len(s.View()); got != want {
			t.Fatalf("filter %v: got %d, want %d", f, got, want)
		}
	}
	check(FilterAll, 5)
	check(FilterActive, 2)
	check(FilterDownloading, 1)
	check(FilterCompleted, 1)
	check(FilterStopped, 2)
	check(FilterError, 1)
	check(FilterDownloadWait, 1)
	check(FilterCheckWait, 0)
	check(FilterSeedingWait, 0)

	s.SetFilter(FilterAll)
	s.SetQuery("DL")
	if got := len(s.View()); got != 1 {
		t.Fatalf("query DL: got %d, want 1", got)
	}
	s.SetQuery("zzz")
	if got := len(s.View()); got != 0 {
		t.Fatalf("query zzz: got %d, want 0", got)
	}
}

func TestStoreReset(t *testing.T) {
	s := NewStore()
	s.ApplySnapshot([]Torrent{
		mk(1, "a", StatusDownloading),
		mk(2, "b", StatusStopped),
	})
	s.UpdateDownloadDirs([]Torrent{{ID: 1, DownloadDir: "/dl"}, {ID: 2, DownloadDir: "/dl"}})
	s.SetFilter(FilterDownloading)
	s.SetLocation("/dl")
	s.SetQuery("a")
	s.SetSort(SortByID, true)
	if s.Len() != 2 || !s.DownloadDirsKnown() {
		t.Fatalf("pre-Reset: Len=%d known=%v, want 2/true", s.Len(), s.DownloadDirsKnown())
	}
	s.Reset()
	if s.Len() != 0 || s.ViewLen() != 0 {
		t.Fatalf("post-Reset: Len=%d ViewLen=%d, want 0/0", s.Len(), s.ViewLen())
	}
	if s.Filter() != FilterAll || s.Location() != "" || s.Query() != "" || s.DownloadDirsKnown() {
		t.Fatalf("post-Reset: filter=%v loc=%q query=%q known=%v, want All/\"\"/\"\"/false",
			s.Filter(), s.Location(), s.Query(), s.DownloadDirsKnown())
	}
	// Sort is a user preference, not server data: Reset keeps it.
	if s.SortField() != SortByID || !s.SortDesc() {
		t.Fatalf("post-Reset sort = %v desc=%v, want SortByID desc", s.SortField(), s.SortDesc())
	}
	// The store stays usable after a Reset.
	s.ApplySnapshot([]Torrent{mk(3, "c", StatusDownloading)})
	if s.Len() != 1 {
		t.Fatalf("after Reset+snapshot Len = %d, want 1", s.Len())
	}
}

func TestProgress(t *testing.T) {
	t1 := mk(1, "a", StatusDownloading)
	t1.LeftUntilDone = 250
	t1.SizeWhenDone = 1000
	if p := t1.Progress(); p != 0.75 {
		t.Fatalf("progress = %v, want 0.75", p)
	}
	checking := Torrent{Status: StatusChecking, RecheckProgress: 0.4, SizeWhenDone: 1000, LeftUntilDone: 0}
	if p := checking.Progress(); p != 0.4 {
		t.Fatalf("checking progress = %v, want 0.4", p)
	}
}
