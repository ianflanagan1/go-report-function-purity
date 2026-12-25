// Package functionpurity renders a report of the verdict go-facts-proven-purity
// gives each function of a project: each function under its package, proven
// or not, and for one not proven each aspect it fails, with that aspect's
// first failure and how many failures it has, and the functions of the
// standard library with no catalog entry that its failures go through; then
// how many are proven, and how many functions fail through each such
// function of the standard library, so that the ones most worth vetting for
// the catalog come first. Those that the code names come apart from the
// methods it reaches only because a value's type has them.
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
	// Name is its name qualified by its package's name, as in
	// counting.Double; a method's has its receiver type first, as in
	// (*counting.Counter).Reset.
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
	b.WriteString(uncatalogedFunctions(unproven))
	return b.String()
}

const (
	namedHeading = "Standard-library functions with no catalog entry that the code or a dependency names"
	heldHeading  = "Methods with no catalog entry that no code names, reached only because code that can run any method of a value gets one of their type"
)

// uncatalogedFunctions returns the sections that list each function of the
// standard library with no catalog entry that a failure of unproven's
// functions goes through: first each one that some code names, then, under
// the type that has them, the methods that none does. Each function, and
// each such type, comes with how many of unproven fail through it, and how
// many it is the only cause of: those whose every failure goes through it
// alone. A section with nothing to list is left out.
func uncatalogedFunctions(unproven []Function) string {
	named := namedByAny(unproven)
	functions, types := newCauses(), newCauses()
	methods := map[string][]string{}
	for _, f := range unproven {
		through := uncatalogedOf(f.Verdict.Failures)
		unnamed := slices.DeleteFunc(slices.Clone(through.held), func(name string) bool { return named[name] })
		callees := slices.DeleteFunc(slices.Concat(through.named, through.held), func(name string) bool { return !named[name] })
		holders := holdersOf(unnamed)
		for _, name := range unnamed {
			holder, method := splitMethod(name)
			methods[holder] = append(methods[holder], method)
		}
		if len(callees)+len(holders) == 1 && through.failures == len(f.Verdict.Failures) {
			functions.addOnly(callees)
			types.addOnly(holders)
		} else {
			functions.add(callees)
			types.add(holders)
		}
	}
	return namedSection(functions) + heldSection(types, methods)
}

// namedByAny holds each function of the standard library with no catalog
// entry that code names on the way to a failure of any of unproven.
func namedByAny(unproven []Function) map[string]bool {
	named := map[string]bool{}
	for _, f := range unproven {
		for _, name := range uncatalogedOf(f.Verdict.Failures).named {
			named[name] = true
		}
	}
	return named
}

// namedSection lists the functions that some code names, and is empty where
// there are none.
func namedSection(functions causes) string {
	if len(functions.stopped) == 0 {
		return ""
	}
	return "\n" + namedHeading + ", by how many functions fail through each; vet one before giving it an entry:\n" +
		functions.lines(func(name string) string { return name })
}

// heldSection lists each type with its methods that no code names, which
// methods holds by type, and is empty where there are none.
func heldSection(types causes, methods map[string][]string) string {
	if len(types.stopped) == 0 {
		return ""
	}
	return "\n" + heldHeading + ", by how many functions fail through the type's:\n" +
		types.lines(func(holder string) string {
			return holder + ": " + strings.Join(sortedOnce(methods[holder]), ", ")
		})
}

// causes counts, for each thing that functions fail through, how many do,
// and how many have no other cause.
type causes struct {
	stopped map[string]int
	alone   map[string]int
}

func newCauses() causes {
	return causes{stopped: map[string]int{}, alone: map[string]int{}}
}

// add counts one function that fails through each of names.
func (c causes) add(names []string) {
	for _, name := range names {
		c.stopped[name]++
	}
}

// addOnly counts one function that fails through each of names, which are
// its only cause.
func (c causes) addOnly(names []string) {
	c.add(names)
	for _, name := range names {
		c.alone[name]++
	}
}

