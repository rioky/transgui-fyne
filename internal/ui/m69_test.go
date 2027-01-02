package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

// TestDownloadDirColumnSortable checks the Download dir header
// sorts (first tap: ascending, second: descending) and that the
// mobile sort label round-trips through sortFieldFor.
func TestDownloadDirColumnSortable(t *testing.T) {
	field, ok := sortFieldForColumn(colIDDownloadDir)
	if !ok || field != model.SortByDownloadDir {
		t.Fatalf("sortFieldForColumn(downloadDir) = %v, %v; want SortByDownloadDir, true", field, ok)
	}
	if got := sortFieldFor(sortFieldLabel(model.SortByDownloadDir)); got != model.SortByDownloadDir {
		t.Fatalf("sort label round-trip = %v, want SortByDownloadDir", got)
	}
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore(), columnWidths: map[string]int{}}
	h := newHeaderCell(c)
	h.setHeader(colIDDownloadDir, 0, "Download dir", true)
	h.sortButton.Tapped(&fyne.PointEvent{})
	if c.store.SortField() != model.SortByDownloadDir || c.store.SortDesc() {
		t.Fatalf("first tap: field=%v desc=%v, want SortByDownloadDir ascending", c.store.SortField(), c.store.SortDesc())
	}
	h.sortButton.Tapped(&fyne.PointEvent{})
	if !c.store.SortDesc() {
		t.Fatal("second tap should sort descending")
	}
}
