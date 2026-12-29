package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

// TestSidebarLocationsNotRebuiltWhenUnchanged checks the poll
// refresh only rebuilds the location button list when its
// signature (dirs, counts, current location, server dir)
// actually changed, instead of tearing down and recreating
// every row widget on every poll.
func TestSidebarLocationsNotRebuiltWhenUnchanged(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "a", DownloadDir: "/dl/a"},
		{ID: 2, Name: "b", DownloadDir: "/dl/b"},
	})
	c.store.UpdateDownloadDirs([]model.Torrent{{ID: 1, DownloadDir: "/dl/a"}, {ID: 2, DownloadDir: "/dl/b"}})
	_ = c.buildFilterSidebar()
	if len(c.sidebarLocationBox.Objects) == 0 {
		t.Fatal("sidebarLocationBox empty after build")
	}
	first := c.sidebarLocationBox.Objects[0]
	c.rebuildSidebarLocations()
	if c.sidebarLocationBox.Objects[0] != first {
		t.Fatal("locations rebuilt despite unchanged signature")
	}
	// A count change must rebuild.
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "a", DownloadDir: "/dl/a"},
		{ID: 2, Name: "b", DownloadDir: "/dl/b"},
		{ID: 3, Name: "c", DownloadDir: "/dl/a"},
	})
	c.rebuildSidebarLocations()
	if c.sidebarLocationBox.Objects[0] == first {
		t.Fatal("locations not rebuilt after count change")
	}
	// Changing the selected location (highlight) must rebuild too.
	c.store.SetLocation("/dl/a")
	c.rebuildSidebarLocations()
	if c.sidebarLocationBox.Objects[0] == first {
		t.Fatal("locations not rebuilt after location change")
	}
}

// TestDetailsTabTracking checks switching tabs updates
// c.detailsTab (driving which table refreshPeersTrackers
// re-lays out each poll) and that the General tab is the
// default.
func TestDetailsTabTracking(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	_ = c.buildDetailsPane()
	if c.detailsTabs == nil || len(c.detailsTabs.Items) != 5 {
		t.Fatalf("detailsTabs = %v, want 5 items", c.detailsTabs)
	}
	if c.detailsTab != 0 {
		t.Fatalf("initial detailsTab = %d, want 0 (General)", c.detailsTab)
	}
	// Tab order: 0 General, 1 Settings, 2 Peers, 3 Files, 4 Trackers.
	c.detailsTabs.Select(c.detailsTabs.Items[1])
	if c.detailsTab != 1 {
		t.Fatalf("after selecting Settings detailsTab = %d, want 1", c.detailsTab)
	}
	c.detailsTabs.Select(c.detailsTabs.Items[2])
	if c.detailsTab != 2 {
		t.Fatalf("after selecting Peers detailsTab = %d, want 2", c.detailsTab)
	}
	c.detailsTabs.Select(c.detailsTabs.Items[4])
	if c.detailsTab != 4 {
		t.Fatalf("after selecting Trackers detailsTab = %d, want 4", c.detailsTab)
	}
	c.detailsTabs.Select(c.detailsTabs.Items[0])
	if c.detailsTab != 0 {
		t.Fatalf("after selecting General detailsTab = %d, want 0", c.detailsTab)
	}
}
