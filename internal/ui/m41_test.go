package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

// TestFileProgressBarMatchesGrid checks the file table Progress
// column (Downloaded/Size) draws the same bar as the main grid
// and peer Progress, and that switching to another column clears
// it. Directory progress aggregates the files under it.
func TestFileProgressBarMatchesGrid(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	roots := buildFileNodes([]model.FileInfo{
		{Name: "a/b.txt", Length: 100, BytesCompleted: 50},
		{Name: "a/c.txt", Length: 100, BytesCompleted: 100},
		{Name: "half.txt", Length: 100, BytesCompleted: 50},
	})
	dir := roots[0] // "a", sorted before files
	if !dir.IsDir || dir.Path != "a" {
		t.Fatalf("first root = %+v, want dir a", dir)
	}
	if p, ok := fileProgress(dir); !ok || p != 0.75 {
		t.Fatalf("dir progress = %v,%v, want 0.75,true", p, ok)
	}
	file := findFileNode(roots, "half.txt")
	if file == nil {
		t.Fatal("half.txt not found")
	}

	cell := newFileTableCell(nil, nil)
	cell.Resize(fyne.NewSize(100, 32))
	cell.set(file, 2)
	if !cell.showProgress || cell.progress != 0.5 {
		t.Fatalf("showProgress=%v progress=%v, want true/0.5", cell.showProgress, cell.progress)
	}
	if cell.progressTrack.Size().Width != 96 || cell.progressFill.Size().Width != 48 {
		t.Fatalf("track/fill widths = %v/%v, want 96/48 (100px cell, 2px inset)",
			cell.progressTrack.Size(), cell.progressFill.Size())
	}
	if cell.label.Text+cell.label2.Text != "50.0%" {
		t.Fatalf("split parts = %q + %q, want 50.0%%", cell.label.Text, cell.label2.Text)
	}
	if got := cell.label.Position().X + (cell.label.Size().Width+cell.label2.Size().Width)/2; got < 49.99 || got > 50.01 {
		t.Fatalf("percent centre = %v, want 50 (cell centre)", got)
	}
	if !sameColor(cell.label.Color, progressFillTextColor()) || !sameColor(cell.label2.Color, headerTextColor()) {
		t.Fatalf("split colours = %v/%v, want fill/foreground", cell.label.Color, cell.label2.Color)
	}
	// Switching to the Size column hides the bar and the second text.
	cell.set(file, 1)
	if cell.showProgress || cell.progressTrack.Size().Width != 0 || cell.progressFill.Size().Width != 0 {
		t.Fatalf("size cell: showProgress=%v track/fill=%v/%v, want false/0/0",
			cell.showProgress, cell.progressTrack.Size(), cell.progressFill.Size())
	}
	if cell.label2.Visible() || cell.label2.Text != "" {
		t.Fatalf("size cell: second visible=%v text=%q, want hidden/empty", cell.label2.Visible(), cell.label2.Text)
	}
}
