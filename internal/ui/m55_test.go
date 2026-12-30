package ui

import "testing"

// TestM55DisplayServerVersion checks the status bar shows the
// daemon name once: upstream's bare version gets a "Transmission"
// prefix, transmission-lt's self-named version passes through.
func TestM55DisplayServerVersion(t *testing.T) {
	cases := map[string]string{
		"4.1.4 (0)":              "Transmission 4.1.4 (0)",
		"lt 0.2.3":               "lt 0.2.3",
		"transmission-lt 0.2.3":  "transmission-lt 0.2.3",
		"Transmission 4.0.0":     "Transmission 4.0.0",
	}
	for in, want := range cases {
		if got := displayServerVersion(in); got != want {
			t.Errorf("displayServerVersion(%q) = %q, want %q", in, got, want)
		}
	}
}
