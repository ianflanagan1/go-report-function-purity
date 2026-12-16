// Command go-report-function-purity prints, for the packages its arguments
// match in the current directory, a verdict on each function they declare:
// report gives go-facts-proven-purity's, and report-panics
// go-facts-proven-non-throwing's. It reads no test files. It fails only when
// a package doesn't load or type-check, never because a function isn't
// proven.
//
//	go-report-function-purity report ./...
//	go-report-function-purity report-panics ./...
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/ianflanagan1/clikit"

	"github.com/ianflanagan1/go-report-function-purity/functionpanics"
	"github.com/ianflanagan1/go-report-function-purity/functionpurity"
	"github.com/ianflanagan1/go-report-function-purity/internal/load"
)

const programName = "go-report-function-purity"

// project is where the packages are loaded from: the directory, and the
// environment the go command runs with.
type project struct {
	dir string
	env []string
}

func main() {
	program := clikit.Program[project]{
		Name: programName,
		Commands: []clikit.Command[project]{
			{Name: "report", Summary: "print each function's verdict: report <package pattern>...", Run: runReport},
			{Name: "report-panics", Summary: "print whether each function can panic: report-panics <package pattern>...", Run: runReportPanics},
		},
		Setup: setup,
	}
	if err := clikit.Run(program, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, programName+":", err)
		os.Exit(1)
	}
}

// setup defines no global flags; the project is the current directory.
func setup(*flag.FlagSet) func() (project, error) {
	return func() (project, error) {
		dir, err := os.Getwd()
		if err != nil {
			return project{}, fmt.Errorf("finding the current directory: %w", err)
		}
		return project{dir: dir, env: os.Environ()}, nil
	}
}

// runReport prints the report on the packages its arguments match.
func runReport(invocation clikit.Invocation[project]) error {
	return printReport(invocation, "report", func(p project, patterns []string) (string, error) {
		functions, err := load.Functions(context.Background(), p.dir, p.env, patterns)
		if err != nil {
			return "", err
		}
		return functionpurity.Render(p.dir, functions), nil
	})
}

// runReportPanics prints the report on the panics of the packages its
// arguments match.
func runReportPanics(invocation clikit.Invocation[project]) error {
	return printReport(invocation, "report-panics", func(p project, patterns []string) (string, error) {
		functions, err := load.PanickingFunctions(context.Background(), p.dir, p.env, patterns)
		if err != nil {
			return "", err
		}
		return functionpanics.Render(p.dir, functions), nil
	})
}

// printReport prints what render gives for the project and the package
// patterns that the arguments of the subcommand called name are.
func printReport(invocation clikit.Invocation[project], name string, render func(p project, patterns []string) (string, error)) error {
	if err := invocation.FlagSet.Parse(invocation.Arguments); err != nil {
		return err
	}
	patterns := invocation.FlagSet.Args()
	if len(patterns) == 0 {
		return errors.New(name + " needs a package pattern, such as ./... for every package")
	}
	p, err := invocation.Load()
	if err != nil {
		return err
	}
	report, err := render(p, patterns)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(invocation.Stdout, report)
	return err
}
