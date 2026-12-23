// SPDX-License-Identifier: GPL-3.0-or-later

package textedit

import "strings"

// Text edit key results.
const (
	None = iota
	Changed
	Confirm
	Cancel
	Next
	Prev
)

// Mask replaces each rune in the first n bytes with one copy of mask.
func Mask(s string, n int, mask string) string {
	if n < 0 || n > len(s) {
		n = len(s)
	}

	var b strings.Builder

	for i := range n {
		if s[i]&0xC0 != 0x80 {
			b.WriteString(mask)
		}
	}

	return b.String()
}
