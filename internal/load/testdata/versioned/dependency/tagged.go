//go:build !functionpurityomit

// Package dependency declares a function in a file with a build constraint.
package dependency

// Separator returns the separator this build has.
func Separator() string { return "/" }
