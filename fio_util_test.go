// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsfio_test

// Import packages
import (
	"os"            // Import os to create and inspect fixtures.
	"path/filepath" // Import filepath to build native fixture paths.
	"testing"       // Import testing for test-owned fixtures.
	"time"          // Import time for file modification times.

	"github.com/thorsphere/tsfio" // Import tsfio for typed fixture paths.
)

// The testcases use these tokens
const (
	testcase      string          = "test1234"        // test string
	testcase_unix string          = testcase + "\n"   // test string with a non-printable rune for a new line
	testcase_win  string          = testcase + "\r\n" // test string with a non-printable rune for a new line in Windows
	testcase_mac  string          = testcase + "\r"   // test string with a non-printable rune for a new line in Mac
	testfile      tsfio.Filename  = "test1234"        // test Filename
	testdir       tsfio.Directory = "test/"           // test Directory
	testRP        rune            = 'ú'               // Test printable rune
	testRNp       rune            = '\u001F'          // Test non-printable rune
)

// tmpDir returns a test-owned temporary directory.
func tmpDir(t *testing.T) tsfio.Directory {
	// Attribute failures to the caller.
	t.Helper()
	// Register the temporary directory for automatic cleanup.
	return tsfio.Directory(t.TempDir())
}

// tmpFile returns the path to an empty file in a test-owned temporary directory.
func tmpFile(t *testing.T) tsfio.Filename {
	// Attribute failures to the caller.
	t.Helper()
	// Choose a path within a unique directory.
	fn := filepath.Join(t.TempDir(), "fixture")
	// Create the empty fixture without using the library under test.
	if err := os.WriteFile(fn, nil, 0600); err != nil {
		// Stop before the caller uses an invalid fixture.
		t.Fatalf("create temporary file %q: %v", fn, err)
	}
	// Return the path of the fixture.
	return tsfio.Filename(fn)
}

// rm removes the test fixture at a or fails the test.
func rm[T tsfio.Fio](t *testing.T, a T) {
	// Attribute failures to the caller.
	t.Helper()
	// Remove the file or empty directory.
	if err := os.Remove(string(a)); err != nil {
		// Stop if the expected filesystem state could not be established.
		t.Fatalf("remove fixture %q: %v", a, err)
	}
}

// modTime returns the modification time of fn or fails the test.
func modTime(t *testing.T, fn tsfio.Filename) time.Time {
	// Attribute failures to the caller.
	t.Helper()
	// Retrieve the timestamp from the filesystem.
	fi, err := os.Stat(string(fn))
	// Stop if the fixture could not be inspected.
	if err != nil {
		t.Fatalf("stat fixture %q: %v", fn, err)
	}
	// Return the modification time as recorded by the filesystem.
	return fi.ModTime()
}
