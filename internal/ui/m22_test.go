package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

func TestM22FileDirIconPair(t *testing.T) {
	collapsed := fileDirIcon(false)
	expanded := fileDirIcon(true)
	if collapsed == nil || expanded == nil {
		t.Fatal("dir icons should be non-nil")
	}
	if collapsed.Name() == expanded.Name() {
		t.Fatalf("collapsed and expanded icons should differ: %q", collapsed.Name())
	}
}

func TestM22FileTableCellWantedCheckAndPrioritySelect(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	var gotWanted *fileNode
	var gotWantedVal bool
	var gotPriority *fileNode
	var gotPriorityVal int
	cell := newFileTableCell(
		func(n *fileNode, wanted bool) { gotWanted, gotWantedVal = n, wanted },
		func(n *fileNode, priority int) { gotPriority, gotPriorityVal = n, priority },
	)
	cell.priorityHandler = true

	roots := buildFileNodes([]model.FileInfo{
		{Name: "a/file.txt", Length: 100, Wanted: true, Priority: 1},
	})
	file := findFileNode(roots, "a/file.txt")
	if file == nil || file.Index != 0 {
		t.Fatalf("file node = %+v, want Index 0", file)
	}

	// Wanted column: Check shown, mirroring the file; toggling it
	// reports the node and the new value.
	cell.set(file, 4)
	if !cell.check.Visible() || cell.label.Visible() || cell.priority.Visible() {
		t.Fatalf("wanted cell visibility: check=%v label=%v priority=%v", cell.check.Visible(), cell.label.Visible(), cell.priority.Visible())
	}
	if !cell.check.Checked {
		t.Fatal("wanted check should start checked for a wanted file")
	}
	cell.check.SetChecked(false)
	if gotWanted != file || gotWantedVal {
		t.Fatalf("onWanted = (%v, %v), want (file, false)", gotWanted, gotWantedVal)
	}

	// Priority column: Select shown, mirroring the file; changing it
	// reports the parsed priority.
	cell.set(file, 3)
	if !cell.priority.Visible() || cell.label.Visible() {
		t.Fatalf("priority cell visibility: priority=%v label=%v", cell.priority.Visible(), cell.label.Visible())
	}
	if cell.priority.Selected != priorityName(1) {
		t.Fatalf("priority select = %q, want %q", cell.priority.Selected, priorityName(1))
	}
	cell.priority.SetSelected(priorityName(-1))
	if gotPriority != file || gotPriorityVal != -1 {
		t.Fatalf("onPriority = (%v, %v), want (file, -1)", gotPriority, gotPriorityVal)
	}

	// Name column for a directory: theme icon shown, no arrow text.
	dir := findFileNode(roots, "a")
	cell.set(dir, 0)
	if !cell.icon.Visible() || !cell.label.Visible() {
		t.Fatal("dir name cell should show icon + label")
	}
	if cell.label.Text != "a (100 B)" {
		t.Fatalf("dir label = %q, want base name + size (icon carries expand state)", cell.label.Text)
	}
	// Name column for a file: no icon.
	cell.set(file, 0)
	if cell.icon.Visible() || cell.label.Text != "file.txt" {
		t.Fatalf("file name cell: icon=%v label=%q, want no icon and base name", cell.icon.Visible(), cell.label.Text)
	}
	// Other columns stay plain labels.
	cell.set(file, 1)
	if !cell.label.Visible() || cell.label.Text != "100 B" {
		t.Fatalf("size cell label = %q, want 100 B", cell.label.Text)
	}
}

func TestM22FileTableCellReadOnlyOnMobile(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	cell := newFileTableCell(nil, nil)
	roots := buildFileNodes([]model.FileInfo{
		{Name: "file.txt", Length: 100, Wanted: false, Priority: -1},
	})
	file := findFileNode(roots, "file.txt")
	cell.set(file, 4)
	if cell.check.Visible() || !cell.label.Visible() || cell.label.Text != "no" {
		t.Fatalf("read-only wanted cell: check=%v label=%q, want label no", cell.check.Visible(), cell.label.Text)
	}
	cell.set(file, 3)
	if cell.priority.Visible() || !cell.label.Visible() || cell.label.Text != priorityName(-1) {
		t.Fatalf("read-only priority cell: priority=%v label=%q, want %q", cell.priority.Visible(), cell.label.Text, priorityName(-1))
	}
}

func TestM22PriorityForName(t *testing.T) {
	if p, ok := priorityForName(priorityName(1)); !ok || p != 1 {
		t.Fatalf("priorityForName(high) = %v,%v", p, ok)
	}
	if p, ok := priorityForName(priorityName(-1)); !ok || p != -1 {
		t.Fatalf("priorityForName(low) = %v,%v", p, ok)
	}
	if _, ok := priorityForName("bogus"); ok {
		t.Fatal("priorityForName(bogus) should not match")
	}
}
