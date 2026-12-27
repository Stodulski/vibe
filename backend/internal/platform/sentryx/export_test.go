package sentryx

import "time"

// SetNowForTest replaces the throttle's clock and returns the restore func.
func SetNowForTest(f func() time.Time) func() {
	previous := now
	now = f
	return func() { now = previous }
}
