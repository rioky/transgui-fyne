package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestOverlayAdjustAddsHeaderHeight(t *testing.T) {
	o := &tableContextOverlay{headerHeight: 32}
	adj := o.adjust(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(10, 5)}})
	if adj.Position.Y != 37 {
		t.Fatalf("adjust Y = %v, want 37 (5+32)", adj.Position.Y)
	}
	if adj.Position.X != 10 {
		t.Fatalf("adjust X = %v, want 10 unchanged", adj.Position.X)
	}
}

func TestOverlayIsTappable(t *testing.T) {
	o := &tableContextOverlay{}
	if _, ok := interface{}(o).(fyne.Tappable); !ok {
		t.Fatal("tableContextOverlay should be fyne.Tappable")
	}
}

func TestOverlayTappedSelectsRow(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	var selected widget.TableCellID
	called := false
	table := widget.NewTable(
		func() (int, int) { return 3, 1 },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, obj fyne.CanvasObject) {},
	)
	table.ShowHeaderRow = true
	table.SetRowHeight(-1, 32)
	table.SetColumnWidth(0, 200)
	table.Resize(fyne.NewSize(300, 200))
	table.OnSelected = func(id widget.TableCellID) {
		called = true
		selected = id
	}
	o := &tableContextOverlay{table: table, headerHeight: 32}
	o.ExtendBaseWidget(o)
	// Overlay-relative Y=10 -> table-relative Y=42, inside the
	// first data row (header 32 + padding, row height 32).
	o.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 10)})
	if !called {
		t.Fatal("overlay Tapped did not select a row")
	}
	if selected.Row != 0 {
		t.Fatalf("selected row = %d, want 0", selected.Row)
	}
}

func TestDefaultShowFilters(t *testing.T) {
	if !defaultShowFilters(false) {
		t.Fatal("desktop default should show filters")
	}
	if defaultShowFilters(true) {
		t.Fatal("mobile default should hide filters")
	}
}
