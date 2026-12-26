package ui

import (
	"fmt"
	"time"
)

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
