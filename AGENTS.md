# Engineering & AI Collaboration Guidelines

These instructions apply throughout the repository. `tsfio` is developed with AI assistance and mandatory human review. Prioritize compatibility, filesystem safety, and regression coverage.

---

## Architecture and Scope

`github.com/thorsphere/tsfio` is a reusable Go library for file and directory I/O, path validation, golden-file testing, and text normalization. It has no runtime configuration: callers pass paths and data explicitly, and the package supplies fixed defaults. Do not add environment-based settings or global configuration.

| Files | Responsibility |
| --- | --- |
| `fio.go` | File and directory operations, including copy, append, and default modes. |
| `fn.go` | `Filename`, `Directory`, `Fio`, path construction, and validation. |
| `inval_unix.go`, `inval_win.go` | Built-in blocklists selected by the `!windows` and `windows` build constraints. |
| `golden.go` | Creation and comparison of golden fixtures. |
| `norm.go`, `printable.go` | Newline normalization and printable-rune helpers. |

Use the Go standard library and the existing `github.com/thorsphere/tserr` dependency. Do not add dependencies, executables, CLI entry points, or HTTP wiring. Cloud Run services and CLI tools may consume the library; deployment and integration belong in those consumers.

## Filesystem Safety and API Contracts

- Use `CheckFile` or `CheckDir` before reading or modifying caller-supplied paths. Validate both operands of copy and append operations. `Path` validates both inputs and the joined result; use `path/filepath` for platform-aware path handling.
- The validators reject empty and blocked paths and existing objects of the wrong type. A missing path can pass validation; existence requirements belong to the operation. `ExistsFile` and `ExistsDir` currently use `os.Stat` after an empty-input check and do not enforce path type or blocklists. Do not use them as validators. For a valid missing path they return `false, nil`, while removal returns an error.
- Treat the platform blocklists as safeguards, not a sandbox or a guarantee of containment within a directory. Keep `InvalDir` and `InvalFile` returning defensive copies. Check both platform variants when changing shared validation; do not assume their lists must be identical.
- Preserve the default `OpenFile` flags (`os.O_RDWR | os.O_APPEND | os.O_CREATE`) and creation modes (`0644` for files, `0755` for directories, subject to OS rules). `OpenFile` does not create parent directories; `CreateDir` does. `WriteStr` appends, `WriteSingleStr` truncates before writing, `CopyFile` rejects an existing destination, and `RemoveDir` is recursive. Do not change these contracts implicitly during a refactor.
- Golden files live at `testdata/<name>.golden` relative to the working directory. `CreateGoldenFile` writes the supplied data; `EvalGoldenFile` normalizes CRLF and CR to LF on both sides before exact comparison. Preserve other whitespace and do not regenerate expected output just to make a failing test pass. Printable helpers follow `unicode.IsPrint`; they are not newline normalizers.
- Return errors to callers rather than logging or panicking. Check errors from filesystem operations and cleanup. Use `tserr` constructors for validation and mismatches, and wrap operation failures with `tserr.Check` or `tserr.Op` as appropriate. Include the relevant path and operation; preserve the primary failure if cleanup also fails.

## Go Style
- **File header:** Every new `.go` file starts with the thorsphere `Required Notice:`
  copyright line and the `PolyForm-Noncommercial-1.0.0` SPDX license header. Keep generator header templates consistent with it.
  In platform-specific files, keep `//go:build` before the package clause and separated by a blank line.
- **Imports:** Precede the import block with `// Import packages` and annotate
  every import inline, e.g. `"strings" // Import the strings package for string manipulation.`
- **Comments:** Doc comment on every declaration — functions (exported
  and unexported), types, and package-level vars/consts. Narrate defensive
  steps inline: `// If the user cancels, return an error.`,
  `// Return no error to indicate success.`
- **Atomic lines:** Comment every code line that carries behavior of its
  own (a call, assignment, branch, or return). Scaffolding lines (braces,
  bare closures) may go without; const-block members each carry their own
  trailing comment.
- **Structs:** Doc comment above every struct declaration, and a purpose
  comment appended to every field line, e.g.
  `Model string // The model identifier for the request.`
- **Consts, vars, and types:** Doc comments open with a complete sentence
  naming the symbol. A type's doc comment states what each instance
  represents or provides; document the zero value's meaning when it is
  not obvious. Grouped consts or vars carry one doc comment for the
  group plus a short end-of-line comment per member; ungrouped
  declarations carry a full doc comment. Typed constants may lean on the
  type's doc comment instead of a group comment. Vars follow the const
  conventions.
- **Function doc comments:** Begin with the function name and state the
  contract, not the implementation: what the function returns, or — for
  functions called for side effects — what it does. Refer to named
  parameters and results directly by name, without backquotes. Name
  results in the signature only when the comment must distinguish
  multiple results; otherwise omit them. Use idiomatic openers:
  "returns" for value-plus-error functions, "reports whether" for
  booleans. A comment that merely restates the function name or narrates
  implementation steps does not satisfy this rule — narration belongs on
  the atomic lines inside the body.
## Tests and Verification

- Add table-driven unit tests for every new feature or package function. Prefer testing public contracts from `package tsfio_test`. Cover success and relevant failures, including nil inputs, wrong path types, missing paths, and content preservation where applicable. Target package coverage above 85%.
- Use `t.TempDir()` and test-owned fixtures. Never write to or delete a real system path to test blocklist enforcement. Build paths with `filepath.Join`, keep tests independent of external binaries, remote services, and elevated privileges, and do not run tests that change the process working directory in parallel.
- For Go changes, use a toolchain that satisfies the version in `go.mod`. Format changed Go files with `gofmt` and check that `gofmt -l .` is silent. Run `go build ./...`, `go test ./...`, and `go vet ./...`; measure coverage with `go test -cover ./...`. For platform-specific changes, verify both Windows and non-Windows variants and distinguish a cross-build from tests run on that platform.

## Changes and Commits

- Keep exported signatures and observable behavior compatible unless a breaking change is explicitly intended. Update all coupled definitions, tests, Go documentation, and README examples affected by a contract change in the same commit.
- Use scoped Conventional Commits: `<type>(<scope>)[!]: <imperative description>`. Keep the header at most 72 bytes and wrap the body at 72 columns. Explain what changed and why, and add a `BREAKING CHANGE:` footer when consumers must adapt.

---

## Human Review and Contributions

All AI-generated code requires human review, hardening, and an optimization pass before submission. Summarize what changed, what was verified, and what remains unverified so reviewers can assess the change. This is an internal workflow: [CONTRIBUTING.md](CONTRIBUTING.md) governs external contributions, and [SECURITY.md](SECURITY.md) governs private vulnerability reporting.
