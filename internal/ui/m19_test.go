package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

func sampleGeneralInfo() *model.GeneralInfo {
	return &model.GeneralInfo{
		ID:                 42,
		Name:               "Sample Torrent",
		Status:             model.StatusDownloading,
		RateDownload:       1024 * 1024,
		RateUpload:         512 * 1024,
		TotalSize:          1000,
		SizeWhenDone:       1000,
		LeftUntilDone:      500,
		PieceCount:         10,
		PieceSize:          16384,
		HaveValid:          500,
		DownloadLimit:      0,
		UploadLimit:        2048,
		MaxConnectedPeers:  50,
		ETA:                300,
		PeersSendingToUs:   3,
		PeersGettingFromUs: 2,
		Seeders:            5,
		Leechers:           7,
		UploadRatio:        1.5,
		DownloadDir:        "/downloads",
		IsPrivate:          true,
		Comment:            "https://example.com/info",
	}
}

func TestM19TransferAndTorrentPairs(t *testing.T) {
	defer i18n.SetLanguage(i18n.LangEnglish)
	i18n.SetLanguage(i18n.LangEnglish)

	g := sampleGeneralInfo()

	transfer := transferPairs(g)
	if len(transfer) < 12 {
		t.Fatalf("transferPairs len = %d, want >= 12", len(transfer))
	}
	if len(transfer)%3 != 0 {
		t.Fatalf("transferPairs len = %d, want multiple of 3", len(transfer))
	}
	if len(transfer) != 15 {
		t.Fatalf("transferPairs len = %d, want 15", len(transfer))
	}
	if len(transfer) == 0 || transfer[0].label != i18n.T(i18n.KeyGenStatus) {
		t.Fatalf("transferPairs first label = %q, want %q", transfer[0].label, i18n.T(i18n.KeyGenStatus))
	}
	if len(transfer) > 1 && transfer[1].value != "50.0%" {
		t.Fatalf("transferPairs progress = %q, want 50.0%%", transfer[1].value)
	}

	torrent := torrentPairs(g)
	if len(torrent) != 21 {
		t.Fatalf("torrentPairs len = %d, want 21 (incl. comment)", len(torrent))
	}
	// Comment is an ordinary pair, last in the grid.
	last := torrent[len(torrent)-1]
	if last.label != i18n.T(i18n.KeyGenComment) || last.value != "https://example.com/info" {
		t.Fatalf("torrentPairs last pair = %+v, want comment pair", last)
	}
	if len(torrent) == 0 || torrent[0].label != i18n.T(i18n.KeyGenName) {
		t.Fatalf("torrentPairs first label = %q, want %q", torrent[0].label, i18n.T(i18n.KeyGenName))
	}
	// Empty values fall back to "-".
	for _, p := range torrent {
		if p.label == i18n.T(i18n.KeyGenError) && p.value != "-" {
			t.Fatalf("torrentPairs Error = %q, want -", p.value)
		}
		if p.label == i18n.T(i18n.KeyGenLabels) && p.value != "-" {
			t.Fatalf("torrentPairs Labels = %q, want -", p.value)
		}
	}
}

func TestM19IsHTTPURL(t *testing.T) {
	if !isHTTPURL("https://example.com/x") {
		t.Fatal("isHTTPURL(https) = false, want true")
	}
	if !isHTTPURL("http://example.com") {
		t.Fatal("isHTTPURL(http) = false, want true")
	}
	if !isHTTPURL("  https://example.com  ") {
		t.Fatal("isHTTPURL(trimmed https) = false, want true")
	}
	if isHTTPURL("just some comment") {
		t.Fatal("isHTTPURL(plain) = true, want false")
	}
	if isHTTPURL("") {
		t.Fatal("isHTTPURL(empty) = true, want false")
	}
}

