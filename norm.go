// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tsfio

// Import packages
import (
	"bytes"   // Replace byte sequences.
	"strings" // Replace string sequences.

	"github.com/thorsphere/tserr" // Construct validation errors.
)

// NormNewlinesBytes returns a copy of i with CRLF and lone CR replaced by LF.
// It preserves all other bytes. If i is nil, it returns nil and an error;
// if i is non-nil but empty, it returns nil without an error.
func NormNewlinesBytes(i []byte) ([]byte, error) {
	// Reject nil input while allowing a non-nil empty slice.
	if i == nil {
		// Return no output for nil input.
		return nil, tserr.NilPtr()
	}
	// Preserve the nil result for a non-nil empty slice.
	if len(i) == 0 {
		// Return no output and no error for empty input.
		return nil, nil
	}
	// Collapse CRLF pairs into a new slice, even if no pairs are present.
	o := bytes.ReplaceAll(i, []byte("\r\n"), []byte("\n"))
	// Scan the copy for lone CR bytes.
	for j, b := range o {
		// Leave every byte other than CR unchanged.
		if b == '\r' {
			// Replace CR in place without allocating a second slice.
			o[j] = '\n'
		}
	}
	// Return the normalized copy.
	return o, nil
}

// NormNewlinesStr returns i with CRLF and lone CR replaced by LF.
// It preserves all other bytes.
func NormNewlinesStr(i string) string {
	// Collapse CRLF pairs before replacing lone CR bytes.
	i = strings.ReplaceAll(i, "\r\n", "\n")
	// Return the result with lone CR bytes replaced by LF.
	return strings.ReplaceAll(i, "\r", "\n")
}
