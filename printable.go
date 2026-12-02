// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsfio

// Import packages
import (
	"strings"      // Import the strings package for filtering runes.
	"unicode"      // Import the unicode package for printability checks.
	"unicode/utf8" // Import the utf8 package for UTF-8 validation and decoding.

	"github.com/thorsphere/tserr" // Import the tserr package for validation errors.
)

// Printable returns the runes of a that satisfy unicode.IsPrint, in their
// original order. It replaces each malformed UTF-8 byte with U+FFFD.
func Printable(a string) string {
	// Return the filtered string.
	return strings.Map(func(r rune) rune {
		// Keep printable runes.
		if unicode.IsPrint(r) {
			// Return r unchanged.
			return r
		}
		// Drop non-printable runes.
		return -1
	}, a)
}

// IsPrintable reports whether every string in a is valid UTF-8 and contains
// only runes that satisfy unicode.IsPrint. Empty strings are printable.
// If a is nil or empty, IsPrintable returns false and an error.
func IsPrintable(a []string) (bool, error) {
	// Reject nil and empty slices.
	if len(a) == 0 {
		// Return the empty-input error.
		return false, tserr.Empty("slice of strings a")
	}
	// Check each string in the slice.
	for _, s := range a {
		// Scan runes directly without allocating a filtered string.
		for i, r := range s {
			// Reject non-printable runes immediately.
			if !unicode.IsPrint(r) {
				// Report that s is not printable.
				return false, nil
			}
			// Distinguish an encoded U+FFFD from a UTF-8 decoding error.
			if r == utf8.RuneError {
				// Decode again to recover the width that range does not expose.
				_, width := utf8.DecodeRuneInString(s[i:])
				// A one-byte U+FFFD result indicates malformed input.
				if width == 1 {
					// Report that s is not printable.
					return false, nil
				}
			}
		}
	}
	// Report that every string is printable.
	return true, nil
}

// RuneToPrintable returns r as a string if it satisfies unicode.IsPrint, or
// an empty string otherwise. Invalid Unicode code points return U+FFFD.
func RuneToPrintable(r rune) string {
	// Preserve Go's string conversion for invalid rune values.
	if !utf8.ValidRune(r) {
		// Return the replacement character.
		return string(utf8.RuneError)
	}
	// Reject valid but non-printable runes.
	if !unicode.IsPrint(r) {
		// Return an empty string for a non-printable rune.
		return ""
	}
	// Convert only the printable rune to a string.
	return string(r)
}
