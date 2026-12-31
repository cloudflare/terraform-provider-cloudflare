package zone_crawler_hints

import "time"

// SetConfirmDelays replaces the waits between confirmation reads and returns a
// function that restores them.
func SetConfirmDelays(delays ...time.Duration) (restore func()) {
	previous := confirmDelays
	confirmDelays = delays
	return func() { confirmDelays = previous }
}
