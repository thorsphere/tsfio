// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsfio

// Import packages
import "github.com/thorsphere/tserr" // Construct validation, operation, and mismatch errors.

// goldenDir and goldenFileType define the default location and suffix for golden files.
const (
	goldenDir      Directory = "testdata/" // Directory relative to the working directory.
	goldenFileType string    = ".golden"   // Suffix appended to the testcase name.
)

// Testcase represents named data to write to or compare with a golden file.
type Testcase struct {
	Name string // Name used to derive the golden file path.
	Data string // Reference data to write or actual data to compare.
}

// GoldenFilePath returns the validated join of testdata and name with the
// .golden suffix appended. The file need not exist. Path validation does not
// enforce containment within testdata.
func GoldenFilePath(name string) (Filename, error) {
	// Join and validate the relative directory and suffixed name.
	return Path(goldenDir, Filename(name+goldenFileType))
}

// CreateGoldenFile writes tc.Data unchanged to the golden file for tc.Name,
// creating testdata if needed and replacing any existing file contents.
// It returns an error if tc is nil or the file cannot be written.
func CreateGoldenFile(tc *Testcase) error {
	// Reject a nil testcase before touching the filesystem.
	if tc == nil {
		// Report the missing testcase.
		return tserr.NilPtr()
	}
	// Ensure the default directory exists.
	if err := CreateDir(goldenDir); err != nil {
		// Report the directory that could not be created.
		return tserr.Op(&tserr.OpArgs{Op: "CreateDir", Fn: string(goldenDir), Err: err})
	}
	// Resolve the destination for this testcase.
	fn, err := GoldenFilePath(tc.Name)
	// Stop if the destination is invalid.
	if err != nil {
		// Report the testcase whose path could not be resolved.
		return tserr.Op(&tserr.OpArgs{Op: "GoldenFilePath", Fn: tc.Name, Err: err})
	}
	// Replace the file contents without normalizing them.
	if err := WriteSingleStr(fn, tc.Data); err != nil {
		// Report the destination that could not be written.
		return tserr.Op(&tserr.OpArgs{Op: "WriteSingleStr", Fn: string(fn), Err: err})
	}
	// Return no error after writing the file.
	return nil
}

// EvalGoldenFile compares tc.Data with the golden file for tc.Name after
// replacing CRLF and lone CR with LF in both. All other bytes must match.
// It returns an error for a nil testcase, an unreadable reference, or a mismatch.
func EvalGoldenFile(tc *Testcase) error {
	// Reject a nil testcase before touching the filesystem.
	if tc == nil {
		// Report the missing testcase.
		return tserr.NilPtr()
	}
	// Resolve the reference for this testcase.
	fn, err := GoldenFilePath(tc.Name)
	// Stop if the reference path is invalid.
	if err != nil {
		// Report the testcase whose path could not be resolved.
		return tserr.Op(&tserr.OpArgs{Op: "GoldenFilePath", Fn: tc.Name, Err: err})
	}
	// Read the reference without modifying the file.
	ref, err := ReadFile(fn)
	// Stop if the reference cannot be read.
	if err != nil {
		// Report the reference file that could not be read.
		return tserr.Op(&tserr.OpArgs{Op: "ReadFile", Fn: string(fn), Err: err})
	}
	// Reuse the original reference string for comparison and diagnostics.
	want := string(ref)
	// Compare both inputs after normalizing only their newline sequences.
	if NormNewlinesStr(tc.Data) != NormNewlinesStr(want) {
		// Report the original values on mismatch.
		return tserr.EqualStr(&tserr.EqualStrArgs{Var: tc.Name, Actual: tc.Data, Want: want})
	}
	// Return no error for a match.
	return nil
}
