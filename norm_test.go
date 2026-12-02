// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsfio_test

// Import packages
import (
	"testing" // Run normalization tests.

	"github.com/thorsphere/tsfio" // Test the public normalization functions.
)

// TestNormNewlines verifies that both normalizers preserve non-newline bytes and
// that NormNewlinesBytes returns an independent slice without changing its input.
func TestNormNewlines(t *testing.T) {
	// Cover individual and mixed line endings, including adjacent and trailing CR.
	for _, tc := range []struct {
		name    string // The subtest name.
		input   string // The original bytes, represented as a string.
		want    string // The expected normalized bytes, represented as a string.
		wantNil bool   // Whether the byte result should be nil.
	}{
		{name: "empty", wantNil: true},
		{name: "LF", input: "a\nb\n", want: "a\nb\n"},
		{name: "CRLF", input: "a\r\nb\r\n", want: "a\nb\n"},
		{name: "CR", input: "a\rb\r", want: "a\nb\n"},
		{name: "mixed", input: "a\r\r\nb\n\rc\r", want: "a\n\nb\n\nc\n"},
		{name: "other bytes", input: " \t café\u2028\x00\xff\r\nend \t", want: " \t café\u2028\x00\xff\nend \t"},
	} {
		// Run both normalizers against the same expected output.
		t.Run(tc.name, func(t *testing.T) {
			// Compare the normalized string byte for byte.
			if got := tsfio.NormNewlinesStr(tc.input); got != tc.want {
				// Quote the strings so differences in whitespace are visible.
				t.Errorf("NormNewlinesStr(%q) = %q, want %q", tc.input, got, tc.want)
			}
			// Convert the input to a writable, non-nil slice, even for an empty string.
			input := []byte(tc.input)
			// Normalize the byte slice.
			got, err := tsfio.NormNewlinesBytes(input)
			// Check the error and distinguish a nil result from an empty slice.
			if err != nil || (got == nil) != tc.wantNil {
				// Stop before testing the contents of an unexpected result.
				t.Fatalf("NormNewlinesBytes(%q) = %#v, %v; want nil result: %t, and no error", tc.input, got, err, tc.wantNil)
			}
			// Compare the normalized output byte for byte.
			if string(got) != tc.want {
				// Quote the slices so differences in whitespace are visible.
				t.Errorf("NormNewlinesBytes(%q) = %q, want %q", tc.input, got, tc.want)
			}
			// Verify that normalization itself did not modify the input.
			if string(input) != tc.input {
				// Report the original and modified bytes.
				t.Fatalf("NormNewlinesBytes modified input: got %q, want %q", input, tc.input)
			}
			// Mutate any non-empty output to check for shared storage.
			if len(got) != 0 {
				// Flip all bits to guarantee the byte changes.
				got[0] = ^got[0]
				// Detect a change to the input through the result.
				if string(input) != tc.input {
					// Report that the slices share storage.
					t.Error("NormNewlinesBytes result aliases input")
				}
			}
		})
	}
}

// TestNormNewlinesBytesNil verifies that a nil input produces no output and an error.
func TestNormNewlinesBytesNil(t *testing.T) {
	// Call the normalizer with a nil slice.
	got, err := tsfio.NormNewlinesBytes(nil)
	// Check both results of nil-input validation.
	if got != nil || err == nil {
		// Report both results to distinguish output and error failures.
		t.Errorf("NormNewlinesBytes(nil) = %#v, %v; want nil output and an error", got, err)
	}
}
