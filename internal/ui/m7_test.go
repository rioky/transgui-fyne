package ui

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
	"transgui-fyne/internal/model"
)

func TestParseVisibleColumnsNewHiddenByDefault(t *testing.T) {
	got := parseVisibleColumns("")
	for _, id := range []string{colIDAdded, colIDDone, colIDRatio, colIDDownloaded, colIDUploaded, colIDQueue, colIDPriority, colIDPrivate, colIDLabels, colIDDownloadDir, colIDPeers, colIDError, colIDLastActivity} {
		if slices.Contains(got, id) {
			t.Fatalf("new column %q should be hidden by default, got %v", id, got)
		}
	}
	// Explicitly enabled new column appears, in canonical order.
	// Icon and Name are always forced.
	got = parseVisibleColumns("ratio,name")
	if len(got) != 3 || got[0] != colIDIcon || got[1] != colIDName || got[2] != colIDRatio {
		t.Fatalf("explicit ratio = %v, want [icon name ratio]", got)
	}
}

func TestNewColumnCellText(t *testing.T) {
	byID := make(map[string]columnDef, len(allColumns))
	for _, def := range allColumns {
		byID[def.ID] = def
	}
	tr := model.Torrent{
		Name: "x", Status: model.StatusDownloading, TotalSize: 1000,
		AddedDate: 1700000000, DoneDate: 0, ActivityDate: 1700000100,
		UploadRatio: 1.5, DownloadedEver: 2048, UploadedEver: 1024,
		QueuePosition: 3, BandwidthPriority: 1, IsPrivate: true,
		Labels: []string{"a", "b"}, DownloadDir: "/data",
		PeersSendingToUs: 2, PeersGettingFromUs: 1, ErrorString: "boom",
	}
	if got := byID[colIDAdded].cellText(tr); got == "-" || got == "" {
		t.Fatalf("added = %q", got)
	}
	if got := byID[colIDDone].cellText(tr); got != "-" {
		t.Fatalf("done (0) = %q, want -", got)
	}
	if got := byID[colIDLastActivity].cellText(tr); got == "-" || got == "" {
		t.Fatalf("lastActivity = %q", got)
	}
	if got := byID[colIDRatio].cellText(tr); got != "1.50" {
		t.Fatalf("ratio = %q", got)
	}
	if got := byID[colIDDownloaded].cellText(tr); got != "2.0 KiB" {
		t.Fatalf("downloaded = %q", got)
	}
	if got := byID[colIDUploaded].cellText(tr); got != "1.0 KiB" {
		t.Fatalf("uploaded = %q", got)
	}
	if got := byID[colIDQueue].cellText(tr); got != "3" {
		t.Fatalf("queue = %q", got)
	}
	if got := byID[colIDPriority].cellText(tr); got != "High" {
		t.Fatalf("priority = %q", got)
	}
	if got := byID[colIDPrivate].cellText(tr); got != "yes" {
		t.Fatalf("private = %q", got)
	}
	if got := byID[colIDLabels].cellText(tr); got != "a, b" {
		t.Fatalf("labels = %q", got)
	}
	if got := byID[colIDDownloadDir].cellText(tr); got != "/data" {
		t.Fatalf("downloadDir = %q", got)
	}
	if got := byID[colIDPeers].cellText(tr); got != "2/1" {
		t.Fatalf("peers = %q", got)
	}
	if got := byID[colIDError].cellText(tr); got != "boom" {
		t.Fatalf("error = %q", got)
	}
	// Zero torrent: no panics, sensible placeholders.
	empty := model.Torrent{}
	for _, id := range []string{colIDAdded, colIDDone, colIDLastActivity, colIDRatio, colIDDownloaded, colIDUploaded, colIDQueue, colIDPriority, colIDPrivate, colIDLabels, colIDDownloadDir, colIDPeers, colIDError} {
		if got := byID[id].cellText(empty); got == "" {
			t.Fatalf("%s cell on zero torrent is empty", id)
		}
	}
	if got := byID[colIDPrivate].cellText(empty); got != "no" {
		t.Fatalf("private zero = %q", got)
	}
	if got := byID[colIDPriority].cellText(empty); got != "Normal" {
		t.Fatalf("priority zero = %q", got)
	}
	if got := byID[colIDLabels].cellText(empty); got != "-" {
		t.Fatalf("labels zero = %q", got)
	}
}

