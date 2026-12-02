// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsfio_test

// Import packages
import (
	"os"            // Create and inspect fixtures independently of tsfio.
	"path/filepath" // Build fixture paths using native separators.
	"testing"       // Run table-driven tests in temporary directories.

	"github.com/thorsphere/tsfio" // Exercise the public golden-file API.
)

// TestGoldenFilePath verifies path construction and rejection of directories as files.
func TestGoldenFilePath(t *testing.T) {
	// Describe when the golden path is valid and when its object type is wrong.
	tests := []struct {
		label   string // Description of the subtest.
		makeDir bool   // Whether to put a directory at the golden file path.
	}{
		{label: "missing file"},
		{label: "directory at file path", makeDir: true},
	}
	// Run each case with its own working directory.
	for _, tt := range tests {
		// Keep working-directory changes out of parallel tests.
		t.Run(tt.label, func(t *testing.T) {
			// Resolve relative paths in a test-owned directory.
			t.Chdir(t.TempDir())
			// Derive the expected path independently of the API.
			want := tsfio.Filename(filepath.Join("testdata", "example.golden"))
			// Put a directory at the expected file path for the wrong-type case.
			if tt.makeDir {
				// Create the fixture and its parent directory.
				if err := os.MkdirAll(string(want), 0755); err != nil {
					// Stop if the fixture cannot be created.
					t.Fatal(err)
				}
				// A rejected path must be returned as an empty string.
				want = ""
			}
			// Resolve the name under test.
			got, err := tsfio.GoldenFilePath("example")
			// Verify both the returned path and error status.
			if got != want || (err != nil) != tt.makeDir {
				// Report unexpected paths and errors together.
				t.Errorf("GoldenFilePath(example) = (%q, %v), want (%q, error=%t)", got, err, want, tt.makeDir)
			}
		})
	}
}

// TestCreateGoldenFile verifies raw writes, replacement, and invalid inputs.
func TestCreateGoldenFile(t *testing.T) {
	// Describe successful writes and filesystem or input failures.
	tests := []struct {
		label   string          // Description of the subtest.
		tc      *tsfio.Testcase // Testcase passed to CreateGoldenFile.
		setup   string          // Path of an existing file to seed, if any.
		wantErr bool            // Whether creation should fail.
	}{
		{label: "creates testdata and preserves bytes", tc: &tsfio.Testcase{Name: "example", Data: " first\r\nsecond\r\t"}},
		{label: "replaces contents", tc: &tsfio.Testcase{Name: "example", Data: "new"}, setup: filepath.Join("testdata", "example.golden")},
		{label: "testdata is a file", tc: &tsfio.Testcase{Name: "example"}, setup: "testdata", wantErr: true},
		{label: "nil testcase", wantErr: true},
	}
	// Run each case with its own working directory.
	for _, tt := range tests {
		// Keep working-directory changes out of parallel tests.
		t.Run(tt.label, func(t *testing.T) {
			// Resolve relative paths in a test-owned directory.
			t.Chdir(t.TempDir())
			// Seed an existing file only when the case calls for one.
			if tt.setup != "" {
				// Write content longer than the replacement to catch incomplete truncation.
				writeGoldenFixture(t, tt.setup, "old fixture contents")
			}
			// Exercise the write operation.
			err := tsfio.CreateGoldenFile(tt.tc)
			// Stop if the error status is wrong.
			if (err != nil) != tt.wantErr {
				// Report unexpected acceptance or failure.
				t.Fatalf("CreateGoldenFile() error = %v, want error=%t", err, tt.wantErr)
			}
			// Skip reading the file when creation was supposed to fail.
			if tt.wantErr {
				// End the failure case after checking its error.
				return
			}
			// Read the expected path independently of the golden-file API.
			got, err := os.ReadFile(filepath.Join("testdata", "example.golden"))
			// Stop if the expected file is missing or unreadable.
			if err != nil {
				// Report the filesystem failure.
				t.Fatal(err)
			}
			// Compare exact bytes, including line endings and whitespace.
			if string(got) != tt.tc.Data {
				// Quote both values to show any invisible differences.
				t.Errorf("golden file contents = %q, want %q", got, tt.tc.Data)
			}
		})
	}
}

// TestEvalGoldenFile verifies newline normalization and exact matching of other bytes.
func TestEvalGoldenFile(t *testing.T) {
	// Use independent references so a broken writer cannot mask a comparison bug.
	tests := []struct {
		label   string // Description of the subtest.
		ref     string // Reference bytes to put on disk.
		actual  string // Data passed in the testcase.
		missing bool   // Whether to leave the reference missing.
		nilCase bool   // Whether to pass a nil testcase.
		wantErr bool   // Whether evaluation should fail.
	}{
		{label: "exact match", ref: "a\nb\n", actual: "a\nb\n"},
		{label: "empty reference and data"},
		{label: "normalize both sides", ref: " a\r\nb\rc\t\n", actual: " a\rb\nc\t\r\n"},
		{label: "different text", ref: "a\r\n", actual: "b\n", wantErr: true},
		{label: "trailing space matters", ref: "a \r\n", actual: "a\n", wantErr: true},
		{label: "final newline matters", ref: "a\r", actual: "a", wantErr: true},
		{label: "missing reference", missing: true, wantErr: true},
		{label: "nil testcase", missing: true, nilCase: true, wantErr: true},
	}
	// Run each case with its own working directory.
	for _, tt := range tests {
		// Keep working-directory changes out of parallel tests.
		t.Run(tt.label, func(t *testing.T) {
			// Resolve relative paths in a test-owned directory.
			t.Chdir(t.TempDir())
			// Seed the exact reference bytes when the file should exist.
			if !tt.missing {
				// Write the reference without calling CreateGoldenFile.
				writeGoldenFixture(t, filepath.Join("testdata", "example.golden"), tt.ref)
			}
			// Default to a nil testcase for the nil input scenario.
			var tc *tsfio.Testcase
			// Supply a testcase for the comparison and missing-reference scenarios.
			if !tt.nilCase {
				// Point to the same name used for the fixture.
				tc = &tsfio.Testcase{Name: "example", Data: tt.actual}
			}
			// Check whether evaluation returns the expected error status.
			if err := tsfio.EvalGoldenFile(tc); (err != nil) != tt.wantErr {
				// Show both data values to diagnose normalization failures.
				t.Errorf("EvalGoldenFile() with actual %q and reference %q: error = %v, want error=%t", tt.actual, tt.ref, err, tt.wantErr)
			}
		})
	}
}

// writeGoldenFixture writes a test-owned file at path, creating its parent if needed.
func writeGoldenFixture(t *testing.T, path, data string) {
	// Attribute fixture errors to the caller.
	t.Helper()
	// Create the parent directory for this fixture.
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		// Stop if the directory could not be created.
		t.Fatal(err)
	}
	// Seed the file with the exact bytes supplied by the test.
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		// Stop if the file could not be written.
		t.Fatal(err)
	}
}
