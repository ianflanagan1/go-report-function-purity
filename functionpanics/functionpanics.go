// Package functionpanics renders a report of the verdict
// go-facts-proven-non-throwing gives each function of a project: each
// function under its package, proven or not, and for one not proven each way
// it can panic, with the first such panic and how many there are; then how
// many are proven, and how many aren't only because a parameter can be nil.
package functionpanics

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ianflanagan1/code-rulebook/gocatalog"
	"github.com/ianflanagan1/go-facts-proven-non-throwing/provennonthrowing"
)

// Function is one function or method a package declares, with its verdict.
type Function struct {
	// Package is the import path of the package that declares it.
	Package string
	// Name is its name qualified by its package's name, as in
	// counting.Double; a method's has its receiver type first, as in
	// (*counting.Counter).Reset.
	Name string
	// Verdict is what go-facts-proven-non-throwing finds of it.
	Verdict provennonthrowing.Verdict
}

// Render returns the report on functions, which come grouped by package
// and in the order to list them. Each position in it is relative to root,
// unless it is outside root.
func Render(root string, functions []Function) string {
	var b strings.Builder
	unproven, onlyNil := 0, 0
	for i, f := range functions {
		if i == 0 || functions[i-1].Package != f.Package {
			b.WriteString(f.Package + "\n")
		}
		b.WriteString(entry(root, f))
		if !f.Verdict.Proven() {
			unproven++
			if needsNilParameter(f.Verdict) {
				onlyNil++
			}
		}
	}
	fmt.Fprintf(&b, "\n%d functions: %d proven, %d not proven", len(functions), len(functions)-unproven, unproven)
	if onlyNil > 0 {
		fmt.Fprintf(&b, ", %d of them only because a parameter can be nil", onlyNil)
	}
	b.WriteString(".\n")
	return b.String()
}

// needsNilParameter reports whether every panic of a function not proven
// needs one of its parameters to be nil.
func needsNilParameter(verdict provennonthrowing.Verdict) bool {
	return !slices.ContainsFunc(verdict.Failures, func(f provennonthrowing.Failure) bool { return f.NilParameter == "" })
}

// mostWays is how many ways to panic the report lists for one function.
const mostWays = 5

// entry returns f's entry in the report: its verdict, and for a function not
// proven, a line for each way it can panic, up to mostWays of them, and how
// many others there are.
func entry(root string, f Function) string {
	if f.Verdict.Proven() {
		return "✅ " + f.Name + "\n"
	}
	var b strings.Builder
	b.WriteString("❌ " + f.Name + "\n")
	groups := ways(f.Verdict.Failures)
	for _, w := range groups[:min(mostWays, len(groups))] {
		fmt.Fprintf(&b, "%s 1/%d: %s\n", w.name, w.count, failureText(root, w.first))
	}
	if others := len(groups) - mostWays; others > 0 {
		fmt.Fprintf(&b, "and %d more ways\n", others)
	}
	return b.String()
}

// way is one way a function can panic: its name, the first panic that
// happens so, and how many do.
type way struct {
	name  string
	first provennonthrowing.Failure
	count int
}

// ways groups failures by the operation that panics, with the parameter that
// must be nil for it and whether a goroutine runs it. The first failure of
// each is the one through the fewest calls, and so is the first group's.
func ways(failures []provennonthrowing.Failure) []way {
	var groups []way
	nearest := slices.Clone(failures)
	slices.SortStableFunc(nearest, func(a provennonthrowing.Failure, b provennonthrowing.Failure) int {
		return cmp.Compare(len(a.Via), len(b.Via))
	})
	for _, f := range nearest {
		name := wayName(f)
		i := slices.IndexFunc(groups, func(w way) bool { return w.name == name })
		if i < 0 {
			groups = append(groups, way{name: name, first: f, count: 1})
			continue
		}
		groups[i].count++
	}
	return groups
}

func wayName(f provennonthrowing.Failure) string {
	name := f.Operation
	switch f.NilParameter {
	case "":
	case gocatalog.Receiver:
		name += " if the receiver is nil"
	default:
		name += " if " + f.NilParameter + " is nil"
	}
	if f.Goroutine == provennonthrowing.GoroutineStarted {
		name += " in a goroutine"
	}
	return name
}

// failureText returns what the report says of f: its cause, with the type of
// what a panic statement throws, where it is, and the calls it goes through
// to get there.
func failureText(root string, f provennonthrowing.Failure) string {
	text := f.Cause
	if f.ThrownType != "" {
		text += " with a value of type " + f.ThrownType
	}
	text += ", at " + relative(root, f.Position)
	if len(f.Via) > 0 {
		text += " via " + strings.Join(f.Via, " > ")
	}
	return text
}

// relative returns position, a file:line:column, with its file relative to
// root, or unchanged when the file is outside root.
func relative(root string, position string) string {
	rel, err := filepath.Rel(root, position)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return position
	}
	return rel
}
