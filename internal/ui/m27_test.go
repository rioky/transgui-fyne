package ui

import (
	"errors"
	"fmt"
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

// A poll error (connection dropped) must drop the previous server's
// cached torrents, selection and details, and reset server metadata,
// instead of leaving stale data on screen until a reconnect.
func TestM27OnPollErrorClearsCachedState(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{
		app:             app,
		store:           model.NewStore(),
		selectedRows:    make(map[int]bool),
		anchorRow:       -1,
		selectedRow:     -1,
		statusLabel:     widget.NewLabel("connected"),
		freeSpaceLabel:  widget.NewLabel("Free space: 12 GB"),
		detailsStatus:   widget.NewLabel("Loaded: 1 peers"),
		generalLabel:    widget.NewLabel("old torrent"),
		isMobile:        false,
		mobileConnected: true,
		mobileFreeSpace: "12 GB",
	}
	// Populate everything a poll of a live server would have left.
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "old-torrent", Status: model.StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50, DownloadDir: "/old/dl"},
	})
	c.store.UpdateDownloadDirs([]model.Torrent{{ID: 1, DownloadDir: "/old/dl"}})
	c.store.SetFilter(model.FilterDownloading)
	c.store.SetLocation("/old/dl")
	c.store.SetQuery("old")
	c.selectedID = 1
	c.selectedRow = 0
	c.hasSelection = true
	c.selectedRows = map[int]bool{0: true}
	c.anchorRow = 0
	c.detailPeers = []model.Peer{{Address: "1.2.3.4"}}
	c.detailTrackers = []model.Tracker{{AnnounceURL: "https://tracker.example"}}
	c.detailGeneral = &model.GeneralInfo{ID: 1, DownloadDir: "/old/dl"}
	c.detailFiles = &model.TorrentFiles{ID: 1, DownloadDir: "/old/dl"}
	c.selectedFilePath = "file.iso"
	c.serverVersion = "4.1.4"
	c.serverRPCVersion = 19
	c.serverDownloadDir = "/old/dl"
	c.locationFetchFailed = true
	c.pollCount = 3

	err := errors.New("connection refused")
	c.onPollError(err)

	if c.store.Len() != 0 || c.store.ViewLen() != 0 {
		t.Fatalf("store after poll error: Len=%d ViewLen=%d, want 0/0", c.store.Len(), c.store.ViewLen())
	}
	if c.store.Filter() != model.FilterAll || c.store.Location() != "" || c.store.Query() != "" || c.store.DownloadDirsKnown() {
		t.Fatalf("filters after poll error: %v %q %q known=%v, want All/\"\"/\"\"/false",
			c.store.Filter(), c.store.Location(), c.store.Query(), c.store.DownloadDirsKnown())
	}
	if c.hasSelection || c.selectedID != 0 || c.selectedRow != -1 || len(c.selectedRows) != 0 || c.anchorRow != -1 {
		t.Fatalf("selection after poll error: has=%v id=%d row=%d rows=%v anchor=%d, want cleared",
			c.hasSelection, c.selectedID, c.selectedRow, c.selectedRows, c.anchorRow)
	}
	if c.detailPeers != nil || c.detailTrackers != nil || c.detailGeneral != nil || c.detailFiles != nil || c.selectedFilePath != "" {
		t.Fatal("details after poll error should be cleared")
	}
	if c.detailsStatus.Text != i18n.T(i18n.KeyLabelNoTorrentSelected) || c.generalLabel.Text != i18n.T(i18n.KeyLabelNoTorrentSelected) {
		t.Fatalf("details labels after poll error: %q / %q, want no-torrent placeholder",
			c.detailsStatus.Text, c.generalLabel.Text)
	}
	if c.serverVersion != "" || c.serverRPCVersion != 0 || c.serverDownloadDir != "" || c.locationFetchFailed || c.pollCount != 0 {
		t.Fatalf("server metadata after poll error: %q %d %q failed=%v polls=%d, want cleared",
			c.serverVersion, c.serverRPCVersion, c.serverDownloadDir, c.locationFetchFailed, c.pollCount)
	}
	if c.mobileConnected || c.mobileFreeSpace != "" {
		t.Fatalf("mobile state after poll error: connected=%v free=%q, want false/\"\"", c.mobileConnected, c.mobileFreeSpace)
	}
	if want := fmt.Sprintf(i18n.T(i18n.KeyStatusDisconnected), err); c.statusLabel.Text != want {
		t.Fatalf("status after poll error = %q, want %q", c.statusLabel.Text, want)
	}
	if c.freeSpaceLabel.Text != i18n.T(i18n.KeyLabelFreeSpaceUnavailable) {
		t.Fatalf("free space after poll error = %q, want %q", c.freeSpaceLabel.Text, i18n.T(i18n.KeyLabelFreeSpaceUnavailable))
	}

	// A second failed poll is idempotent: still empty, status updates.
	err2 := errors.New("timeout")
	c.onPollError(err2)
	if c.store.Len() != 0 || c.hasSelection || c.detailGeneral != nil {
		t.Fatal("second poll error should keep the store empty and selection cleared")
	}
	if want := fmt.Sprintf(i18n.T(i18n.KeyStatusDisconnected), err2); c.statusLabel.Text != want {
		t.Fatalf("status after second poll error = %q, want %q", c.statusLabel.Text, want)
	}
}

func TestM27OnPollErrorMobileStatusLine(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{
		app:             app,
		store:           model.NewStore(),
		statusLabel:     widget.NewLabel("connected"),
		isMobile:        true,
		mobileConnected: true,
		mobileFreeSpace: "12 GB",
	}
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "old-torrent", Status: model.StatusDownloading},
	})

	c.onPollError(errors.New("connection refused"))

	if c.store.Len() != 0 || c.store.ViewLen() != 0 {
		t.Fatalf("mobile store after poll error: Len=%d ViewLen=%d, want 0/0", c.store.Len(), c.store.ViewLen())
	}
	if c.mobileConnected || c.mobileFreeSpace != "" {
		t.Fatalf("mobile state after poll error: connected=%v free=%q, want false/\"\"", c.mobileConnected, c.mobileFreeSpace)
	}
	if want := mobileStatusLine(false, 0, 0, ""); c.statusLabel.Text != want {
		t.Fatalf("mobile status after poll error = %q, want %q", c.statusLabel.Text, want)
	}
}
