// Command transgui-fyne is the Go + Fyne rewrite of Transmission Remote GUI.
//
// See SPEC.md for the design. This is the M0 scaffold: a placeholder window
// while the RPC client, model and UI layers are built out in internal/*.
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.NewWithID("transgui-fyne")
	a.SetIcon(nil)

	w := a.NewWindow("Transmission Remote GUI (Fyne)")
	w.SetContent(container.NewVBox(
		widget.NewLabel("Transmission Remote GUI — Fyne scaffold"),
		widget.NewLabel("RPC client, model and table are not wired up yet. See SPEC.md."),
	))
	w.Resize(fyne.NewSize(640, 480))
	w.ShowAndRun()
}
