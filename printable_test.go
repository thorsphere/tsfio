// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsfio_test

// Import packages
import (
	"testing" // Import the testing package for unit tests.

	"github.com/thorsphere/tsfio" // Import the tsfio package under test.
)

// TestPrintable verifies that filtering preserves printable runes in order.
func TestPrintable(t *testing.T) {
	// Define representative printable, control, and malformed input strings.
	tests := []struct {
		name string // The subtest name.
		in   string // The input string.
		want string // The expected filtered string.
	}{
		{name: "empty"},
		{name: "printable Unicode and spaces", in: " ú界 🙂 ", want: " ú界 🙂 "},
		{name: "mixed controls", in: "\x00a\tú\r\n界\x7f", want: "aú界"},
		{name: "only non-printable runes", in: "\t\n\u00a0"},
		{name: "encoded replacement rune", in: "a\ufffdb", want: "a\ufffdb"},
		{name: "malformed UTF-8", in: "a\xff\xfeb", want: "a\ufffd\ufffdb"},
	}
	// Run each filtering case independently.
	for _, tt := range tests {
		// Check the filtered output in a named subtest.
		t.Run(tt.name, func(t *testing.T) {
			// Compare the filtered string with the expected string.
			if got := tsfio.Printable(tt.in); got != tt.want {
				// Quote strings to make invisible characters visible in failures.
				t.Errorf("Printable(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestIsPrintable verifies the boolean and error contracts for string slices.
func TestIsPrintable(t *testing.T) {
	// Define cases for valid strings, invalid strings, and empty slices.
	tests := []struct {
		name    string   // The subtest name.
		in      []string // The input slice.
		want    bool     // Whether every string should be printable.
		wantErr bool     // Whether the call should return an error.
	}{
		{name: "nil slice", wantErr: true},
		{name: "empty slice", in: []string{}, wantErr: true},
		{name: "empty string", in: []string{""}, want: true},
		{name: "printable Unicode and spaces", in: []string{"a b", "ú界🙂"}, want: true},
		{name: "control in later string", in: []string{"abc", "d\ne"}},
		{name: "non-breaking space", in: []string{"a\u00a0b"}},
		{name: "encoded replacement rune", in: []string{"a\ufffdb"}, want: true},
		{name: "malformed UTF-8", in: []string{"a\xffb"}},
	}
	// Run each validation case independently.
	for _, tt := range tests {
		// Check both return values in a named subtest.
		t.Run(tt.name, func(t *testing.T) {
			// Validate the input slice.
			got, err := tsfio.IsPrintable(tt.in)
			// Compare the result and error presence with expectations.
			if got != tt.want || (err != nil) != tt.wantErr {
				// Report both return values for diagnosis.
				t.Errorf("IsPrintable(%q) = (%t, %v), want %t with error present: %t", tt.in, got, err, tt.want, tt.wantErr)
			}
		})
	}
}

// TestRuneToPrintable verifies filtering and Go's invalid-rune conversion.
func TestRuneToPrintable(t *testing.T) {
	// Define cases for printable, non-printable, and invalid runes.
	tests := []struct {
		name string // The subtest name.
		in   rune   // The input rune.
		want string // The expected string.
	}{
		{name: "zero rune"},
		{name: "printable Unicode", in: testRP, want: string(testRP)},
		{name: "control rune", in: testRNp},
		{name: "encoded replacement rune", in: '\ufffd', want: "\ufffd"},
		{name: "negative rune", in: -1, want: "\ufffd"},
		{name: "surrogate", in: 0xd800, want: "\ufffd"},
		{name: "above Unicode range", in: 0x110000, want: "\ufffd"},
	}
	// Run each conversion case independently.
	for _, tt := range tests {
		// Check the converted string in a named subtest.
		t.Run(tt.name, func(t *testing.T) {
			// Compare the conversion with the expected string.
			if got := tsfio.RuneToPrintable(tt.in); got != tt.want {
				// Report the numeric rune value to preserve invalid values in failures.
				t.Errorf("RuneToPrintable(%d) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
