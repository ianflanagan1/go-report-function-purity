# go-report-function-purity

A command with two reports on a Go project's functions. `report` gives the
verdict
[go-facts-proven-purity](https://github.com/ianflanagan1/go-facts-proven-purity) gives each function the
project declares: proven-purity-preserving or not, and for each one not
proven, each aspect it fails with that aspect's first failure. It ends with
how many functions are proven, then the functions of the standard library
with no catalog entry that failures go through, by how many functions fail
through each, so the ones most worth vetting for the catalog come first, with
the methods that no code names apart from the rest.

`report-panics` gives the verdict of
[go-facts-proven-non-throwing](https://github.com/ianflanagan1/go-facts-proven-non-throwing): whether each
function is shown never to panic, and for each one not shown so, the ways it
can.

It checks nothing: it fails only when a package doesn't load or type-check,
never because a function isn't proven.

## Using it

In a project that uses go-preset-ianf-strict-2:

```sh
devbox run -- task purity-report
```

That runs, in the project's directory:

```sh
go run github.com/ianflanagan1/go-report-function-purity/cmd/go-report-function-purity report ./...
```

For the report on panics:

```sh
devbox run -- task throw-report
```

That runs the same command with `report-panics` in place of `report`. Each
takes any package patterns the go command does, and reads no test files.

## The report on panics

This is part of what `report-panics ./...` prints for clikit:

```
github.com/ianflanagan1/clikit
…
❌ clikit.ParseNoArguments
(*flag.FlagSet).Parse 1/1: the operation-catalog says that it can panic, at clikit.go:100:25
pointer-field-read if flagSet is nil 1/3: a nil pointer, at /…/src/flag/flag.go:440:11 via (*flag.FlagSet).Name
✅ clikit.findCommand
✅ clikit.ignoreHelp
…

5 functions: 2 proven, 3 not proven.
```

Under a function not proven is a line for each way it can panic: the
operation that panics, in code-rulebook's name for it, or the function of the
standard library that the operation-catalog says can; how many of its panics
are of that way; why the first can happen; and where it is, with the calls on
the way to it. `1/3` shows the first of three. `if flagSet is nil` marks
a panic that only passing nil for that parameter causes, so a caller that
never does has nothing to fear from it, and `in a goroutine` one that no
recover in the function or its callers can stop. A function with more than
five ways shows the five through the fewest calls, then how many more there
are.

The last line counts the functions proven, and how many of the others
can panic only where a parameter is nil.

Not proven doesn't mean that a function will panic: only that the analyzer
couldn't show that it never does. Its README says what it can show.

## The report on purity

```
github.com/ianflanagan1/clikit
…
✅ clikit.findCommand
❌ clikit.ignoreHelp
mutable-ambient-read 1/1: errors.Is runs code through its err, from what flag.ErrHelp holds, which the check can't trace, at clikit.go:122:14
ambient-write 1/2: errors.Is runs code through its err, from what flag.ErrHelp holds, which the check can't trace, at clikit.go:122:14
argument-changing(err) 1/1: errors.Is runs code through its err, from what flag.ErrHelp holds, which the check can't trace, so it may change what it is passed, at clikit.go:122:14
identity-reading(err) 1/3: errors.Is runs code through its err, from what flag.ErrHelp holds, which the check can't trace, so it may compare what it is passed by identity, at clikit.go:122:14
within-run-platform-variance 1/1: errors.Is runs code through its err, from what flag.ErrHelp holds, which the check can't trace, at clikit.go:122:14
❌ clikit.writeUsage
mutable-ambient-read 1/2: (*flag.FlagSet).PrintDefaults reads global-state, at clikit.go:134:23 via (*flag.FlagSet).PrintDefaults
ambient-write 1/1: (*flag.FlagSet).PrintDefaults writes console, at clikit.go:134:23 via (*flag.FlagSet).PrintDefaults

5 functions: 1 proven, 4 not proven.
```

That is what `report ./...` prints for clikit, without its first two
functions. Under a function not proven, each aspect it fails has a line with
the first failure of that aspect and how many failures of it there are:
`ambient-write 1/2` shows the first of its two ambient-write failures.

Failures can go through functions of the standard library that the
operation-catalog has no entry for, as some of basicimporter's do:

```
❌ main.main
mutable-ambient-read 1/17: (*os.File).ReadFrom runs code through its r, from what os.Args holds, which the check can't trace, at cmd/basicimporter/main.go:26:22
ambient-write 1/56: (*os.File).ReadFrom runs code through its r, from what os.Args holds, which the check can't trace, at cmd/basicimporter/main.go:26:22
within-run-platform-variance 1/11: (*os.File).ReadFrom runs code through its r, from what os.Args holds, which the check can't trace, at cmd/basicimporter/main.go:26:22
foreign-code 1/1: internal/poll.fdopendir has no Go body the check can read, at cmd/basicimporter/main.go:26:22 via (*internal/poll.FD).OpenDir
through uncataloged standard library, 7 of 85 failures: methods of *internal/poll.FD, methods of *syscall.Iovec
…

15 functions: 6 proven, 9 not proven.

Methods with no catalog entry that no code names, reached only because code that can run any method of a value gets one of their type, by how many functions fail through the type's:
  1  *internal/poll.FD: Accept, Close, Dup, …, Writev
  1  *syscall.Iovec: SetLen
```

The report cuts nothing: `…` stands here for more functions, and more
methods of `*internal/poll.FD`. The analyzer judged each such function by
reading its body, which is stricter than an entry can be: an entry that
someone has vetted against the function's source can set aside state the
standard library keeps for itself. The line that ends a function's entry names those its failures go through,
and says how many of its failures go through one. Up to two sections
at the end tell them apart by how the code reaches them, each left out where
it would list nothing, as the first is here:

- **Those that the code or a dependency names**, by calling them or taking
  them as values. These are the ones to vet.
- **The methods that no code names**, under the type that has them. A value
  of the type was built, or passed to code that can run any method of it, as
  `fmt.Sprint(flagSet)` can run those of `*flag.FlagSet`. An entry for one
  can matter too, where it is a method the code could call: that call fails
  through `(*flag.FlagSet).Output`, which has no entry. A method of an
  internal package's type, such as `*internal/poll.FD`, which an `*os.File`
  holds, is seldom worth one. A method that any code names is in the first
  section only.

Each line counts the functions that fail through the function, or through a
method of the type, and how many of those have no other cause, so would be
proven if vetted entries recorded nothing that fails them. It suggests what
to vet, never what the entry should say.

The functions named are every one that stands behind a failure, not only
those behind the failures shown: a failure through a function the code
calls stands for all that function's failures of the same aspect, and names
each such function of the standard library that any of them goes through. So
an entry that says no more than the analyzer read in the function's body
uncovers no other behind it. One that says more can: an entry that tags a
parameter as code-running where the body doesn't show it makes each call run
the methods of what it passes there, and lists those that have no entry.

A proven function that may run code its caller supplies, itself or through a
function it calls, names the parameters it may run it through: `✅ iter.Map:
code-running parameters: f`. One that makes a string of a slice's bytes
without copying them names the parameters whose bytes the string shares,
since its caller can change those later:
`✅ text.View: makes a string that shares the bytes of b`.

Each function is listed under its package's import path, by its name qualified
with the package's name, as in `clikit.findCommand`. A method has its receiver
type first: `(*flag.FlagSet).Parse` is the method `Parse` of `*FlagSet` in
package `flag`. Positions in failures are relative to the current directory,
apart from those outside it, which stay absolute.

## How it works

It loads the packages with `golang.org/x/tools/go/packages`, every
dependency's source among them, since both analyzers read that for their
facts, and runs the analyzer with `golang.org/x/tools/go/analysis/checker`,
which hands back each package's typed result. It doesn't run as go vet's
vettool, so the build cache doesn't keep its facts between runs; a run on a
small project takes some ten seconds, and one on a project that imports the
Go type checker several minutes.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run --
task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/go/agent-worktrees`; the other tasks work
without it.
