package ui

import (
	"encoding/json"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

// TestM67LocationTreeMultipleRoots checks buildLocationTree gives
// one root per top directory below the filesystem root, subtree
// counts, and Windows drive paths (C:\...) as a single root.
func TestM67LocationTreeMultipleRoots(t *testing.T) {
	roots := buildLocationTree([]model.LocationCount{
		{Dir: "/data", Count: 1},
		{Dir: "/data/Torrents", Count: 2},
		{Dir: "/data/Torrents/Anime", Count: 3},
		{Dir: "/mnt/nas/Movies", Count: 1},
		{Dir: "", Count: 4},
	})
	if len(roots) != 2 {
		t.Fatalf("roots = %d, want 2: %+v", len(roots), roots)
	}
	if roots[0].label != "data" || roots[0].path != "/data" || roots[0].count != 6 {
		t.Fatalf("root[0] = %+v, want /data subtree 6", roots[0])
	}
	if roots[1].label != "mnt" || roots[1].path != "/mnt" || roots[1].count != 1 {
		t.Fatalf("root[1] = %+v, want /mnt subtree 1", roots[1])
	}
	data := roots[0]
	if len(data.children) != 1 || data.children[0].label != "Torrents" || data.children[0].count != 5 {
		t.Fatalf("data children = %+v, want Torrents subtree 5", data.children)
	}
	torrents := data.children[0]
	if len(torrents.children) != 1 || torrents.children[0].label != "Anime" ||
		torrents.children[0].ownCount != 3 || torrents.children[0].count != 3 {
		t.Fatalf("Torrents children = %+v, want Anime own/subtree 3", torrents.children)
	}
	if data.ownCount != 1 {
		t.Fatalf("data ownCount = %d, want 1 (only exact /data torrents)", data.ownCount)
	}
	win := buildLocationTree([]model.LocationCount{{Dir: `C:\Users\dl`, Count: 2}})
	if len(win) != 1 || win[0].label != "Users" || win[0].path != "C:/Users" {
		t.Fatalf("windows roots = %+v, want Users at C:/Users", win)
	}
	if len(win[0].children) != 1 || win[0].children[0].path != "C:/Users/dl" {
		t.Fatalf("windows children = %+v, want dl at C:/Users/dl", win[0].children)
	}
}

func TestM67SidebarLocationsTree(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	defer i18n.SetLanguage(i18n.LangEnglish)
	i18n.SetLanguage(i18n.LangEnglish)
	c := &controller{app: app, store: model.NewStore()}
	mk := func(id int64, dir string) model.Torrent {
		return model.Torrent{ID: id, Name: "t", Status: model.StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50, DownloadDir: dir}
	}
	torrents := []model.Torrent{
		mk(1, "/data"), mk(2, "/data/Torrents"), mk(3, "/data/Torrents"),
		mk(4, "/data/Torrents/Anime"), mk(5, "/data/Torrents/Anime"), mk(6, "/data/Torrents/Anime"),
		mk(7, "/mnt/nas/Movies"), mk(8, ""),
	}
	c.store.ApplySnapshot(torrents)
	c.store.UpdateDownloadDirs(torrents)
	c.locationsTree = true
	c.locationTreeCollapsed = map[string]bool{}
	_ = c.buildFilterSidebar()
	got := c.sidebarLocationButtonTexts()
	want := []string{
		"All locations", "Unknown (1)", "data (6)", "Torrents (5)", "Anime (3)", "mnt (1)", "nas (1)", "Movies (1)",
	}
	if len(got) != len(want) {
		t.Fatalf("tree texts = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("tree texts = %v, want %v", got, want)
		}
	}
	// Arrow tap collapses /data and persists the collapsed path.
	c.sidebarLocationButtons[2].Tapped(&fyne.PointEvent{Position: fyne.NewPos(4, 10)})
	if !c.locationTreeCollapsed["/data"] {
		t.Fatalf("collapsed = %v, want /data collapsed", c.locationTreeCollapsed)
	}
	var saved map[string]bool
	if err := json.Unmarshal([]byte(app.Preferences().String(prefLocationTreeCollapsed)), &saved); err != nil || !saved["/data"] {
		t.Fatalf("saved collapsed pref = %q (%v), want /data", app.Preferences().String(prefLocationTreeCollapsed), err)
	}
	if got := c.sidebarLocationButtonTexts(); len(got) != 6 || got[2] != "data (6)" || got[3] != "mnt (1)" || got[4] != "nas (1)" {
		t.Fatalf("after collapse texts = %v, want All/Unknown/data/mnt/nas/Movies", got)
	}
	// Expand again, then a body tap on Torrents filters by prefix.
	c.sidebarLocationButtons[2].Tapped(&fyne.PointEvent{Position: fyne.NewPos(4, 10)})
	c.sidebarLocationButtons[3].Tapped(&fyne.PointEvent{Position: fyne.NewPos(100, 10)})
	if c.store.Location() != "/data/Torrents" || !c.store.LocationPrefix() {
		t.Fatalf("after Torrents tap: loc=%q prefix=%v, want /data/Torrents prefix", c.store.Location(), c.store.LocationPrefix())
	}
	if got := c.store.ViewLen(); got != 5 {
		t.Fatalf("prefix view = %d torrents, want 5 (Torrents + Anime)", got)
	}
}
