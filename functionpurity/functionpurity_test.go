package functionpurity_test

import (
	"testing"

	"github.com/ianflanagan1/go-facts-proven-purity/provenpurity"

	"github.com/ianflanagan1/go-report-function-purity/functionpurity"
)

func proven(codeRunning ...string) provenpurity.Verdict {
	return provenpurity.Verdict{Failures: nil, CodeRunningParameters: codeRunning, ResultRunningParameters: nil, ShallowChangedParameters: nil, ArgumentFilledParameters: nil, Gives: provenpurity.GivesNoActingCode, ConvertedTypeParameters: nil, SharedParameters: nil}
}

// sharing is the verdict of a proven function that runs its caller's code
// through codeRunning, and makes a string that shares the bytes of shared.
func sharing(codeRunning []string, shared []string) provenpurity.Verdict {
	return provenpurity.Verdict{Failures: nil, CodeRunningParameters: codeRunning, ResultRunningParameters: nil, ShallowChangedParameters: nil, ArgumentFilledParameters: nil, Gives: provenpurity.GivesNoActingCode, ConvertedTypeParameters: nil, SharedParameters: shared}
}

func failing(failures ...provenpurity.Failure) provenpurity.Verdict {
	return provenpurity.Verdict{Failures: failures, CodeRunningParameters: nil, ResultRunningParameters: nil, ShallowChangedParameters: nil, ArgumentFilledParameters: nil, Gives: provenpurity.GivesNoActingCode, ConvertedTypeParameters: nil, SharedParameters: nil}
}

func failure(aspect provenpurity.Aspect, cause string, position string, via ...string) provenpurity.Failure {
	return provenpurity.Failure{Aspect: aspect, Parameter: "", Cause: cause, Position: position, Via: via, Uncataloged: provenpurity.Uncataloged{Named: nil, Held: nil}}
}

// uncataloged is a failure that goes through name, a function of the
// standard library with no catalog entry.
func uncataloged(name string, aspect provenpurity.Aspect, cause string, position string, via ...string) provenpurity.Failure {
	return standingFor([]string{name}, aspect, cause, position, via...)
}

// standingFor is a failure that stands for several, which go through
// names, functions of the standard library with no catalog entry.
func standingFor(names []string, aspect provenpurity.Aspect, cause string, position string, via ...string) provenpurity.Failure {
	return goingThrough(provenpurity.Uncataloged{Named: names, Held: nil}, aspect, cause, position, via...)
}

// goingThrough is a failure that goes through functions.
func goingThrough(functions provenpurity.Uncataloged, aspect provenpurity.Aspect, cause string, position string, via ...string) provenpurity.Failure {
	return provenpurity.Failure{Aspect: aspect, Parameter: "", Cause: cause, Position: position, Via: via, Uncataloged: functions}
}

func function(pkg string, name string, verdict provenpurity.Verdict) functionpurity.Function {
	return functionpurity.Function{Package: pkg, Name: name, Verdict: verdict}
}

func TestTheReportListsEachFunctionUnderItsPackageWithItsVerdict(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "Double", proven()),
		function("example.com/a", "(*Counter).Reset", failing(
			provenpurity.Failure{
				Aspect: provenpurity.AspectArgumentChanging, Parameter: "this",
				Cause: "pointer-field-write changes what its x is bound to", Position: "/root/a/a.go:10:2", Via: nil,
				Uncataloged: provenpurity.Uncataloged{Named: nil, Held: nil},
			},
		)),
		function("example.com/a/b", "Later", failing(
			failure(provenpurity.AspectMutableAmbientRead, "time.Now reads clock", "/root/a/b/b.go:6:9", "clock.Now", "clock.read"),
			failure(provenpurity.AspectWithinRunPlatformVariance, "panic reads runtime-settings", "/root/a/b/b.go:7:2"),
		)),
	})

	want := `example.com/a
✅ Double
❌ (*Counter).Reset
argument-changing(this) 1/1: pointer-field-write changes what its x is bound to, at a/a.go:10:2
example.com/a/b
❌ Later
mutable-ambient-read 1/1: time.Now reads clock, at a/b/b.go:6:9 via clock.Now > clock.read
within-run-platform-variance 1/1: panic reads runtime-settings, at a/b/b.go:7:2

3 functions: 1 proven, 2 not proven.
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestAProvenFunctionNamesItsCodeRunningParameters(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "Map", proven("f", "g")),
	})

	want := `example.com/a
✅ Map: code-running parameters: f, g

1 functions: 1 proven, 0 not proven.
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestAProvenFunctionNamesTheParametersWhoseBytesAStringItMakesShares(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "View", sharing(nil, []string{"b", "c"})),
		function("example.com/a", "Each", sharing([]string{"f"}, []string{"b"})),
	})

	want := `example.com/a
✅ View: makes a string that shares the bytes of b, c
✅ Each: code-running parameters: f; makes a string that shares the bytes of b

2 functions: 2 proven, 0 not proven.
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestAPositionOutsideTheRootStaysAbsolute(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "A", failing(
			failure(provenpurity.AspectMutableAmbientRead, "yaml init reads global-state", "/mod/yaml/decode.go:335:19"),
		)),
	})

	want := `example.com/a
