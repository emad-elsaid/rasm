// String utilities: the subset of upstream core/intern/string.c the kit
// uses.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func lowerUnicode(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			b.WriteByte(s[i])
		} else {
			b.WriteRune(unicode.ToLower(r))
		}
		i += size
	}
	return b.String()
}

func compareBytes(a, b string) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			if int8(a[i]) < int8(b[i]) {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(a) < len(b):
		return -1
	case len(a) > len(b):
		return 1
	}
	return 0
}

// StrCasecmp is BLI_strcasecmp: a case-insensitive compare.
func StrCasecmp(s1, s2 string) int {
	s1 = lowerUnicode(s1)
	s2 = lowerUnicode(s2)
	for i := 0; i < len(s1) || i < len(s2); i++ {
		var c1, c2 byte
		if i < len(s1) {
			c1 = s1[i]
		}
		if i < len(s2) {
			c2 = s2[i]
		}
		if int8(c1) < int8(c2) { // C char is signed on the target
			return -1
		}
		if int8(c1) > int8(c2) {
			return 1
		}
	}
	return 0
}

// leftNumberStrcmp compares the digit runs at the heads of s1 and s2
// numerically; the leading-zero count breaks ties (string.c).
func leftNumberStrcmp(s1, s2 string, tiebreaker *int) int {
	p1, p2 := 0, 0

	// count and skip leading zeros
	numzero1 := 0
	for p1 < len(s1) && s1[p1] == '0' {
		numzero1++
		p1++
	}
	numzero2 := 0
	for p2 < len(s2) && s2[p2] == '0' {
		numzero2++
		p2++
	}

	// find the number of consecutive digits
	numdigit := 0
	for {
		d1 := p1+numdigit < len(s1) && isDigit(s1[p1+numdigit])
		d2 := p2+numdigit < len(s2) && isDigit(s2[p2+numdigit])
		if d1 && d2 {
			numdigit++
			continue
		}
		if d1 {
			return 1 // s2 is bigger
		}
		if d2 {
			return -1 // s1 is bigger
		}
		break
	}

	// same number of digits: compare the numbers
	if numdigit > 0 {
		if c := strings.Compare(s1[p1:p1+numdigit], s2[p2:p2+numdigit]); c != 0 {
			return c
		}
	}

	// number of leading zeros breaks ties, once
	if *tiebreaker == 0 {
		switch {
		case numzero1 > numzero2:
			*tiebreaker = 1
		case numzero1 < numzero2:
			*tiebreaker = -1
		}
	}
	return 0
}

func digitAt(s string, i int) bool { return i < len(s) && isDigit(s[i]) }

// StrcasecmpNatural is BLI_strcasecmp_natural: digit runs compare
// numerically, and "foo.bar" sorts before "foo 1.bar".
func StrcasecmpNatural(s1, s2 string) int {
	lower1, lower2 := lowerUnicode(s1), lowerUnicode(s2)
	d1, d2 := 0, 0
	tiebreaker := 0

	for {
		if digitAt(lower1, d1) && digitAt(lower2, d2) {
			if c := leftNumberStrcmp(lower1[d1:], lower2[d2:], &tiebreaker); c != 0 {
				return c
			}
			// some wasted work here, as upstream: skip the digit run
			d1++
			for digitAt(lower1, d1) {
				d1++
			}
			d2++
			for digitAt(lower2, d2) {
				d2++
			}
		}

		// end of either string first, so shorter strings sort in front
		if d1 >= len(lower1) || d2 >= len(lower2) {
			break
		}

		c1, c2 := lower1[d1], lower2[d2]
		switch {
		case c1 == c2:
			// continue
		case c1 == '.': // "foo.bar" comes before "foo 1.bar"
			return -1
		case c2 == '.':
			return 1
		case int8(c1) < int8(c2):
			return -1
		default:
			return 1
		}

		d1++
		d2++
	}

	if tiebreaker != 0 {
		return tiebreaker
	}
	// still unequal only by case: C's strcmp compares signed chars
	return compareBytes(s1, s2)
}

// StrFormatByteUnit is BLI_str_format_byte_unit: "1.5 KiB" (base-2) or
// "1.5 KB" (base-10), one decimal kept even when the fraction is zero.
func StrFormatByteUnit(bytes int64, base10 bool) string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"}
	base := 1024.0
	if base10 {
		units = []string{"B", "KB", "MB", "GB", "TB", "PB"}
		base = 1000
	}
	converted := float64(bytes)
	order := 0
	for math.Abs(converted) >= base && order+1 < len(units) {
		converted /= base
		order++
	}
	decimals := max(order-1, 0)
	s := strconv.FormatFloat(converted, 'f', decimals, 64)
	// BLI_str_rstrip_float_zero strips trailing zeroes, keeps one decimal
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		s = strings.TrimRight(s, "0")
		if len(s) == dot+1 {
			s += "0"
		}
	}
	return s + " " + units[order]
}
