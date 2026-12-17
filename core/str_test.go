// Tests for the string utilities, against the C behavior.
// SPDX-License-Identifier: GPL-3.0-or-later
package core

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStrcasecmpNatural(t *testing.T) {
	// digit runs compare numerically: file2 < file10
	require.Negative(t, StrcasecmpNatural("file2", "file10"))
	require.Positive(t, StrcasecmpNatural("file10", "file2"))
	// equal apart from case: falls back to plain strcmp, uppercase first
	require.Negative(t, StrcasecmpNatural("Cube.001", "cube.001"))
	// more leading zeros sort after, as the tie breaker
	require.Positive(t, StrcasecmpNatural("a01b", "a1b"))
	require.Negative(t, StrcasecmpNatural("a1b", "a01b"))
	// "foo.bar" comes before "foo 1.bar"
	require.Negative(t, StrcasecmpNatural("foo.bar", "foo 1.bar"))
	// case-only difference falls back to plain comparison
	require.Negative(t, StrcasecmpNatural("ABC", "abc"))
	// a shorter prefix sorts in front
	require.Negative(t, StrcasecmpNatural("foo", "foo 1.bar"))
	require.Positive(t, StrcasecmpNatural("foo\x00z", "foo\x00a"))
}

func TestStrFormatByteUnit(t *testing.T) {
	require.Equal(t, "0 B", StrFormatByteUnit(0, true))
	require.Equal(t, "999 B", StrFormatByteUnit(999, false))
	// order 1 formats with zero decimals: 1.5 rounds to 2, as the C does
	require.Equal(t, "2 KiB", StrFormatByteUnit(1536, false))
	require.Equal(t, "2 KB", StrFormatByteUnit(1500, true))
	// one decimal is kept even when the fraction is zero
	require.Equal(t, "2.0 MiB", StrFormatByteUnit(2*1024*1024, false))
	require.Equal(t, "2.5 MiB", StrFormatByteUnit(2621440, false))
	// fractions are stripped to the shortest form
	require.Equal(t, "1.5 GiB", StrFormatByteUnit(int64(1.5*1024*1024*1024), false))
	require.Equal(t, "1.0 TiB", StrFormatByteUnit(1024*1024*1024*1024, false))
	require.Equal(t, "-1.0 MiB", StrFormatByteUnit(-1024*1024, false))
	require.Equal(t, "-1 KiB", StrFormatByteUnit(-1024, false))
}