❌ A
mutable-ambient-read 1/1: yaml init reads global-state, at /mod/yaml/decode.go:335:19

1 functions: 0 proven, 1 not proven.
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestEachFailedAspectShowsItsFirstFailureAndHowManyFailuresItHas(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "Run", failing(
			failure(provenpurity.AspectMutableAmbientRead, "time.Now reads clock", "/root/a.go:4:9"),
			failure(provenpurity.AspectAmbientWrite, "os.Setenv writes environment", "/root/a.go:5:2"),
			failure(provenpurity.AspectMutableAmbientRead, "os.Getenv reads environment", "/root/a.go:6:9"),
			failure(provenpurity.AspectMutableAmbientRead, "rand.Int reads randomness", "/root/a.go:7:9"),
		)),
	})

	want := `example.com/a
❌ Run
mutable-ambient-read 1/3: time.Now reads clock, at a.go:4:9
ambient-write 1/1: os.Setenv writes environment, at a.go:5:2

1 functions: 0 proven, 1 not proven.
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestAFunctionNotProvenNamesTheUncatalogedStandardLibraryFunctionsItsFailuresGoThrough(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "ParseHost", failing(
			uncataloged("net/netip.ParseAddr", provenpurity.AspectMutableAmbientRead, "unique.Make reads global-state", "/root/a.go:4:9", "net/netip.ParseAddr", "unique.Make"),
			uncataloged("net/netip.ParseAddr", provenpurity.AspectAmbientWrite, "unique.Make writes global-state", "/root/a.go:4:9", "net/netip.ParseAddr", "unique.Make"),
		)),
		function("example.com/a", "Stamp", failing(
			failure(provenpurity.AspectMutableAmbientRead, "time.Now reads clock", "/root/a.go:9:9"),
			uncataloged("regexp.MustCompile", provenpurity.AspectMutableAmbientRead, "sync.Pool reads global-state", "/root/a.go:10:9", "regexp.MustCompile"),
			uncataloged("net/netip.ParseAddr", provenpurity.AspectAmbientWrite, "unique.Make writes global-state", "/root/a.go:11:9", "net/netip.ParseAddr", "unique.Make"),
		)),
	})

	want := `example.com/a
❌ ParseHost
mutable-ambient-read 1/1: unique.Make reads global-state, at a.go:4:9 via net/netip.ParseAddr > unique.Make
ambient-write 1/1: unique.Make writes global-state, at a.go:4:9 via net/netip.ParseAddr > unique.Make
through uncataloged standard library, 2 of 2 failures: net/netip.ParseAddr
❌ Stamp
mutable-ambient-read 1/2: time.Now reads clock, at a.go:9:9
ambient-write 1/1: unique.Make writes global-state, at a.go:11:9 via net/netip.ParseAddr > unique.Make
through uncataloged standard library, 2 of 3 failures: net/netip.ParseAddr, regexp.MustCompile

2 functions: 0 proven, 2 not proven.

Standard-library functions with no catalog entry that the code or a dependency names, by how many functions fail through each; vet one before giving it an entry:
  2  net/netip.ParseAddr (the only cause of 1)
  1  regexp.MustCompile
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestAFailureThatStandsForSeveralNamesEachUncatalogedStandardLibraryFunctionTheyGoThrough(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "Main", failing(
			standingFor([]string{"(*flag.FlagSet).Parse", "(*flag.FlagSet).PrintDefaults"},
				provenpurity.AspectAmbientWrite, "os.Exit writes process", "/root/a.go:4:9", "example.com/cli.Run", "(*flag.FlagSet).Parse", "os.Exit"),
			uncataloged("(*flag.FlagSet).Parse",
				provenpurity.AspectForeignCode, "runtime.exit has no Go body the check can read", "/root/a.go:4:9", "example.com/cli.Run", "(*flag.FlagSet).Parse"),
		)),
		function("example.com/a", "Usage", failing(
			uncataloged("(*flag.FlagSet).PrintDefaults",
				provenpurity.AspectAmbientWrite, "os.Stderr is written", "/root/a.go:9:9", "(*flag.FlagSet).PrintDefaults"),
		)),
	})

	want := `example.com/a
❌ Main
ambient-write 1/1: os.Exit writes process, at a.go:4:9 via example.com/cli.Run > (*flag.FlagSet).Parse > os.Exit
foreign-code 1/1: runtime.exit has no Go body the check can read, at a.go:4:9 via example.com/cli.Run > (*flag.FlagSet).Parse
through uncataloged standard library, 2 of 2 failures: (*flag.FlagSet).Parse, (*flag.FlagSet).PrintDefaults
❌ Usage
ambient-write 1/1: os.Stderr is written, at a.go:9:9 via (*flag.FlagSet).PrintDefaults
through uncataloged standard library, 1 of 1 failures: (*flag.FlagSet).PrintDefaults

2 functions: 0 proven, 2 not proven.

Standard-library functions with no catalog entry that the code or a dependency names, by how many functions fail through each; vet one before giving it an entry:
  2  (*flag.FlagSet).PrintDefaults (the only cause of 1)
  1  (*flag.FlagSet).Parse
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestAMethodReachedOnlyThroughAValuesTypeIsListedUnderTheTypeApartFromTheFunctionsTheCodeNames(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "Print", failing(
			goingThrough(provenpurity.Uncataloged{Named: nil, Held: []string{"(*text/tabwriter.Writer).Flush", "(*text/tabwriter.Writer).Init"}},
				provenpurity.AspectMutableAmbientRead, "a read", "/root/a.go:4:9", "(*text/tabwriter.Writer).Flush"),
		)),
		function("example.com/a", "Log", failing(
			failure(provenpurity.AspectMutableAmbientRead, "time.Now reads clock", "/root/a.go:8:9"),
			goingThrough(provenpurity.Uncataloged{Named: []string{"math/rand.Int"}, Held: []string{"(*text/tabwriter.Writer).Write", "(*math/rand.Rand).Int"}},
				provenpurity.AspectAmbientWrite, "a write", "/root/a.go:9:9", "math/rand.Int"),
		)),
	})

	want := `example.com/a