// lines returns a line for each thing counted, most functions first, which
// shows it as label gives it.
func (c causes) lines(label func(name string) string) string {
	var b strings.Builder
	for _, name := range byCount(c.stopped) {
		fmt.Fprintf(&b, "  %d  %s", c.stopped[name], label(name))
		if c.alone[name] > 0 {
			fmt.Fprintf(&b, " (the only cause of %d)", c.alone[name])
		}
		b.WriteString("\n")
	}
	return b.String()
}

// splitMethod splits the full name of a method, as
// (*text/tabwriter.Writer).Flush, into its receiver type and its own name.
func splitMethod(name string) (string, string) {
	before, after, ok := strings.CutLast(name, ").")
	if !ok {
		return "", name
	}
	return strings.TrimPrefix(before, "("), after
}

// holdersOf lists the receiver types of methods, in order and each once.
func holdersOf(methods []string) []string {
	holders := make([]string, 0, len(methods))
	for _, name := range methods {
		holder, _ := splitMethod(name)
		holders = append(holders, holder)
	}
	return sortedOnce(holders)
}

// sortedOnce lists names in order, each once.
func sortedOnce(names []string) []string {
	sorted := slices.Clone(names)
	slices.Sort(sorted)
	return slices.Compact(sorted)
}

// uncataloged is the functions of the standard library with no catalog
// entry that a function's failures, and the failures each stands for, go
// through, in order, each once, and how many of its failures go through
// one: those that code names, and the methods that it reaches only as ones
// a value's type has.
type uncataloged struct {
	named    []string
	held     []string
	failures int
}

func uncatalogedOf(failures []provenpurity.Failure) uncataloged {
	var named, held []string
	count := 0
	for _, f := range failures {
		if !f.Uncataloged.None() {
			count++
		}
		named = append(named, f.Uncataloged.Named...)
		held = append(held, f.Uncataloged.Held...)
	}
	named = sortedOnce(named)
	held = slices.DeleteFunc(sortedOnce(held), func(name string) bool { return slices.Contains(named, name) })
	return uncataloged{named: named, held: held, failures: count}
}

// text lists the functions named, then each type whose methods are held.
func (u uncataloged) text() string {
	names := slices.Clone(u.named)
	for _, holder := range holdersOf(u.held) {
		names = append(names, "methods of "+holder)
	}
	return strings.Join(names, ", ")
}

// line returns f's entry in the report: its verdict, for a proven function
// what its proof leaves to its caller, and for a function not proven, a line
// for each aspect it fails, with that aspect's first failure and how many
// failures the aspect has, then a line for the functions of the standard
// library with no catalog entry that its failures go through, or the types
// whose methods they are where no code names them, with how many of its
// failures do.
func line(root string, f Function) string {
	if f.Verdict.Proven() {
		return "✅ " + f.Name + leftToCaller(f.Verdict) + "\n"
	}
	var entry strings.Builder
	entry.WriteString("❌ " + f.Name + "\n")
	for _, g := range aspects(f.Verdict.Failures) {
		fmt.Fprintf(&entry, "%s 1/%d: %s\n", g.name, g.count, failureText(root, g.first))
	}
	if through := uncatalogedOf(f.Verdict.Failures); through.failures > 0 {
		fmt.Fprintf(&entry, "through uncataloged standard library, %d of %d failures: %s\n",
			through.failures, len(f.Verdict.Failures), through.text())
	}
	return entry.String()
}

// leftToCaller returns what the entry of a proven function whose verdict is
// v says after its name, which is what the proof leaves to its caller: the
// parameters it may run its caller's code through, and those whose bytes a
// string that it makes shares, which the caller can change later.
func leftToCaller(v provenpurity.Verdict) string {
	var left []string
	if len(v.CodeRunningParameters) > 0 {
		left = append(left, "code-running parameters: "+strings.Join(v.CodeRunningParameters, ", "))
	}
	if len(v.SharedParameters) > 0 {
		left = append(left, "makes a string that shares the bytes of "+strings.Join(v.SharedParameters, ", "))
	}
	if len(left) == 0 {
		return ""
	}
	return ": " + strings.Join(left, "; ")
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

// byCount lists the keys of counts, each a function of the standard library,
// by how many functions fail through each, most first, then alphabetically.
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
