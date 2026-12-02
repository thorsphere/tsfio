// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

// Package tsfio provides a file I/O toolkit that extends the standard library with
// utility functions for common file operations and testing workflows.
//
// # Overview
//
// tsfio offers enhanced file handling with built-in safety features:
//   - File operations validate that paths point to regular files or directories only.
//   - Access to system-critical directories and files is blocked on Linux and Windows
//     (see inval_unix.go and inval_win.go for details).
//   - All errors are returned in JSON format using tserr for structured error handling.
//
// # Default File Modes
//
// File and directory operations use sensible defaults:
//   - Files are opened with read-write, append, and create flags (os.O_RDWR | os.O_APPEND | os.O_CREATE).
//   - File permissions default to 0644 (readable by all, writable by owner).
//   - Directory permissions default to 0755 (full access for owner, read/execute for others).
//
// # Features
//
// Printable: Filter non-printable characters from strings and runes.
//
// Golden Files: Manage gold standard test outputs for regression testing. Store expected
// output in golden files and compare against actual results to detect unintended changes.
//
// Normalization: Standardize line endings across platforms. Converts Windows (CR LF) and
// Mac (CR) line endings to Unix line feed format (LF).
package tsfio

// Import packages
import (
	"fmt"           // Import fmt to format operation details.
	"io/fs"         // Import fs for file modes.
	"os"            // Import os for filesystem operations.
	"path/filepath" // Import filepath to handle native paths.
	"time"          // Import time to update file timestamps.

	"github.com/thorsphere/tserr" // Import tserr for structured errors.
)

// The constants define the default open flags and creation modes.
const (
	flags int         = os.O_APPEND | os.O_CREATE | os.O_RDWR // Open for read, append, and creation.
	fperm fs.FileMode = 0644                                  // Default permissions for new files.
	dperm fs.FileMode = 0755                                  // Default permissions for new directories.
)

// OpenFile opens the named file fn with default flags and permission bits. If the file does
// not exist, it is created. If the directory to the file does not exist, the file will
// not be created and OpenFile returns an error.
// If opened successfully, the file is returned and can be used for
// file input output and error is nil.
func OpenFile(fn Filename) (*os.File, error) {
	// Return nil and error in case fn contains a blocked directory or filename
	if e := CheckFile(fn); e != nil {
		return nil, tserr.Check(&tserr.CheckArgs{F: string(fn), Err: e})
	}
	// Get directory of filename, if it contains a path
	if dn := Directory(filepath.Dir(string(fn))); dn != "" {
		// Check if directory exists
		b, err := ExistsDir(dn)
		// Return nil and an error if ExistsDir fails
		if err != nil {
			return nil, tserr.Op(&tserr.OpArgs{Op: "ExistsDir", Fn: string(dn), Err: err})
		}
		// Return nil and an error if the directory does not exist
		if !b {
			return nil, tserr.NotExistent("directory " + string(dn))
		}
	}
	// Open file with default flags and permission bits
	f, err := os.OpenFile(string(fn), flags, fperm)
	// In case of an error, return nil and error
	if err != nil {
		return nil, tserr.Op(&tserr.OpArgs{Op: "OpenFile", Fn: string(fn), Err: err})
	}
	// If successful, return file for file input output
	return f, nil
}

// CloseFile closes f and returns an error if f is nil or cannot be closed.
func CloseFile(f *os.File) error {
	// Return error in case f is nil
	if f == nil {
		return tserr.NilPtr()
	}
	// Close f
	if e := f.Close(); e != nil {
		// Return error if not successful
		return tserr.Op(&tserr.OpArgs{Op: "Close", Fn: f.Name(), Err: e})
	}
	// If successful, return nil
	return nil
}

// closeFileOnReturn closes f and records a close error only if no earlier error occurred.
func closeFileOnReturn(f *os.File, err *error) {
	// Always close the file, even when the operation already failed.
	if closeErr := CloseFile(f); *err == nil {
		// Report the close result without replacing the primary error.
		*err = closeErr
	}
}

// WriteStr writes string s to file with filename fn. It returns an error, if any. If
// fn exists already, the string will be appended to the file. If fn does not exist,
// it will create fn.
func WriteStr(fn Filename, s string) (err error) {
	// Return an error in case fn contains a blocked directory or filename
	if e := CheckFile(fn); e != nil {
		return tserr.Check(&tserr.CheckArgs{F: string(fn), Err: e})
	}
	// Open file fn with default flags and permission bits. If the file does
	// not exist, it is created.
	f, err := OpenFile(fn)
	// Return error, if OpenFile fails
	if err != nil {
		return tserr.Op(&tserr.OpArgs{Op: "OpenFile", Fn: string(fn), Err: err})
	}
	// Close the file on every return, preserving any write error.
	defer closeFileOnReturn(f, &err)
	// Write string s to file fn
	if _, e := f.WriteString(s); e != nil {
		// Report the failed write.
		return tserr.Op(&tserr.OpArgs{Op: "write string to", Fn: string(fn), Err: e})
	}
	// Let the deferred close report any remaining error.
	return nil
}

