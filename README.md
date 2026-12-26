# vet

A small heavily opinionated CLI wrapper for Go analyzers.

It runs:

- Go vet and additional x/tools correctness analyzers
- staticcheck, stylecheck, quickfix and unused
- modernize analyzers
- error-handling, response-body and duration checks
- repository house rules

Output is rendered as short, readable diagnostics.

## Build

`go build -o vet .`

## Usage

`./vet`

Analyze a different build target:

`./vet --os windows --arch amd64 ./...`

The `--os` and `--arch` options default to the operating system and architecture on which `vet` is running. They select one build target per invocation, including its build constraints and platform-specific filename suffixes.

CGO is disabled by default. Enable it with `./vet --cgo`; vet configures Zig as the C and C++ compiler for the selected target.

With no package patterns, vet analyzes `./...`. You can pass explicit package patterns and the options shown by `vet --help`. The tool forces JSON output internally and prints compact lines.

The default checks include `fmtappendf` for conversions such as `[]byte(fmt.Sprintf(...))`. Four additional modernize checks are opt-in because their suggested changes can affect slice nilness, JSON behavior or benchmark results. Use `./vet --checks=inherit,appendclipped,bloop,omitzero,slicesdelete` to run them alongside the default checks.

Use `./vet --fix` to apply safe automatic fixes before reporting any remaining issues. Fix mode applies an analyzer's suggested edit when it provides exactly one fix, including fixes from staticcheck, quickfix, modernize and other Go analyzers. It also handles unambiguous `breathe` spacing changes. Alternative, conflicting and more involved fixes are left unchanged for manual correction.

## Exit codes

- `0` no issues
- `1` diagnostics found
- `2` runtime or setup error
