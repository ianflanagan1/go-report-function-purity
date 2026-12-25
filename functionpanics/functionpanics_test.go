package functionpanics_test

import (
	"testing"

	"github.com/ianflanagan1/go-facts-proven-non-throwing/provennonthrowing"

	"github.com/ianflanagan1/go-report-function-purity/functionpanics"
)

func function(name string, failures ...provennonthrowing.Failure) functionpanics.Function {
	return functionpanics.Function{Package: "example.com/a", Name: name, Verdict: provennonthrowing.Verdict{Failures: failures}}
}

// outOfRange is a panic that the runtime raises for an index.
func outOfRange(position string, via ...string) provennonthrowing.Failure {
	return provennonthrowing.Failure{
		Operation: "slice-index-read", Cause: "the index can be out of range", Thrown: provennonthrowing.ThrownByRuntime,
		ThrownType: "", NilParameter: "", Goroutine: provennonthrowing.GoroutineOwn, Timing: provennonthrowing.TimingInCall, Position: position, Via: via,
	}
}

// statement is a panic statement with a string.
func statement(position string, goroutine provennonthrowing.GoroutineKind) provennonthrowing.Failure {
	return provennonthrowing.Failure{
		Operation: "panic", Cause: "a panic statement", Thrown: provennonthrowing.ThrownPlain,
		ThrownType: "string", NilParameter: "", Goroutine: goroutine, Timing: provennonthrowing.TimingInCall, Position: position, Via: nil,
	}
}

// nilParameter is a panic that needs the parameter called name to be nil.
func nilParameter(name string, position string) provennonthrowing.Failure {
	return provennonthrowing.Failure{
		Operation: "pointer-field-read", Cause: "a nil pointer", Thrown: provennonthrowing.ThrownByRuntime,
		ThrownType: "", NilParameter: name, Goroutine: provennonthrowing.GoroutineOwn, Timing: provennonthrowing.TimingInCall, Position: position, Via: nil,
	}
}

func check(t *testing.T, want string, functions ...functionpanics.Function) {
	t.Helper()
	if got := functionpanics.Render("/root", functions); got != want {
		t.Errorf("Render gave\n%s\nwant\n%s", got, want)
	}
}

func TestEachWayAFunctionCanPanicShowsItsFirstPanicAndHowManyThereAre(t *testing.T) {
	t.Parallel()
	check(t, `example.com/a
✅ Double
❌ Sum
slice-index-read 1/2: the index can be out of range, at a.go:4:9
panic 1/1: a panic statement with a value of type string, at a.go:5:2

2 functions: 1 proven, 1 not proven.
`,
		function("Double"),
		function("Sum", outOfRange("/root/a.go:4:9"), statement("/root/a.go:5:2", provennonthrowing.GoroutineOwn), outOfRange("/root/a.go:6:9")),
	)
}

func TestAPanicInAnotherFunctionNamesTheCallsOnTheWayToIt(t *testing.T) {
	t.Parallel()
	check(t, `example.com/a
❌ Sum
slice-index-read 1/1: the index can be out of range, at /mod/b/b.go:4:9 via example.com/b.At > example.com/b.at

1 functions: 0 proven, 1 not proven.
`,
		function("Sum", outOfRange("/mod/b/b.go:4:9", "example.com/b.At", "example.com/b.at")),
	)
}

func TestAPanicInAGoroutineIsAWayOfItsOwn(t *testing.T) {
	t.Parallel()
	check(t, `example.com/a
❌ Start
panic 1/1: a panic statement with a value of type string, at a.go:4:9
panic in a goroutine 1/1: a panic statement with a value of type string, at a.go:5:9

1 functions: 0 proven, 1 not proven.
`,
		function("Start", statement("/root/a.go:4:9", provennonthrowing.GoroutineOwn), statement("/root/a.go:5:9", provennonthrowing.GoroutineStarted)),
	)
}

func TestTheTallyCountsTheFunctionsThatPanicOnlyWhereAParameterIsNil(t *testing.T) {
	t.Parallel()
	check(t, `example.com/a
❌ Name
pointer-field-read if u is nil 1/1: a nil pointer, at a.go:4:9
❌ Both
pointer-field-read if u is nil 1/1: a nil pointer, at a.go:8:9
slice-index-read 1/1: the index can be out of range, at a.go:9:9

2 functions: 0 proven, 2 not proven, 1 of them only because a parameter can be nil.
`,
		function("Name", nilParameter("u", "/root/a.go:4:9")),
		function("Both", nilParameter("u", "/root/a.go:8:9"), outOfRange("/root/a.go:9:9")),
	)
}

func TestOnlyTheFiveWaysThroughTheFewestCallsAreListed(t *testing.T) {
	t.Parallel()
	check(t, `example.com/a
❌ Run
slice-index-read 1/2: the index can be out of range, at a.go:9:9
pointer-field-read if a is nil 1/1: a nil pointer, at a.go:1:1
pointer-field-read if b is nil 1/1: a nil pointer, at a.go:2:1
pointer-field-read if c is nil 1/1: a nil pointer, at a.go:3:1
pointer-field-read if d is nil 1/1: a nil pointer, at a.go:4:1
and 1 more ways

1 functions: 0 proven, 1 not proven.
`,
		function("Run", outOfRange("/root/a.go:8:9", "example.com/a.at"), outOfRange("/root/a.go:9:9"),
			nilParameter("a", "/root/a.go:1:1"), nilParameter("b", "/root/a.go:2:1"), nilParameter("c", "/root/a.go:3:1"),
			nilParameter("d", "/root/a.go:4:1"), statement("/root/a.go:7:1", provennonthrowing.GoroutineStarted)),
	)
}

func TestAMethodWhoseReceiverCanBeNilSaysSo(t *testing.T) {
	t.Parallel()
	check(t, `example.com/a
❌ (*Counter).Reset
pointer-field-read if the receiver is nil 1/1: a nil pointer, at a.go:4:9

1 functions: 0 proven, 1 not proven, 1 of them only because a parameter can be nil.
`,
		function("(*Counter).Reset", nilParameter("this", "/root/a.go:4:9")),
	)
}