// WriteSingleStr writes a single string s to file fn. If fn exists, it is
// truncated to size zero first. If it does not exist, it is created. It
// returns an error, if any.
func WriteSingleStr(fn Filename, s string) error {
	// Return an error in case fn contains a blocked directory or filename
	if e := CheckFile(fn); e != nil {
		return tserr.Check(&tserr.CheckArgs{F: string(fn), Err: e})
	}
	// Truncate fn to size zero with ResetFile
	if e := ResetFile(fn); e != nil {
		// Return error if ResetFile fails
		return tserr.Op(&tserr.OpArgs{Op: "ResetFile", Fn: string(fn), Err: e})
	}
	// Write string s to fn with WriteStr
	if e := WriteStr(fn, s); e != nil {
		// Return error if WriteStr fails
		return tserr.Op(&tserr.OpArgs{Op: fmt.Sprintf("write string %v to", s), Fn: string(fn), Err: e})
	}
	// No error occurred, return nil
	return nil
}

// TouchFile updates the access and modification times of filename fn to the
// current time. If fn does not exist, it is created as an empty file. It returns
// an error, if any.
func TouchFile(fn Filename) error {
	// Return an error in case fn contains a blocked directory or filename
	if e := CheckFile(fn); e != nil {
		return tserr.Check(&tserr.CheckArgs{F: string(fn), Err: e})
	}
	// Check if file fn exists
	b, erre := ExistsFile(fn)
	// Return error if ExistsFile fails
	if erre != nil {
		return tserr.Op(&tserr.OpArgs{Op: "ExistsFile", Fn: string(fn), Err: erre})
	}
	// If fn exists, update the access and modification times of fn
	if b {
		// Get current time
		t := time.Now().Local()
		// Update access and modification times of fn. Return error, if any.
		if e := os.Chtimes(string(fn), t, t); e != nil {
			return tserr.Op(&tserr.OpArgs{Op: "Chtimes", Fn: string(fn), Err: e})
		}
	} else {
		// If file does not exist, then create fn with OpenFile.
		f, erro := OpenFile(fn)
		// Return error if OpenFile fails.
		if erro != nil {
			return tserr.Op(&tserr.OpArgs{Op: "OpenFile", Fn: string(fn), Err: erro})
		}
		// Close fn
		if e := f.Close(); e != nil {
			// Return error, if Close fails.
			return tserr.Op(&tserr.OpArgs{Op: "Close", Fn: string(fn), Err: e})
		}
	}
	// No error occurred and return nil
	return nil
}

// ReadFile returns the contents of f or an error if f cannot be read.
func ReadFile(f Filename) ([]byte, error) {
	// Return an error in case f contains a blocked directory or filename
	if e := CheckFile(f); e != nil {
		return nil, tserr.Check(&tserr.CheckArgs{F: string(f), Err: e})
	}
	// Read f and return its contents
	b, err := os.ReadFile(string(f))
	// Return b as nil and the retrieved error, if ReadFile fails
	if err != nil {
		return nil, tserr.Op(&tserr.OpArgs{Op: "ReadFile", Fn: string(f), Err: err})
	}
	// No error occurred, return contents and error is nil
	return b, nil
}

// Append holds the destination and input paths for AppendFile.
type Append struct {
	FileA Filename // The file to extend or create.
	FileI Filename // The file whose contents are appended to FileA.
}

