package ui

import "testing"

// TestM65PeriodicGC checks pollOnce forces a GC only on the
// periodicGCInterval boundary, not on every poll or before the
// first poll.
func TestM65PeriodicGC(t *testing.T) {
	for _, n := range []int{0, 1, 29, 31, 59} {
		if shouldPeriodicGC(n) {
			t.Fatalf("shouldPeriodicGC(%d) = true, want false", n)
		}
	}
	for _, n := range []int{periodicGCInterval, 2 * periodicGCInterval} {
		if !shouldPeriodicGC(n) {
			t.Fatalf("shouldPeriodicGC(%d) = false, want true", n)
		}
	}
}
