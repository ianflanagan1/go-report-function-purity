// Package load loads a project's packages, runs go-facts-proven-purity on
// them and gives each function they declare with its verdict.
package load

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/ianflanagan1/go-facts-proven-purity/provenpurity"

	"github.com/ianflanagan1/go-report-function-purity/functionpurity"
)

// Functions loads the packages patterns match in dir, with env as the go
// command's environment, without their test files, and returns each
// function and method they declare with its verdict: the packages by import
// path, and each one's functions in source order. It fails when a package
// doesn't load or type-check.
func Functions(ctx context.Context, dir string, env []string, patterns []string) ([]functionpurity.Function, error) {
	provenpurityAnalyzer, err := provenpurity.NewAnalyzer()
	if err != nil {
		return nil, fmt.Errorf("building the provenpurity analyzer: %w", err)
	}
	pkgs, err := packages.Load(&packages.Config{
		// go-facts-proven-purity reads the source of every dependency for
		// its facts, and each package's module to tell the project's own
		// from a dependency's, which is a module at a version.
		Mode:       packages.LoadAllSyntax | packages.NeedModule,
		Context:    ctx,
		Logf:       nil,
		Dir:        dir,
		Env:        env,
		BuildFlags: nil,
		Fset:       nil,
		ParseFile:  nil,
		Tests:      false,
		Overlay:    nil,
	}, patterns...)
	if err != nil {
		return nil, fmt.Errorf("loading %s: %w", strings.Join(patterns, " "), err)
	}
	if err := loadErrors(pkgs); err != nil {
		return nil, err
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{provenpurityAnalyzer}, pkgs, nil)
	if err != nil {
		return nil, fmt.Errorf("running provenpurity: %w", err)
	}
	roots := slices.Clone(graph.Roots)
	slices.SortFunc(roots, func(a *checker.Action, b *checker.Action) int {
		return strings.Compare(a.Package.PkgPath, b.Package.PkgPath)
	})
	var functions []functionpurity.Function
	for _, act := range roots {
		if act.Err != nil {
			return nil, fmt.Errorf("running provenpurity on %s: %w", act.Package.PkgPath, act.Err)
		}
		result, ok := act.Result.(provenpurity.Result)
		if !ok {
			return nil, fmt.Errorf("provenpurity gave %s no result", act.Package.PkgPath)
		}
		functions = append(functions, declared(act.Package, result)...)
	}
	return functions, nil
}

// loadErrors joins the errors of every package that didn't load or
// type-check, each dependency's among them.
func loadErrors(pkgs []*packages.Package) error {
	var errs []error
	packages.Visit(pkgs, nil, func(pkg *packages.Package) {
		for _, e := range pkg.Errors {
			errs = append(errs, e)
		}
	})
	if len(errs) > 0 {
		return fmt.Errorf("loading the packages: %w", errors.Join(errs...))
	}
	return nil
}

// declared returns each function and method pkg declares, in source order,
// with the verdict result gives it.
func declared(pkg *packages.Package, result provenpurity.Result) []functionpurity.Function {
	var functions []functionpurity.Function
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			if f, ok := function(pkg, result, decl); ok {
				functions = append(functions, f)
			}
		}
	}
	return functions
}

// function returns the function or method decl declares, with the verdict
// result gives it, and false when decl declares none.
func function(pkg *packages.Package, result provenpurity.Result, decl ast.Decl) (functionpurity.Function, bool) {
	fd, ok := decl.(*ast.FuncDecl)
	if !ok {
		return functionpurity.Function{}, false
	}
	fn, ok := pkg.TypesInfo.Defs[fd.Name].(*types.Func)
	if !ok {
		return functionpurity.Function{}, false
	}
	verdict, ok := result.VerdictOf(fn)
	if !ok {
		return functionpurity.Function{}, false
	}
	return functionpurity.Function{
		Package: pkg.PkgPath,
		Name:    name(fn),
		Verdict: verdict,
	}, true
}

// name returns fn's name, with its receiver type first for a method, as in
// (*Counter).Reset, written relative to fn's package.
func name(fn *types.Func) string {
	recv := fn.Signature().Recv()
	if recv == nil {
		return fn.Name()
	}
	return "(" + types.TypeString(recv.Type(), types.RelativeTo(fn.Pkg())) + ")." + fn.Name()
}
