package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

func TestM30FreshCompletionsSuppressesResumeBlip(t *testing.T) {
	seed := model.Torrent{ID: 1, Status: model.StatusSeeding, SizeWhenDone: 100, LeftUntilDone: 0}
	blip := model.Torrent{ID: 1, Status: model.StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 1} // 99%
	dl := model.Torrent{ID: 1, Status: model.StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50}
	var seen map[int64]bool

	// First poll: already seeding, never notifies.
	_, seen = freshCompletions(nil, []model.Torrent{seed}, seen)
	// Daemon-start blip: downloading at 99% then seeding again.
	// The mark survives (progress >= 0.99), so no repeat notification.
	prev := map[int64]model.Torrent{1: seed}
	fresh, seen := freshCompletions(completedTorrents([]model.Torrent{blip}, prev), []model.Torrent{blip}, seen)
	if len(fresh) != 0 {
		t.Fatalf("blip: fresh = %v, want none", fresh)
	}
	fresh, seen = freshCompletions(completedTorrents([]model.Torrent{seed}, map[int64]model.Torrent{1: blip}), []model.Torrent{seed}, seen)
	if len(fresh) != 0 {
		t.Fatalf("blip -> seeding: fresh = %v, want none", fresh)
	}
	// Genuine re-download (progress well below 99%) clears the mark,
	// and the next finish notifies again.
	_, seen = freshCompletions(nil, []model.Torrent{dl}, seen)
	fresh, seen = freshCompletions(completedTorrents([]model.Torrent{seed}, map[int64]model.Torrent{1: dl}), []model.Torrent{seed}, seen)
	if len(fresh) != 1 || fresh[0].ID != 1 {
		t.Fatalf("re-download -> seeding: fresh = %v, want only id 1", fresh)
	}
	_ = seen
}

func TestM30ColumnDraggedPersistsPreference(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, columnWidths: map[string]int{}}
	h := newHeaderCell(c)
	h.setHeader(colIDSize, 1, "Size", true)
	h.grip.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(50, 0)})
	if got := app.Preferences().String(prefColumnWidths); got != "size:160" {
		t.Fatalf("pref after Dragged = %q, want %q", got, "size:160")
	}
	h.grip.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-30, 0)})
	if got := app.Preferences().String(prefColumnWidths); got != "size:130" {
		t.Fatalf("pref after second Dragged = %q, want %q", got, "size:130")
	}
	h.grip.DragEnd()
	if got := app.Preferences().String(prefColumnWidths); got != "size:130" {
		t.Fatalf("pref after DragEnd = %q, want %q", got, "size:130")
	}
}
