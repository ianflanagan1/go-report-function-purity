// Package load loads a project's packages, runs an analyzer that judges each
// function on them, go-facts-proven-purity or go-facts-proven-non-throwing,
// and gives each function they declare with its verdict.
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

	"github.com/ianflanagan1/go-facts-proven-non-throwing/provennonthrowing"
	"github.com/ianflanagan1/go-facts-proven-purity/provenpurity"

	"github.com/ianflanagan1/go-report-function-purity/functionpanics"
	"github.com/ianflanagan1/go-report-function-purity/functionpurity"
)

// Functions loads the packages patterns match in dir, with env as the go
// command's environment, without their test files, and returns each
// function and method they declare with go-facts-proven-purity's verdict on
// it: the packages by import path, and each one's functions in source order.
// It fails when a package doesn't load or type-check.
func Functions(ctx context.Context, dir string, env []string, patterns []string) ([]functionpurity.Function, error) {
	provenpurityAnalyzer, err := provenpurity.NewAnalyzer()
	if err != nil {
		return nil, fmt.Errorf("building the provenpurity analyzer: %w", err)
	}
	actions, err := analyze(ctx, dir, env, patterns, provenpurityAnalyzer)
	if err != nil {
		return nil, err
	}
	var functions []functionpurity.Function
	for _, act := range actions {
		result, ok := act.Result.(provenpurity.Result)
		if !ok {
			return nil, fmt.Errorf("provenpurity gave %s no result", act.Package.PkgPath)
		}
		for _, fn := range declared(act.Package) {
			if verdict, ok := result.VerdictOf(fn); ok {
				functions = append(functions, functionpurity.Function{Package: act.Package.PkgPath, Name: name(fn), Verdict: verdict})
			}
		}
	}
	return functions, nil
}

// PanickingFunctions is Functions, with go-facts-proven-non-throwing's
// verdict on each function.
func PanickingFunctions(ctx context.Context, dir string, env []string, patterns []string) ([]functionpanics.Function, error) {
	provennonthrowingAnalyzer, err := provennonthrowing.NewAnalyzer()
	if err != nil {
		return nil, fmt.Errorf("building the provennonthrowing analyzer: %w", err)
	}
	actions, err := analyze(ctx, dir, env, patterns, provennonthrowingAnalyzer)
	if err != nil {
		return nil, err
	}
	var functions []functionpanics.Function
	for _, act := range actions {
		result, ok := act.Result.(provennonthrowing.Result)
		if !ok {
			return nil, fmt.Errorf("provennonthrowing gave %s no result", act.Package.PkgPath)
		}
		for _, fn := range declared(act.Package) {
			if verdict, ok := result.VerdictOf(fn); ok {
				functions = append(functions, functionpanics.Function{Package: act.Package.PkgPath, Name: name(fn), Verdict: verdict})
			}
		}
	}
	return functions, nil
}

// analyze loads the packages patterns match, with their dependencies, and
// runs analyzer on them all. It returns what it did with each package
// matched, by import path.
func analyze(ctx context.Context, dir string, env []string, patterns []string, analyzer *analysis.Analyzer) ([]*checker.Action, error) {
	pkgs, err := packages.Load(&packages.Config{
		// Each analyzer reads the source of every dependency for its facts,
		// and each package's module: provenpurity tells the project's own
		// from a dependency's, which is a module at a version, and
		// provennonthrowing the standard library's, which is none.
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
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, pkgs, nil)
	if err != nil {
		return nil, fmt.Errorf("running %s: %w", analyzer.Name, err)
	}
	roots := slices.Clone(graph.Roots)
	slices.SortFunc(roots, func(a *checker.Action, b *checker.Action) int {
		return strings.Compare(a.Package.PkgPath, b.Package.PkgPath)
	})
	for _, act := range roots {
		if act.Err != nil {
			return nil, fmt.Errorf("running %s on %s: %w", analyzer.Name, act.Package.PkgPath, act.Err)
		}
	}
	return roots, nil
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

// declared returns each function and method pkg declares, in source order.
func declared(pkg *packages.Package) []*types.Func {
	var functions []*types.Func
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			source, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if fn, ok := pkg.TypesInfo.Defs[source.Name].(*types.Func); ok {
				functions = append(functions, fn)
			}
		}
	}
	return functions
}

// name returns fn's name qualified by the name of its package, as in
// counting.Double, with its receiver type first for a method, as in
// (*counting.Counter).Reset.
func name(fn *types.Func) string {
	recv := fn.Signature().Recv()
	if recv == nil {
		return fn.Pkg().Name() + "." + fn.Name()
	}
	return "(" + types.TypeString(recv.Type(), (*types.Package).Name) + ")." + fn.Name()
}