// AppendFile appends the contents of a.FileI to a.FileA, creating a.FileA if
// necessary. It returns an error if a is nil or either operation fails.
func AppendFile(a *Append) (err error) {
	// Return error if pointer a is nil.
	if a == nil {
		return tserr.NilPtr()
	}
	// Return an error in case fileA contains a blocked directory or filename
	if e := CheckFile(a.FileA); e != nil {
		return tserr.Check(&tserr.CheckArgs{F: string(a.FileA), Err: e})
	}
	// Return an error in case fileI contains a blocked directory or filename
	if e := CheckFile(a.FileI); e != nil {
		return tserr.Check(&tserr.CheckArgs{F: string(a.FileI), Err: e})
	}
	// Read contents of fileI
	out, errr := ReadFile(a.FileI)
	// Return error, if any
	if errr != nil {
		return tserr.Op(&tserr.OpArgs{Op: "ReadFile", Fn: string(a.FileI), Err: errr})
	}
	// Open fileA. If it does not exist, then create fileA as empty file.
	f, erro := OpenFile(a.FileA)
	// Return error, if any
	if erro != nil {
		return tserr.Op(&tserr.OpArgs{Op: "OpenFile", Fn: string(a.FileA), Err: erro})
	}
	// Close the destination on every return, preserving any write error.
	defer closeFileOnReturn(f, &err)
	// Write contents of fileI to fileA
	if _, e := f.Write(out); e != nil {
		// Report the failed append.
		return tserr.Op(&tserr.OpArgs{Op: fmt.Sprintf("append file %v to", a.FileI), Fn: string(a.FileA), Err: e})
	}
	// Let the deferred close report any remaining error.
	return nil
}

// ExistsFile reports whether os.Stat finds fn. It returns an error for an empty
// fn or a stat failure other than a missing path. It does not validate fn's type or blocklist status.
func ExistsFile(fn Filename) (bool, error) {
	// Return an error in case fn is empty
	if fn == "" {
		return false, tserr.Empty("filename")
	}
	// Return exists on fn
	return exists[Filename](fn)
}

// ExistsDir reports whether os.Stat finds dn. It returns an error for an empty
// dn or a stat failure other than a missing path. It does not validate dn's type or blocklist status.
func ExistsDir(dn Directory) (bool, error) {
	// Return an error in case dn is empty
	if dn == "" {
		return false, tserr.Empty("directory name")
	}
	// Return exists on dn
	return exists[Directory](dn)
}

// exists retrieves FileInfo of fn using os.Stat. If os.Stat is successful, it returns true. If os.Stat returns an error reporting fn
// does not exist, it returns false. It returns false and an error for any other error of os.Stat.
func exists[T Fio](fn T) (bool, error) {
	// Retrieve FileInfo of fn
	_, err := os.Stat(string(fn))
	// If Stat is successful return true and error as nil
	if err == nil {
		return true, nil
	}
	// If Stat returns an error reporting fn does not exist, return false and error as nil
	if os.IsNotExist(err) {
		return false, nil
	}
	// For any other error of Stat return false and the error
	return false, tserr.Op(&tserr.OpArgs{Op: "FileInfo (Stat) of", Fn: string(fn), Err: err})
}

// RemoveDir removes directory d and all its contents. It returns an error, if there is any.
// If d does not exist, it returns an error. If d is a file, it also returns an error.
func RemoveDir(d Directory) error {
	// Return an error in case d contains a blocked directory or filename
	if e := CheckDir(d); e != nil {
		return tserr.Check(&tserr.CheckArgs{F: string(d), Err: e})
	}
	// Check if d exists
	b, err := ExistsDir(d)
	// Return an error if ExistsDir fails
	if err != nil {
		return tserr.Op(&tserr.OpArgs{Op: "check if exists", Fn: string(d), Err: err})
	}
	if b {
		// Remove directory named d, if it exists. Return an error, if RemoveAll fails
		if e := os.RemoveAll(string(d)); e != nil {
			return tserr.Op(&tserr.OpArgs{Op: "RemoveAll", Fn: string(d), Err: e})
		}

	} else {
		// Return an error if d does not exist
		return tserr.NotExistent(string(d))
	}
	// Return nil if no error occurred
	return nil
}

// RemoveFile removes file f. It returns an error, if there is any. If f is a directory
// it returns an error. If f does not exist, it also returns an error.
func RemoveFile(f Filename) error {
	// Return an error in case f contains a blocked directory or filename
	if e := CheckFile(f); e != nil {
		return tserr.Check(&tserr.CheckArgs{F: string(f), Err: e})
	}
	// Check if f exists
	b, err := ExistsFile(f)
	if err != nil {
		// Return an error if ExistsFile fails
		return tserr.Op(&tserr.OpArgs{Op: "check if exists", Fn: string(f), Err: err})
	}
	if b {
		// Remove f, if it exists
		if e := os.Remove(string(f)); e != nil {
			// Return an error if Remove fails
			return tserr.Op(&tserr.OpArgs{Op: "Remove", Fn: string(f), Err: e})
		}
	} else {
		// Return an error if f does not exist
		return tserr.NotExistent(string(f))
	}
	// No error occurred, return nil
	return nil
}

