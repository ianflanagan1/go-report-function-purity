// Package broken does not type-check.
package broken

// F returns a string as an int.
func F() int {
	return "x"
}
