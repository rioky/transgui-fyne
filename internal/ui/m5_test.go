package ui

import (
	"testing"

	"fyne.io/fyne/v2"

	"transgui-fyne/internal/model"
)

func TestParseVisibleColumnsDefaultAll(t *testing.T) {
	got := parseVisibleColumns("")
	// M7: empty pref returns only the default-visible (original eight)
	// columns; the extra columns are hidden by default.
	if len(got) != len(defaultVisibleColumns) {
		t.Fatalf("empty pref: got %v, want default %v", got, defaultVisibleColumns)
	}
	if got[0] != colIDName {
		t.Fatalf("first column = %q, want name", got[0])
	}
	for _, id := range got {
		if !isDefaultVisibleColumn(id) {
			t.Fatalf("non-default column %q in default set %v", id, got)
		}
	}
	if len(allColumns) != 21 {
		t.Fatalf("allColumns = %d, want 21 (8 original + 13 M7)", len(allColumns))
	}
}

func TestParseVisibleColumnsSubset(t *testing.T) {
	got := parseVisibleColumns("size,name,unknown,down,down")
	// Canonical order, deduplicated, unknown dropped, name forced.
	want := []string{colIDName, colIDDown, colIDSize}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	// Name forced even when omitted.
	got = parseVisibleColumns("status")
	if len(got) != 2 || got[0] != colIDName || got[1] != colIDStatus {
		t.Fatalf("name-only omitted: got %v", got)
	}
}

func TestEncodeVisibleColumns(t *testing.T) {
	if got := encodeVisibleColumns([]string{colIDSize, colIDName}); got != "name,size" {
		t.Fatalf("encode = %q, want name,size", got)
	}
	if got := encodeVisibleColumns([]string{}); got != "name" {
		t.Fatalf("encode empty = %q, want name", got)
	}
	// Round-trip.
	enc := encodeVisibleColumns([]string{colIDETA, colIDStatus})
	if got := parseVisibleColumns(enc); len(got) != 3 || got[0] != colIDName || got[1] != colIDStatus || got[2] != colIDETA {
		t.Fatalf("round-trip parse(%q) = %v", enc, got)
	}
}

func TestColumnDefsForVisible(t *testing.T) {
	defs := columnDefsForVisible([]string{colIDSize})
	if len(defs) != 2 || defs[0].ID != colIDName || defs[1].ID != colIDSize {
		t.Fatalf("defs = %v, want name+size", defs)
	}
	if defs[1].Title() != "Size" {
		t.Fatalf("size title = %q", defs[2].Title())
	}
	// All defs have a cellText function that does not panic on a zero torrent.
	for _, def := range allColumns {
		_ = def.cellText(model.Torrent{})
	}
}

func TestFilterOptionsAndParsing(t *testing.T) {
	counts := map[model.Filter]int{
		model.FilterAll: 1745, model.FilterActive: 4, model.FilterChecking: 2,
		model.FilterDownloading: 1, model.FilterCompleted: 3,
		model.FilterStopped: 1738, model.FilterError: 0,
		model.FilterCheckWait: 1, model.FilterDownloadWait: 2, model.FilterSeedingWait: 0,
	}
	opts := filterOptions(counts)
	if opts[0] != "All (1745)" || opts[1] != "Active (4)" ||
		opts[2] != "Checking (2)" || opts[5] != "Stopped (1738)" {
		t.Fatalf("filterOptions = %v", opts)
	}
	if got := filterForOption("Checking (2)"); got != model.FilterChecking {
		t.Fatalf("filterForOption checking = %v", got)
	}
	if got := filterForOption("Downloading (1)"); got != model.FilterDownloading {
		t.Fatalf("filterForOption counted = %v", got)
	}
	if got := filterForOption("All"); got != model.FilterAll {
		t.Fatalf("filterForOption plain = %v", got)
	}
	if got := filterForOption("Stopped (1738)"); got != model.FilterStopped {
		t.Fatalf("filterForOption stopped = %v", got)
	}
	// Wait queues are separate options, parsed back by status name.
	if len(opts) != 10 {
		t.Fatalf("filterOptions len = %d, want 10 (incl. 3 wait queues)", len(opts))
	}
	if got := filterForOption("check_wait (1)"); got != model.FilterCheckWait {
		t.Fatalf("filterForOption check_wait = %v", got)
	}
	if got := filterForOption("download_wait (2)"); got != model.FilterDownloadWait {
		t.Fatalf("filterForOption download_wait = %v", got)
	}
	if got := filterForOption("seeding_wait (0)"); got != model.FilterSeedingWait {
		t.Fatalf("filterForOption seeding_wait = %v", got)
	}
}

