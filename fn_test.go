// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsfio_test

// Import packages
import (
	"fmt"           // Import fmt to format diagnostic messages.
	"os"            // Import os to inspect paths and create fixtures.
	"path/filepath" // Import filepath to construct native paths.
	"runtime"       // Import runtime to select Windows-specific cases.
	"slices"        // Import slices to compare blocklist copies.
	"testing"       // Import testing to run unit tests.

	"github.com/thorsphere/tserr" // Import tserr to identify validation errors.
	"github.com/thorsphere/tsfio" // Import tsfio to exercise its public API.
)

// TestBlockedDir verifies that both validators reject blocked directories and
// their descendants, but allow paths that merely share a name prefix.
func TestBlockedDir(t *testing.T) {
	// Define the directory cases to run against each blocklist entry.
	cases := []struct {
		name   string // The subtest name.
		suffix string // The text appended to the blocked directory.
		block  bool   // Whether the path must be rejected.
	}{
		{name: "exact", block: true},
		{name: "descendant", suffix: string(filepath.Separator) + "tsfio-validation-probe", block: true},
		{name: "sibling-prefix", suffix: "-tsfio-validation-probe"},
	}
	// Exercise all platform-specific blocked directories without changing them.
	for _, d := range tsfio.InvalDir() {
		// Check each match and non-match independently.
		for _, tc := range cases {
			// Identify the directory and comparison case in test output.
			t.Run(string(d)+"/"+tc.name, func(t *testing.T) {
				// Preserve the spelling under test rather than cleaning it here.
				path := string(d) + tc.suffix
				// Verify file validation against the same lexical rules.
				assertBlockedPath(t, "CheckFile", path, string(d), tc.block, tsfio.CheckFile(tsfio.Filename(path)))
				// Verify directory validation against the same lexical rules.
				assertBlockedPath(t, "CheckDir", path, string(d), tc.block, tsfio.CheckDir(tsfio.Directory(path)))
			})
		}
	}
}

// assertBlockedPath checks that err reflects the expected blocklist decision.
func assertBlockedPath(t *testing.T, op, path, blocked string, wantBlocked bool, err error) {
	// Attribute failures to the validator call under test.
	t.Helper()
	// A nonblocked probe should pass validation.
	if !wantBlocked {
		// Reject any error for a path expected to pass.
		if err != nil {
			// Include the validator and path in the failure.
			t.Errorf("%s(%q) = %v, want nil", op, path, err)
		}
		// No forbidden error is expected in this case.
		return
	}
	// Build the expected error to distinguish a blocklist match from a stat or type error.
	want := tserr.Forbidden(blocked)
	// Require the blocklist error for blocked paths.
	if err == nil || err.Error() != want.Error() {
		// Include the validator and both errors in the failure.
		t.Errorf("%s(%q) = %v, want %v", op, path, err, want)
	}
}

// TestBlockedFile verifies that both validators reject every exact blocklist match.
func TestBlockedFile(t *testing.T) {
	// Iterate over the platform's exact-match blocklist.
	for _, f := range tsfio.InvalFile() {
		// Verify rejection even when the path may not exist.
		assertBlockedPath(t, "CheckFile", string(f), string(f), true, tsfio.CheckFile(f))
		// Verify that directory validation also honors the exact-match list.
		assertBlockedPath(t, "CheckDir", string(f), string(f), true, tsfio.CheckDir(tsfio.Directory(f)))
	}
}

// TestWindowsBlocklistCase verifies that Windows blocklist comparisons ignore case.
func TestWindowsBlocklistCase(t *testing.T) {
	// Skip case-insensitive checks on other platforms.
	if runtime.GOOS != "windows" {
		// Only Windows uses case-insensitive blocklist matching.
		t.Skip("Windows blocklist comparison")
	}
	// Define cases for both blocklist comparison rules.
	cases := []struct {
		name    string         // The subtest name.
		path    tsfio.Filename // The input path with changed casing.
		blocked string         // The path named in the expected error.
	}{
		{name: "exact filename", path: `c:/pRoGrAm FiLeS`, blocked: `c:/pRoGrAm FiLeS`},
		{name: "directory descendant", path: `c:/wInDoWs/sYsTeM32/tsfio-validation-probe`, blocked: `C:\Windows\System32`},
	}
	// Check each spelling independently.
	for _, tc := range cases {
		// Use the subtest name to identify which comparison failed.
		t.Run(tc.name, func(t *testing.T) {
			// Verify blocklist rejection rather than an unrelated filesystem error.
			assertBlockedPath(t, "CheckFile", string(tc.path), tc.blocked, true, tsfio.CheckFile(tc.path))
		})
	}
}

// TestEmptyDir tests if CheckDir returns an error for an empty string
// as Directory. If it returns nil for the empty string as Directory,
// the test fails.
func TestEmptyDir(t *testing.T) {
	// If CheckDir of the empty string as Directory returns nil, then the test fails
	if err := tsfio.CheckDir(""); err == nil {
		t.Error(tserr.NilFailed("CheckDir"))
	}
}

