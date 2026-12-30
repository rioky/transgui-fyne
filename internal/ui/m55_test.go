package ui

import "testing"

// TestM55DisplayServerVersion checks the status bar shows the
// daemon name once: bare upstream versions and "lt ..." get a
// "Transmission" prefix, a string already starting with
// "Transmission" passes through without doubling.
func TestM55DisplayServerVersion(t *testing.T) {
	cases := map[string]string{
		"4.1.4 (0)":              "Transmission 4.1.4 (0)",
		"lt 0.2.4":               "Transmission lt 0.2.4",
		"transmission-lt 0.2.3":  "transmission-lt 0.2.3",
		"Transmission 4.0.0":     "Transmission 4.0.0",
	}
	for in, want := range cases {
		if got := displayServerVersion(in); got != want {
			t.Errorf("displayServerVersion(%q) = %q, want %q", in, got, want)
		}
	}
}
