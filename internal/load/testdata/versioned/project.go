// Package project names one declaration that a dependency selects by build
// and one that it selects itself.
package project

import "example.com/dependency"

// CallsTheDependencys calls a function the dependency declares in a file
// with a build constraint.
func CallsTheDependencys() string { return dependency.Separator() }

// CallsItsOwn calls a function this module declares in a file with a build
// constraint.
func CallsItsOwn() string { return separator() }
