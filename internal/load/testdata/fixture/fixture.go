// Package fixture holds functions whose verdicts the tests know: some
// proven, some not, and a method of each kind.
package fixture

import "example.com/fixture/clock"

// Double is proven.
func Double(n int) int {
	return n * 2
}

// Later reaches the clock through clock.Now.
func Later() int64 {
	return clock.Now() + 1
}

// Counter is a value with methods.
type Counter struct {
	N int
}

// Next is a proven method.
func (c Counter) Next() int {
	return c.N + 1
}

// Reset changes what its receiver points to.
func (c *Counter) Reset() {
	c.N = 0
}
