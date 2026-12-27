package ui

import (
	"strings"
	"testing"

	"transgui-fyne/internal/model"
)

func TestCardStatusText(t *testing.T) {
	if got := cardStatusText(model.Torrent{Status: model.StatusDownloading}); got != "downloading" {
		t.Fatalf("downloading status = %q", got)
	}
	if got := cardStatusText(model.Torrent{Status: model.StatusStopped, ErrorString: "boom"}); got != "error" {
		t.Fatalf("error status = %q, want error", got)
	}
	if got := cardStatusText(model.Torrent{Status: model.StatusSeeding}); got != "seeding" {
		t.Fatalf("seeding status = %q", got)
	}
}

func TestCardStatusIconText(t *testing.T) {
	cases := []struct {
		name string
		tr   model.Torrent
		want string
	}{
		{"downloading", model.Torrent{Status: model.StatusDownloading, SizeWhenDone: 100, LeftUntilDone: 50}, "↓ downloading"},
		{"stopped", model.Torrent{Status: model.StatusStopped}, "⏸ stopped"},
		{"error", model.Torrent{Status: model.StatusDownloading, ErrorString: "boom"}, "✗ error"},
	}
	for _, tc := range cases {
		if got := cardStatusLine(tc.tr); got != tc.want {
			t.Errorf("%s: cardStatusLine = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestCardInfoText(t *testing.T) {
	tr := model.Torrent{
		Status:            model.StatusDownloading,
		SizeWhenDone:      1024 * 1024 * 100,
		LeftUntilDone:     1024 * 1024 * 50,
		TotalSize:         1024 * 1024 * 100,
		ETA:               120,
		SmoothedDownSpeed: 1024 * 1024,
		SmoothedUpSpeed:   0,
	}
	info := cardInfoText(tr)
	for _, want := range []string{"↓", "↑", "ETA 2m 0s", "100.0 MiB"} {
		if !strings.Contains(info, want) {
			t.Fatalf("cardInfoText = %q, want substring %q", info, want)
		}
	}
	// No percent (the bar shows it) and no "Size" prefix, so the
	// line fits a phone without truncating to an ellipsis.
	if strings.Contains(info, "%") || strings.Contains(info, "Size") {
		t.Fatalf("cardInfoText = %q, want no percent and no Size prefix", info)
	}
	if p := cardProgress(tr); p != 0.5 {
		t.Fatalf("cardProgress = %v, want 0.5", p)
	}
}

// A stopped torrent (the common case) must render a short info
// line that fits a ~360px screen without truncation.
func TestCardInfoTextStoppedFitsPhone(t *testing.T) {
	info := cardInfoText(model.Torrent{Status: model.StatusStopped, TotalSize: 1024 * 1024 * 100})
	if got := len([]rune(info)); got > 40 {
		t.Fatalf("stopped cardInfoText = %q (%d runes), want <= 40 runes", info, got)
	}
}

func TestCardProgressClamped(t *testing.T) {
	if p := cardProgress(model.Torrent{Status: model.StatusStopped}); p != 0 {
		t.Fatalf("empty torrent progress = %v, want 0", p)
	}
	tr := model.Torrent{SizeWhenDone: 100, LeftUntilDone: 0}
	if p := cardProgress(tr); p != 1 {
		t.Fatalf("complete torrent progress = %v, want 1", p)
	}
}

func TestMobileStatusLineCompact(t *testing.T) {
	got := mobileStatusLine(true, 1024*1024, 512*1024, "12.3 GB")
	for _, want := range []string{"●", "↓ 1.0 MiB/s", "↑ 512.0 KiB/s", "· 12.3 GB"} {
		if !strings.Contains(got, want) {
			t.Fatalf("mobileStatusLine connected = %q, want substring %q", got, want)
		}
	}
	for _, word := range []string{"Connected", "Down", "Up", "Transmission"} {
		if strings.Contains(got, word) {
			t.Fatalf("mobileStatusLine = %q, unexpected word %q (icons only)", got, word)
		}
	}
	// Disconnected, no free space known: dot only, no free segment.
	got = mobileStatusLine(false, 0, 0, "")
	if !strings.HasPrefix(got, "○") || strings.Contains(got, "·") {
		t.Fatalf("mobileStatusLine disconnected = %q, want ○ prefix and no free segment", got)
	}
}

func TestDefaultIntervalForDevice(t *testing.T) {
	// No current Fyne app in tests: isMobileDevice() must not panic and
	// must fall back to the desktop interval.
	if got := defaultIntervalForDevice(); got != defaultInterval {
		t.Fatalf("defaultIntervalForDevice without app = %d, want %d", got, defaultInterval)
	}
	if mobileDefaultInterval <= defaultInterval {
		t.Fatalf("mobile default %d should exceed desktop %d", mobileDefaultInterval, defaultInterval)
	}
}