func TestColumnWidthsRoundTrip(t *testing.T) {
	enc := encodeColumnWidths(map[string]int{colIDName: 320, colIDSize: 110, "bogus": 200, colIDRatio: 70})
	if !strings.Contains(enc, "name:320") || !strings.Contains(enc, "size:110") || !strings.Contains(enc, "ratio:70") || strings.Contains(enc, "bogus") {
		t.Fatalf("encode = %q", enc)
	}
	// Canonical order: name before size before ratio.
	if strings.Index(enc, "name:") > strings.Index(enc, "size:") || strings.Index(enc, "size:") > strings.Index(enc, "ratio:") {
		t.Fatalf("encode not canonical: %q", enc)
	}
	parsed := parseColumnWidths(enc)
	if parsed[colIDName] != 320 || parsed[colIDSize] != 110 || parsed[colIDRatio] != 70 {
		t.Fatalf("parse round-trip = %v", parsed)
	}
	if len(parsed) != 3 {
		t.Fatalf("parse len = %d, want 3: %v", len(parsed), parsed)
	}
}

func TestParseColumnWidthsClampAndInvalid(t *testing.T) {
	parsed := parseColumnWidths("name:10,size:9999,down:abc,unknown:100,,up:100")
	if parsed[colIDName] != minColumnWidth {
		t.Fatalf("name clamped low = %d, want %d", parsed[colIDName], minColumnWidth)
	}
	if parsed[colIDSize] != maxColumnWidth {
		t.Fatalf("size clamped high = %d, want %d", parsed[colIDSize], maxColumnWidth)
	}
	if _, ok := parsed[colIDDown]; ok {
		t.Fatalf("down should be dropped (non-numeric), got %v", parsed)
	}
	if _, ok := parsed["unknown"]; ok {
		t.Fatalf("unknown id should be dropped, got %v", parsed)
	}
	if parsed[colIDUp] != 100 {
		t.Fatalf("up = %d, want 100", parsed[colIDUp])
	}
	if len(parseColumnWidths("")) != 0 {
		t.Fatalf("empty should give empty map")
	}
	if got := clampColumnWidth(59); got != 60 {
		t.Fatalf("clamp 59 = %d", got)
	}
	if got := clampColumnWidth(601); got != 600 {
		t.Fatalf("clamp 601 = %d", got)
	}
	if got := clampColumnWidth(200); got != 200 {
		t.Fatalf("clamp 200 = %d", got)
	}
}

func TestColumnWidthForFallback(t *testing.T) {
	c := &controller{columnWidths: map[string]int{colIDName: 400}}
	def := allColumns[1] // name (icon is first)
	if got := c.columnWidthFor(def); got != 400 {
		t.Fatalf("saved width = %v, want 400", got)
	}
	sizeDef := allColumns[7] // size
	if got := c.columnWidthFor(sizeDef); got != sizeDef.Width {
		t.Fatalf("fallback width = %v, want %v", got, sizeDef.Width)
	}
	c2 := &controller{}
	if got := c2.columnWidthFor(def); got != def.Width {
		t.Fatalf("nil map fallback = %v, want %v", got, def.Width)
	}
}

