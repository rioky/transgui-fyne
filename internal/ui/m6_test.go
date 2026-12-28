package ui

import (
	"testing"

	"transgui-fyne/internal/model"
)

func TestIsCompletionTransition(t *testing.T) {
	dl := model.Torrent{ID: 1, Status: model.StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50}
	seed := model.Torrent{ID: 1, Status: model.StatusSeeding, SizeWhenDone: 100, LeftUntilDone: 0}
	if !isCompletionTransition(dl, seed, true) {
		t.Fatal("downloading -> seeding should complete")
	}
	seedWait := model.Torrent{ID: 1, Status: model.StatusSeedingWait, SizeWhenDone: 100, LeftUntilDone: 0}
	if !isCompletionTransition(dl, seedWait, true) {
		t.Fatal("downloading -> seeding_wait should complete")
	}
	// Still downloading: no completion.
	if isCompletionTransition(dl, dl, true) {
		t.Fatal("downloading -> downloading should not complete")
	}
	// Already seeding previously: no repeat notification.
	if isCompletionTransition(seed, seed, true) {
		t.Fatal("seeding -> seeding should not complete again")
	}
	// First poll (unseen): no notification even if already seeding.
	if isCompletionTransition(dl, seed, false) {
		t.Fatal("unseen torrent should not complete")
	}
	// Progress 100% while still downloading counts.
	done := model.Torrent{ID: 1, Status: model.StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 0}
	if !isCompletionTransition(dl, done, true) {
		t.Fatal("100% progress should complete")
	}
	// Already complete in prev (brief downloading blip at daemon
	// startup, resume check) then seeding: no completion.
	if isCompletionTransition(done, seed, true) {
		t.Fatal("downloading at 100% -> seeding should not complete")
	}
}

func TestCompletedTorrents(t *testing.T) {
	prev := map[int64]model.Torrent{
		1: {ID: 1, Status: model.StatusDownloading},
		2: {ID: 2, Status: model.StatusStopped},
	}
	next := []model.Torrent{
		{ID: 1, Status: model.StatusSeeding, SizeWhenDone: 100, LeftUntilDone: 0},
		{ID: 2, Status: model.StatusSeeding, SizeWhenDone: 100, LeftUntilDone: 0},
		{ID: 3, Status: model.StatusSeeding, SizeWhenDone: 100, LeftUntilDone: 0}, // newly seen
	}
	got := completedTorrents(next, prev)
	if len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("completed = %v, want only id 1", got)
	}
}

func TestVersion(t *testing.T) {
	if Version != "0.2.0" {
		t.Fatalf("Version = %q, want 0.2.0", Version)
	}
}
