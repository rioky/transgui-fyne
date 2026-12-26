// Command transgui-fyne is the Go + Fyne rewrite of Transmission Remote GUI.
//
// See SPEC.md for the design. M1: RPC client, delta sync and a
// read-only virtualized table with background polling.
package main

import "transgui-fyne/internal/ui"

func main() {
	ui.Run()
}
