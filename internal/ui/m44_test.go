package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

// TestPeerTableRefreshUpdatesChangedPeer checks a poll-style
// Refresh re-renders a peer whose rate changed while other cells
// keep their (unchanged) text: the Refresh-on-change guards must
// not skip a real change.
func TestPeerTableRefreshUpdatesChangedPeer(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.rowHeight = 32
	_ = c.buildDetailsPane()
	c.detailPeers = []model.Peer{
		{Address: "192.0.2.1", Port: 50001, Client: "qBittorrent 4.6.4", RateToPeer: 1000, RateToClient: 2000},
		{Address: "192.0.2.2", Port: 50002, Client: "qBittorrent 4.6.4", RateToPeer: 3000, RateToClient: 4000},
	}
	orig := c.peerTable.UpdateCell
	var lastDown map[int]string
	c.peerTable.UpdateCell = func(id widget.TableCellID, obj fyne.CanvasObject) {
		orig(id, obj)
		if id.Col == 4 { // Down (rateToPeer)
			if cell, ok := obj.(*detailCell); ok {
				if lastDown == nil {
					lastDown = make(map[int]string)
				}
				lastDown[id.Row] = cell.textObj.Text
			}
		}
	}
	w.SetContent(c.peerTable)
	w.Resize(fyne.NewSize(1400, 900))
	c.peerTable.Refresh()
	if got, want := lastDown[0], formatSpeed(1000); got != want {
		t.Fatalf("row 0 Down = %q, want %q", got, want)
	}
	c.detailPeers[0].RateToPeer = 999999
	c.peerTable.Refresh()
	if got, want := lastDown[0], formatSpeed(999999); got != want {
		t.Fatalf("after rate change row 0 Down = %q, want %q", got, want)
	}
	if got, want := lastDown[1], formatSpeed(3000); got != want {
		t.Fatalf("row 1 Down = %q, want %q (unchanged)", got, want)
	}
}

// TestDetailCellRepeatedSetKeepsState checks calling setText /
// setProgress twice with the same value (as every poll does for
// static fields) leaves the cell exactly as the first call did.
func TestDetailCellRepeatedSetKeepsState(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	cell := newDetailCell(func() int { return 32 })
	cell.Resize(fyne.NewSize(100, 32))

	cell.setText("192.0.2.1")
	pos, text := cell.textObj.Position(), cell.textObj.Text
	cell.setText("192.0.2.1")
	if cell.textObj.Position() != pos || cell.textObj.Text != text {
		t.Fatalf("repeated setText: position/text = %v/%q, want %v/%q",
			cell.textObj.Position(), cell.textObj.Text, pos, text)
	}
	cell.setProgress(0.5)
	fillW, text1, text2 := cell.progressFill.Size().Width, cell.textObj.Text, cell.text2.Text
	cell.setProgress(0.5)
	if cell.progressFill.Size().Width != fillW || cell.textObj.Text != text1 || cell.text2.Text != text2 {
		t.Fatalf("repeated setProgress(0.5): fill/text/second = %v/%q/%q, want %v/%q/%q",
			cell.progressFill.Size().Width, cell.textObj.Text, cell.text2.Text, fillW, text1, text2)
	}
}