// ResetFile truncates fn to size zero. If fn does not exist, it is created as empty file.
// It returns an error, if there is any.
func ResetFile(fn Filename) error {
	// Return an error in case fn contains a blocked directory or filename
	if e := CheckFile(fn); e != nil {
		return tserr.Check(&tserr.CheckArgs{F: string(fn), Err: e})
	}
	// Check if fn exists
	b, err := ExistsFile(fn)
	if err != nil {
		// Return error, if ExistsFile fails
		return tserr.Op(&tserr.OpArgs{Op: "check if exists", Fn: string(fn), Err: err})
	}
	if !b {
		// If fn does not exist, it is created as an empty file with TouchFile
		if e := TouchFile(fn); e != nil {
			// Return error, if TouchFile fails
			return tserr.Op(&tserr.OpArgs{Op: "TouchFile", Fn: string(fn), Err: e})
		}
	}
	// Truncate file fn to size zero
	err = os.Truncate(string(fn), 0)
	if err != nil {
		// Return error if Truncate fails
		return tserr.Op(&tserr.OpArgs{Op: "Truncate", Fn: string(fn), Err: err})
	}
	// No error occurred, return nil
	return nil
}

// CreateDir creates a directory named d with any necessary parents. If d already exists as
// directory, it does nothing and returns nil. It returns an error, if there is any.
func CreateDir(d Directory) error {
	// Return an error in case d contains a blocked directory or filename
	if e := CheckDir(d); e != nil {
		return tserr.Check(&tserr.CheckArgs{F: string(d), Err: e})
	}
	// Create directory named d with any necessary parents
	err := os.MkdirAll(string(d), dperm)
	if err != nil {
		// Return an error, if MKdirAll fails
		return tserr.Op(&tserr.OpArgs{Op: "make directory", Fn: string(d), Err: err})
	}
	// No error occurred, return nil
	return nil
}

// FileSize returns the length in bytes for the regular file fn. If fn is a blocked filename,
// a directory or if FileInfo for fn cannot be retrieved, it returns 0 and an error.
func FileSize(fn Filename) (int64, error) {
	// Return an error in case fn contains a blocked directory or filename
	if err := CheckFile(fn); err != nil {
		return 0, tserr.Check(&tserr.CheckArgs{F: string(fn), Err: err})
	}
	// Retrieve FileInfo of fn
	fi, e := os.Stat(string(fn))
	if e != nil {
		// For any error of Stat return 0 and the error
		return 0, tserr.Op(&tserr.OpArgs{Op: "FileInfo (Stat) of", Fn: string(fn), Err: e})
	}
	return fi.Size(), nil
}

// Copy holds the source and destination paths for CopyFile.
type Copy struct {
	Src Filename // The existing file to read.
	Dst Filename // The new file to create.
}

// CopyFile copies a.Src to a new file at a.Dst. It returns an error if a is nil,
// a path is invalid, a.Dst already exists, or any file operation fails.
// A failure after creating a.Dst may leave a partial copy.
func CopyFile(a *Copy) (err error) {
	// Return error if pointer a is nil.
	if a == nil {
		return tserr.NilFailed("CopyFile")
	}
	// Return an error in case src contains a blocked directory or filename
	if e := CheckFile(a.Src); e != nil {
		return tserr.Check(&tserr.CheckArgs{F: string(a.Src), Err: e})
	}
	// Return an error in case dst contains a blocked directory or filename
	if e := CheckFile(a.Dst); e != nil {
		return tserr.Check(&tserr.CheckArgs{F: string(a.Dst), Err: e})
	}

	// Open source file
	srcFile, err := os.Open(string(a.Src))
	// Return an error if Open fails
	if err != nil {
		return tserr.Op(&tserr.OpArgs{Op: "Open", Fn: string(a.Src), Err: err})
	}

	// Close the source on every return after it is opened.
	defer closeFileOnReturn(srcFile, &err)

	// Create the destination only if its directory entry does not already exist.
	dstFile, err := os.OpenFile(string(a.Dst), os.O_WRONLY|os.O_CREATE|os.O_EXCL, fperm)
	// Report an existing destination without opening it for writing.
	if os.IsExist(err) {
		return tserr.AlreadyExistent(string(a.Dst))
	}
	// Report other creation failures.
	if err != nil {
		return tserr.Op(&tserr.OpArgs{Op: "Create", Fn: string(a.Dst), Err: err})
	}
	// Close the destination on every return after it is created.
	defer closeFileOnReturn(dstFile, &err)

	// Copy contents from source to destination
	if _, err := dstFile.ReadFrom(srcFile); err != nil {
		// Report the failed transfer.
		return tserr.Op(&tserr.OpArgs{Op: "ReadFrom", Fn: fmt.Sprintf("%v to %v", a.Src, a.Dst), Err: err})
	}

	// Let the deferred closes report any remaining error.
	return nil
}
