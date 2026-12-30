package ui

import (
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// newTruncatedLabel returns an empty label whose text is clipped with
// an ellipsis instead of overflowing into the next column. Use it as
// the CreateCell/CreateHeader template for widget.Table cells.
func newTruncatedLabel() *widget.Label {
	l := widget.NewLabel("")
	l.Truncation = fyne.TextTruncateEllipsis
	return l
}

// formatFloat renders a float without a trailing ".0" for integral
// values, e.g. 2 for 2.0, 2.5 for 2.5.
func formatFloat(f float64) string {
	if f == float64(int64(f)) {
		return fmt.Sprintf("%d", int64(f))
	}
	return fmt.Sprintf("%g", f)
}

// formatBytes renders a byte count with a binary unit.
func formatBytes(n int64) string {
	if n < 0 {
		return "-"
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for n >= div*unit && exp < 4 {
		div *= unit
		exp++
	}
	units := []string{"KiB", "MiB", "GiB", "TiB"}
	return fmt.Sprintf("%.1f %s", float64(n)/float64(div), units[exp])
}

// displayServerVersion returns the daemon's version string for the
// status bar, adding a "Transmission " name when the daemon's own
// string does not carry one. Upstream returns a bare version
// ("4.1.4 (0)") and transmission-lt returns "lt 0.2.4"; both get
// the prefix ("Transmission 4.1.4 (0)", "Transmission lt 0.2.4").
// Only a string already starting with "Transmission" (e.g.
// "Transmission 4.1.4" or "transmission-lt 0.2.3") passes through,
// so the name never doubles up.
func displayServerVersion(v string) string {
	if strings.HasPrefix(strings.ToLower(v), "transmission") {
		return v
	}
	return "Transmission " + v
}

// formatSpeed renders a bytes/sec rate.
func formatSpeed(n int64) string {
	if n <= 0 {
		return "0 B/s"
	}
	return formatBytes(n) + "/s"
}

// formatETA renders a Transmission eta value (-1/-2 = unknown).
func formatETA(eta int64) string {
	if eta < 0 {
		return "-"
	}
	if eta == 0 {
		return "0s"
	}
	d := time.Duration(eta) * time.Second
	if d < time.Minute {
		return fmt.Sprintf("%ds", eta)
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm %ds", eta/60, eta%60)
	}
	return fmt.Sprintf("%dh %dm", eta/3600, (eta%3600)/60)
}

// formatTime renders a unix timestamp, or "-" for zero.
func formatTime(unix int64) string {
	if unix <= 0 {
		return "-"
	}
	return time.Unix(unix, 0).Format("2006-01-02 15:04")
}

// truncate cuts s to at most n runes, adding an ellipsis.
func truncate(s string, n int) string {
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}
