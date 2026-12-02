# tsfio

[![Go Reference](https://pkg.go.dev/badge/github.com/thorsphere/tsfio.svg)](https://pkg.go.dev/github.com/thorsphere/tsfio)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/thorsphere/tsfio)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/thorsphere/tsfio)
![GitHub Top Language](https://img.shields.io/github/languages/top/thorsphere/tsfio)
[![CodeFactor](https://www.codefactor.io/repository/github/thorsphere/tsfio/badge)](https://www.codefactor.io/repository/github/thorsphere/tsfio)
![OSS Lifecycle](https://img.shields.io/osslifecycle/thorsphere/tsfio)

`tsfio` is a Go package for common file and directory operations, path validation, golden-file testing, and text normalization. It requires no runtime configuration and has one direct external dependency: [tserr](https://github.com/thorsphere/tserr).

## Installation

Requires Go 1.27 or later. From your Go module, run:

```sh
go get github.com/thorsphere/tsfio
```

## Safety & Defaults

`CheckFile` and `CheckDir` reject empty paths, blocklisted paths, and existing objects of the wrong type. A missing path can pass validation; each operation decides whether the path needs to exist. `ExistsFile` and `ExistsDir` are `os.Stat` probes, not validators: they check neither the object type nor the blocklist and return `false, nil` for missing paths.

The [non-Windows](inval_unix.go) and [Windows](inval_win.go) blocklists compare cleaned path strings. They are safeguards, not a sandbox or a guarantee that a path stays within a directory. `Path` also does not enforce containment.

- `OpenFile` uses `os.O_RDWR | os.O_APPEND | os.O_CREATE` and does not create missing parent directories. Use `CreateDir` to create directories and their parents.
- Creation modes are `0644` for files and `0755` for directories, subject to OS rules.
- `RemoveFile` and `RemoveDir` return errors for missing paths. `RemoveDir` removes the directory and its contents recursively.

## API

Import the package:

```go
import "github.com/thorsphere/tsfio"
```

### Type Definitions

Define file and directory paths:

```go
type Filename string  // Path to a regular file
type Directory string // Path to a directory
```

### Validation

Use these functions to validate paths independently of a file operation:

```go
func CheckFile(f Filename) error // Validate file paths
func CheckDir(d Directory) error  // Validate directory paths
```

### File Operations

```go
func OpenFile(fn Filename) (*os.File, error)           // Open/create a file
func CloseFile(f *os.File) error                       // Close a file
func WriteStr(fn Filename, s string) error             // Append string to file
func WriteSingleStr(fn Filename, s string) error       // Write string (truncate if exists)
func TouchFile(fn Filename) error                      // Create/update file timestamp
func ReadFile(f Filename) ([]byte, error)              // Read file contents
func RemoveFile(f Filename) error                      // Delete a file
func ResetFile(fn Filename) error                      // Truncate file to empty
func ExistsFile(fn Filename) (bool, error)             // Check whether os.Stat finds the path
func FileSize(fn Filename) (int64, error)              // Get file size in bytes
```

### Directory Operations

```go
func CreateDir(d Directory) error                      // Create directory (with parents)
func ExistsDir(dn Directory) (bool, error)             // Check whether os.Stat finds the path
func RemoveDir(d Directory) error                      // Remove directory and all its contents
```

### File Copy & Append

```go
type Copy struct {
	Src Filename // Source file
	Dst Filename // Destination file
}
func CopyFile(a *Copy) error                           // Copy file contents (dst must not exist)

type Append struct {
	FileA Filename // File to extend
	FileI Filename // File to append
}
func AppendFile(a *Append) error                       // Append one file to another
```

`CopyFile` never overwrites an existing destination. If it fails after creating the destination, it may leave a partial copy. `AppendFile` creates the destination if it is missing.

### Printable Characters

Check or filter characters using `unicode.IsPrint`. These helpers do not normalize line endings.

```go
func Printable(a string) string                        // Remove non-printable runes
func IsPrintable(a []string) (bool, error)             // Check if strings are printable
func RuneToPrintable(r rune) string                    // Convert rune to printable
```

### Golden Files

Golden files live at `testdata/<name>.golden` relative to the working directory. `CreateGoldenFile` writes `Testcase.Data` unchanged, replacing existing contents. `EvalGoldenFile` normalizes CRLF and lone CR to LF on both sides before comparing; other whitespace, including trailing spaces and the presence of a final newline, remains significant.

```go
type Testcase struct {
	Name string // Test case name
	Data string // Test data
}
func GoldenFilePath(name string) (Filename, error)     // Get golden file path
func CreateGoldenFile(tc *Testcase) error              // Create reference golden file
func EvalGoldenFile(tc *Testcase) error                // Compare against golden file
```

### Line Ending Normalization

Convert CRLF and lone CR to LF without changing other bytes. `NormNewlinesBytes` rejects nil input and does not modify the input slice.

```go
func NormNewlinesBytes(i []byte) ([]byte, error)       // Normalize byte slice
func NormNewlinesStr(i string) string                  // Normalize string
```

## Path Helpers

```go
func Sprintf[T Fio](f string, a ...any) T              // Format a path without validating it
func Path(d Directory, f Filename) (Filename, error)   // Validate both inputs and the joined path
```

## Blocked Path Inspection

```go
func InvalDir() []Directory                            // Return a copy of the blocked directories
func InvalFile() []Filename                            // Return a copy of the blocked filenames
```

## Quick Start

`WriteStr` creates a missing file and appends to an existing one. This example writes twice, reads the result, and removes its temporary directory:

```go
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/thorsphere/tsfio"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	dir, err := os.MkdirTemp("", "tsfio-example-*")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(dir))
	}()

	file := tsfio.Filename(filepath.Join(dir, "message.txt"))
	if err := tsfio.WriteStr(file, "Hello, "); err != nil {
		return err
	}
	if err := tsfio.WriteStr(file, "world!"); err != nil {
		return err
	}
	data, err := tsfio.ReadFile(file)
	if err != nil {
		return err
	}
	_, err = fmt.Println(string(data)) // Hello, world!
	return err
}
```

---

## Documentation & Resources

- [Go Package Documentation](https://pkg.go.dev/github.com/thorsphere/tsfio) — Complete API reference
- [Open Source Insights](https://deps.dev/go/github.com%2Fthorsphere%2Ftsfio) — Dependency analysis

---

## ⚖️ License & Commercial Usage

Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)

This project is publicly available under the [PolyForm Noncommercial License 1.0.0](LICENSE.md) (`PolyForm-Noncommercial-1.0.0`). That license permits noncommercial purposes and certain uses by qualifying organizations. If your intended use is not permitted by the public license, contact thorsphere for a separate license.

### 💼 Commercial Licensing & Inquiries

To purchase a commercial license or discuss custom terms, please reach out directly:

- 📩 **Contact:** business at thorsphere dot com
- 💬 **Response Time:** Usually within a couple of business days.

*Please include your company name and a brief overview of your use case so I can provide the right licensing details.*
