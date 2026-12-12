# go-report-function-purity

See README.md. `devbox run -- task check` runs every check: vet,
golangci-lint (with exhaustruct and exhaustive), the custom analyzers and the
tests.

- `functionpurity` renders the report from plain values, with no I/O; test
  it with verdicts built in the test. `internal/load` loads the packages and
  runs go-facts-proven-purity; its tests run it on the fixture modules under
  `internal/load/testdata`, outside the workspace (`GOWORK=off`).
  `cmd/go-report-function-purity` is a clikit program with one subcommand,
  `report`.
- It is a report, not a check: it must never exit non-zero because a
  function isn't proven, only when a package doesn't load or type-check.
- code-rulebook registers it as the tool `go-report-function-purity` and the
  addon `function-purity-report`, which go-preset-ianf-strict-2 requires and
  runs as its `purity-report` task.

The tasks and linter settings come from go-preset-ianf-strict-2
(`~/projects/go/presets/ianf-strict-2`): each task in `Taskfile.yml` runs the
preset's task of the same name from its `Taskfile.project.yml`, and
golangci-lint reads the preset's `.config/.golangci.yml`. Change a check
there, not here.

go-facts-proven-purity, clikit, code-rulebook and the custom analyzers
aren't required in `go.mod` yet. Until they are published and pinned,
`go.work` (not committed, a symlink to `../../shared.go.work`, the workspace
the Go projects in `~/projects/go` share) lists their modules, this module's
among them.