❌ Print
mutable-ambient-read 1/1: a read, at a.go:4:9 via (*text/tabwriter.Writer).Flush
through uncataloged standard library, 1 of 1 failures: methods of *text/tabwriter.Writer
❌ Log
mutable-ambient-read 1/1: time.Now reads clock, at a.go:8:9
ambient-write 1/1: a write, at a.go:9:9 via math/rand.Int
through uncataloged standard library, 1 of 2 failures: math/rand.Int, methods of *math/rand.Rand, methods of *text/tabwriter.Writer

2 functions: 0 proven, 2 not proven.

Standard-library functions with no catalog entry that the code or a dependency names, by how many functions fail through each; vet one before giving it an entry:
  1  math/rand.Int

Methods with no catalog entry that no code names, reached only because code that can run any method of a value gets one of their type, by how many functions fail through the type's:
  2  *text/tabwriter.Writer: Flush, Init, Write (the only cause of 1)
  1  *math/rand.Rand: Int
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestAMethodThatAnyFunctionNamesIsListedOnlyAmongTheFunctionsTheCodeNames(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "Flush", failing(
			goingThrough(provenpurity.Uncataloged{Named: []string{"(*text/tabwriter.Writer).Flush"}, Held: []string{"(*text/tabwriter.Writer).Flush"}},
				provenpurity.AspectMutableAmbientRead, "a read", "/root/a.go:4:9", "(*text/tabwriter.Writer).Flush"),
		)),
		function("example.com/a", "Print", failing(
			goingThrough(provenpurity.Uncataloged{Named: nil, Held: []string{"(*text/tabwriter.Writer).Flush"}},
				provenpurity.AspectMutableAmbientRead, "a read", "/root/a.go:8:9", "(*text/tabwriter.Writer).Flush"),
		)),
	})

	want := `example.com/a
❌ Flush
mutable-ambient-read 1/1: a read, at a.go:4:9 via (*text/tabwriter.Writer).Flush
through uncataloged standard library, 1 of 1 failures: (*text/tabwriter.Writer).Flush
❌ Print
mutable-ambient-read 1/1: a read, at a.go:8:9 via (*text/tabwriter.Writer).Flush
through uncataloged standard library, 1 of 1 failures: methods of *text/tabwriter.Writer

2 functions: 0 proven, 2 not proven.

Standard-library functions with no catalog entry that the code or a dependency names, by how many functions fail through each; vet one before giving it an entry:
  2  (*text/tabwriter.Writer).Flush (the only cause of 2)
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestTheReportLeavesOutTheFunctionsTheCodeNamesWhereItNamesNone(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "Print", failing(
			goingThrough(provenpurity.Uncataloged{Named: nil, Held: []string{"(*text/tabwriter.Writer).Flush"}},
				provenpurity.AspectMutableAmbientRead, "a read", "/root/a.go:4:9", "(*text/tabwriter.Writer).Flush"),
		)),
	})

	want := `example.com/a
❌ Print
mutable-ambient-read 1/1: a read, at a.go:4:9 via (*text/tabwriter.Writer).Flush
through uncataloged standard library, 1 of 1 failures: methods of *text/tabwriter.Writer

1 functions: 0 proven, 1 not proven.

Methods with no catalog entry that no code names, reached only because code that can run any method of a value gets one of their type, by how many functions fail through the type's:
  1  *text/tabwriter.Writer: Flush (the only cause of 1)
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}
