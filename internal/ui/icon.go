package ui

import _ "embed"

// appIcon is the Transmission logo (512x512), copied from the repo root
// icon.png used for `fyne package`. The root file is kept for packaging;
// this embedded copy is used at runtime via fyne.NewStaticResource.
//
//go:embed icon.png
var appIcon []byte
