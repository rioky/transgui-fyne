package ui

import (
	"testing"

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