func TestBuildFileTreeChildrenNested(t *testing.T) {
	files := []model.FileInfo{
		{Name: "a/b/c.txt", Length: 100, BytesCompleted: 50, Wanted: true},
		{Name: "a/d.txt", Length: 200, BytesCompleted: 200, Wanted: true},
		{Name: "top.txt", Length: 10, BytesCompleted: 0, Wanted: false},
	}
	children, dirSizes, byPath := buildFileTreeChildren(files)
	// Root children: directory "a" before file "top.txt".
	if !slices.Equal(children[""], []string{"a", "top.txt"}) {
		t.Fatalf("root children = %v, want [a top.txt]", children[""])
	}
	if !slices.Equal(children["a"], []string{"a/b", "a/d.txt"}) {
		t.Fatalf("a children = %v, want [a/b a/d.txt] (dirs first)", children["a"])
	}
	if !slices.Equal(children["a/b"], []string{"a/b/c.txt"}) {
		t.Fatalf("a/b children = %v", children["a/b"])
	}
	// Branches are exactly the nodes with children.
	if len(children["a/b/c.txt"]) != 0 || len(children["top.txt"]) != 0 {
		t.Fatalf("files should be leaves")
	}
	if len(children["a"]) == 0 || len(children["a/b"]) == 0 {
		t.Fatalf("dirs should be branches")
	}
	// Aggregated dir sizes.
	if dirSizes["a"] != 300 {
		t.Fatalf("dirSizes[a] = %d, want 300", dirSizes["a"])
	}
	if dirSizes["a/b"] != 100 {
		t.Fatalf("dirSizes[a/b] = %d, want 100", dirSizes["a/b"])
	}
	if _, ok := byPath["a/b/c.txt"]; !ok {
		t.Fatalf("byPath missing a/b/c.txt")
	}
}

func TestBuildFileTreeChildrenTopLevelOnly(t *testing.T) {
	files := []model.FileInfo{{Name: "b.txt", Length: 1}, {Name: "a.txt", Length: 2}}
	children, _, _ := buildFileTreeChildren(files)
	if !slices.Equal(children[""], []string{"a.txt", "b.txt"}) {
		t.Fatalf("root children = %v, want sorted files", children[""])
	}
}

func TestFileNodeNameText(t *testing.T) {
	files := []model.FileInfo{
		{Name: "a/b/c.txt", Length: 1000, BytesCompleted: 450, Wanted: true, Priority: 0},
		{Name: "a/d.txt", Length: 2000, BytesCompleted: 2000, Wanted: false, Priority: -1},
	}
	roots := buildFileNodes(files)
	if len(roots) != 1 || roots[0].Path != "a" {
		t.Fatalf("roots = %+v", roots)
	}
	// Display text carries no indent/arrow: the cell renderer
	// indents by depth and draws a theme icon for directories.
	if got := fileNodeNameText(roots[0]); got != "a (2.9 KiB)" {
		t.Fatalf("dir name = %q", got)
	}
	child := findFileNode(roots, "a/b")
	if child == nil || !child.IsDir {
		t.Fatalf("a/b = %+v", child)
	}
	if got := fileNodeNameText(child); got != "b (1000 B)" {
		t.Fatalf("subdir name = %q", got)
	}
	if child.Index != -1 {
		t.Fatalf("dir Index = %d, want -1", child.Index)
	}
	file := findFileNode(roots, "a/d.txt")
	if file == nil || file.IsDir {
		t.Fatalf("a/d.txt = %+v", file)
	}
	if got := fileNodeNameText(file); got != "d.txt" {
		t.Fatalf("file name = %q", got)
	}
	if file.Index != 1 {
		t.Fatalf("file Index = %d, want 1 (second in files)", file.Index)
	}
	if got := fileCellText(file, 4); got != "no" {
		t.Fatalf("wanted = %q", got)
	}
	if got := fileCellText(file, 3); got != "Low" {
		t.Fatalf("priority = %q", got)
	}
}

func TestBuildFileTableCollapsed(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	files := []model.FileInfo{
		{Name: "a/b/c.txt", Length: 100},
		{Name: "top.txt", Length: 10},
	}
	roots := buildFileNodes(files)
	visible := visibleFileNodes(roots)
	if len(visible) != 2 || visible[0].Path != "a" || visible[1].Path != "top.txt" {
		t.Fatalf("visible = %v", visiblePaths(visible))
	}
	if roots[0].Expanded {
		t.Fatal("dirs should be collapsed by default")
	}
	tbl := buildFileTable(files, nil, nil, nil)
	if tbl == nil {
		t.Fatal("buildFileTable returned nil")
	}
	if _, cols := tbl.Length(); cols != 5 {
		t.Fatalf("file table cols = %d, want 5", cols)
	}
}
