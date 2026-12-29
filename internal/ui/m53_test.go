package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// TestM53DesktopSettingsPanelCapped checks the desktop Settings
// panel is width-capped (fields do not stretch across the window)
// while the mobile panel stays a plain full-width VBox.
func TestM53DesktopSettingsPanelCapped(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	desktop := &controller{app: app}
	editor := desktop.buildGeneralEditor()
	vbox, ok := editor.(*fyne.Container)
	if !ok || len(vbox.Objects) != 3 {
		t.Fatalf("desktop editor = %T with %d objects, want VBox(header, panel, groups)", editor, len(vbox.Objects))
	}
	panel, ok := vbox.Objects[1].(*fyne.Container)
	if !ok {
		t.Fatalf("desktop panel = %T, want *fyne.Container", vbox.Objects[1])
	}
	if _, ok := panel.Layout.(cappedWidthLayout); !ok {
		t.Fatalf("desktop panel layout = %T, want cappedWidthLayout", panel.Layout)
	}
	if len(desktop.generalEditControls) != 13 {
		t.Fatalf("desktop generalEditControls = %d, want 13", len(desktop.generalEditControls))
	}

	mobile := &controller{app: app, isMobile: true}
	editor = mobile.buildGeneralEditor()
	vbox, ok = editor.(*fyne.Container)
	if !ok || len(vbox.Objects) != 3 {
		t.Fatalf("mobile editor = %T with %d objects, want VBox(header, panel, groups)", editor, len(vbox.Objects))
	}
	if _, ok := vbox.Objects[1].(*fyne.Container).Layout.(cappedWidthLayout); ok {
		t.Fatal("mobile panel layout is cappedWidthLayout, want plain VBox")
	}
}

// TestM53CappedWidthLayoutCapsAndLeavesRoom checks the layout gives
// the child at most maxWidth and the full height, and no more than
// the available width when narrower.
func TestM53CappedWidthLayoutCapsAndLeavesRoom(t *testing.T) {
	child := widget.NewLabel("x")
	cont := fyne.NewContainerWithLayout(cappedWidthLayout{maxWidth: 560}, child)
	cont.Resize(fyne.NewSize(1400, 400))
	if child.Size().Width != 560 || child.Size().Height != 400 {
		t.Fatalf("wide container: child = %v, want 560x400", child.Size())
	}
	cont.Resize(fyne.NewSize(300, 200))
	if child.Size().Width != 300 || child.Size().Height != 200 {
		t.Fatalf("narrow container: child = %v, want 300x200", child.Size())
	}
}