// TestEmptyFile tests if CheckFile returns an error for an empty string
// as Filename. If it returns nil for the empty string as Filename,
// the test fails.
func TestEmptyFile(t *testing.T) {
	// If CheckFile of the empty string as Filename returns nil, then the test fails
	if err := tsfio.CheckFile(""); err == nil {
		t.Error(tserr.NilFailed("CheckFile"))
	}
}

// TestDir1 tests if CheckDir returns nil for a newly created temporary directory.
// If it returns an error, the test fails.
func TestDir1(t *testing.T) {
	// Create a temporary directory with name d
	d := tmpDir(t)
	// Test fails, if Checkdir returns an error for d
	if err := tsfio.CheckDir(d); err != nil {
		t.Error(tserr.Return(&tserr.ReturnArgs{
			Op:     fmt.Sprintf("CheckDir of %v", d),
			Actual: fmt.Sprint(err),
			Want:   "nil",
		}))
	}
	// Remove the temporary directory d
	rm(t, d)
}

// TestDir2 tests if CheckDir returns nil for a newly created temporary directory
// which is removed before the check. If it returns an error, the test fails.
func TestDir2(t *testing.T) {
	// Create a temporary directory with name d
	d := tmpDir(t)
	// Remove the temporary directory d before the check
	rm(t, d)
	// Test fails, if Checkdir returns an error for d
	if err := tsfio.CheckDir(d); err != nil {
		t.Error(tserr.Return(&tserr.ReturnArgs{
			Op:     fmt.Sprintf("CheckDir of %v", d),
			Actual: fmt.Sprint(err),
			Want:   "nil",
		}))
	}
}

// TestFile1 tests if CheckFile returns nil for a newly created temporary file.
// If it returns an error, the test fails.
func TestFile1(t *testing.T) {
	// Create a temporary file with name f
	f := tmpFile(t)
	// Test fails, if CheckFile returns an error for f
	if err := tsfio.CheckFile(f); err != nil {
		t.Error(tserr.Return(&tserr.ReturnArgs{
			Op:     fmt.Sprintf("CheckFile of %v", f),
			Actual: fmt.Sprint(err),
			Want:   "nil",
		}))
	}
	// Remove the temporary file f
	rm(t, f)
}

// TestFile2 tests if CheckFile returns nil for a newly created temporary file
// which is removed before the check. If it returns an error, the test fails.
func TestFile2(t *testing.T) {
	// Create a temporary file with name f
	f := tmpFile(t)
	// Remove the temporary file f before the check
	rm(t, f)
	// Test fails, if CheckFile returns an error for f
	if err := tsfio.CheckFile(f); err != nil {
		t.Error(tserr.Return(&tserr.ReturnArgs{
			Op:     fmt.Sprintf("CheckFile of %v", f),
			Actual: fmt.Sprint(err),
			Want:   "nil",
		}))
	}
}

// TestDir3 tests if CheckDir returns an error when it receives
// a temporary file. If it returns nil, the test fails.
func TestDir3(t *testing.T) {
	// Create a temporary file with name f
	f := tmpFile(t)
	// If CheckDir returns nil, the test fails
	if tsfio.CheckDir(tsfio.Directory(f)) == nil {
		t.Error(tserr.NilFailed(fmt.Sprintf("CheckDir of file %v", f)))
	}
	// Remove the temporary file f
	rm(t, f)
}

// TestFile3 tests if CheckFile returns an error when it receives a
// temporary directory. If it returns nil, the test fails.
func TestFile3(t *testing.T) {
	// Create a temporary directory with name d
	d := tmpDir(t)
	// If CheckFile returns nil, the test fails
	if tsfio.CheckFile(tsfio.Filename(d)) == nil {
		t.Error(tserr.NilFailed(fmt.Sprintf("CheckFile of directory %v", d)))
	}
	// Remove the temporary directory d
	rm(t, d)
}

// TestSprintf tests if Sprintf formats according to the format specifier and
// returns the resulting Filename or Directory. The test fails if not.
func TestSprintf(t *testing.T) {
	// Wanted string swant
	swant := os.TempDir() + string(os.PathSeparator) + testcase
	// Use Sprintf for a Directory d
	d := tsfio.Sprintf[tsfio.Directory]("%v%v%v", os.TempDir(), string(os.PathSeparator), testcase)
	// Use Sprintf for a Filename f
	f := tsfio.Sprintf[tsfio.Filename]("%v%v%v", os.TempDir(), string(os.PathSeparator), testcase)
	// If d does not equal swant, the test fails
	if tsfio.Directory(swant) != d {
		t.Error(tserr.EqualStr(&tserr.EqualStrArgs{
			Var:    "d",
			Want:   swant,
			Actual: string(d),
		}))
	}
	// If f does not equal swant, the test fails
	if tsfio.Filename(swant) != f {
		t.Error(tserr.EqualStr(&tserr.EqualStrArgs{
			Var:    "f",
			Want:   swant,
			Actual: string(f),
		}))
	}
}

// TestEmptyJoin tests Path to return an error if d and f are empty. The test fails if the returned path is not empty or the error is nil.
func TestEmptyJoin(t *testing.T) {
	// Retrieve p and e from Path
	p, e := tsfio.Path("", "")
	// The test fails if the returned path is not empty or the error is nil
	if p != "" || e == nil {
		t.Error(tserr.NilFailed("Path"))
	}
}

