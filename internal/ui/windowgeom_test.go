package ui

import "testing"

func TestRectOnWorkArea(t *testing.T) {
	area := workArea{x: 0, y: 0, width: 1920, height: 1080}
	second := workArea{x: 1920, y: 0, width: 1920, height: 1080}
	cases := []struct {
		name           string
		x, y, w, h     int
		area           workArea
		want           bool
	}{
		{"normal", 100, 100, 1200, 800, area, true},
		{"minimized sentinel", -32000, -32000, 1200, 800, area, false},
		{"fully right of screen", 1920, 100, 1200, 800, area, false},
		{"partially right, title bar visible", 1800, 100, 1200, 800, area, true},
		{"only sliver right", 1900, 100, 1200, 800, area, false},
		{"under taskbar", 100, 1060, 1200, 800, area, false},
		{"taskbar 40px strip visible", 100, 1040, 1200, 800, area, true},
		{"negative but mostly on screen", -100, 100, 1200, 800, area, true},
		{"negative fully off left", -1300, 100, 1200, 800, area, false},
		{"zero size", 100, 100, 0, 0, area, false},
		{"secondary monitor", 1920, 100, 1200, 800, second, true},
		{"secondary monitor, off its left edge", 1800, 100, 100, 800, second, false},
	}
	for _, tc := range cases {
		if got := rectOnWorkArea(tc.x, tc.y, tc.w, tc.h, tc.area); got != tc.want {
			t.Errorf("%s: rectOnWorkArea(%d, %d, %d, %d, %+v) = %v, want %v",
				tc.name, tc.x, tc.y, tc.w, tc.h, tc.area, got, tc.want)
		}
	}
}

func TestPositionOnScreenFallback(t *testing.T) {
	// No native window: coarse bounds only.
	if positionOnScreen(nil, -32000, -32000, 1200, 800) {
		t.Error("minimized sentinel should fail the fallback bounds check")
	}
	if !positionOnScreen(nil, 100, 100, 1200, 800) {
		t.Error("normal position should pass the fallback bounds check")
	}
}
