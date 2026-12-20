package load_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ianflanagan1/go-report-function-purity/internal/load"
)

// The fixtures are modules of their own, outside the workspace.
func outsideTheWorkspace() []string {
	return append(os.Environ(), "GOWORK=off")
}

func TestEveryFunctionDeclaredInTheMatchedPackagesGetsItsVerdictInSourceOrder(t *testing.T) {
	t.Parallel()
	dir, err := filepath.Abs(filepath.Join("testdata", "fixture"))
	if err != nil {
		t.Fatal(err)
	}

	functions, err := load.Functions(t.Context(), dir, outsideTheWorkspace(), []string{"./..."})
	if err != nil {
		t.Fatalf("Functions: %v", err)
	}

	got := make([]string, 0, len(functions))
	for _, f := range functions {
		got = append(got, fmt.Sprintf("%s %s proven=%t", f.Package, f.Name, f.Verdict.Proven()))
	}
	want := []string{
		"example.com/fixture fixture.Double proven=true",
		"example.com/fixture fixture.Later proven=false",
		"example.com/fixture (fixture.Counter).Next proven=true",
		"example.com/fixture (*fixture.Counter).Reset proven=false",
		"example.com/fixture/clock clock.Now proven=false",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Functions gave\n%q\nwant\n%q", got, want)
	}
}

// The fixture's dependency is a module at a version, and both modules
// declare a function in a file with a build constraint.
func TestOnlyADeclarationTheProjectSelectsByBuildFailsTheFunctionThatNamesIt(t *testing.T) {
	t.Parallel()
	dir, err := filepath.Abs(filepath.Join("testdata", "versioned"))
	if err != nil {
		t.Fatal(err)
	}

	functions, err := load.Functions(t.Context(), dir, outsideTheWorkspace(), []string{"./..."})
	if err != nil {
		t.Fatalf("Functions: %v", err)
	}

	got := make([]string, 0, len(functions))
	for _, f := range functions {
		got = append(got, fmt.Sprintf("%s %s proven=%t", f.Package, f.Name, f.Verdict.Proven()))
	}
	want := []string{
		"example.com/project project.CallsTheDependencys proven=true",
		"example.com/project project.CallsItsOwn proven=false",
		"example.com/project project.separator proven=true",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Functions gave\n%q\nwant\n%q", got, want)
	}
}

func TestAPackageThatDoesNotBuildIsAnError(t *testing.T) {
	t.Parallel()
	dir := filepath.Join("testdata", "broken")

	if _, err := load.Functions(t.Context(), dir, outsideTheWorkspace(), []string{"./..."}); err == nil {
		t.Error("Functions gave no error for a package that doesn't build")
	}
}