func TestLocationOptionsAndParsing(t *testing.T) {
	counts := []model.LocationCount{
		{Dir: "", Count: 2},
		{Dir: "/data", Count: 10},
	}
	if opts := locationOptions(counts, false); len(opts) != 1 || opts[0] != "All locations" {
		t.Fatalf("unknown locations opts = %v", opts)
	}
	opts := locationOptions(counts, true)
	if len(opts) != 3 || opts[1] != "Unknown (2)" || opts[2] != "/data (10)" {
		t.Fatalf("known location opts = %v", opts)
	}
	if got := locationFromOption("All locations"); got != "" {
		t.Fatalf("all -> %q", got)
	}
	if got := locationFromOption("Unknown (2)"); got != model.LocationUnknown {
		t.Fatalf("unknown -> %q", got)
	}
	if got := locationFromOption("/data (10)"); got != "/data" {
		t.Fatalf("/data -> %q", got)
	}
	// Directory containing " (" in the name: lastIndex strips the count.
	if got := locationFromOption("/data (old) (5)"); got != "/data (old)" {
		t.Fatalf("paren dir -> %q", got)
	}
}

func TestNormalizeThemeVariant(t *testing.T) {
	if normalizeThemeVariant("light") != themeVariantLight {
		t.Fatal("light should stay light")
	}
	if normalizeThemeVariant("dark") != themeVariantDark {
		t.Fatal("dark should stay dark")
	}
	if normalizeThemeVariant("") != themeVariantDark {
		t.Fatal("empty should default dark")
	}
	if normalizeThemeVariant("bogus") != themeVariantDark {
		t.Fatal("bogus should default dark")
	}
}

func TestFormDialogSize(t *testing.T) {
	if got := formDialogSize(false, fyne.NewSize(1200, 800)); got != fyne.NewSize(480, 320) {
		t.Fatalf("desktop dialog size = %v, want 480x320", got)
	}
	if got := formDialogSize(true, fyne.NewSize(400, 800)); got != fyne.NewSize(360, 720) {
		t.Fatalf("mobile dialog size = %v, want 360x720 (90%%)", got)
	}
	if got := formDialogSize(true, fyne.NewSize(0, 0)); got != fyne.NewSize(480, 320) {
		t.Fatalf("mobile unknown size = %v, want fallback 480x320", got)
	}
}

func TestColumnCellText(t *testing.T) {
	byID := make(map[string]columnDef, len(allColumns))
	for _, def := range allColumns {
		byID[def.ID] = def
	}
	tr := model.Torrent{
		Name: "ubuntu.iso", Status: model.StatusDownloading,
		SizeWhenDone: 1000, LeftUntilDone: 500, TotalSize: 1000,
		Seeders: 3, Leechers: 2, ETA: 60,
	}
	// Name cell is the bare name; the status icon is drawn in the
	// cell's fixed-width icon slot instead of inline.
	if got := byID[colIDName].cellText(tr); got != "ubuntu.iso" {
		t.Fatalf("name cell = %q, want %q", got, "ubuntu.iso")
	}
	if got := byID[colIDStatus].cellText(tr); got != "downloading" {
		t.Fatalf("status cell = %q", got)
	}
	if got := byID[colIDProgress].cellText(tr); got != "50.0%" {
		t.Fatalf("progress cell = %q", got)
	}
	if got := byID[colIDSeedsPeers].cellText(tr); got != "3/2" {
		t.Fatalf("seeds/peers cell = %q", got)
	}
	if got := byID[colIDETA].cellText(tr); got != "1m 0s" {
		t.Fatalf("eta cell = %q", got)
	}
}
