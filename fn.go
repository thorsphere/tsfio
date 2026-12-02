// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsfio

// Import packages
import (
	"fmt"           // Import fmt to format paths.
	"os"            // Import os to inspect filesystem objects.
	"path/filepath" // Import filepath to handle native paths.
	"runtime"       // Import runtime to select Windows path comparison.
	"strings"       // Import strings to compare blocklist paths.

	"github.com/thorsphere/tserr" // Import tserr to construct validation errors.
)

// Fio constrains type parameters to Filename and Directory.
type Fio interface {
	Filename | Directory
}

// Filename represents a regular file's name or path. The zero value is invalid.
type Filename string

// Directory represents a directory's name or path. The zero value is invalid.
type Directory string

// CheckFile returns an error if f is empty, blocked, or names an existing
// object other than a regular file. A missing path is valid; other stat
// errors are returned. The blocklist is not a containment check.
func CheckFile(f Filename) error {
	// Require a regular file if f exists.
	return checkWrapper(f, false)
}

// CheckDir returns an error if d is empty, blocked, or names an existing
// object other than a directory. A missing path is valid; other stat
// errors are returned. The blocklist is not a containment check.
func CheckDir(d Directory) error {
	// Require a directory if d exists.
	return checkWrapper(d, true)
}

// checkWrapper returns an error for invalid paths or existing objects of the
// wrong type. It expects a directory when dir is true and a regular file otherwise.
func checkWrapper[T Fio](f T, dir bool) error {
	// Return an error if f is an empty string
	if f == "" {
		return tserr.Empty(string(f))
	}
	// Return an error if f contains a blocked directory or filename
	if err := checkInval(f); err != nil {
		return err
	}
	// Retrieve FileInfo of f
	i, err := os.Stat(string(f))
	// Set w to file or directory
	w := "regular file"
	// Select the expected type for directory validation.
	if dir {
		// Use the directory label in type errors.
		w = "directory"
	}
	// If Stat returns no error, then check if expected type matches type of f
	if err == nil {
		// Accept only the requested object type.
		if (dir && i.IsDir()) || (!dir && i.Mode().IsRegular()) {
			// Return no error for a matching object type.
			return nil
		}
		// Return an error otherwise
		return tserr.TypeNotMatching(&tserr.TypeNotMatchingArgs{Actual: string(f), Want: w})
	}
	// If Stat returns an error reporting f does not exist, return nil
	if os.IsNotExist(err) {
		return nil
	}
	// If Stat returns any other error, return the error
	return tserr.Check(&tserr.CheckArgs{F: string(f), Err: err})
}

// checkInval returns an error if f matches a blocked filename or is at or
// beneath a blocked directory.
func checkInval[T Fio](f T) error {
	// Use the same comparison form for the input and the blocklist entries.
	fc := blocklistKey(string(f))
	// Read the internal list without making a defensive copy.
	for _, i := range invalFile {
		// Match only the exact blocked filename.
		if blocklistKey(string(i)) == fc {
			// Report the rejected input.
			return tserr.Forbidden(string(f))
		}
	}
	// Use the native separator to distinguish children from similarly named siblings.
	sep := string(filepath.Separator)
	// Check the internal directory list without copying it.
	for _, i := range invalDir {
		// Normalize the blocked directory for comparison.
		ic := blocklistKey(string(i))
		// Match the directory itself or a prefix ending at a path separator.
		if fc == ic || strings.HasPrefix(fc, strings.TrimSuffix(ic, sep)+sep) {
			// Report the blocked directory.
			return tserr.Forbidden(string(i))
		}
	}
	// No error occurred, return nil
	return nil
}

// blocklistKey returns the cleaned path used for lexical blocklist comparisons.
func blocklistKey(path string) string {
	// Clean redundant separators and dot segments using native path rules.
	clean := filepath.Clean(path)
	// Compare Windows paths without regard to case.
	if runtime.GOOS == "windows" {
		// Fold both the input and the blocklist entry to uppercase.
		return strings.ToUpper(clean)
	}
	// Preserve case on other platforms.
	return clean
}

// Sprintf formats a path using f and a and returns it as a Filename or Directory.
func Sprintf[T Fio](f string, a ...any) T {
	// Format the path without validating it.
	return T(fmt.Sprintf(f, a...))
}

// Path returns the result of joining d and f with filepath.Join. It returns
// an empty path and an error if validation of either input or the joined path fails.
func Path(d Directory, f Filename) (Filename, error) {
	// Return an error in case d contains a blocked directory or filename
	if e := CheckDir(d); e != nil {
		return "", tserr.Check(&tserr.CheckArgs{F: string(d), Err: e})
	}
	// Return an error in case f contains a blocked directory or filename
	if e := CheckFile(f); e != nil {
		return "", tserr.Check(&tserr.CheckArgs{F: string(f), Err: e})
	}
	// Join the validated inputs using the platform's path rules.
	p := Filename(filepath.Join(string(d), string(f)))
	// Return an error in case p contains a blocked directory or filename
	if e := CheckFile(p); e != nil {
		return "", tserr.Check(&tserr.CheckArgs{F: string(p), Err: e})
	}
	// Return the validated joined path.
	return p, nil
}
