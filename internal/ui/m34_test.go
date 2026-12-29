package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"transgui-fyne/internal/model"
)

// Peer Down/Up follow the torrent grid: rateToPeer is the peer→us
// flow (sums to rateDownload) and rateToClient the us→peer flow
// (sums to rateUpload), despite the field names.
func TestPeerCellTextDownUpFollowGrid(t *testing.T) {
	p := model.Peer{RateToPeer: 1024 * 1024, RateToClient: 512 * 1024}
	if got := peerCellText(p, 4); got != "1.0 MiB/s" {
		t.Fatalf("peer Down = %q, want %q (rateToPeer)", got, "1.0 MiB/s")
	}
	if got := peerCellText(p, 5); got != "512.0 KiB/s" {
		t.Fatalf("peer Up = %q, want %q (rateToClient)", got, "512.0 KiB/s")
	}
}

// TestPeerProgressBarMatchesGrid checks the peer Progress cell draws
// the same bar as the main grid: track/fill rects, centred percent
// split at the fill edge, repositioned by setProgress alone (the
// UpdateCell path, after Fyne has already laid the cell out).
func TestPeerProgressBarMatchesGrid(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	cell := newDetailCell(func() int { return 32 })
	cell.Resize(fyne.NewSize(100, 32))

	cell.setProgress(0.5)
	if cell.progressTrack.Size().Width != 96 || cell.progressFill.Size().Width != 48 {
		t.Fatalf("track/fill widths = %v/%v, want 96/48 (100px cell, 2px inset)",
			cell.progressTrack.Size(), cell.progressFill.Size())
	}
	if cell.textObj.Text+cell.text2.Text != "50.0%" {
		t.Fatalf("split parts = %q + %q, want 50.0%%", cell.textObj.Text, cell.text2.Text)
	}
	if got := cell.textObj.Position().X + (cell.textObj.Size().Width+cell.text2.Size().Width)/2; got < 49.99 || got > 50.01 {
		t.Fatalf("percent centre = %v, want 50 (cell centre)", got)
	}
	if !sameColor(cell.textObj.Color, progressFillTextColor()) || !sameColor(cell.text2.Color, headerTextColor()) {
		t.Fatalf("split colours = %v/%v, want fill/foreground", cell.textObj.Color, cell.text2.Color)
	}
	// At 100% the percent is one fill-coloured centred text, and
	// the second text is really gone (not just resized to 0x0).
	cell.setProgress(1)
	if cell.textObj.Text != "100.0%" || cell.text2.Size().Width != 0 || !sameColor(cell.textObj.Color, progressFillTextColor()) {
		t.Fatalf("100%%: text=%q second width=%v colour=%v, want full fill-coloured text",
			cell.textObj.Text, cell.text2.Size().Width, cell.textObj.Color)
	}
	if cell.text2.Visible() || cell.text2.Text != "" {
		t.Fatalf("100%%: second visible=%v text=%q, want hidden/empty", cell.text2.Visible(), cell.text2.Text)
	}
	if got := cell.textObj.Position().X + cell.textObj.Size().Width/2; got < 49.99 || got > 50.01 {
		t.Fatalf("100%% centre = %v, want 50", got)
	}
	// Switching back to a plain cell hides the bar and restores
	// left alignment at x=4.
	cell.setText("192.0.2.1")
	if cell.progressTrack.Size().Width != 0 || cell.progressFill.Size().Width != 0 || cell.text2.Size().Width != 0 {
		t.Fatalf("plain cell: track/fill/second widths = %v/%v/%v, want all 0",
			cell.progressTrack.Size(), cell.progressFill.Size(), cell.text2.Size())
	}
	if cell.textObj.Alignment != fyne.TextAlignLeading || cell.textObj.Position().X != 4 {
		t.Fatalf("plain text alignment=%v X=%v, want Leading/4", cell.textObj.Alignment, cell.textObj.Position().X)
	}
}

// Tracker seeders/leechers are -1 when the tracker never scraped
// (hasScraped false, the usual case on this box) — shown as "N/A"
// (localized: "Н/д" in Russian).
func TestTrackerSeedersLeechersUnknownNA(t *testing.T) {
	tr := model.Tracker{SeederCount: -1, LeecherCount: -1}
	if got := trackerCellText(tr, 3); got != "N/A" {
		t.Fatalf("seeders -1 = %q, want N/A", got)
	}
	if got := trackerCellText(tr, 4); got != "N/A" {
		t.Fatalf("leechers -1 = %q, want N/A", got)
	}
	tr.SeederCount, tr.LeecherCount = 54, 15
	if got := trackerCellText(tr, 3); got != "54" {
		t.Fatalf("seeders = %q, want 54", got)
	}
	if got := trackerCellText(tr, 4); got != "15" {
		t.Fatalf("leechers = %q, want 15", got)
	}
}
