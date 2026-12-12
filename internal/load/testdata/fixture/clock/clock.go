// Package clock reads the clock.
package clock

import "time"

// Now reads the clock.
func Now() int64 {
	return time.Now().Unix()
}
