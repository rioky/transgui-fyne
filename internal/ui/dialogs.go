package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
)

// showDialog sizes a dialog (desktopSize on desktop, dialogSize() on
// mobile, MinSize when desktopSize is zero) and pre-refreshes it
// before showing, so the first painted frame already has the dim
// layer and dialog background laid out instead of flashing white
// first, then transparency/dim + content.
func (c *controller) showDialog(d dialog.Dialog, desktopSize fyne.Size) {
	if c.isMobile {
		d.Resize(c.dialogSize())
	} else if desktopSize.IsZero() {
		d.Resize(d.MinSize())
	} else {
		d.Resize(desktopSize)
	}
	d.Refresh()
	d.Show()
}
