package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// TestM64SingleLineComment checks a comment with embedded line
// breaks renders on one line, and an empty comment reserves no row.
func TestM64SingleLineComment(t *testing.T) {
	if got := singleLineComment("line one\nline two\r\n  line\tthree  "); got != "line one line two line three" {
		t.Fatalf("singleLineComment = %q, want collapsed single line", got)
	}
	if got := singleLineComment("  \n\t "); got != "" {
		t.Fatalf("singleLineComment(blank) = %q, want empty", got)
	}

	app := test.NewApp()
	defer app.Quit()
	g := sampleGeneralInfo()
	g.Comment = "first line\nsecond line"
	v := buildGeneralView(nil, g)
	box, ok := v.(*fyne.Container)
	if !ok || len(box.Objects) == 0 {
		t.Fatalf("buildGeneralView = %T, want *fyne.Container with objects", v)
	}
	row, ok := box.Objects[len(box.Objects)-1].(*fyne.Container)
	if !ok || len(row.Objects) != 2 {
		t.Fatalf("comment row = %T, want label + value", box.Objects[len(box.Objects)-1])
	}
	lbl, ok := row.Objects[1].(*widget.Label)
	if !ok {
		t.Fatalf("plain comment value = %T, want *widget.Label", row.Objects[1])
	}
	if lbl.Text != "first line second line" {
		t.Fatalf("comment text = %q, want newline collapsed to a space", lbl.Text)
	}
	if lbl.Truncation != fyne.TextTruncateEllipsis {
		t.Fatalf("comment Truncation = %v, want ellipsis (single line)", lbl.Truncation)
	}

	// Empty comment: no comment row (the torrent grid is last).
	g.Comment = "  \n "
	v = buildGeneralView(nil, g)
	box, ok = v.(*fyne.Container)
	if !ok || len(box.Objects) == 0 {
		t.Fatalf("buildGeneralView(empty comment) = %T", v)
	}
	if len(box.Objects) != 4 {
		t.Fatalf("buildGeneralView(empty comment) objects = %d, want 4 (no comment row)", len(box.Objects))
	}
}
