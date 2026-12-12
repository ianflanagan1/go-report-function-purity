// Package functionpurity renders a report of the verdict go-facts-proven-purity
// gives each function of a project: each function under its package, proven
// or not, and for one not proven each aspect it fails, with that aspect's
// first failure and how many failures it has, and the functions of the
// standard library with no catalog entry that its failures go through; then
// how many are proven, how many functions each first failure stops, most
// first, so that the causes worth removing from the analyzer or its catalog
// come first, and how many functions fail through each such function of the
// standard library, so that the ones most worth vetting for the catalog
// come first.
package functionpurity

import (
	"cmp"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ianflanagan1/go-facts-proven-purity/provenpurity"
)

// Function is one function or method a package declares, with its verdict.
type Function struct {
	// Package is the import path of the package that declares it.
	Package string
	// Name is its name; a method's has its receiver type first, as in
	// (*Counter).Reset.
	Name string
	// Verdict is what go-facts-proven-purity finds of it.
	Verdict provenpurity.Verdict
}

// Render returns the report on functions, which come grouped by package
// and in the order to list them. Each position in it is relative to root,
// unless it is outside root.
func Render(root string, functions []Function) string {
	var b strings.Builder
	var unproven []Function
	for i, f := range functions {
		if i == 0 || functions[i-1].Package != f.Package {
			b.WriteString(f.Package + "\n")
		}
		b.WriteString(line(root, f))
		if !f.Verdict.Proven() {
			unproven = append(unproven, f)
		}
	}
	fmt.Fprintf(&b, "\n%d functions: %d proven, %d not proven.\n",
		len(functions), len(functions)-len(unproven), len(unproven))
	b.WriteString(firstFailures(unproven))
	b.WriteString(uncatalogedFunctions(unproven))
	return b.String()
}

// firstFailures returns the section that lists the first failure of each
// function of unproven, none of them proven, by how many of them it stops,
// or nothing where there are none.
func firstFailures(unproven []Function) string {
	if len(unproven) == 0 {
		return ""
	}
	counts := map[string]int{}
	for _, f := range unproven {
		counts[f.Verdict.Failures[0].Cause]++
	}
	var b strings.Builder
	b.WriteString("\nFirst failure of each function not proven, by how many functions it stops:\n")
	for _, cause := range byCount(counts) {
		fmt.Fprintf(&b, "  %d  %s\n", counts[cause], cause)
	}
	return b.String()
}

// uncatalogedFunctions returns the section that lists each function of the
// standard library with no catalog entry that a failure of unproven's
// functions goes through, by how many of them fail through it, with how
// many it is the only cause of: those whose every failure goes through it
// alone. It returns nothing where no failure goes through one.
func uncatalogedFunctions(unproven []Function) string {
	stopped, alone := map[string]int{}, map[string]int{}
	for _, f := range unproven {
		through := uncatalogedOf(f.Verdict.Failures)
		for _, name := range through.names {
			stopped[name]++
		}
		if len(through.names) == 1 && through.failures == len(f.Verdict.Failures) {
			alone[through.names[0]]++
		}
	}
	if len(stopped) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nStandard-library functions with no catalog entry, by how many functions fail through each; vet one before giving it an entry:\n")
	for _, name := range byCount(stopped) {
		fmt.Fprintf(&b, "  %d  %s", stopped[name], name)
		if alone[name] > 0 {
			fmt.Fprintf(&b, " (the only cause of %d)", alone[name])
		}
		b.WriteString("\n")
	}
	return b.String()
}

// uncataloged is the functions of the standard library with no catalog
// entry that a function's failures, and the failures each stands for, go
// through, in order, each once, and how many of its failures go through
// one.
type uncataloged struct {
	names    []string
	failures int
}

func uncatalogedOf(failures []provenpurity.Failure) uncataloged {
	through := uncataloged{names: nil, failures: 0}
	for _, f := range failures {
		if len(f.Uncataloged) > 0 {
			through.failures++
		}
		through.names = append(through.names, f.Uncataloged...)
	}
	slices.Sort(through.names)
	through.names = slices.Compact(through.names)
	return through
}

// line returns f's entry in the report: its verdict, and for a function
// not proven, a line for each aspect it fails, with that aspect's first
// failure and how many failures the aspect has, then a line for the
// functions of the standard library with no catalog entry that its failures
// go through, with how many of its failures do.
func line(root string, f Function) string {
	if f.Verdict.Proven() {
		entry := "✅ " + f.Name + ": proven"
		if len(f.Verdict.CodeRunningParameters) > 0 {
			entry += "; runs its caller's code through " + strings.Join(f.Verdict.CodeRunningParameters, ", ")
		}
		return entry + "\n"
	}
	var entry strings.Builder
	entry.WriteString("❌ " + f.Name + "\n")
	for _, g := range aspects(f.Verdict.Failures) {
		fmt.Fprintf(&entry, "%s 1/%d: %s\n", g.name, g.count, failureText(root, g.first))
	}
	if through := uncatalogedOf(f.Verdict.Failures); through.failures > 0 {
		fmt.Fprintf(&entry, "through uncataloged standard library, %d of %d failures: %s\n",
			through.failures, len(f.Verdict.Failures), strings.Join(through.names, ", "))
	}
	return entry.String()
}

// failureText returns what a failure report says of f: its cause, where it
// is, and the calls it goes through to get there.
func failureText(root string, f provenpurity.Failure) string {
	text := f.Cause + ", at " + relative(root, f.Position)
	if len(f.Via) > 0 {
		text += " via " + strings.Join(f.Via, " > ")
	}
	return text
}

// aspect is one aspect a function fails: its name, with the parameter
// after an argument-changing or identity-reading one, the first failure of
// it, and how many failures of it there are.
type aspect struct {
	name  string
	first provenpurity.Failure
	count int
}

// aspects groups failures by the aspect each fails, in the order of the
// first failure of each.
func aspects(failures []provenpurity.Failure) []aspect {
	var groups []aspect
	for _, f := range failures {
		name := string(f.Aspect)
		if f.Parameter != "" {
			name += "(" + f.Parameter + ")"
		}
		i := slices.IndexFunc(groups, func(g aspect) bool { return g.name == name })
		if i < 0 {
			groups = append(groups, aspect{name: name, first: f, count: 1})
			continue
		}
		groups[i].count++
	}
	return groups
}

// byCount lists the keys of counts, each a cause or a function, by how many
// functions each stops, most first, then alphabetically.
func byCount(counts map[string]int) []string {
	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a string, b string) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
	return keys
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
