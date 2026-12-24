// SPDX-License-Identifier: GPL-3.0-or-later

package textedit

import (
	"strings"
	"unicode/utf8"

	"github.com/go-text/typesetting/segmenter"
)

// Text edit key results.
const (
	None = iota
	Changed
	Confirm
	Cancel
	Next
	Prev
)

// Mask replaces each grapheme in the first n bytes with one copy of mask.
func Mask(s string, n int, mask string) string {
	if n < 0 || n > len(s) {
		n = len(s)
	}

	count := utf8.RuneCountInString(s[:n])
	if count != n || strings.Contains(s[:n], "\r\n") {
		var seg segmenter.Segmenter

		seg.Init([]rune(s[:n]))

		count = 0
		for it := seg.GraphemeIterator(); it.Next(); {
			count++
		}
	}

	return strings.Repeat(mask, count)
}

// MaskOffset maps a count of displayed mask characters back to a source byte offset.
func MaskOffset(s string, count int) int {
	if count <= 0 {
		return 0
	}

	if utf8.RuneCountInString(s) == len(s) && !strings.Contains(s, "\r\n") {
		return min(count, len(s))
	}

	var seg segmenter.Segmenter

	seg.Init([]rune(s))

	offset := 0

	for it := seg.GraphemeIterator(); it.Next(); {
		for range it.Grapheme().Text {
			_, n := utf8.DecodeRuneInString(s[offset:])

			offset += n
		}

		count--
		if count == 0 {
			break
		}
	}

	return offset
}
