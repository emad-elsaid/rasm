// String utilities: the subset of upstream core/intern/string.c the kit
// uses.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"cmp"
	"math"
	"strconv"
	"strings"
)

func isASCIIDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func digitRun(s string) (digits string, width int) {
	for width < len(s) && isASCIIDigit(s[width]) {
		width++
	}

	return strings.TrimLeft(s[:width], "0"), width
}

// StrcasecmpNatural is BLI_strcasecmp_natural: digit runs compare
// numerically, and "foo.bar" sorts before "foo 1.bar".
func StrcasecmpNatural(s1, s2 string) int {
	lower1, lower2 := strings.ToLower(s1), strings.ToLower(s2)
	tiebreaker := 0

	for lower1 != "" && lower2 != "" {
		c1, c2 := lower1[0], lower2[0]
		if isASCIIDigit(c1) && isASCIIDigit(c2) {
			a, width1 := digitRun(lower1)
			b, width2 := digitRun(lower2)
			if c := cmp.Compare(len(a), len(b)); c != 0 {
				return c
			}
			if c := strings.Compare(a, b); c != 0 {
				return c
			}
			// Equal numbers differ in width only by leading zeros.
			tiebreaker = cmp.Or(tiebreaker, cmp.Compare(width1, width2))
			lower1, lower2 = lower1[width1:], lower2[width2:]
			continue
		}

		switch {
		case c1 == c2:
			lower1, lower2 = lower1[1:], lower2[1:]
		case c1 == '.': // "foo.bar" comes before "foo 1.bar"
			return -1
		case c2 == '.':
			return 1
		default:
			return cmp.Compare(c1, c2)
		}
	}

	if tiebreaker != 0 {
		return tiebreaker
	}
	// still unequal only by case
	return strings.Compare(s1, s2)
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
