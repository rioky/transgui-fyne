package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// TestM16CtrlToggleKeepsPreviousAfterUnselected simulates the real
// Table.Select order: OnUnselected(previous) fires before
// OnSelected(new). With Ctrl, the previous row must survive the
// OnUnselected so the Ctrl toggle adds the new row instead of
// replacing the set.
func TestM16CtrlToggleKeepsPreviousAfterUnselected(t *testing.T) {
	m := map[int64]bool{3: true}
	anchor := int64(3)

	// Ctrl-click 5: OnUnselected(3) with Ctrl keeps {3}...
	if applyUnselected(m, 3, fyne.KeyModifierControl) {
		t.Fatal("Ctrl OnUnselected reported empty, want false")
	}
	if got := selectedIDKeys(m); len(got) != 1 || got[0] != 3 {
		t.Fatalf("after Ctrl OnUnselected = %v, want [3]", got)
	}
	// ...then OnSelected(5) with Ctrl toggles 5 in: {3, 5}.
	anchor = applyMultiSelect(m, anchor, 5, viewIDsForSelectTest, fyne.KeyModifierControl)
	if anchor != 3 {
		t.Fatalf("anchor = %d, want 3 (unchanged)", anchor)
	}
	if got := selectedIDKeys(m); len(got) != 2 || got[0] != 3 || got[1] != 5 {
		t.Fatalf("after Ctrl click 5 = %v, want [3 5]", got)
	}
}

func TestM16PlainClickAfterCtrlSelectionReplaces(t *testing.T) {
	m := map[int64]bool{3: true, 5: true}
	anchor := int64(3)

	// Plain click 7: OnUnselected(5) (Table's last selected cell)
	// deletes 5, set not empty so details are kept...
	if applyUnselected(m, 5, 0) {
		t.Fatal("plain OnUnselected(5) reported empty, want false")
	}
	if got := selectedIDKeys(m); len(got) != 1 || got[0] != 3 {
		t.Fatalf("after plain OnUnselected = %v, want [3]", got)
	}
	// ...then OnSelected(7) plain clears and selects only 7.
	anchor = applyMultiSelect(m, anchor, 7, viewIDsForSelectTest, 0)
	if anchor != 7 {
		t.Fatalf("anchor = %d, want 7", anchor)
	}
	if got := selectedIDKeys(m); len(got) != 1 || got[0] != 7 {
		t.Fatalf("after plain click 7 = %v, want [7]", got)
	}
}

func TestM16ShiftRangeFromAnchorAfterUnselected(t *testing.T) {
	m := map[int64]bool{3: true}
	anchor := int64(3)

	// Shift-click 10: OnUnselected(3) with Shift keeps the anchor...
	if applyUnselected(m, 3, fyne.KeyModifierShift) {
		t.Fatal("Shift OnUnselected reported empty, want false")
	}
	if got := selectedIDKeys(m); len(got) != 1 || got[0] != 3 {
		t.Fatalf("after Shift OnUnselected = %v, want [3]", got)
	}
	// ...then OnSelected(10) with Shift selects 3..10 inclusive.
	anchor = applyMultiSelect(m, anchor, 10, viewIDsForSelectTest, fyne.KeyModifierShift)
	if anchor != 3 {
		t.Fatalf("anchor = %d, want 3 (unchanged)", anchor)
	}
	if got := selectedIDKeys(m); len(got) != 8 || got[0] != 3 || got[7] != 10 {
		t.Fatalf("after Shift click 10 = %v, want [3..10]", got)
	}
}

func TestM16ApplyUnselectedPlainEmptyAndCtrlShiftNoop(t *testing.T) {
	// Plain click deleting the only row reports empty (clear details).
	m := map[int64]bool{4: true}
	if !applyUnselected(m, 4, 0) {
		t.Fatal("plain OnUnselected deleting last row = false, want true")
	}
	if len(m) != 0 {
		t.Fatalf("selected = %v, want empty", selectedIDKeys(m))
	}
	// Ctrl and Shift never delete, even for the only row.
	for _, mod := range []fyne.KeyModifier{fyne.KeyModifierControl, fyne.KeyModifierShift, fyne.KeyModifierControl | fyne.KeyModifierShift} {
		m := map[int64]bool{4: true}
		if applyUnselected(m, 4, mod) {
			t.Fatalf("modifier %v OnUnselected reported empty, want false", mod)
		}
		if !m[4] {
			t.Fatalf("modifier %v OnUnselected dropped 4, want kept", mod)
		}
	}
	// Nil map: plain reports empty, modifier reports false.
	if !applyUnselected(nil, 1, 0) {
		t.Fatal("nil plain OnUnselected = false, want true")
	}
	if applyUnselected(nil, 1, fyne.KeyModifierControl) {
		t.Fatal("nil Ctrl OnUnselected = true, want false")
	}
}

