package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
)

// TestM62ReconnectBackoffRamps checks the poll wait follows the
// original app's ramp (poll interval, then 5, 10, 20, ... capped at
// 60s) instead of jumping to a fixed long backoff after two failures.
func TestM62ReconnectBackoffRamps(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("test")
	defer w.Close()
	c := newController(app, w)
	c.interval = 5 * time.Second
	cases := []struct {
		failures int32
		want     time.Duration
	}{
		{0, 5 * time.Second},
		{1, 5 * time.Second},
		{2, 5 * time.Second},
		{3, 10 * time.Second},
		{4, 20 * time.Second},
		{5, 30 * time.Second},
		{9, 60 * time.Second},
		{100, 60 * time.Second},
	}
	for _, tc := range cases {
		c.pollFailures.Store(tc.failures)
		if got := c.nextPollInterval(); got != tc.want {
			t.Errorf("failures=%d: nextPollInterval = %v, want %v", tc.failures, got, tc.want)
		}
	}
}
