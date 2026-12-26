package model

import "testing"

func TestSortingNewFields(t *testing.T) {
	a := mk(1, "a", StatusDownloading)
	a.AddedDate, a.DoneDate, a.ActivityDate, a.UploadRatio, a.DownloadedEver, a.UploadedEver, a.QueuePosition, a.BandwidthPriority = 200, 0, 300, 2.0, 500, 100, 5, 1
	b := mk(2, "b", StatusDownloading)
	b.AddedDate, b.DoneDate, b.ActivityDate, b.UploadRatio, b.DownloadedEver, b.UploadedEver, b.QueuePosition, b.BandwidthPriority = 100, 300, 200, 1.0, 200, 900, 1, -1
	s := NewStore()
	s.ApplySnapshot([]Torrent{a, b})
	cases := []struct {
		field SortField
		first int64
	}{
		{SortByAddedDate, 2},
		{SortByDoneDate, 1}, // 0 < 300
		{SortByActivityDate, 2},
		{SortByRatio, 2},
		{SortByDownloaded, 2},
		{SortByUploaded, 1}, // a uploaded 100 < b 900
		{SortByQueue, 2},
		{SortByPriority, 2},
	}
	for _, tc := range cases {
		s.SetSort(tc.field, false)
		if got := s.View()[0].ID; got != tc.first {
			t.Errorf("sort %v first = %d, want %d", tc.field, got, tc.first)
		}
	}
}
