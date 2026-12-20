package main_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func build(t *testing.T) string {
	t.Helper()
	program := filepath.Join(t.TempDir(), "go-report-function-purity")
	var output bytes.Buffer
	cmd := exec.CommandContext(t.Context(), "go", "build", "-o", program, ".")
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		t.Fatalf("building the program: %v\n%s", err, output.String())
	}
	return program
}

// output is what one run of the program printed and returned.
type output struct {
	stdout string
	stderr string
	err    error
}

// runIn runs the program with arguments in dir, a fixture module outside
// the workspace.
func runIn(t *testing.T, program string, dir string, arguments ...string) output {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), program, arguments...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return output{stdout: stdout.String(), stderr: stderr.String(), err: err}
}

func TestReportPrintsTheVerdictOfEachFunctionInThePackagesTheArgumentsMatch(t *testing.T) {
	t.Parallel()
	program := build(t)

	got := runIn(t, program, filepath.Join("..", "..", "internal", "load", "testdata", "fixture"), "report", "./...")
	if got.err != nil {
		t.Fatalf("report failed: %v\n%s", got.err, got.stderr)
	}

	for _, want := range []string{
		"example.com/fixture\n✅ fixture.Double\n",
		"example.com/fixture/clock\n❌ clock.Now\n",
		"\n5 functions: 2 proven, 3 not proven.\n",
	} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("report printed\n%s\nwithout\n%s", got.stdout, want)
		}
	}
}

func TestReportPanicsNeedsAPackagePattern(t *testing.T) {
	t.Parallel()
	program := build(t)

	if got := runIn(t, program, filepath.Join("..", "..", "internal", "load", "testdata", "fixture"), "report-panics"); got.err == nil {
		t.Error("report-panics succeeded with no package pattern")
	}
}

func TestReportFailsWhenAPackageDoesNotBuild(t *testing.T) {
	t.Parallel()
	program := build(t)

	got := runIn(t, program, filepath.Join("..", "..", "internal", "load", "testdata", "broken"), "report", "./...")
	if got.err == nil {
		t.Fatal("report succeeded on a package that doesn't build")
	}
	if !strings.Contains(got.stderr, "cannot use") {
		t.Errorf("report's error\n%s\ndoesn't give the type error", got.stderr)
	}
}

func TestReportNeedsAPackagePattern(t *testing.T) {
	t.Parallel()
	program := build(t)

	if got := runIn(t, program, filepath.Join("..", "..", "internal", "load", "testdata", "fixture"), "report"); got.err == nil {
		t.Error("report succeeded with no package pattern")
	}
}
