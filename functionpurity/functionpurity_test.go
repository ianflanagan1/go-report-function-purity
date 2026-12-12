package functionpurity_test

import (
	"testing"

	"github.com/ianflanagan1/go-facts-proven-purity/provenpurity"

	"github.com/ianflanagan1/go-report-function-purity/functionpurity"
)

func proven(codeRunning ...string) provenpurity.Verdict {
	return provenpurity.Verdict{Failures: nil, CodeRunningParameters: codeRunning}
}

func failing(failures ...provenpurity.Failure) provenpurity.Verdict {
	return provenpurity.Verdict{Failures: failures, CodeRunningParameters: nil}
}

func failure(aspect provenpurity.Aspect, cause string, position string, via ...string) provenpurity.Failure {
	return provenpurity.Failure{Aspect: aspect, Parameter: "", Cause: cause, Position: position, Via: via, Uncataloged: nil}
}

// uncataloged is a failure that goes through name, a function of the
// standard library with no catalog entry.
func uncataloged(name string, aspect provenpurity.Aspect, cause string, position string, via ...string) provenpurity.Failure {
	return standingFor([]string{name}, aspect, cause, position, via...)
}

// standingFor is a failure that stands for several, which go through
// names, functions of the standard library with no catalog entry.
func standingFor(names []string, aspect provenpurity.Aspect, cause string, position string, via ...string) provenpurity.Failure {
	return provenpurity.Failure{Aspect: aspect, Parameter: "", Cause: cause, Position: position, Via: via, Uncataloged: names}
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
				Uncataloged: nil,
			},
		)),
		function("example.com/a/b", "Later", failing(
			failure(provenpurity.AspectAmbientRead, "time.Now reads clock", "/root/a/b/b.go:6:9", "clock.Now", "clock.read"),
			failure(provenpurity.AspectWithinRunPlatformVariance, "panic reads runtime-settings", "/root/a/b/b.go:7:2"),
		)),
	})

	want := `example.com/a
✅ Double: proven
❌ (*Counter).Reset
argument-changing(this) 1/1: pointer-field-write changes what its x is bound to, at a/a.go:10:2
example.com/a/b
❌ Later
ambient-read 1/1: time.Now reads clock, at a/b/b.go:6:9 via clock.Now > clock.read
within-run-platform-variance 1/1: panic reads runtime-settings, at a/b/b.go:7:2

3 functions: 1 proven, 2 not proven.

First failure of each function not proven, by how many functions it stops:
  1  pointer-field-write changes what its x is bound to
  1  time.Now reads clock
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestAProvenFunctionNamesTheParametersThroughWhichItRunsItsCallersCode(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "Map", proven("f", "g")),
	})

	want := `example.com/a
✅ Map: proven; runs its caller's code through f, g

1 functions: 1 proven, 0 not proven.
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestTheFirstFailuresAreCountedMostCommonFirst(t *testing.T) {
	t.Parallel()
	clock := failing(failure(provenpurity.AspectAmbientRead, "time.Now reads clock", "/root/a.go:4:9"))
	panics := failing(failure(provenpurity.AspectAmbientRead, "panic reads runtime-settings", "/root/a.go:9:2"))
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "A", clock),
		function("example.com/a", "B", panics),
		function("example.com/a", "C", panics),
	})

	want := `example.com/a
❌ A
ambient-read 1/1: time.Now reads clock, at a.go:4:9
❌ B
ambient-read 1/1: panic reads runtime-settings, at a.go:9:2
❌ C
ambient-read 1/1: panic reads runtime-settings, at a.go:9:2

3 functions: 0 proven, 3 not proven.

First failure of each function not proven, by how many functions it stops:
  2  panic reads runtime-settings
  1  time.Now reads clock
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestAPositionOutsideTheRootStaysAbsolute(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "A", failing(
			failure(provenpurity.AspectAmbientRead, "yaml init reads global-state", "/mod/yaml/decode.go:335:19"),
		)),
	})

	want := `example.com/a
❌ A
ambient-read 1/1: yaml init reads global-state, at /mod/yaml/decode.go:335:19

1 functions: 0 proven, 1 not proven.

First failure of each function not proven, by how many functions it stops:
  1  yaml init reads global-state
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestEachFailedAspectShowsItsFirstFailureAndHowManyFailuresItHas(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "Run", failing(
			failure(provenpurity.AspectAmbientRead, "time.Now reads clock", "/root/a.go:4:9"),
			failure(provenpurity.AspectAmbientWrite, "os.Setenv writes environment", "/root/a.go:5:2"),
			failure(provenpurity.AspectAmbientRead, "os.Getenv reads environment", "/root/a.go:6:9"),
			failure(provenpurity.AspectAmbientRead, "rand.Int reads randomness", "/root/a.go:7:9"),
		)),
	})

	want := `example.com/a
❌ Run
ambient-read 1/3: time.Now reads clock, at a.go:4:9
ambient-write 1/1: os.Setenv writes environment, at a.go:5:2

1 functions: 0 proven, 1 not proven.

First failure of each function not proven, by how many functions it stops:
  1  time.Now reads clock
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestAFunctionNotProvenNamesTheUncatalogedStandardLibraryFunctionsItsFailuresGoThrough(t *testing.T) {
	t.Parallel()
	got := functionpurity.Render("/root", []functionpurity.Function{
		function("example.com/a", "ParseHost", failing(
			uncataloged("net/netip.ParseAddr", provenpurity.AspectAmbientRead, "unique.Make reads global-state", "/root/a.go:4:9", "net/netip.ParseAddr", "unique.Make"),
			uncataloged("net/netip.ParseAddr", provenpurity.AspectAmbientWrite, "unique.Make writes global-state", "/root/a.go:4:9", "net/netip.ParseAddr", "unique.Make"),
		)),
		function("example.com/a", "Stamp", failing(
			failure(provenpurity.AspectAmbientRead, "time.Now reads clock", "/root/a.go:9:9"),
			uncataloged("regexp.MustCompile", provenpurity.AspectAmbientRead, "sync.Pool reads global-state", "/root/a.go:10:9", "regexp.MustCompile"),
			uncataloged("net/netip.ParseAddr", provenpurity.AspectAmbientWrite, "unique.Make writes global-state", "/root/a.go:11:9", "net/netip.ParseAddr", "unique.Make"),
		)),
	})

	want := `example.com/a
❌ ParseHost
ambient-read 1/1: unique.Make reads global-state, at a.go:4:9 via net/netip.ParseAddr > unique.Make
ambient-write 1/1: unique.Make writes global-state, at a.go:4:9 via net/netip.ParseAddr > unique.Make
through uncataloged standard library, 2 of 2 failures: net/netip.ParseAddr
❌ Stamp
ambient-read 1/2: time.Now reads clock, at a.go:9:9
ambient-write 1/1: unique.Make writes global-state, at a.go:11:9 via net/netip.ParseAddr > unique.Make
through uncataloged standard library, 2 of 3 failures: net/netip.ParseAddr, regexp.MustCompile

2 functions: 0 proven, 2 not proven.

First failure of each function not proven, by how many functions it stops:
  1  time.Now reads clock
  1  unique.Make reads global-state

Standard-library functions with no catalog entry, by how many functions fail through each; vet one before giving it an entry:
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

First failure of each function not proven, by how many functions it stops:
  1  os.Exit writes process
  1  os.Stderr is written

Standard-library functions with no catalog entry, by how many functions fail through each; vet one before giving it an entry:
  2  (*flag.FlagSet).PrintDefaults (the only cause of 1)
  1  (*flag.FlagSet).Parse
`
	if got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}