func TestM16SnapTableTapY(t *testing.T) {
	// header 32, rowHeight 32, padding 4 => stride 36. Data rows in
	// table coordinates: row 0 [32,64), gap [64,68), row 1 [68,100),
	// gap [100,104), row 2 [104,136). Snapping maps any Y to
	// header+1 inside its row bucket (gap -> row above).
	const header = float32(32)
	cases := []struct {
		name      string
		tableY    float32
		rowHeight int
		want      float32
	}{
		{"inside row 0", 42, 32, 33},      // relative 10 -> snapped 1
		{"first px of row 0", 33, 32, 33}, // relative 1 == snapped
		{"gap after row 0", 65, 32, 33},   // relative 33 -> row 0
		{"last px of gap after row 0", 67, 32, 33},
		{"start of row 1", 68, 32, 69}, // relative 36 -> snapped 37
		{"inside row 1", 90, 32, 69},
		{"gap after row 1", 101, 32, 69}, // relative 69 -> row 1
		{"above header unchanged", 10, 32, 10},
		{"nonpositive rowHeight defaults 32", 65, 0, 33},
		{"negative rowHeight defaults 32", 65, -1, 33},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := snapTableTapY(tc.tableY, header, tc.rowHeight, 4); got != tc.want {
				t.Fatalf("snapTableTapY(%v, %v, %d, 4) = %v, want %v", tc.tableY, header, tc.rowHeight, got, tc.want)
			}
		})
	}
}

func TestM16OverlayTappedGapSelectsRowAbove(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	var selectedRow int
	called := false
	// Use the production cell/header templates so the Table's
	// template size (max of cell MinSize 10 and header MinSize
	// rowHeight) is exactly 32 and data rows stride
	// rowHeight+padding, as in buildTable. A plain label template
	// has a larger MinSize in the test driver and would stride
	// differently.
	table := widget.NewTable(
		func() (int, int) { return 3, 1 },
		func() fyne.CanvasObject { return newTorrentCell() },
		func(id widget.TableCellID, obj fyne.CanvasObject) {},
	)
	table.ShowHeaderRow = true
	table.CreateHeader = func() fyne.CanvasObject { return newHeaderCell(&controller{rowHeight: 32}) }
	table.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		if hc, ok := template.(*headerCell); ok && id.Row == -1 {
			hc.setHeader("", id.Col, "", false)
		}
	}
	table.SetRowHeight(-1, 32)
	table.SetColumnWidth(0, 200)
	table.Resize(fyne.NewSize(300, 200))
	table.OnSelected = func(id widget.TableCellID) {
		called = true
		selectedRow = id.Row
	}
	padding := theme.Size(theme.SizeNamePadding)
	if padding <= 0 {
		t.Fatalf("theme padding = %v, want > 0", padding)
	}
	// Gap after row 0 in overlay coordinates: [32, 32+padding).
	// Its midpoint used to return early (rowAt -1); now selects row 0.
	o := &tableContextOverlay{table: table, headerHeight: 32, ctrl: &controller{rowHeight: 32}}
	o.ExtendBaseWidget(o)
	o.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 32+padding/2)})
	if !called {
		t.Fatal("gap tap after row 0 did not select a row")
	}
	if selectedRow != 0 {
		t.Fatalf("gap tap after row 0 selected row %d, want 0", selectedRow)
	}
	// Gap after row 1: overlay [stride+32, stride+32+padding).
	called = false
	o.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 32+32+padding+padding/2)})
	if !called {
		t.Fatal("gap tap after row 1 did not select a row")
	}
	if selectedRow != 1 {
		t.Fatalf("gap tap after row 1 selected row %d, want 1", selectedRow)
	}
	// A tap inside row 2 (overlay-relative: 2 strides + 1px)
	// still selects row 2.
	called = false
	o.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 2*(32+padding)+1)})
	if !called || selectedRow != 2 {
		t.Fatalf("row 2 tap: called=%v row=%d, want row 2", called, selectedRow)
	}

	// Nil controller defaults to rowHeight 32 and still snaps.
	called = false
	o2 := &tableContextOverlay{table: table, headerHeight: 32}
	o2.ExtendBaseWidget(o2)
	o2.Tapped(&fyne.PointEvent{Position: fyne.NewPos(10, 32+padding/2)})
	if !called || selectedRow != 0 {
		t.Fatalf("nil-ctrl gap tap: called=%v row=%d, want row 0", called, selectedRow)
	}
}
