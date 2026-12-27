# go-report-function-purity

See README.md.

## Checks

Every linter, analyzer and unit test runs from the git pre-commit hook,
`.githooks/pre-commit`, which `task setup` turns on. It runs `task
pre-commit`, the fast local gate, which adds what the fixers changed to the
commit. That task refuses to run while the working tree has unstaged changes
or untracked files, so commit with `git add -A && git commit -m "…"`, and
stage everything before running it by hand. No Claude
Code hook checks this project.

Run each as `devbox run -- task <name>`:

| Task | Runs |
|---|---|
| `fix` | Every auto-fixer, fixes applied: `golangci-lint fmt`, the custom fixers, `golangci-lint run --fix` and `go mod tidy`. Fails only when a tool errors, never on a finding it can't fix |
| `fix:check` | The same fixers without fixing; fails if any would change a file |
| `lint` | The project's own rules: the pinned toolchain, no import from `testdata/`, and `coupled` |
| `analyze` | `go vet`, golangci-lint (with exhaustruct, which requires every field in every struct literal, and exhaustive, which requires every constant of an enum in each switch on it), the custom analyzers, govulncheck and deadcode |
| `test:unit` | `go test -race ./...` |
| `test:all` (alias `test`) | `go test -race -tags integration ./...`, the integration tests too: those that run `report-panics`, whose analyzer reads the whole runtime's source, about ten seconds for each |
| `pre-commit` | Refuses unless everything is staged, then `fix`, `lint`, `analyze`, `test:unit`, in that order, then `git add -A`; the hook and `task agent:land` run it |
| `check` | `fix:check`, `lint`, `analyze`, `test:all`; for CI, and changes nothing |

## Tools and layout

- `functionpurity` renders the report on purity, and `functionpanics` the one
  on panics, from plain values, with no I/O; test each with verdicts built in
  the test. `internal/load` loads the packages and runs go-facts-proven-purity
  or go-facts-proven-non-throwing; its tests run it on the fixture modules under
  `internal/load/testdata`, outside the workspace (`GOWORK=off`).
  `cmd/go-report-function-purity` is a clikit program with two subcommands,
  `report` and `report-panics`.
- It is a report, not a check: it must never exit non-zero because a
  function isn't proven, only when a package doesn't load or type-check.
- code-rulebook registers it as the tool `go-report-function-purity` and the
  addons `function-purity-report` and `function-throw-report`, which
  go-preset-ianf-strict-2 requires and runs as its `purity-report` task, with
  `report`, and its `throw-report` task, with `report-panics`.

The tasks and linter settings come from go-preset-ianf-strict-2
(`~/projects/go/presets/ianf-strict-2`): each task in `Taskfile.yml` runs the
preset's task of the same name from its `Taskfile.project.yml`, and
golangci-lint reads the preset's `.config/.golangci.yml`. Change a check
there, not here.

`devbox.json` pins its own tools rather than including the preset's
`plugin.json`. Its `GOTOOLCHAIN` must match the one in `plugin.json`, which
`lint` checks: when the preset moves to a new Go release, change it here too.

go-facts-proven-purity, go-facts-proven-non-throwing, clikit, code-rulebook and the custom analyzers
aren't required in `go.mod` yet. Until they are published and pinned,
`go.work` (not committed, a symlink to `../../shared.go.work`, the workspace
the Go projects in `~/projects/go` share) lists their modules, this module's
among them. While that workspace is in use, the preset skips its `go mod
tidy` step, which can't resolve unpublished modules, and prints a notice.

Parallel agent sessions each work in a slot of the agent worktree pool
(`task agent:start`; see `~/projects/go/agent-worktrees/README.md`), configured by
`.config/agent-worktrees.toml`. A slot is at `~/agent-worktrees/go/reports/function-purity/slot-NN`,
so a path to anything outside the repository must not be relative: each slot
gets its own `go.work`, written from the main checkout's with the slot's path in
place of the main checkout's.

@~/projects/go/agent-worktrees/AGENT.md
