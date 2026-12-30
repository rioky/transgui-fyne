package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestScratchFullBuildLayout(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.rowHeight = 32
	w.SetContent(c.build())
	w.Resize(fyne.NewSize(1200, 800))
	t.Logf("rootContent size=%v", c.rootContent.Size())
	t.Logf("detailsSplit size=%v offset=%v", c.detailsSplit.Size(), c.detailsSplit.Offset)
	t.Logf("mainSplit size=%v visible=%v", c.mainSplit.Size(), c.mainSplit.Visible())
	if c.table != nil {
		t.Logf("table size=%v visible=%v", c.table.Size(), c.table.Visible())
	} else {
		t.Logf("table is nil")
	}
	if c.detailsPane != nil {
		t.Logf("detailsPane size=%v visible=%v", c.detailsPane.Size(), c.detailsPane.Visible())
	}
	if c.sidebarHolder != nil {
		t.Logf("sidebarHolder size=%v", c.sidebarHolder.Size())
	}
}
