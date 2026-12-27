package ui

import (
	"reflect"
	"testing"

	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

func TestAddHistoryMRUAndCap(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app}
	for _, dir := range []string{"/a", "/b", "/c", "/b", "/d"} {
		c.recordDownloadDirHistory(dir)
	}
	got := c.loadDownloadDirHistory()
	want := []string{"/d", "/b", "/c", "/a"}
	if len(got) != len(want) {
		t.Fatalf("history = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("history[%d] = %q, want %q (full %v)", i, got[i], want[i], got)
		}
	}
	// Remove and empty.
	c.removeDownloadDirHistory("/b")
	for _, d := range c.loadDownloadDirHistory() {
		if d == "/b" {
			t.Fatalf("history still contains /b: %v", c.loadDownloadDirHistory())
		}
	}
	c.removeDownloadDirHistory("/missing") // no-op, no panic
	c.recordDownloadDirHistory("  ")       // blank ignored
}

func TestAddHistoryCapTen(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app}
	for i := 0; i < 12; i++ {
		c.recordDownloadDirHistory(string(rune('a' + i)))
	}
	if got := len(c.loadDownloadDirHistory()); got != maxAddHistory {
		t.Fatalf("history length = %d, want cap %d", got, maxAddHistory)
	}
}

func TestMergeDownloadDirOptions(t *testing.T) {
	cases := []struct {
		name     string
		history  []string
		existing []string
		want     []string
	}{
		{
			name:     "history first, existing appended, deduped",
			history:  []string{"/recent", "/shared"},
			existing: []string{"/existing", "/shared", "/other"},
			want:     []string{"/recent", "/shared", "/existing", "/other"},
		},
		{
			name:     "existing only",
			history:  nil,
			existing: []string{"/a", "/b"},
			want:     []string{"/a", "/b"},
		},
		{
			name:     "history only",
			history:  []string{"/a"},
			existing: nil,
			want:     []string{"/a"},
		},
		{
			name:     "both empty",
			history:  nil,
			existing: nil,
			want:     nil,
		},
		{
			name:     "blanks and duplicates trimmed",
			history:  []string{"  ", "/a", "/a"},
			existing: []string{" /a ", "/b", ""},
			want:     []string{"/a", "/b"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := mergeDownloadDirOptions(tc.history, tc.existing); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("mergeDownloadDirOptions(%v, %v) = %v, want %v", tc.history, tc.existing, got, tc.want)
			}
		})
	}
}

func TestExistingDownloadDirsFromStore(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore()}
	// Nothing known yet: no full-info fetch.
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "a", DownloadDir: "/home/user/Downloads"},
		{ID: 2, Name: "b"},
		{ID: 3, Name: "c"},
	})
	if got := c.existingDownloadDirs(); got != nil {
		t.Fatalf("before full fetch existingDownloadDirs = %v, want nil", got)
	}
	c.store.UpdateDownloadDirs([]model.Torrent{
		{ID: 1, DownloadDir: "/home/user/Downloads"},
		{ID: 2, DownloadDir: "/home/user/Downloads/Torrents"},
		{ID: 3, DownloadDir: ""},
	})
	got := c.existingDownloadDirs()
	want := []string{"/home/user/Downloads", "/home/user/Downloads/Torrents"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("existingDownloadDirs = %v, want %v (full paths, unknown skipped)", got, want)
	}
	// A nil store is safe.
	if got := (&controller{app: app}).existingDownloadDirs(); got != nil {
		t.Fatalf("nil store existingDownloadDirs = %v, want nil", got)
	}
}

func TestAppendPendingAddDedup(t *testing.T) {
	got := appendPendingAdd(nil,
		pendingAdd{Name: "a.torrent", Data: []byte("x")},
		pendingAdd{Name: "a.torrent", Data: []byte("y")},
		pendingAdd{Name: "b.torrent", Data: []byte("z")},
		pendingAdd{Name: "magnet:?xt=1", Magnet: "magnet:?xt=1"},
		pendingAdd{Name: "magnet:?xt=1", Magnet: "magnet:?xt=1"},
	)
	if len(got) != 3 {
		t.Fatalf("dedup length = %d, want 3: %v", len(got), got)
	}
	// Appending to existing keeps order and dedups against it.
	got = appendPendingAdd(got, pendingAdd{Name: "b.torrent", Data: []byte("q")})
	if len(got) != 3 {
		t.Fatalf("append dedup length = %d, want 3", len(got))
	}
}

func TestTorrentNameFromMetainfo(t *testing.T) {
	// d4:infod4:name10:My Torrent...e e  (valid minimal metainfo)
	good := []byte("d4:infod4:name10:My Torrent5:piece20:xxxxxxxxxxxxxxxxxxxxee")
	if got := torrentNameFromMetainfo(good); got != "My Torrent" {
		t.Fatalf("torrentNameFromMetainfo = %q, want %q", got, "My Torrent")
	}
	if got := torrentNameFromMetainfo([]byte("d4:name3:foo e")); got != "" {
		t.Fatalf("no info dict: got %q, want empty", got)
	}
	if got := torrentNameFromMetainfo([]byte("not bencode")); got != "" {
		t.Fatalf("garbage: got %q, want empty", got)
	}
	if got := torrentNameFromMetainfo(nil); got != "" {
		t.Fatalf("nil: got %q, want empty", got)
	}
}

func TestNewFilePendingAddUsesTorrentName(t *testing.T) {
	data := []byte("d4:infod4:name10:My Torrent5:piece20:xxxxxxxxxxxxxxxxxxxxee")
	p := newFilePendingAdd("download.torrent", data)
	if p.Name != "My Torrent" || p.FileName != "download.torrent" {
		t.Fatalf("pendingAdd = %+v, want Name My Torrent / FileName download.torrent", p)
	}
	fallback := newFilePendingAdd("x.torrent", []byte("junk"))
	if fallback.Name != "x.torrent" {
		t.Fatalf("fallback Name = %q, want x.torrent", fallback.Name)
	}
}

func TestMagnetDisplayName(t *testing.T) {
	if got := magnetDisplayName("magnet:?xt=urn:btih:abc&dn=Cool%20Movie"); got != "Cool Movie" {
		t.Fatalf("dn magnet = %q, want Cool Movie", got)
	}
	if got := magnetDisplayName("magnet:?xt=urn:btih:abc"); got != "magnet:?xt=urn:btih:abc" {
		t.Fatalf("plain magnet = %q, want URI unchanged", got)
	}
}

func TestPendingListHeight(t *testing.T) {
	if h := pendingListHeight(false); h < 5*36 || h > 10*36 {
		t.Fatalf("desktop pending height = %v, want 5-10 rows (~180-360px)", h)
	}
	if h := pendingListHeight(true); h > pendingListHeight(false) || h > 4*36 {
		t.Fatalf("mobile pending height = %v, want <= desktop and <= 4 rows", h)
	}
}

func TestIsTorrentFileName(t *testing.T) {
	for name, want := range map[string]bool{
		"a.torrent": true, "A.TORRENT": true, "x.Torrent": true,
		"a.txt": false, "torrent": false, "a.torrent.bak": false,
	} {
		if got := isTorrentFileName(name); got != want {
			t.Fatalf("isTorrentFileName(%q) = %v, want %v", name, got, want)
		}
	}
}
