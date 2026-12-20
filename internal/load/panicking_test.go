//go:build integration

package load_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ianflanagan1/go-report-function-purity/internal/load"
)

// The analyzer reads the source of all that the fixture imports, the runtime
// included, which takes too long for the commit gate.
func TestEveryFunctionDeclaredInTheMatchedPackagesIsSaidToPanicOrNot(t *testing.T) {
	t.Parallel()
	dir, err := filepath.Abs(filepath.Join("testdata", "fixture"))
	if err != nil {
		t.Fatal(err)
	}

	functions, err := load.PanickingFunctions(t.Context(), dir, outsideTheWorkspace(), []string{"./..."})
	if err != nil {
		t.Fatalf("PanickingFunctions: %v", err)
	}

	got := make([]string, 0, len(functions))
	for _, f := range functions {
		got = append(got, fmt.Sprintf("%s %s proven=%t", f.Package, f.Name, f.Verdict.Proven()))
	}
	want := []string{
		"example.com/fixture fixture.Double proven=true",
		"example.com/fixture fixture.Later proven=true",
		"example.com/fixture (fixture.Counter).Next proven=true",
		"example.com/fixture (*fixture.Counter).Reset proven=false",
		"example.com/fixture/clock clock.Now proven=true",
	}
	if !slices.Equal(got, want) {
		t.Errorf("PanickingFunctions gave\n%q\nwant\n%q", got, want)
	}
}