func TestM19PickOpenTarget(t *testing.T) {
	// Single file opens itself.
	rel, isFile, ok := pickOpenTarget([]model.FileInfo{{Name: "movie.mkv"}})
	if !ok || !isFile || rel != "movie.mkv" {
		t.Fatalf("single: (%q, %v, %v), want (movie.mkv, true, true)", rel, isFile, ok)
	}

	// Video + subtitle (either order, case-insensitive) opens the video.
	for _, files := range [][]model.FileInfo{
		{{Name: "show/Movie.MKV"}, {Name: "show/Movie.SRT"}},
		{{Name: "show/Movie.srt"}, {Name: "show/Movie.mkv"}},
	} {
		rel, isFile, ok := pickOpenTarget(files)
		if !ok || !isFile || rel != "show/Movie.mkv" && rel != "show/Movie.MKV" {
			t.Fatalf("video+subtitle %v: (%q, %v, %v), want video file", files, rel, isFile, ok)
		}
	}

	// Two non-video files open their common directory.
	rel, isFile, ok = pickOpenTarget([]model.FileInfo{
		{Name: "pack/a.txt"}, {Name: "pack/b.txt"},
	})
	if !ok || isFile || rel != "pack" {
		t.Fatalf("two non-video: (%q, %v, %v), want (pack, false, true)", rel, isFile, ok)
	}

	// Files at the root have no common directory.
	rel, isFile, ok = pickOpenTarget([]model.FileInfo{
		{Name: "a.txt"}, {Name: "b.txt"},
	})
	if !ok || isFile || rel != "" {
		t.Fatalf("root files: (%q, %v, %v), want (, false, true)", rel, isFile, ok)
	}

	// Three files in divergent subdirectories open only the shared prefix.
	rel, isFile, ok = pickOpenTarget([]model.FileInfo{
		{Name: "root/sub1/a.txt"}, {Name: "root/sub2/b.txt"}, {Name: "root/c.txt"},
	})
	if !ok || isFile || rel != "root" {
		t.Fatalf("three divergent: (%q, %v, %v), want (root, false, true)", rel, isFile, ok)
	}

	// No files: not ok.
	if _, _, ok := pickOpenTarget(nil); ok {
		t.Fatal("no files: ok = true, want false")
	}
}

func TestM19GeneralSectionHeaderStyle(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	h := newGeneralSectionHeader("Transfer")
	if !h.textObj.TextStyle.Bold {
		t.Fatal("section header text is not Bold")
	}
	if h.textObj.Alignment != fyne.TextAlignCenter {
		t.Fatalf("section header alignment = %v, want TextAlignCenter", h.textObj.Alignment)
	}
	r, ok := h.CreateRenderer().(*generalSectionHeaderRenderer)
	if !ok {
		t.Fatalf("CreateRenderer = %T, want *generalSectionHeaderRenderer", h.CreateRenderer())
	}
	if got := r.MinSize().Height; got < 32 {
		t.Fatalf("section header MinSize height = %v, want >= 32", got)
	}
	// Background must differ from the plain theme background.
	hr, hg, hb, _ := h.bg.FillColor.RGBA()
	br, bg, bb, _ := theme.BackgroundColor().RGBA()
	if hr == br && hg == bg && hb == bb {
		t.Fatalf("section header background %v equals theme background", h.bg.FillColor)
	}
	// buildGeneralView leads with a section header for Transfer.
	v := buildGeneralView(nil, sampleGeneralInfo())
	if box, ok := v.(*fyne.Container); ok && len(box.Objects) > 0 {
		if _, ok := box.Objects[0].(*generalSectionHeader); !ok {
			t.Fatalf("buildGeneralView first object = %T, want *generalSectionHeader", box.Objects[0])
		}
	}
}

func TestM19BuildGeneralView(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	defer i18n.SetLanguage(i18n.LangEnglish)
	i18n.SetLanguage(i18n.LangEnglish)

	if v := buildGeneralView(nil, sampleGeneralInfo()); v == nil {
		t.Fatal("buildGeneralView with URL comment = nil")
	}
	g := sampleGeneralInfo()
	g.Comment = "plain comment, not a URL"
	if v := buildGeneralView(nil, g); v == nil {
		t.Fatal("buildGeneralView with plain comment = nil")
	}
	if v := buildGeneralView(nil, nil); v == nil {
		t.Fatal("buildGeneralView(nil) = nil")
	}
}

func TestM19BuildGeneralViewCommentLink(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	defer i18n.SetLanguage(i18n.LangEnglish)
	i18n.SetLanguage(i18n.LangEnglish)

	commentValue := func(t *testing.T, v fyne.CanvasObject) fyne.CanvasObject {
		t.Helper()
		box, ok := v.(*fyne.Container)
		if !ok || len(box.Objects) == 0 {
			t.Fatalf("buildGeneralView = %T, want *fyne.Container with objects", v)
		}
		// The Torrent grid is last; the comment pair is its last pair,
		// so its value cell is the grid's last object.
		grid, ok := box.Objects[len(box.Objects)-1].(*fyne.Container)
		if !ok || len(grid.Objects) == 0 {
			t.Fatalf("torrent grid = %T, want *fyne.Container with objects", box.Objects[len(box.Objects)-1])
		}
		return grid.Objects[len(grid.Objects)-1]
	}

	got := commentValue(t, buildGeneralView(nil, sampleGeneralInfo()))
	if _, ok := got.(*commentLink); !ok {
		t.Fatalf("URL comment value = %T, want *commentLink", got)
	}
	g := sampleGeneralInfo()
	g.Comment = "plain comment, not a URL"
	got = commentValue(t, buildGeneralView(nil, g))
	if cell, ok := got.(*generalCell); !ok || cell.text != "plain comment, not a URL" {
		t.Fatalf("plain comment value = %#v, want *generalCell with the comment text", got)
	}
}
