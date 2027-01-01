package model

import "testing"

func TestFilterCounts(t *testing.T) {
	s := NewStore()
	dl := mk(1, "dl", StatusDownloading)
	st := mk(2, "st", StatusStopped)
	se := mk(3, "se", StatusSeeding)
	errT := mk(4, "err", StatusStopped)
	errT.ErrorString = "boom"
	wt := mk(5, "wt", StatusDownloadWait)
	ckWait := mk(6, "ckwait", StatusCheckWait)
	ck := mk(7, "ck", StatusChecking)
	s.ApplySnapshot([]Torrent{dl, st, se, errT, wt, ckWait, ck})

	counts := s.FilterCounts()
	if counts[FilterAll] != 7 {
		t.Fatalf("FilterAll = %d, want 7", counts[FilterAll])
	}
	// Active includes checking (status 2) but not check_wait (status 1).
	if counts[FilterActive] != 3 {
		t.Fatalf("FilterActive = %d, want 3", counts[FilterActive])
	}
	if counts[FilterChecking] != 1 {
		t.Fatalf("FilterChecking = %d, want 1 (checking only, not check_wait)", counts[FilterChecking])
	}
	if counts[FilterDownloading] != 1 {
		t.Fatalf("FilterDownloading = %d, want 1", counts[FilterDownloading])
	}
	if counts[FilterCompleted] != 1 {
		t.Fatalf("FilterCompleted = %d, want 1", counts[FilterCompleted])
	}
	if counts[FilterStopped] != 2 {
		t.Fatalf("FilterStopped = %d, want 2", counts[FilterStopped])
	}
	if counts[FilterError] != 1 {
		t.Fatalf("FilterError = %d, want 1", counts[FilterError])
	}
	if counts[FilterCheckWait] != 1 || counts[FilterDownloadWait] != 1 || counts[FilterSeedingWait] != 0 {
		t.Fatalf("wait counts = check %d download %d seeding %d, want 1/1/0",
			counts[FilterCheckWait], counts[FilterDownloadWait], counts[FilterSeedingWait])
	}
	// Every specific filter is a subset of All.
	for f, n := range counts {
		if f != FilterAll && n > counts[FilterAll] {
			t.Fatalf("filter %v count %d exceeds total %d", f, n, counts[FilterAll])
		}
	}
}

func TestCheckingFilterAndActiveIncludesChecking(t *testing.T) {
	s := NewStore()
	s.ApplySnapshot([]Torrent{
		mk(1, "ckwait", StatusCheckWait),
		mk(2, "ck", StatusChecking),
		mk(3, "dl", StatusDownloading),
		mk(4, "st", StatusStopped),
	})
	s.SetFilter(FilterActive)
	if got := s.ViewLen(); got != 2 {
		t.Fatalf("Active view len = %d, want 2 (downloading + checking)", got)
	}
	s.SetFilter(FilterChecking)
	if got := s.ViewLen(); got != 1 {
		t.Fatalf("Checking view len = %d, want 1 (checking only, not check_wait)", got)
	}
	s.SetFilter(FilterCheckWait)
	if got := s.ViewLen(); got != 1 {
		t.Fatalf("CheckWait view len = %d, want 1 (check_wait only)", got)
	}
	s.SetFilter(FilterDownloadWait)
	if got := s.ViewLen(); got != 0 {
		t.Fatalf("DownloadWait view len = %d, want 0", got)
	}
	s.SetFilter(FilterSeedingWait)
	if got := s.ViewLen(); got != 0 {
		t.Fatalf("SeedingWait view len = %d, want 0", got)
	}
}

func TestLocationCountsAndFilter(t *testing.T) {
	s := NewStore()
	a := mk(1, "a", StatusStopped)
	a.DownloadDir = "/downloads/linux"
	b := mk(2, "b", StatusStopped)
	b.DownloadDir = "/downloads/linux"
	c := mk(3, "c", StatusStopped)
	c.DownloadDir = "/downloads/movies"
	d := mk(4, "d", StatusStopped) // unknown downloadDir
	s.ApplySnapshot([]Torrent{a, b, c, d})

	counts := s.LocationCounts()
	if len(counts) != 3 {
		t.Fatalf("LocationCounts len = %d, want 3: %v", len(counts), counts)
	}
	// Unknown (empty) first, then alphabetical.
	if counts[0].Dir != "" || counts[0].Count != 1 {
		t.Fatalf("first LocationCount = %+v, want empty dir count 1", counts[0])
	}
	if counts[1].Dir != "/downloads/linux" || counts[1].Count != 2 {
		t.Fatalf("second LocationCount = %+v, want /downloads/linux 2", counts[1])
	}
	if counts[2].Dir != "/downloads/movies" || counts[2].Count != 1 {
		t.Fatalf("third LocationCount = %+v, want /downloads/movies 1", counts[2])
	}

	s.SetLocation("/downloads/linux")
	if got := s.ViewLen(); got != 2 {
		t.Fatalf("location linux view len = %d, want 2", got)
	}
	s.SetLocation(LocationUnknown)
	if got := s.ViewLen(); got != 1 {
		t.Fatalf("unknown location view len = %d, want 1", got)
	}
	s.SetLocation("")
	if got := s.ViewLen(); got != 4 {
		t.Fatalf("all locations view len = %d, want 4", got)
	}
}

func TestUpdateDownloadDirsPreservesOnTablePoll(t *testing.T) {
	s := NewStore()
	s.ApplySnapshot([]Torrent{mk(1, "a", StatusStopped)})
	if s.DownloadDirsKnown() {
		t.Fatal("DownloadDirsKnown before full fetch = true, want false")
	}
	full := mk(1, "a", StatusStopped)
	full.DownloadDir = "/data"
	s.UpdateDownloadDirs([]Torrent{full})
	if !s.DownloadDirsKnown() {
		t.Fatal("DownloadDirsKnown after full fetch = false, want true")
	}
	// A table-format poll (no downloadDir) must not erase the cached dir.
	s.ApplySnapshot([]Torrent{mk(1, "a", StatusDownloading)})
	if got := s.View()[0].DownloadDir; got != "/data" {
		t.Fatalf("downloadDir after table poll = %q, want /data", got)
	}
	if got := s.LocationCounts(); len(got) != 1 || got[0].Dir != "/data" {
		t.Fatalf("LocationCounts after table poll = %v, want [/data]", got)
	}
}

func TestLocationFilterCombinesWithStatusFilter(t *testing.T) {
	s := NewStore()
	a := mk(1, "a", StatusDownloading)
	a.DownloadDir = "/data"
	b := mk(2, "b", StatusStopped)
	b.DownloadDir = "/data"
	s.ApplySnapshot([]Torrent{a, b})
	s.SetFilter(FilterDownloading)
	s.SetLocation("/data")
	if got := s.ViewLen(); got != 1 {
		t.Fatalf("combined filter view len = %d, want 1", got)
	}
	s.SetLocation("/other")
	if got := s.ViewLen(); got != 0 {
		t.Fatalf("non-matching location view len = %d, want 0", got)
	}
}
