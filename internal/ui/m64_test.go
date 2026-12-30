package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"transgui-fyne/internal/i18n"
)

// TestM64SingleLineComment checks a comment with embedded line
// breaks is collapsed to one line in the Torrent grid, and an empty
// comment shows "-" like the other fields.
func TestM64SingleLineComment(t *testing.T) {
	if got := singleLineComment("line one\nline two\r\n  line\tthree  "); got != "line one line two line three" {
		t.Fatalf("singleLineComment = %q, want collapsed single line", got)
	}
	if got := singleLineComment("  \n\t "); got != "" {
		t.Fatalf("singleLineComment(blank) = %q, want empty", got)
	}

	app := test.NewApp()
	defer app.Quit()
	defer i18n.SetLanguage(i18n.LangEnglish)
	i18n.SetLanguage(i18n.LangEnglish)

	g := sampleGeneralInfo()
	g.Comment = "first line\nsecond line"
	pairs := torrentPairs(g)
	last := pairs[len(pairs)-1]
	if last.label != i18n.T(i18n.KeyGenComment) || last.value != "first line second line" {
		t.Fatalf("comment pair = %+v, want collapsed single-line value", last)
	}

	g.Comment = "  \n "
	pairs = torrentPairs(g)
	last = pairs[len(pairs)-1]
	if last.value != "" {
		t.Fatalf("empty comment pair value = %q, want empty (grid shows -)", last.value)
	}
}
