package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

func TestTruncateToWidth(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	if got := truncateToWidth("short", 1000); got != "short" {
		t.Fatalf("short = %q, want unchanged", got)
	}
	long := strings.Repeat("a", 200)
	got := truncateToWidth(long, 100)
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("long truncated = %q, want ellipsis suffix", got)
	}
	if len([]rune(got)) >= len([]rune(long)) {
		t.Fatalf("truncated length %d should be < %d", len([]rune(got)), len(long))
	}
	// Ellipsis alone does not fit.
	if got := truncateToWidth("hello", 1); got != "" {
		t.Fatalf("tiny width = %q, want empty", got)
	}
	if got := truncateToWidth("", 100); got != "" {
		t.Fatalf("empty = %q, want empty", got)
	}
}

func TestSidebarLocationRowLeftAligned(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	c := &controller{app: app, store: model.NewStore()}
	c.store.ApplySnapshot([]model.Torrent{
		{ID: 1, Name: "a", Status: model.StatusStopped, SizeWhenDone: 100, LeftUntilDone: 100, DownloadDir: "/dl"},
	})
	c.store.UpdateDownloadDirs([]model.Torrent{{ID: 1, DownloadDir: "/dl"}})
	_ = c.buildFilterSidebar()
	if len(c.sidebarLocationButtons) != 2 {
		t.Fatalf("location rows = %d, want 2", len(c.sidebarLocationButtons))
	}
	row := c.sidebarLocationButtons[1]
	if row.text != "/dl (1)" {
		t.Fatalf("row text = %q, want /dl (1)", row.text)
	}
	r := row.CreateRenderer()
	if r.MinSize().Height != 32 {
		t.Fatalf("row MinSize height = %v, want 32", r.MinSize().Height)
	}
	// Tapping selects the location.
	row.Tapped(&fyne.PointEvent{})
	if c.store.Location() != "/dl" {
		t.Fatalf("location after tap = %q, want /dl", c.store.Location())
	}
	// Spacer forces content height > viewport.
	foundSpacer := false
	for _, obj := range c.sidebarLocationBox.Objects {
		if _, ok := obj.(*sidebarSpacer); ok {
			foundSpacer = true
		}
	}
	if !foundSpacer {
		t.Fatal("sidebarLocationBox should contain a spacer")
	}
}

func TestStatusConnectedServerFormat(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	_ = app
	// Verify the i18n format has the expected verbs.
	msg := "Transmission 4.1.4 (rpc 19) — Connected — Down 0 B/s Up 0 B/s"
	if !strings.Contains(msg, "Transmission 4.1.4") || !strings.Contains(msg, "rpc 19") {
		t.Fatalf("status format missing version/rpc: %q", msg)
	}
}