// TestBlockedDirJoin tests Path to return an empty path and an error in case d equals a blocked directory. The test
// fails if Path does not return an empty path or the error is nil.
func TestBlockedDirJoin(t *testing.T) {
	// The test fails if InvalDir is empty
	if len(tsfio.InvalDir()) == 0 {
		t.Fatal(tserr.NilPtr())
	}
	// Retrieve first blocked directory in d
	d := tsfio.InvalDir()[0]
	// Retrieve test filename in f
	f := testfile
	// Retrieve p from path with blocked directory d and test filename f
	p, e := tsfio.Path(d, f)
	// The test fails if Path does not return an empty path or the is nil
	if p != "" || e == nil {
		t.Error(tserr.NilFailed("Path"))
	}
}

// TestBlockedFileJoin tests Path to return an empty path and an error in case f equals a blocked filename. The test
// fails if Path does not return an empty path or the error is nil.
func TestBlockedFileJoin(t *testing.T) {
	// The test fails if InvalFile is empty
	if len(tsfio.InvalFile()) == 0 {
		t.Fatal(tserr.NilPtr())
	}
	// Retrieve the test directory name in d
	d := testdir
	// Retrieve first blocked filename in f
	f := tsfio.InvalFile()[0]
	// Retrieve p from Path with test directory d and blocked filename f
	p, e := tsfio.Path(d, f)
	// The test fails if Path does not return an empty path or the is nil
	if p != "" || e == nil {
		t.Error(tserr.NilFailed("Path"))
	}
}

// TestJoin tests Path to return the joined directory d and filename f. The test fails if Path returns
// an error or if Path does not match the expected result.
func TestJoin(t *testing.T) {
	// Retrieve test directory name in d
	d := testdir
	// Retrieve test filename in f
	f := testfile
	// Retrieve p from Path
	p, e := tsfio.Path(d, f)
	// The test fails if Path returns an error
	if e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "Path", Fn: fmt.Sprintf("%v,%v", d, f), Err: e}))
	}
	// Retrieve expected result from filepath.Join
	r := tsfio.Filename(filepath.Join(string(d), string(f)))
	// The test fails if the result of Path in p does not equal the expected result
	if p != r {
		t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "p", Actual: string(p), Want: string(r)}))
	}
}

// TestPathJoinedType verifies that Path rejects a directory at the joined
// path even when both operands pass validation separately.
func TestPathJoinedType(t *testing.T) {
	// Resolve relative filenames in an isolated working directory.
	t.Chdir(t.TempDir())
	// Create a separate base directory for the join.
	dir := tsfio.Directory(t.TempDir())
	// Use the same relative filename for the standalone and joined checks.
	file := tsfio.Filename("child")
	// Compute the expected join independently of Path.
	joined := filepath.Join(string(dir), string(file))
	// Verify a missing joined path is valid.
	if got, err := tsfio.Path(dir, file); err != nil || got != tsfio.Filename(joined) {
		// Stop if the operands or the missing result do not pass validation.
		t.Fatalf("Path(%q, %q) = (%q, %v), want (%q, nil)", dir, file, got, err, joined)
	}
	// Make only the joined path a directory.
	if err := os.Mkdir(joined, 0755); err != nil {
		// Stop if the fixture could not be created.
		t.Fatal(err)
	}
	// Verify that the resulting directory is rejected as a filename.
	if got, err := tsfio.Path(dir, file); got != "" || err == nil {
		// Report a missing error or a nonempty result on failure.
		t.Errorf("Path(%q, %q) = (%q, %v), want an empty path and an error", dir, file, got, err)
	}
}

// TestInvalDir tests InvalDir to return copies of the slice of blocked directories. It retrieves two copies. One copy of the slice
// is changed. The test fails if both copies are equal, if only one copy is changed.
func TestInvalDir(t *testing.T) {
	// Retrieve a copy of blocked directories from InvalDir
	d1 := tsfio.InvalDir()
	// Retrieve a copy of blocked directories from InvalDir
	d2 := tsfio.InvalDir()
	// Change the first copy
	d1[0] = testdir
	// The test fails if both copies are equal
	if slices.Equal(d1, d2) {
		t.Error(tserr.NotEqual(&tserr.NotEqualArgs{X: "d1", Y: "d2"}))
	}
}

// TestInvalFile tests InvalFIle to return copies of the slice of blocked filenames.
// It retrieves two copies. One copy of the slice is changed. The test fails
// if both copies are equal, if only one copy is changed.
func TestInvalFile(t *testing.T) {
	// Retrieve a copy of blocked directories from InvalFile
	f1 := tsfio.InvalFile()
	// Retrieve a copy of blocked directories from InvalFile
	f2 := tsfio.InvalFile()
	// Change the first copy
	f1[0] = testfile
	// The test fails if both copies are equal
	if slices.Equal(f1, f2) {
		t.Error(tserr.NotEqual(&tserr.NotEqualArgs{X: "f1", Y: "f2"}))
	}
}
