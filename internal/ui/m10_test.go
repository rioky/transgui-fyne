package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

func visiblePaths(nodes []*fileNode) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, n.Path)
	}
	return out
}

func TestFileNodesExpandCollapse(t *testing.T) {
	files := []model.FileInfo{
		{Name: "a/b/c.txt", Length: 100, BytesCompleted: 50},
		{Name: "a/d.txt", Length: 200, BytesCompleted: 200},
		{Name: "top.txt", Length: 10},
		{Name: "z/a.txt", Length: 5},
	}
	roots := buildFileNodes(files)
	// Top level: dirs first (a, z), then files (top.txt).
	visible := visibleFileNodes(roots)
	if got := visiblePaths(visible); len(got) != 3 || got[0] != "a" || got[1] != "z" || got[2] != "top.txt" {
		t.Fatalf("initial visible = %v, want [a z top.txt]", got)
	}
	// Expand a: children appear, dirs first.
	a := findFileNode(roots, "a")
	a.Expanded = true
	visible = visibleFileNodes(roots)
	want := []string{"a", "a/b", "a/d.txt", "z", "top.txt"}
	if got := visiblePaths(visible); len(got) != len(want) {
		t.Fatalf("expanded visible = %v, want %v", got, want)
	}
	for i := range want {
		if visible[i].Path != want[i] {
			t.Fatalf("expanded visible = %v, want %v", visiblePaths(visible), want)
		}
	}
	// Aggregated dir sizes.
	if a.Size != 300 {
		t.Fatalf("a size = %d, want 300", a.Size)
	}
	if a.Downloaded != 250 {
		t.Fatalf("a downloaded = %d, want 250", a.Downloaded)
	}
	if got := fileNodeNameText(a); got != "a (300 B)" {
		t.Fatalf("expanded dir name = %q", got)
	}
	if fileDirIcon(true) == nil || fileDirIcon(false) == nil {
		t.Fatal("dir icons should be non-nil for both states")
	}
	// Collapse again hides children.
	a.Expanded = false
	visible = visibleFileNodes(roots)
	if len(visible) != 3 {
		t.Fatalf("collapsed visible = %v", visiblePaths(visible))
	}
	// Nested expand: a/b only shows its file.
	ab := findFileNode(roots, "a/b")
	ab.Expanded = true
	a.Expanded = true
	visible = visibleFileNodes(roots)
	found := false
	for _, n := range visible {
		if n.Path == "a/b/c.txt" {
			found = true
		}
	}
	if !found {
		t.Fatalf("nested file not visible: %v", visiblePaths(visible))
	}
}

func TestStatusIcon(t *testing.T) {
	cases := []struct {
		torrent model.Torrent
		want    string
	}{
		{model.Torrent{Status: model.StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50}, "↓"},
		{model.Torrent{Status: model.StatusSeeding, SizeWhenDone: 100, LeftUntilDone: 0}, "✓"},
		{model.Torrent{Status: model.StatusSeeding, SizeWhenDone: 100, LeftUntilDone: 50}, "↑"},
		{model.Torrent{Status: model.StatusStopped}, "⏸"},
		{model.Torrent{Status: model.StatusDownloading, ErrorString: "boom"}, "✗"},
		{model.Torrent{Status: model.StatusChecking}, "…"},
		{model.Torrent{Status: model.StatusDownloadWait}, "…"},
		{model.Torrent{Status: model.StatusSeedingWait, SizeWhenDone: 100, LeftUntilDone: 0}, "✓"},
	}
	for _, tc := range cases {
		if got := statusIcon(tc.torrent); got != tc.want {
			t.Fatalf("statusIcon(%v, err=%q) = %q, want %q", tc.torrent.Status, tc.torrent.ErrorString, got, tc.want)
		}
	}
}

func TestDarkenColor(t *testing.T) {
	// 255 -> 0.92*255 = 234 (truncated)
	d := darkenColor(color.White, 0.92)
	if d.R != 234 || d.G != 234 || d.B != 234 {
		t.Fatalf("darken white = %v, want 234", d)
	}
}

func TestNameColumnFirstAndDefaultVisible(t *testing.T) {
	if allColumns[0].ID != colIDName {
		t.Fatalf("first column = %s, want name", allColumns[0].ID)
	}
	if allColumns[0].Width != 320 {
		t.Fatalf("name width = %v, want 320", allColumns[0].Width)
	}
	if !isDefaultVisibleColumn(colIDName) {
		t.Fatal("name should be default visible")
	}
	if _, ok := sortFieldForColumn(colIDName); !ok {
		t.Fatal("name should be sortable")
	}
	defs := columnDefsForVisible([]string{colIDName})
	if len(defs) != 1 || defs[0].ID != colIDName {
		t.Fatalf("defs for name only = %v, want [name]", defs)
	}
	// The status icon is drawn in the cell's fixed-width icon slot
	// (see torrentCell.showIcon / buildTable UpdateCell), not inline,
	// so cellText is the bare name with no icon prefix.
	byID := make(map[string]columnDef, len(allColumns))
	for _, def := range allColumns {
		byID[def.ID] = def
	}
	tr := model.Torrent{Name: "ubuntu.iso", Status: model.StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50}
	if got := byID[colIDName].cellText(tr); got != "ubuntu.iso" {
		t.Fatalf("name cell = %q, want %q", got, "ubuntu.iso")
	}
}

func TestRowBackgroundAlternating(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	// Even rows are contrast-adjusted (lightened on dark themes,
	// darkened on light themes); odd rows use the theme background.
	// Even and odd must differ, and both must be opaque.
	even := rowBackgroundColor(0)
	odd := rowBackgroundColor(1)
	er, eg, eb, ea := even.RGBA()
	or, og, ob, oa := odd.RGBA()
	if er == or && eg == og && eb == ob {
		t.Fatalf("even %v and odd %v should differ", even, odd)
	}
	if ea != 0xFFFF || oa != 0xFFFF {
		t.Fatalf("even alpha %d odd alpha %d, want opaque", ea, oa)
	}
}
